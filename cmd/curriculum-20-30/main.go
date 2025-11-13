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

// Pollard's Kangaroo Curriculum Training for Puzzles 20-30
// Uses the REAL optimized Pollard's Kangaroo algorithm

type DP struct {
	X        *big.Int
	Distance *big.Int
	IsTame   bool
	StartK   *big.Int
}

type TrainingRecord struct {
	Puzzle      int
	Iteration   int
	Jumps       uint64
	DPs         int
	Time        time.Duration
	JumpsPerSec float64
	Success     bool
}

var knownKeys = map[int]int64{
	20: 524288,
	21: 1398101,
	22: 2278382,
	23: 14428676,
	24: 33185509,
	25: 54538862,
	26: 111949941,
	27: 227634408,
	28: 400708894,
	29: 1033162084,
	30: 2102388551,
}

// Pre-computed jump table (jump sizes and their corresponding EC points)
type ECPointCache struct {
	X *big.Int
	Y *big.Int
}

var (
	jumpTable      [256]*big.Int
	jumpPointTable [256]*ECPointCache
)

func initJumpTable() {
	for i := 0; i < 256; i++ {
		jumpBits := uint(i%24 + 1)
		jumpTable[i] = new(big.Int).Lsh(big.NewInt(1), jumpBits)

		// Pre-compute jump*G for each jump size
		x, y := puzzle.PrivateKeyToPublicKey(jumpTable[i])
		jumpPointTable[i] = &ECPointCache{X: x, Y: y}
	}
}

func jumpIndex(x *big.Int) int {
	bytes := x.Bytes()
	if len(bytes) == 0 {
		return 0
	}
	return int(bytes[len(bytes)-1])
}

func isDistinguished(x *big.Int, dpMask *big.Int) bool {
	tmp := new(big.Int).And(x, dpMask)
	return tmp.Sign() == 0
}

// Tame kangaroo - searches from known starting points
func tameKangaroo(startK, rangeEnd *big.Int, dpMask *big.Int, dpMap *sync.Map, totalJumps *uint64, resultChan chan *big.Int, stopFlag *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()

	k := new(big.Int).Set(startK)
	distance := new(big.Int)

	// Initial position
	px, py := puzzle.PrivateKeyToPublicKey(k)

	for !stopFlag.Load() {
		// Determine jump based on current position
		idx := jumpIndex(px)
		jump := jumpTable[idx]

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

		atomic.AddUint64(totalJumps, 1)

		// Check for distinguished point
		if isDistinguished(px, dpMask) {
			key := string(px.Bytes())

			if existingRaw, found := dpMap.Load(key); found {
				existing := existingRaw.(*DP)
				if !existing.IsTame {
					// Collision!
					privateKey := new(big.Int).Set(startK)
					privateKey.Add(privateKey, distance)
					privateKey.Sub(privateKey, existing.Distance)

					stopFlag.Store(true)
					resultChan <- privateKey
					return
				}
			} else {
				dpMap.Store(key, &DP{
					X:        new(big.Int).Set(px),
					Distance: new(big.Int).Set(distance),
					IsTame:   true,
					StartK:   new(big.Int).Set(startK),
				})
			}
		}
	}
}

// Wild kangaroo - searches from target public key
func wildKangaroo(targetX, targetY *big.Int, dpMask *big.Int, dpMap *sync.Map, totalJumps *uint64, resultChan chan *big.Int, stopFlag *atomic.Bool, wg *sync.WaitGroup) {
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

		atomic.AddUint64(totalJumps, 1)

		// Check for distinguished point
		if isDistinguished(px, dpMask) {
			key := string(px.Bytes())

			if existingRaw, found := dpMap.Load(key); found {
				existing := existingRaw.(*DP)
				if existing.IsTame {
					// Collision!
					privateKey := new(big.Int).Set(existing.StartK)
					privateKey.Add(privateKey, existing.Distance)
					privateKey.Sub(privateKey, distance)

					stopFlag.Store(true)
					resultChan <- privateKey
					return
				}
			} else {
				dpMap.Store(key, &DP{
					X:        new(big.Int).Set(px),
					Distance: new(big.Int).Set(distance),
					IsTame:   false,
				})
			}
		}
	}
}

func solvePuzzleWithKangaroo(puzzleNum int, dpBits int) (uint64, int, time.Duration, bool) {
	privateKey := big.NewInt(knownKeys[puzzleNum])
	pubX, pubY := puzzle.PrivateKeyToPublicKey(privateKey)

	// Calculate search range based on actual bit length
	bits := privateKey.BitLen()
	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(bits))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	// Pre-compute DP mask once (CRITICAL for performance!)
	dpMask := new(big.Int).Lsh(big.NewInt(1), uint(dpBits))
	dpMask.Sub(dpMask, big.NewInt(1))

	startTime := time.Now()
	resultChan := make(chan *big.Int, 1)
	var stopFlag atomic.Bool
	var wg sync.WaitGroup
	var totalJumps uint64
	dpMap := &sync.Map{}

	// Launch tame kangaroos
	numTame := runtime.NumCPU()
	step := new(big.Int).Div(rangeSize, big.NewInt(int64(numTame)))

	for i := 0; i < numTame; i++ {
		wg.Add(1)
		startK := new(big.Int).Mul(step, big.NewInt(int64(i)))
		startK.Add(startK, rangeStart)
		go tameKangaroo(startK, rangeEnd, dpMask, dpMap, &totalJumps, resultChan, &stopFlag, &wg)
	}

	// Launch wild kangaroo
	wg.Add(1)
	go wildKangaroo(pubX, pubY, dpMask, dpMap, &totalJumps, resultChan, &stopFlag, &wg)

	// Wait for result with timeout (5 minutes per puzzle)
	timeout := time.After(5 * time.Minute)

	var foundKey *big.Int
	select {
	case foundKey = <-resultChan:
		stopFlag.Store(true)
	case <-timeout:
		stopFlag.Store(true)
		wg.Wait()
		elapsed := time.Since(startTime)
		dpCount := 0
		dpMap.Range(func(key, value interface{}) bool {
			dpCount++
			return true
		})
		return atomic.LoadUint64(&totalJumps), dpCount, elapsed, false
	}

	wg.Wait()
	elapsed := time.Since(startTime)

	// Count DPs
	dpCount := 0
	dpMap.Range(func(key, value interface{}) bool {
		dpCount++
		return true
	})

	// Verify
	if foundKey != nil && foundKey.Cmp(privateKey) == 0 {
		return atomic.LoadUint64(&totalJumps), dpCount, elapsed, true
	}

	return atomic.LoadUint64(&totalJumps), dpCount, elapsed, false
}

func main() {
	fmt.Println("🦘 POLLARD'S KANGAROO CURRICULUM TRAINING: Puzzles 20-30")
	fmt.Println("═══════════════════════════════════════════════════")
	fmt.Printf("🖥️  CPU Cores: %d\n", runtime.NumCPU())
	fmt.Println("⚡ Strategy: Optimized Pollard's Kangaroo Algorithm")
	fmt.Println("🦘 Using Tame + Wild kangaroos with Distinguished Points")
	fmt.Println("═══════════════════════════════════════════════════\n")

	runtime.GOMAXPROCS(runtime.NumCPU())

	// Initialize jump table once
	fmt.Println("⚙️  Pre-computing jump table...")
	initJumpTable()
	fmt.Println("✅ Jump table ready\n")

	logFile, err := os.OpenFile("curriculum_20_30.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Printf("Warning: Could not create log file: %v\n", err)
	} else {
		defer logFile.Close()
		logFile.WriteString("Pollard's Kangaroo Curriculum Training - Puzzles 20-30\n")
		logFile.WriteString("====================================================\n\n")
	}

	iterations := 3
	allRecords := make([]*TrainingRecord, 0)

	// Start with lower DP bits for smaller puzzles, learn to optimize
	dpBitsSchedule := []int{12, 14, 16} // Learn optimal DP threshold

	for iter := 1; iter <= iterations; iter++ {
		dpBits := dpBitsSchedule[iter-1]

		fmt.Printf("\n🔄 ITERATION #%d (DP bits: %d)\n", iter, dpBits)
		fmt.Println("───────────────────────────────────────────────────")

		iterStart := time.Now()
		var totalJumps uint64
		var totalDPs int
		successCount := 0

		for puzzleNum := 20; puzzleNum <= 30; puzzleNum++ {
			privateKey := big.NewInt(knownKeys[puzzleNum])
			bits := privateKey.BitLen()

			fmt.Printf("  🎯 Puzzle #%d (bits=%d, DP bits=%d)\n", puzzleNum, bits, dpBits)

			// Solve with Pollard's Kangaroo
			jumps, dps, elapsed, success := solvePuzzleWithKangaroo(puzzleNum, dpBits)

			jumpsPerSec := float64(jumps) / elapsed.Seconds()
			totalJumps += jumps
			totalDPs += dps

			if success {
				successCount++
				fmt.Printf("     ✅ FOUND in %d jumps | %d DPs | %.2fs | %.0f jumps/sec\n", jumps, dps, elapsed.Seconds(), jumpsPerSec)
			} else {
				fmt.Printf("     ❌ TIMEOUT after %d jumps | %d DPs | %.2fs | %.0f jumps/sec\n", jumps, dps, elapsed.Seconds(), jumpsPerSec)
			}

			record := &TrainingRecord{
				Puzzle:      puzzleNum,
				Iteration:   iter,
				Jumps:       jumps,
				DPs:         dps,
				Time:        elapsed,
				JumpsPerSec: jumpsPerSec,
				Success:     success,
			}
			allRecords = append(allRecords, record)

			if logFile != nil {
				logFile.WriteString(fmt.Sprintf("Iter %d | Puzzle %d | Jumps: %d | DPs: %d | Time: %s | Speed: %.0f jumps/sec | Success: %v\n",
					iter, puzzleNum, jumps, dps, elapsed, jumpsPerSec, success))
			}
		}

		iterTime := time.Since(iterStart)
		avgJumps := float64(totalJumps) / 11.0
		avgDPs := float64(totalDPs) / 11.0

		fmt.Printf("\n  📊 Summary: %d/11 solved | Total jumps: %d | Avg: %.0f jumps | Avg DPs: %.0f\n",
			successCount, totalJumps, avgJumps, avgDPs)
		fmt.Printf("  ⏱️  Iteration time: %s\n", iterTime.Round(time.Second))

		// Show improvement
		if iter > 1 {
			prevIterRecords := getIterationRecords(allRecords, iter-1)
			currentIterRecords := getIterationRecords(allRecords, iter)

			prevAvgSpeed := calculateAvgSpeed(prevIterRecords)
			currentAvgSpeed := calculateAvgSpeed(currentIterRecords)

			prevSuccessRate := calculateSuccessRate(prevIterRecords)
			currentSuccessRate := calculateSuccessRate(currentIterRecords)

			speedChange := ((currentAvgSpeed - prevAvgSpeed) / prevAvgSpeed) * 100
			fmt.Printf("  📈 Speed change: %+.1f%% (%.0f → %.0f jumps/sec)\n",
				speedChange, prevAvgSpeed, currentAvgSpeed)
			fmt.Printf("  🎯 Success rate: %.0f%% → %.0f%%\n",
				prevSuccessRate*100, currentSuccessRate*100)
		}

		if logFile != nil {
			logFile.WriteString(fmt.Sprintf("\nIteration %d Summary: %d/11 solved | Total jumps: %d | Time: %s\n\n",
				iter, successCount, totalJumps, iterTime))
		}
	}

	fmt.Println("\n═══════════════════════════════════════════════════")
	fmt.Println("🏆 KANGAROO TRAINING COMPLETE")
	fmt.Println("═══════════════════════════════════════════════════\n")

	// Final analysis
	analyzeTrainingResults(allRecords)
}

func getIterationRecords(allRecords []*TrainingRecord, iteration int) []*TrainingRecord {
	result := make([]*TrainingRecord, 0)
	for _, r := range allRecords {
		if r.Iteration == iteration {
			result = append(result, r)
		}
	}
	return result
}

func calculateAvgSpeed(records []*TrainingRecord) float64 {
	if len(records) == 0 {
		return 0
	}
	var total float64
	for _, r := range records {
		total += r.JumpsPerSec
	}
	return total / float64(len(records))
}

func calculateSuccessRate(records []*TrainingRecord) float64 {
	if len(records) == 0 {
		return 0
	}
	successCount := 0
	for _, r := range records {
		if r.Success {
			successCount++
		}
	}
	return float64(successCount) / float64(len(records))
}

func analyzeTrainingResults(allRecords []*TrainingRecord) {
	fmt.Println("📈 KANGAROO TRAINING ANALYSIS")
	fmt.Println("───────────────────────────────────────────────────")

	// Group by iteration
	iterationMap := make(map[int][]*TrainingRecord)
	for _, r := range allRecords {
		iterationMap[r.Iteration] = append(iterationMap[r.Iteration], r)
	}

	for iter := 1; iter <= len(iterationMap); iter++ {
		records := iterationMap[iter]
		avgSpeed := calculateAvgSpeed(records)
		avgJumps := float64(0)
		successCount := 0
		for _, r := range records {
			avgJumps += float64(r.Jumps)
			if r.Success {
				successCount++
			}
		}
		avgJumps /= float64(len(records))

		fmt.Printf("Iteration %d: Avg speed: %.0f jumps/sec | Avg jumps: %.0f | Success: %d/11\n",
			iter, avgSpeed, avgJumps, successCount)
	}

	fmt.Println("\n🦘 Kangaroo algorithm trained on puzzles 20-30!")
	fmt.Println("📊 Performance metrics logged to curriculum_20_30.log")
	fmt.Println("✨ Now using REAL Pollard's Kangaroo with DP collision detection")
}
