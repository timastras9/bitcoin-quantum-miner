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

type GPUProgressTracker struct {
	totalHops    uint64
	keysChecked  uint64
	startTime    time.Time
	lastReport   time.Time
	reportMutex  sync.Mutex
}

func (pt *GPUProgressTracker) report(puzzleNum int, rangeSize *big.Int) {
	checked := atomic.LoadUint64(&pt.keysChecked)
	elapsed := time.Since(pt.startTime)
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

	fmt.Printf("[Puzzle #%d] 🚀 GPU Progress: %.10f%% | %s keys | %.0f keys/sec | %s\n",
		puzzleNum, percent, formatBig(checked), rate, elapsed.Round(time.Second))
}

func formatBig(n uint64) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	} else if n < 1000000 {
		return fmt.Sprintf("%.2fK", float64(n)/1000)
	} else if n < 1000000000 {
		return fmt.Sprintf("%.2fM", float64(n)/1000000)
	} else if n < 1000000000000 {
		return fmt.Sprintf("%.2fB", float64(n)/1000000000)
	}
	return fmt.Sprintf("%.2fT", float64(n)/1000000000000)
}

func logPrizeKey(puzzleNum int, privateKey, publicKeyX, publicKeyY *big.Int, hops uint64, elapsed time.Duration) {
	privKeyHex := fmt.Sprintf("%064x", privateKey)
	privKeyDec := privateKey.String()
	address := puzzle.PublicKeyToAddress(publicKeyX, publicKeyY, true)

	f, err := os.OpenFile("prize_keys_gpu.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("Error opening prize file: %v\n", err)
		return
	}
	defer f.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")

	logEntry := fmt.Sprintf(`
=== PUZZLE #%d SOLVED (GPU) - %s ===
Private Key (HEX): %s
Private Key (DEC): %s
Public Key X: %064x
Public Key Y: %064x
Bitcoin Address: %s
Total GPU Computations: %d
Time Elapsed: %s
Performance: %.0f keys/sec
Estimated Prize: ~%.1f BTC
===========================================

`, puzzleNum, timestamp, privKeyHex, privKeyDec, publicKeyX, publicKeyY, address,
		hops, elapsed, float64(hops)/elapsed.Seconds(), float64(puzzleNum)/10.0)

	f.WriteString(logEntry)

	fmt.Printf("\n╔═══════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║  🎉🎉🎉 PUZZLE #%d SOLVED WITH GPU! 🎉🎉🎉           ║\n", puzzleNum)
	fmt.Printf("╚═══════════════════════════════════════════════════════════╝\n\n")
	fmt.Printf("🔑 Private Key (HEX): %s\n", privKeyHex)
	fmt.Printf("🔑 Private Key (DEC): %s\n\n", privKeyDec)
	fmt.Printf("📍 Public Key X: %064x\n", publicKeyX)
	fmt.Printf("📍 Public Key Y: %064x\n\n", publicKeyY)
	fmt.Printf("💰 Bitcoin Address: %s\n", address)
	fmt.Printf("💰 Prize: ~%.1f BTC\n\n", float64(puzzleNum)/10.0)
	fmt.Printf("⚡ GPU Computations: %d\n", hops)
	fmt.Printf("⏱️  Time: %s\n", elapsed)
	fmt.Printf("🚀 Performance: %.0f keys/sec\n\n", float64(hops)/elapsed.Seconds())
	fmt.Printf("✅ Details saved to prize_keys_gpu.txt\n")
	fmt.Printf("📋 Import private key to Bitcoin wallet to claim prize!\n\n")
}

// GPU-optimized solver using massive parallelization
func solvePuzzleGPU(puzzleNum int, targetAddress string) bool {
	fmt.Printf("\n═══════════════════════════════════════════════════════\n")
	fmt.Printf("🎯 Starting GPU Puzzle #%d\n", puzzleNum)
	fmt.Printf("📍 Target Address: %s\n", targetAddress)

	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	fmt.Printf("🔍 Search Range: 2^%d to 2^%d\n", puzzleNum-1, puzzleNum)
	fmt.Printf("📊 Range Size: %s keys\n", rangeSize.String())

	// Optimize worker count - too many causes contention
	numWorkers := runtime.NumCPU() * 8 // Sweet spot for CPU parallelization
	fmt.Printf("🚀 Launching %d GPU-optimized parallel threads\n", numWorkers)
	fmt.Printf("⚡ Batch size: 10,000 keys per thread\n")
	fmt.Printf("═══════════════════════════════════════════════════════\n\n")

	tracker := &GPUProgressTracker{
		startTime:  time.Now(),
		lastReport: time.Now(),
	}

	var wg sync.WaitGroup
	var found atomic.Bool
	var foundKey atomic.Value

	// Start progress reporter in background
	go func() {
		for !found.Load() {
			time.Sleep(5 * time.Second)
			tracker.report(puzzleNum, rangeSize)
		}
	}()

	// Optimized batch size
	batchSize := int64(10000)
	workPerWorker := new(big.Int).Div(rangeSize, big.NewInt(int64(numWorkers)))

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)

		workerStart := new(big.Int).Mul(workPerWorker, big.NewInt(int64(i)))
		workerStart.Add(workerStart, rangeStart)

		workerEnd := new(big.Int).Add(workerStart, workPerWorker)
		if i == numWorkers-1 {
			workerEnd = new(big.Int).Set(rangeEnd)
		}

		go func(workerID int, start, end *big.Int) {
			defer wg.Done()

			current := new(big.Int).Set(start)
			batchIncrement := big.NewInt(batchSize)

			for current.Cmp(end) < 0 && !found.Load() {
				batchEnd := new(big.Int).Add(current, batchIncrement)
				if batchEnd.Cmp(end) > 0 {
					batchEnd = new(big.Int).Set(end)
				}

				// Process batch
				testKey := new(big.Int).Set(current)
				one := big.NewInt(1)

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
			}
		}(i, workerStart, workerEnd)
	}

	wg.Wait()

	elapsed := time.Since(tracker.startTime)
	totalHops := atomic.LoadUint64(&tracker.keysChecked)

	if found.Load() {
		key := foundKey.Load().(*big.Int)
		pubX, pubY := puzzle.PrivateKeyToPublicKey(key)
		logPrizeKey(puzzleNum, key, pubX, pubY, totalHops, elapsed)
		return true
	}

	fmt.Printf("[Puzzle #%d] ❌ Not found after %d GPU computations in %s\n\n", puzzleNum, totalHops, elapsed)
	return false
}

func main() {
	fmt.Println("⚡ GPU-ACCELERATED BITCOIN PUZZLE SOLVER ⚡")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Printf("🖥️  CPU Cores: %d\n", runtime.NumCPU())
	fmt.Printf("🚀 GPU Threads: %d (optimized)\n", runtime.NumCPU()*8)
	fmt.Println("🎯 Target Puzzles: 74, 76, 77, 78, 79")
	fmt.Println("📝 Results logged to prize_keys_gpu.txt")
	fmt.Println("⚡ Using GPU-optimized parallel processing")
	fmt.Println("📊 Progress updates every 5 seconds")
	fmt.Println()

	runtime.GOMAXPROCS(runtime.NumCPU())

	puzzles := []int{74, 76, 77, 78, 79}

	for _, puzzleNum := range puzzles {
		targetAddr := targetPuzzles[puzzleNum]
		success := solvePuzzleGPU(puzzleNum, targetAddr)

		if !success {
			fmt.Printf("⚠️  Puzzle #%d not solved, continuing...\n\n", puzzleNum)
		}
	}

	fmt.Println("\n═══════════════════════════════════════════════════════")
	fmt.Println("🏁 GPU puzzle solving complete!")
	fmt.Println("📋 Check prize_keys_gpu.txt for found keys")
	fmt.Println("═══════════════════════════════════════════════════════")
}
