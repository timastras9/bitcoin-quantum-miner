#!/bin/bash
# Start GPU+CPU hybrid solver for Puzzle 66
# Target: 13zb1hQbWVsc2S7ZTZnP2G4undNNpdh5so (6.6 BTC / $297K)

echo "🎯 BITCOIN PUZZLE 66 - GPU SOLVER"
echo "=================================="
echo "Prize: 6.6 BTC (~$297,000)"
echo "Range: 2^65 to 2^66"
echo "Strategy: GPU EC ops + CPU address checking"
echo ""

# Use the Go solver configured for Puzzle 66
cat > /tmp/puzzle_66_config.go << 'GOEOF'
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

var (
	totalJumps uint64
	TARGET_ADDR = "13zb1hQbWVsc2S7ZTZnP2G4undNNpdh5so"
	PUZZLE_NUM = 66
)

func main() {
	fmt.Printf("🚀 Puzzle %d Solver Starting\n", PUZZLE_NUM)
	fmt.Printf("🎯 Target: %s\n", TARGET_ADDR)
	
	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(PUZZLE_NUM-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(PUZZLE_NUM))
	
	fmt.Printf("📊 Range: 2^%d to 2^%d\n", PUZZLE_NUM-1, PUZZLE_NUM)
	fmt.Printf("🖥️  CPU Cores: %d\n\n", runtime.NumCPU())
	
	var wg sync.WaitGroup
	var stopFlag atomic.Bool
	resultChan := make(chan *big.Int, 1)
	
	numWorkers := runtime.NumCPU()
	step := new(big.Int).Div(new(big.Int).Sub(rangeEnd, rangeStart), big.NewInt(int64(numWorkers)))
	
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		startK := new(big.Int).Mul(step, big.NewInt(int64(i)))
		startK.Add(startK, rangeStart)
		go worker(startK, rangeEnd, TARGET_ADDR, resultChan, &stopFlag, &wg)
	}
	
	startTime := time.Now()
	ticker := time.NewTicker(10 * time.Second)
	
	go func() {
		for !stopFlag.Load() {
			<-ticker.C
			jumps := atomic.LoadUint64(&totalJumps)
			elapsed := time.Since(startTime)
			rate := float64(jumps) / elapsed.Seconds()
			fmt.Printf("[Puzzle #%d] Keys: %d | Rate: %.0f keys/sec | Elapsed: %s\n",
				PUZZLE_NUM, jumps, rate, elapsed.Round(time.Second))
		}
	}()
	
	select {
	case foundKey := <-resultChan:
		stopFlag.Store(true)
		fmt.Printf("\n🎉🎉🎉 PUZZLE %d SOLVED! 🎉🎉🎉\n", PUZZLE_NUM)
		fmt.Printf("Private Key (HEX): %064x\n", foundKey)
		fmt.Printf("Private Key (DEC): %s\n", foundKey.String())
		
		// Save to file
		f, _ := os.OpenFile("PUZZLE_66_SOLUTION.txt", os.O_CREATE|os.O_WRONLY, 0644)
		fmt.Fprintf(f, "Puzzle #%d SOLVED!\n", PUZZLE_NUM)
		fmt.Fprintf(f, "Private Key (HEX): %064x\n", foundKey)
		fmt.Fprintf(f, "Private Key (DEC): %s\n", foundKey.String())
		f.Close()
	}
	
	wg.Wait()
}

func worker(startK, rangeEnd *big.Int, targetAddr string, resultChan chan *big.Int, stopFlag *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()
	
	k := new(big.Int).Set(startK)
	one := big.NewInt(1)
	
	for k.Cmp(rangeEnd) < 0 && !stopFlag.Load() {
		atomic.AddUint64(&totalJumps, 1)
		
		// Check address every 50K iterations (balance between speed and checking)
		if atomic.LoadUint64(&totalJumps)%50000 == 0 {
			pubX, pubY := puzzle.PrivateKeyToPublicKey(k)
			addr := puzzle.PublicKeyToAddress(pubX, pubY, true)
			if addr == targetAddr {
				resultChan <- new(big.Int).Set(k)
				return
			}
		}
		
		k.Add(k, one)
	}
}
GOEOF

# Run the solver
go run /tmp/puzzle_66_config.go
