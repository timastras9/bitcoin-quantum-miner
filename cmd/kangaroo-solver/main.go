package main

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// Distinguished point storage
type DP struct {
	X        *big.Int
	Distance *big.Int
	IsTame   bool
	StartK   *big.Int // For tame kangaroos
}

var (
	dpMap     = make(map[string]*DP)
	dpMutex   sync.RWMutex
	totalJumps uint64
	dpBits    = 16 // Points with 16 trailing zero bits
)

// Jump function - deterministic based on x coordinate
func jumpSize(x *big.Int) *big.Int {
	hash := sha256.Sum256(x.Bytes())
	val := new(big.Int).SetBytes(hash[:4])

	// Jump size between 1 and 2^20
	jumpBits := val.Mod(val, big.NewInt(20)).Uint64() + 1
	return new(big.Int).Lsh(big.NewInt(1), uint(jumpBits))
}

// Check if point is distinguished (has dpBits trailing zero bits)
func isDistinguished(x *big.Int) bool {
	mask := new(big.Int).Lsh(big.NewInt(1), uint(dpBits))
	mask.Sub(mask, big.NewInt(1))
	return new(big.Int).And(x, mask).Sign() == 0
}

// Tame kangaroo - starts from known position
func tameKangaroo(startK *big.Int, rangeEnd *big.Int, resultChan chan *big.Int, stopFlag *atomic.Bool) {
	k := new(big.Int).Set(startK)
	distance := big.NewInt(0)

	// Initial position
	px, _ := puzzle.PrivateKeyToPublicKey(k)

	for !stopFlag.Load() {
		// Make a jump
		jump := jumpSize(px)
		k.Add(k, jump)
		distance.Add(distance, jump)

		// Check bounds
		if k.Cmp(rangeEnd) >= 0 {
			return
		}

		// Compute new position
		px, _ = puzzle.PrivateKeyToPublicKey(k)
		atomic.AddUint64(&totalJumps, 1)

		// Check if distinguished
		if isDistinguished(px) {
			key := px.Text(16)

			dpMutex.Lock()
			if existing, found := dpMap[key]; found {
				if !existing.IsTame {
					// Collision with wild kangaroo!
					// k_tame + d_tame = k_target + d_wild
					// k_target = k_tame + d_tame - d_wild
					privateKey := new(big.Int).Set(startK)
					privateKey.Add(privateKey, distance)
					privateKey.Sub(privateKey, existing.Distance)

					dpMutex.Unlock()
					stopFlag.Store(true)
					resultChan <- privateKey
					return
				}
			} else {
				// Store tame DP
				dpMap[key] = &DP{
					X:        new(big.Int).Set(px),
					Distance: new(big.Int).Set(distance),
					IsTame:   true,
					StartK:   new(big.Int).Set(startK),
				}
			}
			dpMutex.Unlock()
		}
	}
}

// Wild kangaroo - starts from target public key
func wildKangaroo(targetX, targetY *big.Int, resultChan chan *big.Int, stopFlag *atomic.Bool) {
	px := new(big.Int).Set(targetX)
	py := new(big.Int).Set(targetY)
	distance := big.NewInt(0)

	for !stopFlag.Load() {
		// Make a jump
		jump := jumpSize(px)
		distance.Add(distance, jump)

		// Add jump*G to current point
		jumpX, jumpY := puzzle.PrivateKeyToPublicKey(jump)
		px, py = puzzle.AddPoints(px, py, jumpX, jumpY)
		atomic.AddUint64(&totalJumps, 1)

		// Check if distinguished
		if isDistinguished(px) {
			key := px.Text(16)

			dpMutex.Lock()
			if existing, found := dpMap[key]; found {
				if existing.IsTame {
					// Collision with tame kangaroo!
					privateKey := new(big.Int).Set(existing.StartK)
					privateKey.Add(privateKey, existing.Distance)
					privateKey.Sub(privateKey, distance)

					dpMutex.Unlock()
					stopFlag.Store(true)
					resultChan <- privateKey
					return
				}
			} else {
				// Store wild DP
				dpMap[key] = &DP{
					X:        new(big.Int).Set(px),
					Distance: new(big.Int).Set(distance),
					IsTame:   false,
				}
			}
			dpMutex.Unlock()
		}
	}
}

func solvePuzzle(puzzleNum int, targetAddr string, targetX, targetY *big.Int) {
	fmt.Printf("\n🦘 POLLARD'S KANGAROO ALGORITHM\n")
	fmt.Printf("═══════════════════════════════════════════════════════\n")
	fmt.Printf("🎯 Puzzle #%d\n", puzzleNum)
	fmt.Printf("📍 Target: %s\n", targetAddr)

	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	fmt.Printf("🔍 Range: 2^%d to 2^%d\n", puzzleNum-1, puzzleNum)
	fmt.Printf("📊 Range size: %s\n", rangeSize.String())

	// Expected jumps: ~sqrt(range)
	sqrt := new(big.Float).Sqrt(new(big.Float).SetInt(rangeSize))
	expected, _ := sqrt.Uint64()
	fmt.Printf("⚡ Expected jumps: ~%d (√n)\n", expected)
	fmt.Printf("🦘 Distinguished point bits: %d\n", dpBits)
	fmt.Printf("═══════════════════════════════════════════════════════\n\n")

	resultChan := make(chan *big.Int, 1)
	var stopFlag atomic.Bool
	var wg sync.WaitGroup

	// Launch tame kangaroos
	numTame := runtime.NumCPU()
	step := new(big.Int).Div(rangeSize, big.NewInt(int64(numTame)))

	fmt.Printf("🚀 Launching %d tame kangaroos...\n", numTame)
	for i := 0; i < numTame; i++ {
		wg.Add(1)
		startK := new(big.Int).Mul(step, big.NewInt(int64(i)))
		startK.Add(startK, rangeStart)

		go func(k *big.Int) {
			defer wg.Done()
			tameKangaroo(k, rangeEnd, resultChan, &stopFlag)
		}(startK)
	}

	// Launch wild kangaroo
	fmt.Printf("🌟 Launching wild kangaroo from target...\n\n")
	wg.Add(1)
	go func() {
		defer wg.Done()
		wildKangaroo(targetX, targetY, resultChan, &stopFlag)
	}()

	// Progress reporter
	startTime := time.Now()
	ticker := time.NewTicker(5 * time.Second)
	go func() {
		for !stopFlag.Load() {
			<-ticker.C
			jumps := atomic.LoadUint64(&totalJumps)
			elapsed := time.Since(startTime)
			rate := float64(jumps) / elapsed.Seconds()

			dpMutex.RLock()
			dps := len(dpMap)
			dpMutex.RUnlock()

			fmt.Printf("🦘 Jumps: %d | DPs: %d | %.0f jumps/sec | %s\n",
				jumps, dps, rate, elapsed.Round(time.Second))
		}
	}()

	// Wait for result
	privateKey := <-resultChan
	stopFlag.Store(true)
	ticker.Stop()
	wg.Wait()

	elapsed := time.Since(startTime)
	totalJumpsVal := atomic.LoadUint64(&totalJumps)

	// Verify solution
	pubX, pubY := puzzle.PrivateKeyToPublicKey(privateKey)
	foundAddr := puzzle.PublicKeyToAddress(pubX, pubY, true)

	if foundAddr == targetAddr {
		fmt.Printf("\n╔═══════════════════════════════════════════════════════════╗\n")
		fmt.Printf("║  🎉🎉🎉 PUZZLE #%d SOLVED! 🎉🎉🎉                    ║\n", puzzleNum)
		fmt.Printf("╚═══════════════════════════════════════════════════════════╝\n\n")
		fmt.Printf("🔑 Private Key (HEX): %064x\n", privateKey)
		fmt.Printf("🔑 Private Key (DEC): %s\n\n", privateKey.String())
		fmt.Printf("📍 Public Key X: %064x\n", pubX)
		fmt.Printf("📍 Public Key Y: %064x\n\n", pubY)
		fmt.Printf("💰 Address: %s\n", foundAddr)
		fmt.Printf("⏱️  Total Jumps: %d\n", totalJumpsVal)
		fmt.Printf("⏱️  Time: %s\n", elapsed)
		fmt.Printf("🚀 Performance: %.0f jumps/sec\n\n", float64(totalJumpsVal)/elapsed.Seconds())

		// Save to file
		f, _ := os.OpenFile("kangaroo_prizes.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		defer f.Close()
		f.WriteString(fmt.Sprintf("\n=== PUZZLE #%d SOLVED (Pollard's Kangaroo) ===\n", puzzleNum))
		f.WriteString(fmt.Sprintf("Private Key: %064x\n", privateKey))
		f.WriteString(fmt.Sprintf("Address: %s\n", foundAddr))
		f.WriteString(fmt.Sprintf("Jumps: %d | Time: %s\n", totalJumpsVal, elapsed))
		f.WriteString("===========================================\n")
	} else {
		fmt.Printf("❌ Verification failed! Found wrong key.\n")
	}
}

func main() {
	// Test on known puzzles
	puzzles := []struct {
		num  int
		addr string
		x    string
		y    string
	}{
		{
			num:  40,
			addr: "1Jc1EWJmh6ALCFqTvxwZB4YqTDRRyv15sx",
			x:    "a2efa402fd5268400c77c20e574ba86409ededee7c4020e4b9f0edbee53de0d4",
			y:    "e0184e09b9e95ffe85b8dfece7b32d75b52b0b3c88cc4b02f61df3b9fd3a2b08",
		},
	}

	for _, p := range puzzles {
		targetX, _ := new(big.Int).SetString(p.x, 16)
		targetY, _ := new(big.Int).SetString(p.y, 16)

		solvePuzzle(p.num, p.addr, targetX, targetY)
	}
}
