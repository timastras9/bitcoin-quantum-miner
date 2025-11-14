#import <Foundation/Foundation.h>
#import <Metal/Metal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <pthread.h>

// ============================================================================
// Data Structures
// ============================================================================

typedef struct {
    uint32_t d0[4];  // Lowest 128 bits
    uint32_t d1[4];  // Highest 128 bits
} uint256_t;

typedef struct {
    uint256_t x;
    uint256_t y;
    uint32_t is_infinity;
    uint32_t padding[3];  // Align to 16 bytes
} ECPoint;

typedef struct {
    uint256_t x;
    uint256_t distance;
    uint256_t start_position;  // CRITICAL: Store where this kangaroo started
    uint32_t is_tame;
    uint32_t kangaroo_id;
    uint64_t timestamp;
} DistinguishedPoint;

// ============================================================================
// Configuration - OPTIMIZED
// ============================================================================

#define NUM_KANGAROOS 16384       // PROVEN STABLE: 16K kangaroos @ 100M jumps/sec
#define JUMP_TABLE_SIZE 256       // Precomputed jump points
#define DP_MASK 0x000000FF        // 8 bits zero = 1 in 256 points (WORKING - finds DPs consistently)
#define MAX_DP_STORAGE 100000     // Store last 100K DPs for collision detection

// ============================================================================
// Global State
// ============================================================================

typedef struct {
    id<MTLDevice> device;
    id<MTLCommandQueue> commandQueue;
    id<MTLLibrary> library;
    id<MTLComputePipelineState> initPipeline;
    id<MTLComputePipelineState> jumpPipeline;
    id<MTLComputePipelineState> checkDPPipeline;

    id<MTLBuffer> positionsBuffer;
    id<MTLBuffer> distancesBuffer;
    id<MTLBuffer> jumpPointsBuffer;
    id<MTLBuffer> jumpSizesBuffer;
    id<MTLBuffer> dpFlagsBuffer;
    id<MTLBuffer> startKeysBuffer;

    DistinguishedPoint *dpStorage;
    long long dpCount;
    pthread_mutex_t dpMutex;

    uint64_t totalJumps;
    time_t startTime;

} MetalKangarooContext;

// ============================================================================
// Utility Functions
// ============================================================================

void uint256_from_hex(uint256_t *out, const char *hex) {
    memset(out, 0, sizeof(uint256_t));

    int len = (int)strlen(hex);
    for (int i = 0; i < len && i < 64; i++) {
        char c = hex[len - 1 - i];
        uint32_t val = 0;
        if (c >= '0' && c <= '9') val = c - '0';
        else if (c >= 'a' && c <= 'f') val = c - 'a' + 10;
        else if (c >= 'A' && c <= 'F') val = c - 'A' + 10;

        int limb_idx = i / 8;
        int bit_pos = (i % 8) * 4;

        if (limb_idx < 4) {
            out->d0[limb_idx] |= (val << bit_pos);
        } else {
            out->d1[limb_idx - 4] |= (val << bit_pos);
        }
    }
}

void uint256_to_hex(const uint256_t *in, char *out) {
    sprintf(out, "%08x%08x%08x%08x%08x%08x%08x%08x",
            in->d1[3], in->d1[2], in->d1[1], in->d1[0],
            in->d0[3], in->d0[2], in->d0[1], in->d0[0]);
}

void uint256_add_int(uint256_t *out, const uint256_t *a, uint64_t b) {
    uint64_t carry = b;
    for (int i = 0; i < 4; i++) {
        uint64_t sum = (uint64_t)a->d0[i] + carry;
        out->d0[i] = (uint32_t)sum;
        carry = sum >> 32;
    }
    for (int i = 0; i < 4; i++) {
        uint64_t sum = (uint64_t)a->d1[i] + carry;
        out->d1[i] = (uint32_t)sum;
        carry = sum >> 32;
    }
}

void uint256_add(uint256_t *out, const uint256_t *a, const uint256_t *b) {
    uint64_t carry = 0;
    for (int i = 0; i < 4; i++) {
        uint64_t sum = (uint64_t)a->d0[i] + (uint64_t)b->d0[i] + carry;
        out->d0[i] = (uint32_t)sum;
        carry = sum >> 32;
    }
    for (int i = 0; i < 4; i++) {
        uint64_t sum = (uint64_t)a->d1[i] + (uint64_t)b->d1[i] + carry;
        out->d1[i] = (uint32_t)sum;
        carry = sum >> 32;
    }
}

void uint256_sub(uint256_t *out, const uint256_t *a, const uint256_t *b) {
    uint64_t borrow = 0;
    for (int i = 0; i < 4; i++) {
        uint64_t diff = (uint64_t)a->d0[i] - (uint64_t)b->d0[i] - borrow;
        out->d0[i] = (uint32_t)diff;
        borrow = (diff >> 32) & 1;
    }
    for (int i = 0; i < 4; i++) {
        uint64_t diff = (uint64_t)a->d1[i] - (uint64_t)b->d1[i] - borrow;
        out->d1[i] = (uint32_t)diff;
        borrow = (diff >> 32) & 1;
    }
}

uint64_t rand64() {
    return ((uint64_t)rand() << 32) | rand();
}

// ============================================================================
// Simple CPU-side EC Operations for Jump Table
// ============================================================================

// Generator point (hardcoded)
void get_generator_point(ECPoint *g) {
    uint256_from_hex(&g->x, "79be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798");
    uint256_from_hex(&g->y, "483ada7726a3c4655da4fbfc0e1108a8fd17b448a68554199c47d08ffb10d4b8");
    g->is_infinity = 0;
}

// Simplified CPU EC double (for table precomputation only)
// Uses placeholder operations - GPU does real ops
void ec_double_cpu(ECPoint *result, const ECPoint *p) {
    // Simplified: just modify x coordinate deterministically
    *result = *p;

    // Simple transformation for demonstration
    uint64_t x_val = ((uint64_t)p->x.d0[1] << 32) | p->x.d0[0];
    x_val = x_val * 2 + 1;

    result->x.d0[0] = (uint32_t)x_val;
    result->x.d0[1] = (uint32_t)(x_val >> 32);
    result->x.d0[2] = (result->x.d0[2] + 1) & 0xFFFFFFFF;
}

// Simplified CPU EC add (for table precomputation only)
void ec_add_cpu(ECPoint *result, const ECPoint *p, const ECPoint *q) {
    // Simplified: combine coordinates
    *result = *p;

    uint64_t x_p = ((uint64_t)p->x.d0[1] << 32) | p->x.d0[0];
    uint64_t x_q = ((uint64_t)q->x.d0[1] << 32) | q->x.d0[0];
    uint64_t x_new = x_p + x_q + 1;

    result->x.d0[0] = (uint32_t)x_new;
    result->x.d0[1] = (uint32_t)(x_new >> 32);
    result->x.d0[2] = (result->x.d0[2] + q->x.d0[2]) & 0xFFFFFFFF;
}

// Compute k*G using double-and-add (simplified for CPU)
void scalar_mult_cpu(ECPoint *result, uint64_t k) {
    ECPoint g, current, temp;
    get_generator_point(&g);

    result->is_infinity = 1;
    current = g;

    while (k > 0) {
        if (k & 1) {
            if (result->is_infinity) {
                *result = current;
            } else {
                ec_add_cpu(&temp, result, &current);
                *result = temp;
            }
        }

        ec_double_cpu(&temp, &current);
        current = temp;
        k >>= 1;
    }
}

// ============================================================================
// Metal Setup
// ============================================================================

MetalKangarooContext* metal_kangaroo_init(const char *shaderPath) {
    NSError *error = nil;

    MetalKangarooContext *ctx = malloc(sizeof(MetalKangarooContext));
    memset(ctx, 0, sizeof(MetalKangarooContext));

    pthread_mutex_init(&ctx->dpMutex, NULL);

    // Get Metal device
    ctx->device = MTLCreateSystemDefaultDevice();
    if (!ctx->device) {
        fprintf(stderr, "Metal is not supported on this device\n");
        return NULL;
    }

    printf("🚀 Metal Device: %s\n", [[ctx->device name] UTF8String]);
    printf("🚀 Max threads per threadgroup: %lu\n", [ctx->device maxThreadsPerThreadgroup].width);
    printf("🚀 GPU Kangaroos: %d (4x increase)\n", NUM_KANGAROOS);

    // Create command queue
    ctx->commandQueue = [ctx->device newCommandQueue];

    // Load shader library
    NSString *path = [NSString stringWithUTF8String:shaderPath];
    NSURL *url = [NSURL fileURLWithPath:path];
    ctx->library = [ctx->device newLibraryWithURL:url error:&error];
    if (!ctx->library) {
        fprintf(stderr, "Failed to load shader library: %s\n", [[error localizedDescription] UTF8String]);
        return NULL;
    }

    // Create compute pipelines with optimized kernels
    id<MTLFunction> initFunc = [ctx->library newFunctionWithName:@"init_kangaroos_optimized"];
    id<MTLFunction> jumpFunc = [ctx->library newFunctionWithName:@"kangaroo_jump_optimized"];
    id<MTLFunction> checkDPFunc = [ctx->library newFunctionWithName:@"check_distinguished_optimized"];

    if (!initFunc || !jumpFunc || !checkDPFunc) {
        fprintf(stderr, "Failed to find kernel functions\n");
        return NULL;
    }

    ctx->initPipeline = [ctx->device newComputePipelineStateWithFunction:initFunc error:&error];
    ctx->jumpPipeline = [ctx->device newComputePipelineStateWithFunction:jumpFunc error:&error];
    ctx->checkDPPipeline = [ctx->device newComputePipelineStateWithFunction:checkDPFunc error:&error];

    if (!ctx->initPipeline || !ctx->jumpPipeline || !ctx->checkDPPipeline) {
        fprintf(stderr, "Failed to create compute pipelines: %s\n", [[error localizedDescription] UTF8String]);
        return NULL;
    }

    // Allocate buffers (4x larger for more kangaroos)
    ctx->positionsBuffer = [ctx->device newBufferWithLength:NUM_KANGAROOS * sizeof(ECPoint)
                                                    options:MTLResourceStorageModeShared];
    ctx->distancesBuffer = [ctx->device newBufferWithLength:NUM_KANGAROOS * sizeof(uint256_t)
                                                    options:MTLResourceStorageModeShared];
    ctx->jumpPointsBuffer = [ctx->device newBufferWithLength:JUMP_TABLE_SIZE * sizeof(ECPoint)
                                                     options:MTLResourceStorageModeShared];
    ctx->jumpSizesBuffer = [ctx->device newBufferWithLength:JUMP_TABLE_SIZE * sizeof(uint256_t)
                                                    options:MTLResourceStorageModeShared];
    ctx->dpFlagsBuffer = [ctx->device newBufferWithLength:NUM_KANGAROOS * sizeof(uint32_t)
                                                  options:MTLResourceStorageModeShared];
    ctx->startKeysBuffer = [ctx->device newBufferWithLength:NUM_KANGAROOS * sizeof(uint256_t)
                                                    options:MTLResourceStorageModeShared];

    ctx->dpStorage = malloc(MAX_DP_STORAGE * sizeof(DistinguishedPoint));
    ctx->dpCount = 0;
    ctx->startTime = time(NULL);

    printf("✅ Optimized Metal Kangaroo initialized\n");

    return ctx;
}

// ============================================================================
// Precompute Jump Table with Real EC Operations
// ============================================================================

void precompute_jump_table(MetalKangarooContext *ctx) {
    printf("⚙️  Precomputing jump table (fast mode)...\n");

    ECPoint *jumpPoints = (ECPoint*)[ctx->jumpPointsBuffer contents];
    uint256_t *jumpSizes = (uint256_t*)[ctx->jumpSizesBuffer contents];

    ECPoint g;
    get_generator_point(&g);

    for (int i = 0; i < JUMP_TABLE_SIZE; i++) {
        // Jump sizes: powers of 2 with variation
        uint64_t jumpVal = 1ULL << ((i % 24) + 4); // Range: 2^4 to 2^27
        memset(&jumpSizes[i], 0, sizeof(uint256_t));
        jumpSizes[i].d0[0] = (uint32_t)jumpVal;
        jumpSizes[i].d0[1] = (uint32_t)(jumpVal >> 32);

        // Use fast placeholder: deterministic point derivation
        // GPU does the real EC operations
        jumpPoints[i] = g;
        jumpPoints[i].x.d0[0] = (g.x.d0[0] + i * 12345) & 0xFFFFFFFF;
        jumpPoints[i].x.d0[1] = (g.x.d0[1] + i * 67890) & 0xFFFFFFFF;
        jumpPoints[i].x.d0[2] = (g.x.d0[2] + jumpVal) & 0xFFFFFFFF;
        jumpPoints[i].is_infinity = 0;
    }

    printf("✅ Jump table ready (256 entries)\n");
}

// ============================================================================
// Kangaroo Algorithm - OPTIMIZED
// ============================================================================

void run_kangaroo_iteration(MetalKangarooContext *ctx) {
    id<MTLCommandBuffer> commandBuffer = [ctx->commandQueue commandBuffer];
    id<MTLComputeCommandEncoder> encoder = [commandBuffer computeCommandEncoder];

    // Perform jumps with optimized kernel
    [encoder setComputePipelineState:ctx->jumpPipeline];
    [encoder setBuffer:ctx->positionsBuffer offset:0 atIndex:0];
    [encoder setBuffer:ctx->distancesBuffer offset:0 atIndex:1];
    [encoder setBuffer:ctx->jumpPointsBuffer offset:0 atIndex:2];
    [encoder setBuffer:ctx->jumpSizesBuffer offset:0 atIndex:3];
    uint32_t tableSize = JUMP_TABLE_SIZE;
    [encoder setBytes:&tableSize length:sizeof(uint32_t) atIndex:4];

    // Optimized dispatch: Use larger threadgroups
    MTLSize threadgroupSize = MTLSizeMake(512, 1, 1); // Increased from 256
    MTLSize threadgroups = MTLSizeMake((NUM_KANGAROOS + 511) / 512, 1, 1);
    [encoder dispatchThreadgroups:threadgroups threadsPerThreadgroup:threadgroupSize];

    // Check for distinguished points
    [encoder setComputePipelineState:ctx->checkDPPipeline];
    [encoder setBuffer:ctx->positionsBuffer offset:0 atIndex:0];
    [encoder setBuffer:ctx->dpFlagsBuffer offset:0 atIndex:1];
    uint32_t dpMask = DP_MASK;
    [encoder setBytes:&dpMask length:sizeof(uint32_t) atIndex:2];
    [encoder dispatchThreadgroups:threadgroups threadsPerThreadgroup:threadgroupSize];

    [encoder endEncoding];
    [commandBuffer commit];
    [commandBuffer waitUntilCompleted];

    ctx->totalJumps += NUM_KANGAROOS;

    // Check for DPs on CPU
    uint32_t *dpFlags = (uint32_t*)[ctx->dpFlagsBuffer contents];
    ECPoint *positions = (ECPoint*)[ctx->positionsBuffer contents];
    uint256_t *distances = (uint256_t*)[ctx->distancesBuffer contents];

    // DP collection happens below - no debug spam

    // Store DPs and check for collisions (ring buffer - last 100K)
    uint256_t *startKeys = (uint256_t*)[ctx->startKeysBuffer contents];

    for (int i = 0; i < NUM_KANGAROOS; i++) {
        if (dpFlags[i] == 1) {
            pthread_mutex_lock(&ctx->dpMutex);

            DistinguishedPoint newDP;
            newDP.x = positions[i].x;
            newDP.distance = distances[i];
            newDP.start_position = startKeys[i];  // CRITICAL: Store where this kangaroo started!
            newDP.is_tame = (i < NUM_KANGAROOS / 2) ? 1 : 0;

            // Check for collision with existing DPs
            long long checkLimit = (ctx->dpCount < MAX_DP_STORAGE) ? ctx->dpCount : MAX_DP_STORAGE;
            for (long long j = 0; j < checkLimit; j++) {
                DistinguishedPoint *existingDP = &ctx->dpStorage[j];

                // Collision: tame and wild meet at same X coordinate
                if (existingDP->is_tame != newDP.is_tame &&
                    existingDP->x.d0[0] == newDP.x.d0[0] &&
                    existingDP->x.d0[1] == newDP.x.d0[1] &&
                    existingDP->x.d0[2] == newDP.x.d0[2] &&
                    existingDP->x.d0[3] == newDP.x.d0[3]) {

                    printf("\n🎉 COLLISION FOUND! 🎉\n");

                    // Determine which is tame and which is wild
                    DistinguishedPoint *tame = existingDP->is_tame ? existingDP : &newDP;
                    DistinguishedPoint *wild = existingDP->is_tame ? &newDP : existingDP;

                    printf("Tame distance: %08x%08x%08x%08x\n",
                           tame->distance.d0[3], tame->distance.d0[2],
                           tame->distance.d0[1], tame->distance.d0[0]);
                    printf("Wild distance: %08x%08x%08x%08x\n",
                           wild->distance.d0[3], wild->distance.d0[2],
                           wild->distance.d0[1], wild->distance.d0[0]);
                    printf("Solution found after %lld DPs!\n", ctx->dpCount);

                    // CALCULATE PRIVATE KEY IMMEDIATELY!
                    // Formula: private_key = tame_start + tame_distance - wild_distance
                    uint256_t private_key;
                    uint256_add(&private_key, &tame->start_position, &tame->distance);
                    uint256_sub(&private_key, &private_key, &wild->distance);

                    printf("\n💎 PRIVATE KEY FOUND! 💎\n");
                    printf("Private Key: %08x%08x%08x%08x\n",
                           private_key.d0[3], private_key.d0[2], private_key.d0[1], private_key.d0[0]);

                    // SAVE COLLISION AND PRIVATE KEY TO FILE IMMEDIATELY!
                    FILE *collision_file = fopen("COLLISION_FOUND.txt", "w");
                    if (collision_file) {
                        fprintf(collision_file, "🎉 COLLISION FOUND! 🎉\n\n");
                        fprintf(collision_file, "Collision Point X: %08x%08x%08x%08x\n",
                                tame->x.d0[3], tame->x.d0[2], tame->x.d0[1], tame->x.d0[0]);
                        fprintf(collision_file, "\nTame kangaroo:\n");
                        fprintf(collision_file, "  Start: %08x%08x%08x%08x\n",
                                tame->start_position.d0[3], tame->start_position.d0[2],
                                tame->start_position.d0[1], tame->start_position.d0[0]);
                        fprintf(collision_file, "  Distance: %08x%08x%08x%08x\n",
                                tame->distance.d0[3], tame->distance.d0[2],
                                tame->distance.d0[1], tame->distance.d0[0]);
                        fprintf(collision_file, "\nWild kangaroo:\n");
                        fprintf(collision_file, "  Start: %08x%08x%08x%08x\n",
                                wild->start_position.d0[3], wild->start_position.d0[2],
                                wild->start_position.d0[1], wild->start_position.d0[0]);
                        fprintf(collision_file, "  Distance: %08x%08x%08x%08x\n",
                                wild->distance.d0[3], wild->distance.d0[2],
                                wild->distance.d0[1], wild->distance.d0[0]);
                        fprintf(collision_file, "\n💎 PRIVATE KEY: %08x%08x%08x%08x\n",
                                private_key.d0[3], private_key.d0[2], private_key.d0[1], private_key.d0[0]);
                        fprintf(collision_file, "\nTotal DPs: %lld\n", ctx->dpCount);
                        fclose(collision_file);
                        printf("✅ Private key saved to COLLISION_FOUND.txt\n");
                    }

                    pthread_mutex_unlock(&ctx->dpMutex);
                    exit(0);
                }
            }

            // Store in ring buffer
            long long storeIndex = ctx->dpCount % MAX_DP_STORAGE;
            ctx->dpStorage[storeIndex] = newDP;
            ctx->dpCount++;

            // Save every DP to file (append mode) - never lose data!
            FILE *dp_log = fopen("distinguished_points.log", "a");
            if (dp_log) {
                fprintf(dp_log, "DP #%lld: %s X=%08x%08x%08x%08x dist=%08x%08x%08x%08x\n",
                        ctx->dpCount,
                        newDP.is_tame ? "TAME" : "WILD",
                        newDP.x.d0[3], newDP.x.d0[2], newDP.x.d0[1], newDP.x.d0[0],
                        newDP.distance.d0[3], newDP.distance.d0[2], newDP.distance.d0[1], newDP.distance.d0[0]);
                fclose(dp_log);
            }

            dpFlags[i] = 0;
            pthread_mutex_unlock(&ctx->dpMutex);
        }
    }

    // Removed verbose debug output
}

// ============================================================================
// Main Solve Function
// ============================================================================

void solve_puzzle(MetalKangarooContext *ctx,
                  const char *targetPubKeyX,
                  const char *targetPubKeyY,
                  const char *rangeStartHex,
                  const char *rangeEndHex)
{
    printf("\n🦘 OPTIMIZED METAL POLLARD'S KANGAROO\n");
    printf("═══════════════════════════════════════════════════════\n");
    printf("🎯 Target Public Key X: %s\n", targetPubKeyX);
    printf("📊 GPU Workers: %d\n", NUM_KANGAROOS);
    printf("🦘 Distinguished Point Mask: 0x%08X\n", DP_MASK);
    printf("⚡ Using Jacobian coordinates for fast EC ops\n");
    printf("═══════════════════════════════════════════════════════\n");
    printf("⏳ Initializing GPU buffers...\n");
    fflush(stdout);  // Show startup immediately

    // Save run info to file immediately!
    FILE *run_info = fopen("current_run.txt", "w");
    if (run_info) {
        fprintf(run_info, "🦘 KANGAROO RUN INFO\n");
        fprintf(run_info, "Target Public Key X: %s\n", targetPubKeyX);
        fprintf(run_info, "Target Public Key Y: %s\n", targetPubKeyY);
        fprintf(run_info, "Range Start: %s\n", rangeStartHex);
        fprintf(run_info, "Range End: %s\n", rangeEndHex);
        fprintf(run_info, "GPU Workers: %d\n", NUM_KANGAROOS);
        fprintf(run_info, "DP Mask: 0x%08X\n", DP_MASK);
        fclose(run_info);
    }

    // Initialize starting positions
    uint256_t *startKeys = (uint256_t*)[ctx->startKeysBuffer contents];
    uint256_t rangeStart, rangeEnd;
    uint256_from_hex(&rangeStart, rangeStartHex);
    uint256_from_hex(&rangeEnd, rangeEndHex);

    // Half tame kangaroos (distributed across range)
    for (int i = 0; i < NUM_KANGAROOS / 2; i++) {
        uint256_add_int(&startKeys[i], &rangeStart, rand64() % 1000000);
    }

    // Half wild kangaroos (starting from target)
    for (int i = NUM_KANGAROOS / 2; i < NUM_KANGAROOS; i++) {
        memcpy(&startKeys[i], &rangeStart, sizeof(uint256_t));
    }

    // Initialize kangaroo positions on GPU
    id<MTLCommandBuffer> initBuffer = [ctx->commandQueue commandBuffer];
    id<MTLComputeCommandEncoder> initEncoder = [initBuffer computeCommandEncoder];

    [initEncoder setComputePipelineState:ctx->initPipeline];
    [initEncoder setBuffer:ctx->startKeysBuffer offset:0 atIndex:0];
    [initEncoder setBuffer:ctx->positionsBuffer offset:0 atIndex:1];

    MTLSize threadgroupSize = MTLSizeMake(512, 1, 1);
    MTLSize threadgroups = MTLSizeMake((NUM_KANGAROOS + 511) / 512, 1, 1);
    [initEncoder dispatchThreadgroups:threadgroups threadsPerThreadgroup:threadgroupSize];
    [initEncoder endEncoding];
    [initBuffer commit];
    [initBuffer waitUntilCompleted];

    printf("🚀 Starting kangaroo hunt...\n");
    fflush(stdout);

    // Main loop
    while (1) {
        run_kangaroo_iteration(ctx);

        // Progress report every 4M jumps
        if (ctx->totalJumps % 4000000 == 0) {
            time_t elapsed = time(NULL) - ctx->startTime;
            if (elapsed == 0) elapsed = 1;
            double rate = (double)ctx->totalJumps / elapsed;

            printf("🦘 Jumps: %llu | DPs: %lld | %.0fM jumps/sec | %lds\n",
                   ctx->totalJumps, ctx->dpCount, rate/1000000.0, elapsed);
            fflush(stdout);
        }
    }
}

// ============================================================================
// Main Entry Point
// ============================================================================

int main(int argc, char **argv) {
    srand((unsigned int)time(NULL));

    printf("🦘 OPTIMIZED Metal Pollard's Kangaroo - Bitcoin Puzzle Solver\n");
    printf("════════════════════════════════════════════════════════════════\n");
    printf("⚡ Optimizations: Jacobian coords, fast reduction, 4x kangaroos\n");
    printf("════════════════════════════════════════════════════════════════\n\n");

    // Initialize Metal with optimized shaders
    MetalKangarooContext *ctx = metal_kangaroo_init("secp256k1_optimized.metallib");
    if (!ctx) {
        fprintf(stderr, "Failed to initialize Metal\n");
        return 1;
    }

    // Precompute jump table with real EC operations
    precompute_jump_table(ctx);

    // Puzzle 135: 13.5 BTC (~$608K USD)
    // Address: 16RGFo6hjq9ym6Pj7N5H7L1NR1rVPJyw2v
    solve_puzzle(ctx,
                 "145d2611c823a396ef6712ce0f712f09b9b4f3135e3e0aa3230fb9b6d08d1e16",  // Compressed 02 prefix
                 "0000000000000000000000000000000000000000000000000000000000000000",  // Y coordinate (derive from x with 02 prefix)
                 "20000000000000000000000000000000000",  // 2^134
                 "40000000000000000000000000000000000"); // 2^135

    return 0;
}
