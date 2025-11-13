package main

import (
	"flag"
	"fmt"
	"math/big"
	"os"

	"bitcoin-quantum-miner/pkg/puzzle"
)

func main() {
	fmt.Println("🦘 Pollard's Kangaroo - ECDLP Solver")
	fmt.Println("=====================================\n")

	testMode := flag.Bool("test", false, "Test mode: solve small 20-bit puzzle")
	puzzleNum := flag.Int("puzzle", 66, "Puzzle number (66-70)")
	workers := flag.Int("workers", 4, "Number of parallel workers")
	flag.Parse()

	if *testMode {
		runTestPuzzle(*workers)
	} else {
		runRealPuzzle(*puzzleNum, *workers)
	}
}

func runTestPuzzle(workers int) {
	fmt.Println("🧪 TEST MODE: 20-bit puzzle")
	fmt.Println("Creating a small puzzle to verify Kangaroo algorithm...\n")

	// Generate a random 20-bit private key
	secretKey := big.NewInt(654321) // Known key in 20-bit range
	rangeStart := big.NewInt(524288) // 2^19
	rangeEnd := big.NewInt(1048576)  // 2^20

	// Compute public key
	pubX, pubY := puzzle.PrivateKeyToPublicKey(secretKey)

	fmt.Printf("Test Puzzle:\n")
	fmt.Printf("  Secret key: %d (0x%x)\n", secretKey, secretKey)
	fmt.Printf("  Public key X: %x\n", pubX)
	fmt.Printf("  Public key Y: %x\n", pubY)
	fmt.Printf("  Range: 2^19 to 2^20 (%d keys)\n\n", rangeEnd.Int64()-rangeStart.Int64())

	// Expected operations: √(2^20 - 2^19) = √524288 ≈ 724
	fmt.Println("Expected: ~724 operations (√n)\n")

	// Run Kangaroo
	solver := puzzle.NewKangarooSolver(pubX, pubY, rangeStart, rangeEnd)
	result := solver.Solve(workers)

	if result.Found {
		if result.PrivateKey.Cmp(secretKey) == 0 {
			fmt.Println("\n✅ SUCCESS: Kangaroo algorithm works correctly!")
			fmt.Printf("Found key: %d (matches secret)\n", result.PrivateKey)
			fmt.Printf("Operations: %d\n", result.Operations)
			fmt.Printf("Time: %s\n", result.TimeSpent)

			// Calculate efficiency
			rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)
			expectedOps := new(big.Int).Sqrt(rangeSize)
			efficiency := float64(result.Operations) / float64(expectedOps.Uint64())

			fmt.Printf("Efficiency: %.2fx theoretical optimum\n", efficiency)
		} else {
			fmt.Printf("\n❌ ERROR: Found wrong key: %d (expected %d)\n",
				result.PrivateKey, secretKey)
		}
	} else {
		fmt.Println("\n❌ FAILED: No collision found")
	}
}

func runRealPuzzle(puzzleNum int, workers int) {
	// Find the puzzle
	var selectedPuzzle *puzzle.Puzzle
	for i := range puzzle.KnownPuzzles {
		if puzzle.KnownPuzzles[i].Number == puzzleNum {
			selectedPuzzle = &puzzle.KnownPuzzles[i]
			break
		}
	}

	if selectedPuzzle == nil {
		fmt.Printf("❌ Puzzle #%d not found\n", puzzleNum)
		fmt.Println("\nAvailable puzzles:")
		for _, p := range puzzle.KnownPuzzles {
			fmt.Printf("  #%d: %s (%.1f BTC)\n", p.Number, p.Address, p.Reward)
		}
		os.Exit(1)
	}

	fmt.Printf("🎯 Real Puzzle #%d\n", puzzleNum)
	fmt.Printf("Address: %s\n", selectedPuzzle.Address)
	fmt.Printf("Reward: %.1f BTC (~$%.0f USD @ $100k/BTC)\n\n",
		selectedPuzzle.Reward, selectedPuzzle.Reward*100000)

	// Warning
	rangeSize := new(big.Int).Sub(selectedPuzzle.EndRange, selectedPuzzle.StartRange)
	expectedOps := new(big.Int).Sqrt(rangeSize)

	fmt.Printf("Expected operations: ~%s (√n)\n", expectedOps.String())
	fmt.Printf("At 100k ops/sec: ~%.0f days\n\n",
		float64(expectedOps.Uint64())/100000.0/86400.0)

	fmt.Println("⚠️  WARNING: This will take a VERY long time!")
	fmt.Printf("For puzzle #%d: Expected ~%s operations\n",
		puzzleNum, expectedOps.String())
	fmt.Println("This could take months or years on CPU")
	fmt.Println("Consider:")
	fmt.Println("  1. GPU acceleration (1000x faster)")
	fmt.Println("  2. FPGA/ASIC hardware")
	fmt.Println("  3. Distributed computing pool\n")

	fmt.Print("Continue anyway? (y/n): ")
	var response string
	fmt.Scanln(&response)
	if response != "y" && response != "Y" {
		fmt.Println("Cancelled")
		return
	}

	fmt.Println()

	// For real puzzles, we need the public key
	// The puzzles only give us the address, so we need to:
	// 1. Find a transaction spending from the address (reveals pubkey)
	// 2. Or use a different approach

	fmt.Println("❌ LIMITATION: Bitcoin puzzles only provide the address")
	fmt.Println("We need the public key for Kangaroo algorithm")
	fmt.Println("\nOptions:")
	fmt.Println("  1. Wait for someone to spend from the address (reveals pubkey)")
	fmt.Println("  2. Use brute force address scanning (slower)")
	fmt.Println("  3. Check if pubkey is already known for this puzzle")
	fmt.Println("\nFor now, use --test mode to verify the algorithm works")
}
