package puzzle

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"sync"
	"time"
)

// Pollard's Kangaroo (Lambda) algorithm for ECDLP with known range
// This is the BEST classical algorithm for Bitcoin puzzles!
//
// Given: Public key P, range [a, b] where private key k ∈ [a, b]
// Find: k such that P = k*G
//
// Time complexity: O(√(b-a)) ≈ 2^(bits/2)
// Space complexity: O(√(b-a))
//
// For puzzle #66 (65-bit): ~2^32.5 ≈ 6 billion operations
// Much better than brute force 2^65 ≈ 37 quintillion!

// KangarooResult contains the solution
type KangarooResult struct {
	PrivateKey *big.Int
	Found      bool
	Operations uint64
	TimeSpent  time.Duration
}

// KangarooSolver uses Pollard's Kangaroo algorithm
type KangarooSolver struct {
	TargetPubX  *big.Int
	TargetPubY  *big.Int
	RangeStart  *big.Int // a (minimum key)
	RangeEnd    *big.Int // b (maximum key)
	RangeSize   *big.Int // b - a

	// Kangaroo parameters
	DistinguishedBits int // How many leading zeros for distinguished points
	TameDistance      *big.Int

	// Trap storage (distinguished points)
	trapMutex sync.RWMutex
	traps     map[string]*big.Int // pubkey_hash -> distance

	// Statistics
	Operations uint64
	mutex      sync.Mutex
}

// NewKangarooSolver creates a solver for the given puzzle
func NewKangarooSolver(targetPubX, targetPubY, rangeStart, rangeEnd *big.Int) *KangarooSolver {
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	// Distinguished bits: ~bits/2 - 16 for good performance
	// For 65-bit range: ~16-20 distinguished bits
	distinguishedBits := rangeSize.BitLen()/2 - 10
	if distinguishedBits < 8 {
		distinguishedBits = 8
	}

	return &KangarooSolver{
		TargetPubX:        targetPubX,
		TargetPubY:        targetPubY,
		RangeStart:        rangeStart,
		RangeEnd:          rangeEnd,
		RangeSize:         rangeSize,
		DistinguishedBits: distinguishedBits,
		TameDistance:      big.NewInt(0),
		traps:             make(map[string]*big.Int),
	}
}

// Solve runs the Kangaroo algorithm
func (ks *KangarooSolver) Solve(workers int) *KangarooResult {
	fmt.Println("🦘 Pollard's Kangaroo Algorithm")
	fmt.Println("================================\n")

	fmt.Printf("Target Public Key:\n")
	fmt.Printf("  X: %x\n", ks.TargetPubX)
	fmt.Printf("  Y: %x\n\n", ks.TargetPubY)

	fmt.Printf("Search Range:\n")
	fmt.Printf("  Start: %x (2^%d)\n", ks.RangeStart, ks.RangeStart.BitLen()-1)
	fmt.Printf("  End:   %x (2^%d)\n", ks.RangeEnd, ks.RangeEnd.BitLen()-1)
	fmt.Printf("  Size:  %s keys\n\n", ks.RangeSize.String())

	expectedOps := new(big.Int).Sqrt(ks.RangeSize)
	expectedOps.Mul(expectedOps, big.NewInt(2)) // 2√n heuristic

	fmt.Printf("Expected Operations: ~%s (2√n)\n", expectedOps.String())
	fmt.Printf("Distinguished bits: %d (1/%d points stored)\n\n",
		ks.DistinguishedBits, 1<<ks.DistinguishedBits)

	fmt.Printf("Workers: %d\n", workers)
	fmt.Println("Strategy: Tame + Wild kangaroos colliding at distinguished points\n")

	startTime := time.Now()

	// Phase 1: Launch tame kangaroo (knows the distance)
	fmt.Println("🦘 Phase 1: Tame Kangaroo (setting traps)...")
	ks.runTameKangaroo()

	fmt.Printf("✅ Tame kangaroo completed: %d traps set\n\n", len(ks.traps))

	// Phase 2: Launch wild kangaroos (parallel)
	fmt.Println("🦘 Phase 2: Wild Kangaroos (hunting for collision)...")

	resultChan := make(chan *KangarooResult, workers)
	doneChan := make(chan bool)

	// Launch workers
	for i := 0; i < workers; i++ {
		go ks.runWildKangaroo(i, resultChan, doneChan)
	}

	// Progress monitor
	go ks.monitorProgress(startTime)

	// Wait for result
	result := <-resultChan

	// Stop all workers
	close(doneChan)

	result.TimeSpent = time.Since(startTime)

	fmt.Println("\n" + string(make([]rune, 60)))
	if result.Found {
		fmt.Println("🎉 COLLISION FOUND!")
		fmt.Printf("Private Key: %x\n", result.PrivateKey)
		fmt.Printf("Operations: %d\n", result.Operations)
		fmt.Printf("Time: %s\n", result.TimeSpent)

		// Verify
		pubX, pubY := PrivateKeyToPublicKey(result.PrivateKey)
		if pubX.Cmp(ks.TargetPubX) == 0 && pubY.Cmp(ks.TargetPubY) == 0 {
			fmt.Println("✅ VERIFIED: Private key is correct!")
		}
	} else {
		fmt.Println("❌ No solution found (should not happen for valid puzzle)")
	}

	return result
}

// runTameKangaroo sets traps by jumping from known positions
func (ks *KangarooSolver) runTameKangaroo() {
	// Start from middle of range
	middle := new(big.Int).Add(ks.RangeStart, new(big.Int).Div(ks.RangeSize, big.NewInt(2)))

	// Tame position: (x, y) = k*G where k is known
	currentK := new(big.Int).Set(middle)
	currentX, currentY := PrivateKeyToPublicKey(currentK)
	distance := new(big.Int).Sub(currentK, ks.RangeStart)

	maxTraps := 100000 // Limit trap storage
	jumps := 0

	for len(ks.traps) < maxTraps && jumps < maxTraps*2 {
		// Check if distinguished point
		if ks.isDistinguished(currentX) {
			hash := ks.pointHash(currentX, currentY)
			ks.traps[hash] = new(big.Int).Set(distance)
		}

		// Jump
		jumpSize := ks.computeJump(currentX)
		currentK.Add(currentK, jumpSize)
		distance.Add(distance, jumpSize)

		// Ensure we stay in range
		if currentK.Cmp(ks.RangeEnd) >= 0 {
			// Wrap around or restart
			currentK.Set(middle)
			distance.Sub(currentK, ks.RangeStart)
		}

		// Compute new position
		currentX, currentY = PrivateKeyToPublicKey(currentK)
		jumps++

		ks.addOperation()
	}

	ks.TameDistance.Set(distance)
}

// runWildKangaroo searches for collision with tame kangaroo
func (ks *KangarooSolver) runWildKangaroo(workerID int, result chan<- *KangarooResult, done <-chan bool) {
	// Start from target public key (unknown k)
	// Wild position: P + d*G where d is distance traveled
	currentX := new(big.Int).Set(ks.TargetPubX)
	currentY := new(big.Int).Set(ks.TargetPubY)
	distance := big.NewInt(0)

	for {
		select {
		case <-done:
			return
		default:
		}

		// Check if distinguished point
		if ks.isDistinguished(currentX) {
			hash := ks.pointHash(currentX, currentY)

			// Check for collision with tame kangaroo
			ks.trapMutex.RLock()
			tameDistance, exists := ks.traps[hash]
			ks.trapMutex.RUnlock()

			if exists {
				// Collision! Compute private key
				// k = (tameK + tameDistance) - (wildDistance)
				// Where tameK is starting position of tame kangaroo

				privateKey := new(big.Int).Add(ks.RangeStart, tameDistance)
				privateKey.Sub(privateKey, distance)

				// Ensure positive and in range
				if privateKey.Sign() < 0 {
					privateKey.Add(privateKey, secp256k1N)
				}

				result <- &KangarooResult{
					PrivateKey: privateKey,
					Found:      true,
					Operations: ks.Operations,
				}
				return
			}
		}

		// Jump
		jumpSize := ks.computeJump(currentX)
		distance.Add(distance, jumpSize)

		// Compute new position: current + jumpSize*G
		jumpX, jumpY := PrivateKeyToPublicKey(jumpSize)
		currentX, currentY = pointAdd(currentX, currentY, jumpX, jumpY)

		ks.addOperation()

		// Safety check: don't run forever
		if distance.Cmp(ks.RangeSize) > 0 {
			// Restart from different position
			distance.SetInt64(int64(workerID * 1000))
			currentX, currentY = PrivateKeyToPublicKey(distance)
			currentX, currentY = pointAdd(ks.TargetPubX, ks.TargetPubY, currentX, currentY)
		}
	}
}

// computeJump calculates jump size based on current position
// Uses pseudorandom function of x-coordinate
func (ks *KangarooSolver) computeJump(x *big.Int) *big.Int {
	// Use low bits of x to determine jump
	// Jump size: 2^(x mod jumpBits)

	jumpBits := ks.RangeSize.BitLen() / 4
	if jumpBits < 4 {
		jumpBits = 4
	}
	if jumpBits > 32 {
		jumpBits = 32
	}

	// Extract low bits
	mask := new(big.Int).Lsh(big.NewInt(1), uint(jumpBits))
	mask.Sub(mask, big.NewInt(1))
	index := new(big.Int).And(x, mask)

	// Jump size = 2^(index mod jumpBits)
	power := new(big.Int).Mod(index, big.NewInt(int64(jumpBits)))
	jumpSize := new(big.Int).Lsh(big.NewInt(1), uint(power.Uint64()))

	return jumpSize
}

// isDistinguished checks if point is a distinguished point
// Distinguished = leading bits match pattern (e.g., multiple zeros)
func (ks *KangarooSolver) isDistinguished(x *big.Int) bool {
	// Check if high bits are zero
	threshold := new(big.Int).Lsh(big.NewInt(1), uint(256-ks.DistinguishedBits))
	return x.Cmp(threshold) < 0
}

// pointHash creates a unique hash for a point
func (ks *KangarooSolver) pointHash(x, y *big.Int) string {
	hasher := sha256.New()
	hasher.Write(x.Bytes())
	hasher.Write(y.Bytes())
	return fmt.Sprintf("%x", hasher.Sum(nil))
}

// addOperation safely increments operation counter
func (ks *KangarooSolver) addOperation() {
	ks.mutex.Lock()
	ks.Operations++
	ks.mutex.Unlock()
}

// monitorProgress prints periodic updates
func (ks *KangarooSolver) monitorProgress(startTime time.Time) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		elapsed := time.Since(startTime).Seconds()
		opsPerSec := float64(ks.Operations) / elapsed

		ks.trapMutex.RLock()
		trapCount := len(ks.traps)
		ks.trapMutex.RUnlock()

		fmt.Printf("⚡ %d ops (%.0f ops/sec) | 🎯 %d traps | ⏱️  %.1fs\n",
			ks.Operations, opsPerSec, trapCount, elapsed)
	}
}
