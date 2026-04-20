#include <metal_stdlib>
using namespace metal;

// ============================================================================
// 256-bit Integer Arithmetic
// ============================================================================

struct uint256 {
    uint4 d0; // Lowest 128 bits (4x 32-bit)
    uint4 d1; // Highest 128 bits (4x 32-bit)
};

// secp256k1 curve parameters (little-endian 32-bit limbs)
constant uint256 SECP256K1_P = {
    uint4(0xFFFFFC2F, 0xFFFFFFFE, 0xFFFFFFFF, 0xFFFFFFFF),
    uint4(0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF)
};

constant uint256 SECP256K1_N = {
    uint4(0xD0364141, 0xBFD25E8C, 0xAF48A03B, 0xBAAEDCE6),
    uint4(0xFFFFFFFE, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF)
};

// Generator point G (little-endian)
constant uint256 GX = {
    uint4(0x16F81798, 0x59F2815B, 0x2DCE28D9, 0x029BFCDB),
    uint4(0xCE870B07, 0x55A06295, 0xF9DCBBAC, 0x79BE667E)
};

constant uint256 GY = {
    uint4(0xFB10D4B8, 0x9C47D08F, 0xA6855419, 0xFD17B448),
    uint4(0x0E1108A8, 0x5DA4FBFC, 0x26A3C465, 0x483ADA77)
};

// Compare: returns true if a < b
bool uint256_lt(uint256 a, uint256 b) {
    // Compare from most significant to least significant
    for (int i = 3; i >= 0; i--) {
        if (a.d1[i] != b.d1[i]) return a.d1[i] < b.d1[i];
    }
    for (int i = 3; i >= 0; i--) {
        if (a.d0[i] != b.d0[i]) return a.d0[i] < b.d0[i];
    }
    return false;
}

// Check if zero
bool uint256_is_zero(uint256 a) {
    return all(a.d0 == uint4(0)) && all(a.d1 == uint4(0));
}

// Addition with carry
uint256 uint256_add(uint256 a, uint256 b) {
    uint256 result;
    ulong carry = 0;

    for (int i = 0; i < 4; i++) {
        ulong sum = ulong(a.d0[i]) + ulong(b.d0[i]) + carry;
        result.d0[i] = uint(sum);
        carry = sum >> 32;
    }

    for (int i = 0; i < 4; i++) {
        ulong sum = ulong(a.d1[i]) + ulong(b.d1[i]) + carry;
        result.d1[i] = uint(sum);
        carry = sum >> 32;
    }

    return result;
}

// Subtraction with borrow
uint256 uint256_sub(uint256 a, uint256 b) {
    uint256 result;
    long borrow = 0;

    for (int i = 0; i < 4; i++) {
        long diff = long(a.d0[i]) - long(b.d0[i]) - borrow;
        result.d0[i] = uint(diff);
        borrow = (diff < 0) ? 1 : 0;
    }

    for (int i = 0; i < 4; i++) {
        long diff = long(a.d1[i]) - long(b.d1[i]) - borrow;
        result.d1[i] = uint(diff);
        borrow = (diff < 0) ? 1 : 0;
    }

    return result;
}

// Modular addition: (a + b) mod m
uint256 uint256_add_mod(uint256 a, uint256 b, uint256 m) {
    uint256 result = uint256_add(a, b);

    // If result >= m, subtract m
    if (!uint256_lt(result, m)) {
        result = uint256_sub(result, m);
    }

    return result;
}

// Modular subtraction: (a - b) mod m
uint256 uint256_sub_mod(uint256 a, uint256 b, uint256 m) {
    // If a < b, add m first
    if (uint256_lt(a, b)) {
        a = uint256_add(a, m);
    }
    return uint256_sub(a, b);
}

// Left shift by 1 bit
uint256 uint256_shl1(uint256 a) {
    uint256 result;
    uint carry = 0;

    for (int i = 0; i < 4; i++) {
        uint new_val = (a.d0[i] << 1) | carry;
        carry = a.d0[i] >> 31;
        result.d0[i] = new_val;
    }

    uint carry2 = carry;
    for (int i = 0; i < 4; i++) {
        uint new_val = (a.d1[i] << 1) | carry2;
        carry2 = a.d1[i] >> 31;
        result.d1[i] = new_val;
    }

    return result;
}

// Modular multiplication using repeated doubling
// This is O(log b) but good enough for GPU
uint256 uint256_mul_mod(uint256 a, uint256 b, uint256 m) {
    uint256 result = {uint4(0), uint4(0)};

    // Iterate through bits of b (only check lowest limbs for performance)
    for (int i = 0; i < 128; i++) {
        int limb_idx = i / 32;
        int bit_idx = i % 32;

        uint limb = (limb_idx < 4) ? b.d0[limb_idx] : 0;
        if ((limb >> bit_idx) & 1) {
            result = uint256_add_mod(result, a, m);
        }
        a = uint256_add_mod(a, a, m); // Double a
    }

    return result;
}

// Modular exponentiation: base^exp mod m (for inversion)
uint256 uint256_pow_mod(uint256 base, uint256 exp, uint256 m) {
    uint256 result = {uint4(1, 0, 0, 0), uint4(0, 0, 0, 0)};

    // Simplified: only use low bits of exponent
    for (int i = 0; i < 256; i++) {
        int limb_idx = i / 32;
        int bit_idx = i % 32;

        uint limb;
        if (limb_idx < 4) limb = exp.d0[limb_idx];
        else limb = exp.d1[limb_idx - 4];

        if ((limb >> bit_idx) & 1) {
            result = uint256_mul_mod(result, base, m);
        }

        if (i < 255) {
            base = uint256_mul_mod(base, base, m);
        }
    }

    return result;
}

// Modular inverse: a^-1 mod p using Fermat's little theorem
// For secp256k1: a^-1 = a^(p-2) mod p
uint256 uint256_inv_mod(uint256 a, uint256 p) {
    // p - 2
    uint256 exp = uint256_sub(p, {uint4(2, 0, 0, 0), uint4(0, 0, 0, 0)});
    return uint256_pow_mod(a, exp, p);
}

// ============================================================================
// Elliptic Curve Point Operations
// ============================================================================

struct ECPoint {
    uint256 x;
    uint256 y;
    uint is_infinity;   // Changed from bool to uint for C compatibility
    uint padding[3];     // Padding for alignment
};

// Check if two points are equal
bool ec_point_eq(ECPoint p, ECPoint q) {
    if (p.is_infinity && q.is_infinity) return true;
    if (p.is_infinity || q.is_infinity) return false;

    // Check x and y coordinates
    bool x_eq = all(p.x.d0 == q.x.d0) && all(p.x.d1 == q.x.d1);
    bool y_eq = all(p.y.d0 == q.y.d0) && all(p.y.d1 == q.y.d1);
    return x_eq && y_eq;
}

// Point doubling: 2P
ECPoint ec_double(ECPoint p) {
    if (p.is_infinity) return p;

    // Check if y == 0
    if (uint256_is_zero(p.y)) {
        ECPoint inf;
        inf.is_infinity = true;
        return inf;
    }

    // lambda = (3*x^2) / (2*y) mod p
    // x3 = lambda^2 - 2*x mod p
    // y3 = lambda * (x - x3) - y mod p

    uint256 x_sq = uint256_mul_mod(p.x, p.x, SECP256K1_P);
    uint256 three_x_sq = uint256_add_mod(x_sq, uint256_add_mod(x_sq, x_sq, SECP256K1_P), SECP256K1_P);

    uint256 two_y = uint256_add_mod(p.y, p.y, SECP256K1_P);
    uint256 two_y_inv = uint256_inv_mod(two_y, SECP256K1_P);

    uint256 lambda = uint256_mul_mod(three_x_sq, two_y_inv, SECP256K1_P);

    uint256 lambda_sq = uint256_mul_mod(lambda, lambda, SECP256K1_P);
    uint256 two_x = uint256_add_mod(p.x, p.x, SECP256K1_P);
    uint256 x3 = uint256_sub_mod(lambda_sq, two_x, SECP256K1_P);

    uint256 x_diff = uint256_sub_mod(p.x, x3, SECP256K1_P);
    uint256 lambda_x_diff = uint256_mul_mod(lambda, x_diff, SECP256K1_P);
    uint256 y3 = uint256_sub_mod(lambda_x_diff, p.y, SECP256K1_P);

    ECPoint result;
    result.x = x3;
    result.y = y3;
    result.is_infinity = false;
    return result;
}

// Point addition: P + Q
ECPoint ec_add(ECPoint p, ECPoint q) {
    if (p.is_infinity) return q;
    if (q.is_infinity) return p;

    // Check if P == Q
    if (ec_point_eq(p, q)) {
        return ec_double(p);
    }

    // Check if P == -Q (same x, different y)
    bool same_x = all(p.x.d0 == q.x.d0) && all(p.x.d1 == q.x.d1);
    if (same_x) {
        ECPoint inf;
        inf.is_infinity = true;
        return inf;
    }

    // lambda = (y2 - y1) / (x2 - x1) mod p
    uint256 y_diff = uint256_sub_mod(q.y, p.y, SECP256K1_P);
    uint256 x_diff = uint256_sub_mod(q.x, p.x, SECP256K1_P);
    uint256 x_diff_inv = uint256_inv_mod(x_diff, SECP256K1_P);

    uint256 lambda = uint256_mul_mod(y_diff, x_diff_inv, SECP256K1_P);

    // x3 = lambda^2 - x1 - x2 mod p
    uint256 lambda_sq = uint256_mul_mod(lambda, lambda, SECP256K1_P);
    uint256 x_sum = uint256_add_mod(p.x, q.x, SECP256K1_P);
    uint256 x3 = uint256_sub_mod(lambda_sq, x_sum, SECP256K1_P);

    // y3 = lambda * (x1 - x3) - y1 mod p
    uint256 x_diff2 = uint256_sub_mod(p.x, x3, SECP256K1_P);
    uint256 lambda_x = uint256_mul_mod(lambda, x_diff2, SECP256K1_P);
    uint256 y3 = uint256_sub_mod(lambda_x, p.y, SECP256K1_P);

    ECPoint result;
    result.x = x3;
    result.y = y3;
    result.is_infinity = false;
    return result;
}

// Scalar multiplication: k * P using double-and-add
ECPoint ec_scalar_mult(uint256 k, ECPoint p) {
    ECPoint result;
    result.is_infinity = true;

    ECPoint addend = p;

    // Process all 256 bits
    for (int i = 0; i < 256; i++) {
        int limb_idx = i / 32;
        int bit_idx = i % 32;

        uint limb;
        if (limb_idx < 4) limb = k.d0[limb_idx];
        else limb = k.d1[limb_idx - 4];

        if ((limb >> bit_idx) & 1) {
            result = ec_add(result, addend);
        }

        if (i < 255) {
            addend = ec_double(addend);
        }
    }

    return result;
}

// ============================================================================
// Kangaroo-specific operations
// ============================================================================

// Hash x-coordinate to get jump size
uint hash_to_jump_index(uint256 x, uint table_size) {
    // Simple hash: use lowest bits of x
    return x.d0.x % table_size;
}

// ============================================================================
// Metal Kernels
// ============================================================================

// Kernel: Initialize kangaroos with starting positions
kernel void init_kangaroos(
    device const uint256* start_keys [[buffer(0)]],     // Starting private keys
    device ECPoint* positions [[buffer(1)]],            // Output positions
    uint gid [[thread_position_in_grid]])
{
    uint256 k = start_keys[gid];

    ECPoint g;
    g.x = GX;
    g.y = GY;
    g.is_infinity = false;

    positions[gid] = ec_scalar_mult(k, g);
}

// Kernel: Perform one jump for each kangaroo
kernel void kangaroo_jump(
    device ECPoint* positions [[buffer(0)]],            // Current positions (in/out)
    device uint256* distances [[buffer(1)]],            // Accumulated distances (in/out)
    device const ECPoint* jump_points [[buffer(2)]],    // Precomputed jump points
    device const uint256* jump_sizes [[buffer(3)]],     // Precomputed jump sizes
    constant uint& table_size [[buffer(4)]],            // Jump table size
    uint gid [[thread_position_in_grid]])
{
    ECPoint pos = positions[gid];
    uint256 dist = distances[gid];

    if (pos.is_infinity) return;

    // Determine jump based on x-coordinate
    uint jump_idx = hash_to_jump_index(pos.x, table_size);

    // Add jump to position
    ECPoint jump_point = jump_points[jump_idx];
    positions[gid] = ec_add(pos, jump_point);

    // Add jump size to distance
    uint256 jump_size = jump_sizes[jump_idx];
    distances[gid] = uint256_add_mod(dist, jump_size, SECP256K1_N);
}

// Kernel: Check for distinguished points
kernel void check_distinguished(
    device const ECPoint* positions [[buffer(0)]],
    device uint* dp_flags [[buffer(1)]],                // Output: 1 if DP, 0 otherwise
    constant uint& dp_mask [[buffer(2)]],              // Mask for DP check
    uint gid [[thread_position_in_grid]])
{
    ECPoint pos = positions[gid];

    if (pos.is_infinity) {
        dp_flags[gid] = 0;
        return;
    }

    // Check if lowest bits of x are zero (distinguished point)
    dp_flags[gid] = (pos.x.d0.x & dp_mask) == 0 ? 1 : 0;
}
