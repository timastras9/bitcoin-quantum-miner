package main

import (
	"fmt"
	"math/big"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

type DP struct {
	X        *big.Int
	Distance *big.Int
	IsTame   bool
	StartK   *big.Int
}

var (
	dpMap      = make(map[string]*DP)
	dpMutex    sync.RWMutex
	totalJumps uint64
	dpBits     = 20
	dpMask     *big.Int // Pre-computed mask
)

// Pre-computed jump table (jump sizes and their corresponding EC points)
var (
	jumpTable      [256]*big.Int  // Jump sizes
	jumpPointTable [256]*ECPointCache // Pre-computed jump*G points
)

type ECPointCache struct {
	X *big.Int
	Y *big.Int
}

func init() {
	// Pre-compute DP mask
	dpMask = new(big.Int).Lsh(big.NewInt(1), uint(dpBits))
	dpMask.Sub(dpMask, big.NewInt(1))

	// Pre-compute jump table
	fmt.Println("⚙️  Pre-computing jump table...")
	for i := 0; i < 256; i++ {
		jumpBits := uint(i%24 + 1)
		jumpTable[i] = new(big.Int).Lsh(big.NewInt(1), jumpBits)

		// Pre-compute jump*G for each jump size
		x, y := puzzle.PrivateKeyToPublicKey(jumpTable[i])
		jumpPointTable[i] = &ECPointCache{X: x, Y: y}
	}
	fmt.Println("✅ Jump table ready")
}

// Fast jump index from x-coordinate (no big.Int allocation)
func jumpIndex(x *big.Int) int {
	// Use low byte of x
	bytes := x.Bytes()
	if len(bytes) == 0 {
		return 0
	}
	return int(bytes[len(bytes)-1])
}

// Fast distinguished point check (no allocation)
func isDistinguished(x *big.Int) bool {
	tmp := new(big.Int).And(x, dpMask)
	return tmp.Sign() == 0
}

// Optimized tame kangaroo with point addition instead of recalculation
func tameKangarooOptimized(startK, rangeEnd *big.Int, resultChan chan *big.Int, stopFlag *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()

	k := new(big.Int).Set(startK)
	distance := new(big.Int)

	// Initial position
	px, py := puzzle.PrivateKeyToPublicKey(k)

	// Reusable variables
	jump := new(big.Int)

	for !stopFlag.Load() {
		// Determine jump based on current position
		idx := jumpIndex(px)
		jump.Set(jumpTable[idx])

		// Update distance
		distance.Add(distance, jump)

		// Update private key
		k.Add(k, jump)
		if k.Cmp(rangeEnd) >= 0 {
			return
		}

		// Add jump point to current position (much faster than recalculating k*G)
		jumpPoint := jumpPointTable[idx]
		px, py = puzzle.AddPoints(px, py, jumpPoint.X, jumpPoint.Y)

		atomic.AddUint64(&totalJumps, 1)

		// Check for distinguished point
		if isDistinguished(px) {
			// Use binary key instead of hex string
			key := string(px.Bytes())

			dpMutex.Lock()
			if existing, found := dpMap[key]; found {
				if !existing.IsTame {
					// Collision!
					privateKey := new(big.Int).Set(startK)
					privateKey.Add(privateKey, distance)
					privateKey.Sub(privateKey, existing.Distance)

					dpMutex.Unlock()
					stopFlag.Store(true)
					resultChan <- privateKey
					return
				}
			} else {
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

// Optimized wild kangaroo
func wildKangarooOptimized(targetX, targetY *big.Int, resultChan chan *big.Int, stopFlag *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()

	px := new(big.Int).Set(targetX)
	py := new(big.Int).Set(targetY)
	distance := new(big.Int)

	for !stopFlag.Load() {
		// Determine jump
		idx := jumpIndex(px)
		jump := jumpTable[idx]

		// Update distance
		distance.Add(distance, jump)

		// Add jump point
		jumpPoint := jumpPointTable[idx]
		px, py = puzzle.AddPoints(px, py, jumpPoint.X, jumpPoint.Y)

		atomic.AddUint64(&totalJumps, 1)

		// Check for distinguished point
		if isDistinguished(px) {
			key := string(px.Bytes())

			dpMutex.Lock()
			if existing, found := dpMap[key]; found {
				if existing.IsTame {
					// Collision!
					privateKey := new(big.Int).Set(existing.StartK)
					privateKey.Add(privateKey, existing.Distance)
					privateKey.Sub(privateKey, distance)

					dpMutex.Unlock()
					stopFlag.Store(true)
					resultChan <- privateKey
					return
				}
			} else {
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

func solveBigPuzzle(puzzleNum int, addr, pubKeyX string, prefix byte, prize float64) {
	fmt.Printf("\n🦘 OPTIMIZED POLLARD'S KANGAROO\n")
	fmt.Printf("═══════════════════════════════════════════════════════\n")
	fmt.Printf("🎯 Puzzle #%d\n", puzzleNum)
	fmt.Printf("📍 Address: %s\n", addr)
	fmt.Printf("💰 Prize: %.1f BTC (~$%.0fK USD)\n", prize, prize*45)

	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	fmt.Printf("🔍 Range: 2^%d to 2^%d\n", puzzleNum-1, puzzleNum)
	fmt.Printf("📊 Range size: %s\n", rangeSize.String())
	fmt.Printf("🦘 Distinguished point bits: %d\n", dpBits)
	fmt.Printf("═══════════════════════════════════════════════════════\n\n")

	// Decompress public key
	targetX, targetY, err := puzzle.DecompressPublicKey(pubKeyX, prefix)
	if err != nil {
		fmt.Printf("❌ Error decompressing public key: %v\n", err)
		return
	}
	fmt.Printf("✅ Public key decompressed\n\n")

	resultChan := make(chan *big.Int, 1)
	var stopFlag atomic.Bool
	var wg sync.WaitGroup

	// Launch tame kangaroos
	numTame := runtime.NumCPU()
	step := new(big.Int).Div(rangeSize, big.NewInt(int64(numTame)))

	fmt.Printf("🚀 Launching %d optimized tame kangaroos...\n", numTame)
	for i := 0; i < numTame; i++ {
		wg.Add(1)
		startK := new(big.Int).Mul(step, big.NewInt(int64(i)))
		startK.Add(startK, rangeStart)
		go tameKangarooOptimized(startK, rangeEnd, resultChan, &stopFlag, &wg)
	}

	// Launch wild kangaroo
	fmt.Printf("🌟 Launching optimized wild kangaroo...\n\n")
	wg.Add(1)
	go wildKangarooOptimized(targetX, targetY, resultChan, &stopFlag, &wg)

	// Progress reporter
	startTime := time.Now()
	ticker := time.NewTicker(10 * time.Second)
	logFile, _ := os.OpenFile(fmt.Sprintf("puzzle_%d_optimized.log", puzzleNum), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

	go func() {
		for !stopFlag.Load() {
			<-ticker.C
			jumps := atomic.LoadUint64(&totalJumps)
			elapsed := time.Since(startTime)
			rate := float64(jumps) / elapsed.Seconds()

			dpMutex.RLock()
			dps := len(dpMap)
			dpMutex.RUnlock()

			msg := fmt.Sprintf("🦘 [OPTIMIZED] Jumps: %d | DPs: %d | %.0f jumps/sec | %s\n",
				jumps, dps, rate, elapsed.Round(time.Second))
			fmt.Print(msg)
			if logFile != nil {
				logFile.WriteString(time.Now().Format("2006-01-02 15:04:05") + " " + msg)
			}
		}
	}()

	// Wait for result
	privateKey := <-resultChan
	stopFlag.Store(true)
	ticker.Stop()
	wg.Wait()
	if logFile != nil {
		logFile.Close()
	}

	elapsed := time.Since(startTime)
	totalJumpsVal := atomic.LoadUint64(&totalJumps)

	// Verify
	pubX, pubY := puzzle.PrivateKeyToPublicKey(privateKey)
	foundAddr := puzzle.PublicKeyToAddress(pubX, pubY, true)

	if foundAddr == addr {
		fmt.Printf("\n╔═══════════════════════════════════════════════════════════╗\n")
		fmt.Printf("║  🎉🎉🎉 PUZZLE #%d SOLVED! %.1f BTC! 🎉🎉🎉           ║\n", puzzleNum, prize)
		fmt.Printf("╚═══════════════════════════════════════════════════════════╝\n\n")
		fmt.Printf("🔑 Private Key (HEX): %064x\n", privateKey)
		fmt.Printf("🔑 Private Key (DEC): %s\n\n", privateKey.String())
		fmt.Printf("💰 Address: %s\n", foundAddr)
		fmt.Printf("💰 Prize: %.1f BTC\n\n", prize)
		fmt.Printf("⏱️  Total Jumps: %d\n", totalJumpsVal)
		fmt.Printf("⏱️  Time: %s\n", elapsed)
		fmt.Printf("🚀 Performance: %.0f jumps/sec\n\n", float64(totalJumpsVal)/elapsed.Seconds())

		// Save
		f, _ := os.OpenFile("BIG_PRIZES_FOUND.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		defer f.Close()
		f.WriteString(fmt.Sprintf("\n=== PUZZLE #%d SOLVED (Optimized Kangaroo) ===\n", puzzleNum))
		f.WriteString(fmt.Sprintf("Private Key (HEX): %064x\n", privateKey))
		f.WriteString(fmt.Sprintf("Address: %s\n", foundAddr))
		f.WriteString(fmt.Sprintf("Jumps: %d | Time: %s\n", totalJumpsVal, elapsed))
		f.WriteString("===========================================\n")
	}
}

var bigPuzzles = []struct {
	num     int
	addr    string
	pubKeyX string
	prefix  byte
	prize   float64
}{
	{135, "16RGFo6hjq9ym6Pj7N5H7L1NR1rVPJyw2v", "145D2611C823A396EF6712CE0F712F09B9B4F3135E3E0AA3230FB9B6D08D1E16", 0x02, 13.5},
	{140, "1QKBaU6WAeycb3DbKbLBkX7vJiaS8r42Xo", "1F6A332D3C5C4F2DE2378C012F429CD109BA07D69690C6C701B6BB87860D6640", 0x03, 14.0},
	{145, "19GpszRNUej5yYqxXoLnbZWKew3KdVLkXg", "AFDDA497369E219A2C1C369954A930E4D3740968E5E4352475BCFFCE3140DAE5", 0x03, 14.5},
}

func main() {
	fmt.Println("🦘 OPTIMIZED Bitcoin Kangaroo - Big Prizes")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Printf("🖥️  CPU Cores: %d\n", runtime.NumCPU())
	fmt.Println("🎯 Target: Puzzles 135, 140, 145")
	fmt.Println("💰 Total Potential: 42 BTC (~$1.89M USD)")
	fmt.Println("⚡ OPTIMIZED: Point addition instead of recalculation")
	fmt.Println("═══════════════════════════════════════════════════════")

	runtime.GOMAXPROCS(runtime.NumCPU())

	for _, p := range bigPuzzles {
		dpMap = make(map[string]*DP)
		atomic.StoreUint64(&totalJumps, 0)

		solveBigPuzzle(p.num, p.addr, p.pubKeyX, p.prefix, p.prize)

		fmt.Println("\n⏸️  Moving to next puzzle...")
		time.Sleep(2 * time.Second)
	}

	fmt.Println("\n🏁 All puzzles processed!")
}
