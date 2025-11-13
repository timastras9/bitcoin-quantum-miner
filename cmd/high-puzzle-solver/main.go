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

// Target puzzles with known solutions
var targetPuzzles = map[int]string{
	74: "1NLbHuJebVwUZ1XqDjsAyfTRUPwDQbemfv",
	76: "1AoeP37TmHdFh8uN72fu9AqgtLrUwcv2wJ",
	77: "1FTpAbQa4h8trvhQXjXnmNhqdiGBd1oraE",
	78: "14JHoRAdmJg3XR4RjMDh6Wed6ft6hzbQe9",
	79: "19EEC52krRUK1RkUAEZmQdjTyHT7Gp1TYT",
}

type ProgressTracker struct {
	totalHops    uint64
	keysChecked  uint64
	startTime    time.Time
	lastReport   time.Time
	reportMutex  sync.Mutex
}

func (pt *ProgressTracker) report(puzzleNum int, rangeSize *big.Int) {
	pt.reportMutex.Lock()
	defer pt.reportMutex.Unlock()

	now := time.Now()
	if now.Sub(pt.lastReport) < 10*time.Second {
		return
	}
	pt.lastReport = now

	checked := atomic.LoadUint64(&pt.keysChecked)
	elapsed := now.Sub(pt.startTime)
	rate := float64(checked) / elapsed.Seconds()

	percent := float64(0)
	if rangeSize.Cmp(big.NewInt(0)) > 0 {
		checkedBig := new(big.Int).SetUint64(checked)
		percentBig := new(big.Float).Quo(
			new(big.Float).SetInt(checkedBig),
			new(big.Float).SetInt(rangeSize),
		)
		percent, _ = percentBig.Float64()
		percent *= 100
	}

	fmt.Printf("[Puzzle #%d] Progress: %.8f%% | %s keys checked | %.0f keys/sec | Elapsed: %s\n",
		puzzleNum, percent, formatBig(checked), rate, elapsed.Round(time.Second))
}

func formatBig(n uint64) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	} else if n < 1000000 {
		return fmt.Sprintf("%.1fK", float64(n)/1000)
	} else if n < 1000000000 {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	} else if n < 1000000000000 {
		return fmt.Sprintf("%.1fB", float64(n)/1000000000)
	}
	return fmt.Sprintf("%.1fT", float64(n)/1000000000000)
}

func logPrizeKey(puzzleNum int, privateKey, publicKeyX, publicKeyY *big.Int, hops uint64, elapsed time.Duration) {
	privKeyHex := fmt.Sprintf("%064x", privateKey)
	privKeyDec := privateKey.String()
	address := puzzle.PublicKeyToAddress(publicKeyX, publicKeyY, true)

	// Log to file
	f, err := os.OpenFile("prize_keys_high.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("Error opening prize file: %v\n", err)
		return
	}
	defer f.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")

	logEntry := fmt.Sprintf(`
=== PUZZLE #%d SOLVED - %s ===
Private Key (HEX): %s
Private Key (DEC): %s
Public Key X: %064x
Public Key Y: %064x
Bitcoin Address: %s
Total Hops: %d
Time Elapsed: %s
Estimated Prize: ~%.1f BTC
===========================================

`, puzzleNum, timestamp, privKeyHex, privKeyDec, publicKeyX, publicKeyY, address, hops, elapsed, float64(puzzleNum)/10.0)

	f.WriteString(logEntry)

	fmt.Printf("\n╔═══════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║  🎉🎉🎉 PUZZLE #%d SOLVED! 🎉🎉🎉                    ║\n", puzzleNum)
	fmt.Printf("╚═══════════════════════════════════════════════════════════╝\n\n")
	fmt.Printf("🔑 Private Key (HEX): %s\n", privKeyHex)
	fmt.Printf("🔑 Private Key (DEC): %s\n\n", privKeyDec)
	fmt.Printf("📍 Public Key X: %064x\n", publicKeyX)
	fmt.Printf("📍 Public Key Y: %064x\n\n", publicKeyY)
	fmt.Printf("💰 Bitcoin Address: %s\n", address)
	fmt.Printf("💰 Prize: ~%.1f BTC\n\n", float64(puzzleNum)/10.0)
	fmt.Printf("⏱️  Total Hops: %d\n", hops)
	fmt.Printf("⏱️  Time: %s\n\n", elapsed)
	fmt.Printf("✅ Details saved to prize_keys_high.txt\n")
	fmt.Printf("📋 Import private key to Bitcoin wallet to claim prize!\n\n")
}

func solvePuzzleParallel(puzzleNum int, targetAddress string) bool {
	fmt.Printf("\n═══════════════════════════════════════════════════════\n")
	fmt.Printf("🎯 Starting Puzzle #%d\n", puzzleNum)
	fmt.Printf("📍 Target Address: %s\n", targetAddress)

	// Calculate search range
	// For puzzle N, key is in range [2^(N-1), 2^N)
	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	fmt.Printf("🔍 Search Range: 2^%d to 2^%d\n", puzzleNum-1, puzzleNum)
	fmt.Printf("📊 Range Size: %s keys\n", rangeSize.String())

	// Use all CPU cores
	numWorkers := runtime.NumCPU()
	fmt.Printf("🚀 Launching %d parallel workers\n", numWorkers)
	fmt.Printf("═══════════════════════════════════════════════════════\n\n")

	// Progress tracking
	tracker := &ProgressTracker{
		startTime:  time.Now(),
		lastReport: time.Now(),
	}

	// Divide work among workers
	var wg sync.WaitGroup
	var found atomic.Bool
	var foundKey atomic.Value // Will store *big.Int

	// Batch size for efficiency
	batchSize := int64(10000)

	// Calculate work per worker
	workPerWorker := new(big.Int).Div(rangeSize, big.NewInt(int64(numWorkers)))

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)

		workerStart := new(big.Int).Mul(workPerWorker, big.NewInt(int64(i)))
		workerStart.Add(workerStart, rangeStart)

		workerEnd := new(big.Int).Add(workerStart, workPerWorker)
		if i == numWorkers-1 {
			workerEnd = new(big.Int).Set(rangeEnd) // Last worker takes remainder
		}

		go func(workerID int, start, end *big.Int) {
			defer wg.Done()

			current := new(big.Int).Set(start)
			one := big.NewInt(1)
			batchIncrement := big.NewInt(batchSize)

			for current.Cmp(end) < 0 && !found.Load() {
				// Process batch
				batchEnd := new(big.Int).Add(current, batchIncrement)
				if batchEnd.Cmp(end) > 0 {
					batchEnd = new(big.Int).Set(end)
				}

				// Check each key in batch
				testKey := new(big.Int).Set(current)
				for testKey.Cmp(batchEnd) < 0 && !found.Load() {
					pubX, pubY := puzzle.PrivateKeyToPublicKey(testKey)
					testAddr := puzzle.PublicKeyToAddress(pubX, pubY, true)

					atomic.AddUint64(&tracker.keysChecked, 1)

					if testAddr == targetAddress {
						found.Store(true)
						foundKey.Store(new(big.Int).Set(testKey))
						return
					}

					testKey.Add(testKey, one)
				}

				current = batchEnd

				// Report progress periodically
				if workerID == 0 {
					tracker.report(puzzleNum, rangeSize)
				}
			}
		}(i, workerStart, workerEnd)
	}

	// Wait for all workers
	wg.Wait()

	elapsed := time.Since(tracker.startTime)
	totalHops := atomic.LoadUint64(&tracker.keysChecked)

	if found.Load() {
		key := foundKey.Load().(*big.Int)
		pubX, pubY := puzzle.PrivateKeyToPublicKey(key)
		logPrizeKey(puzzleNum, key, pubX, pubY, totalHops, elapsed)
		return true
	}

	fmt.Printf("[Puzzle #%d] ❌ Not found after %d hops in %s\n\n", puzzleNum, totalHops, elapsed)
	return false
}

func main() {
	fmt.Println("🎯 HIGH-LEVEL BITCOIN PUZZLE SOLVER")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Printf("🖥️  CPU Cores Available: %d\n", runtime.NumCPU())
	fmt.Println("🎯 Target Puzzles: 74, 76, 77, 78, 79")
	fmt.Println("📝 Results will be logged to prize_keys_high.txt")
	fmt.Println("⚡ Using parallel multi-core processing")
	fmt.Println()

	// Set to use all CPUs
	runtime.GOMAXPROCS(runtime.NumCPU())

	// Solve puzzles in order
	puzzles := []int{74, 76, 77, 78, 79}

	for _, puzzleNum := range puzzles {
		targetAddr := targetPuzzles[puzzleNum]
		success := solvePuzzleParallel(puzzleNum, targetAddr)

		if !success {
			fmt.Printf("⚠️  Puzzle #%d not solved, continuing to next...\n\n", puzzleNum)
		}
	}

	fmt.Println("\n═══════════════════════════════════════════════════════")
	fmt.Println("🏁 High-level puzzle solving complete!")
	fmt.Println("📋 Check prize_keys_high.txt for any found keys")
	fmt.Println("═══════════════════════════════════════════════════════")
}
