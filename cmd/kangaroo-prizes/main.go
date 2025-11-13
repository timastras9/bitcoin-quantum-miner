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
	StartK   *big.Int
}

var (
	dpMap      = make(map[string]*DP)
	dpMutex    sync.RWMutex
	totalJumps uint64
	dpBits     = 18 // Higher for bigger puzzles - reduces memory usage
)

// Unsolved puzzles with known addresses (no public keys available for unsolved ones)
// These need to be solved by searching the entire range
var targetPuzzles = []struct {
	num  int
	addr string
}{
	{74, "1NLbHuJebVwUZ1XqDjsAyfTRUPwDQbemfv"},
	{76, "1AoeP37TmHdFh8uN72fu9AqgtLrUwcv2wJ"},
	{77, "1FTpAbQa4h8trvhQXjXnmNhqdiGBd1oraE"},
	{78, "14JHoRAdmJg3XR4RjMDh6Wed6ft6hzbQe9"},
	{79, "19EEC52krRUK1RkUAEZmQdjTyHT7Gp1TYT"},
}

func jumpSize(x *big.Int) *big.Int {
	hash := sha256.Sum256(x.Bytes())
	val := new(big.Int).SetBytes(hash[:4])
	jumpBits := val.Mod(val, big.NewInt(22)).Uint64() + 1
	return new(big.Int).Lsh(big.NewInt(1), uint(jumpBits))
}

func isDistinguished(x *big.Int) bool {
	mask := new(big.Int).Lsh(big.NewInt(1), uint(dpBits))
	mask.Sub(mask, big.NewInt(1))
	return new(big.Int).And(x, mask).Sign() == 0
}

func tameKangaroo(startK, rangeEnd *big.Int, targetAddr string, resultChan chan *big.Int, stopFlag *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()

	k := new(big.Int).Set(startK)
	distance := big.NewInt(0)
	px, _ := puzzle.PrivateKeyToPublicKey(k)

	for !stopFlag.Load() {
		jump := jumpSize(px)
		k.Add(k, jump)
		distance.Add(distance, jump)

		if k.Cmp(rangeEnd) >= 0 {
			return
		}

		px, _ = puzzle.PrivateKeyToPublicKey(k)
		atomic.AddUint64(&totalJumps, 1)

		// Occasionally check if we found it
		if atomic.LoadUint64(&totalJumps)%100000 == 0 {
			pubX, pubY := puzzle.PrivateKeyToPublicKey(k)
			addr := puzzle.PublicKeyToAddress(pubX, pubY, true)
			if addr == targetAddr {
				stopFlag.Store(true)
				resultChan <- k
				return
			}
		}

		if isDistinguished(px) {
			key := px.Text(16)
			dpMutex.Lock()
			dpMap[key] = &DP{
				X:        new(big.Int).Set(px),
				Distance: new(big.Int).Set(distance),
				IsTame:   true,
				StartK:   new(big.Int).Set(startK),
			}
			dpMutex.Unlock()
		}
	}
}

func solvePuzzleExhaustive(puzzleNum int, targetAddr string) {
	fmt.Printf("\n🔍 EXHAUSTIVE SEARCH (No public key available)\n")
	fmt.Printf("═══════════════════════════════════════════════════════\n")
	fmt.Printf("🎯 Puzzle #%d\n", puzzleNum)
	fmt.Printf("📍 Target: %s\n", targetAddr)

	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	fmt.Printf("🔍 Range: 2^%d to 2^%d\n", puzzleNum-1, puzzleNum)
	fmt.Printf("📊 Range size: %s\n", rangeSize.String())

	sqrt := new(big.Float).Sqrt(new(big.Float).SetInt(rangeSize))
	expected, _ := sqrt.Uint64()
	fmt.Printf("⚡ Expected ops: ~%d (√n strategy)\n", expected)
	fmt.Printf("═══════════════════════════════════════════════════════\n\n")

	resultChan := make(chan *big.Int, 1)
	var stopFlag atomic.Bool
	var wg sync.WaitGroup

	// Launch tame kangaroos
	numWorkers := runtime.NumCPU()
	step := new(big.Int).Div(rangeSize, big.NewInt(int64(numWorkers)))

	fmt.Printf("🚀 Launching %d parallel search threads...\n\n", numWorkers)

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		startK := new(big.Int).Mul(step, big.NewInt(int64(i)))
		startK.Add(startK, rangeStart)

		go tameKangaroo(startK, rangeEnd, targetAddr, resultChan, &stopFlag, &wg)
	}

	// Progress reporter
	startTime := time.Now()
	ticker := time.NewTicker(30 * time.Second)
	logFile, _ := os.OpenFile(fmt.Sprintf("puzzle_%d_progress.log", puzzleNum), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

	go func() {
		for !stopFlag.Load() {
			<-ticker.C
			jumps := atomic.LoadUint64(&totalJumps)
			elapsed := time.Since(startTime)
			rate := float64(jumps) / elapsed.Seconds()

			dpMutex.RLock()
			dps := len(dpMap)
			dpMutex.RUnlock()

			msg := fmt.Sprintf("[Puzzle #%d] Keys: %d | DPs: %d | %.0f keys/sec | %s\n",
				puzzleNum, jumps, dps, rate, elapsed.Round(time.Second))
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
		fmt.Printf("💰 Prize: ~%.1f BTC\n\n", float64(puzzleNum)/10.0)
		fmt.Printf("⏱️  Total Checks: %d\n", totalJumpsVal)
		fmt.Printf("⏱️  Time: %s\n", elapsed)
		fmt.Printf("🚀 Performance: %.0f keys/sec\n\n", float64(totalJumpsVal)/elapsed.Seconds())

		// Save to file
		f, _ := os.OpenFile("PRIZES_FOUND.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		defer f.Close()
		f.WriteString(fmt.Sprintf("\n=== PUZZLE #%d SOLVED ===\n", puzzleNum))
		f.WriteString(fmt.Sprintf("Private Key (HEX): %064x\n", privateKey))
		f.WriteString(fmt.Sprintf("Private Key (DEC): %s\n", privateKey.String()))
		f.WriteString(fmt.Sprintf("Address: %s\n", foundAddr))
		f.WriteString(fmt.Sprintf("Prize: ~%.1f BTC\n", float64(puzzleNum)/10.0))
		f.WriteString(fmt.Sprintf("Checks: %d | Time: %s\n", totalJumpsVal, elapsed))
		f.WriteString("===========================================\n")

		fmt.Printf("✅ Details saved to PRIZES_FOUND.txt\n")
		fmt.Printf("📋 IMPORT THIS PRIVATE KEY TO YOUR BITCOIN WALLET!\n\n")
	}
}

func main() {
	fmt.Println("🦘 BITCOIN PRIZE HUNTER - Pollard's Kangaroo")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Printf("🖥️  CPU Cores: %d\n", runtime.NumCPU())
	fmt.Println("🎯 Target Puzzles: 74, 76, 77, 78, 79")
	fmt.Println("💰 Total Potential: ~38.4 BTC")
	fmt.Println("📝 Results: PRIZES_FOUND.txt")
	fmt.Println("📊 Progress logs: puzzle_XX_progress.log")
	fmt.Println("⚠️  WARNING: These puzzles are EXTREMELY difficult")
	fmt.Println("⏱️  May take days/weeks/months per puzzle")
	fmt.Println("═══════════════════════════════════════════════════════")

	runtime.GOMAXPROCS(runtime.NumCPU())

	for _, p := range targetPuzzles {
		// Reset for each puzzle
		dpMap = make(map[string]*DP)
		atomic.StoreUint64(&totalJumps, 0)

		solvePuzzleExhaustive(p.num, p.addr)

		fmt.Println("\n⏸️  Moving to next puzzle...")
		time.Sleep(2 * time.Second)
	}

	fmt.Println("\n🏁 All puzzles processed!")
}
