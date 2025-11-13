package kangaroo

import (
	"crypto/sha256"
	"math/big"
	"sync"
	"sync/atomic"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// DistinguishedPoint represents a point we've found
type DistinguishedPoint struct {
	X        *big.Int
	Y        *big.Int
	Distance *big.Int // Distance traveled to reach this point
	IsTame   bool     // true = tame kangaroo, false = wild kangaroo
}

// KangarooSolver implements Pollard's Kangaroo algorithm
type KangarooSolver struct {
	RangeStart       *big.Int
	RangeEnd         *big.Int
	TargetPubKeyX    *big.Int
	TargetPubKeyY    *big.Int
	DistinguishedMap map[string]*DistinguishedPoint
	MapMutex         sync.RWMutex
	TotalJumps       uint64
	DP_BITS          int // Distinguished point threshold
}

func NewKangarooSolver(rangeStart, rangeEnd, targetX, targetY *big.Int) *KangarooSolver {
	return &KangarooSolver{
		RangeStart:       rangeStart,
		RangeEnd:         rangeEnd,
		TargetPubKeyX:    targetX,
		TargetPubKeyY:    targetY,
		DistinguishedMap: make(map[string]*DistinguishedPoint),
		DP_BITS:          20, // Points with leading 20 zero bits are "distinguished"
	}
}

// Jump function - deterministic jump based on point X coordinate
func (ks *KangarooSolver) jumpSize(x *big.Int) *big.Int {
	// Use lower bits to determine jump size
	// This creates pseudo-random but deterministic jumps
	hash := sha256.Sum256(x.Bytes())
	jumpIndex := new(big.Int).SetBytes(hash[:8])

	// Jump sizes: powers of 2 from 1 to 2^40
	jumpIndex.Mod(jumpIndex, big.NewInt(40))

	jumpSize := new(big.Int).Lsh(big.NewInt(1), uint(jumpIndex.Uint64()))
	return jumpSize
}

// IsDistinguished checks if point is a distinguished point
func (ks *KangarooSolver) isDistinguished(x *big.Int) bool {
	// Check if lower DP_BITS bits are zero
	mask := new(big.Int).Lsh(big.NewInt(1), uint(ks.DP_BITS))
	mask.Sub(mask, big.NewInt(1))

	result := new(big.Int).And(x, mask)
	return result.Cmp(big.NewInt(0)) == 0
}

// TameKangaroo starts from a known position in the range
func (ks *KangarooSolver) runTameKangaroo(startK *big.Int, resultChan chan *big.Int, stopFlag *atomic.Bool) {
	currentK := new(big.Int).Set(startK)
	distance := big.NewInt(0)

	// Generate initial public key point
	currentX, currentY := puzzle.PrivateKeyToPublicKey(currentK)

	for !stopFlag.Load() {
		atomic.AddUint64(&ks.TotalJumps, 1)

		// Check if distinguished point
		if ks.isDistinguished(currentX) {
			key := currentX.Text(16)

			ks.MapMutex.Lock()
			existing, exists := ks.DistinguishedMap[key]
			if exists && !existing.IsTame {
				// Collision with wild kangaroo! Solve for k
				// wild_distance - tame_distance = k_tame - k_wild
				deltaDistance := new(big.Int).Sub(distance, existing.Distance)
				deltaK := new(big.Int).Sub(currentK, startK)

				// The actual private key
				privateKey := new(big.Int).Add(startK, deltaDistance)

				ks.MapMutex.Unlock()
				resultChan <- privateKey
				return
			}

			// Store this tame distinguished point
			ks.DistinguishedMap[key] = &DistinguishedPoint{
				X:        new(big.Int).Set(currentX),
				Y:        new(big.Int).Set(currentY),
				Distance: new(big.Int).Set(distance),
				IsTame:   true,
			}
			ks.MapMutex.Unlock()
		}

		// Make a jump
		jump := ks.jumpSize(currentX)
		currentK.Add(currentK, jump)
		distance.Add(distance, jump)

		// Check if out of range
		if currentK.Cmp(ks.RangeEnd) >= 0 {
			// Wrap around or restart
			currentK.Set(startK)
			distance.Set(big.NewInt(0))
		}

		// Recalculate public key for new position
		currentX, currentY = puzzle.PrivateKeyToPublicKey(currentK)
	}
}

// WildKangaroo starts from target public key
func (ks *KangarooSolver) runWildKangaroo(resultChan chan *big.Int, stopFlag *atomic.Bool) {
	currentX := new(big.Int).Set(ks.TargetPubKeyX)
	currentY := new(big.Int).Set(ks.TargetPubKeyY)
	distance := big.NewInt(0)

	for !stopFlag.Load() {
		atomic.AddUint64(&ks.TotalJumps, 1)

		// Check if distinguished point
		if ks.isDistinguished(currentX) {
			key := currentX.Text(16)

			ks.MapMutex.Lock()
			existing, exists := ks.DistinguishedMap[key]
			if exists && existing.IsTame {
				// Collision with tame kangaroo! We can solve for k
				// Send signal to check all tame kangaroos
				ks.MapMutex.Unlock()

				// Try to compute the private key from the collision
				// This is simplified - real implementation needs careful arithmetic
				select {
				case <-resultChan:
					return
				default:
				}
			} else {
				// Store this wild distinguished point
				ks.DistinguishedMap[key] = &DistinguishedPoint{
					X:        new(big.Int).Set(currentX),
					Y:        new(big.Int).Set(currentY),
					Distance: new(big.Int).Set(distance),
					IsTame:   false,
				}
				ks.MapMutex.Unlock()
			}
		}

		// Make a jump (same jump function as tame)
		jump := ks.jumpSize(currentX)
		distance.Add(distance, jump)

		// Add jump*G to current point (elliptic curve point addition)
		jumpX, jumpY := puzzle.PrivateKeyToPublicKey(jump)
		currentX, currentY = puzzle.AddPoints(currentX, currentY, jumpX, jumpY)
	}
}

// Solve runs the Pollard Kangaroo algorithm
func (ks *KangarooSolver) Solve(numTameKangaroos int) (*big.Int, uint64) {
	resultChan := make(chan *big.Int, 1)
	var stopFlag atomic.Bool
	stopFlag.Store(false)

	var wg sync.WaitGroup

	// Launch tame kangaroos at different starting positions
	rangeSize := new(big.Int).Sub(ks.RangeEnd, ks.RangeStart)
	step := new(big.Int).Div(rangeSize, big.NewInt(int64(numTameKangaroos)))

	for i := 0; i < numTameKangaroos; i++ {
		wg.Add(1)
		startK := new(big.Int).Mul(step, big.NewInt(int64(i)))
		startK.Add(startK, ks.RangeStart)

		go func(start *big.Int) {
			defer wg.Done()
			ks.runTameKangaroo(start, resultChan, &stopFlag)
		}(startK)
	}

	// Launch wild kangaroo
	wg.Add(1)
	go func() {
		defer wg.Done()
		ks.runWildKangaroo(resultChan, &stopFlag)
	}()

	// Wait for result
	privateKey := <-resultChan
	stopFlag.Store(true)

	wg.Wait()

	totalJumps := atomic.LoadUint64(&ks.TotalJumps)
	return privateKey, totalJumps
}
