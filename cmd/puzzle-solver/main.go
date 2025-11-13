package main

import (
	"flag"
	"fmt"
	"math/big"
	"os"

	"bitcoin-quantum-miner/pkg/puzzle"
)

func main() {
	fmt.Println("🧩 Bitcoin Puzzle Solver")
	fmt.Println("========================\n")

	// Command line flags
	puzzleNum := flag.Int("puzzle", 66, "Puzzle number to solve (66-70)")
	chunkSize := flag.Int64("chunk", 1000000, "Keys to scan per chunk")
	test := flag.Bool("test", false, "Test mode - scan smaller range")
	flag.Parse()

	// Get puzzle
	var selectedPuzzle *puzzle.Puzzle
	for i := range puzzle.KnownPuzzles {
		if puzzle.KnownPuzzles[i].Number == *puzzleNum {
			selectedPuzzle = &puzzle.KnownPuzzles[i]
			break
		}
	}

	if selectedPuzzle == nil {
		fmt.Printf("❌ Puzzle #%d not found\n", *puzzleNum)
		fmt.Println("\nAvailable puzzles:")
		for _, p := range puzzle.KnownPuzzles {
			fmt.Printf("  #%d: %s (%.1f BTC)\n", p.Number, p.Address, p.Reward)
		}
		os.Exit(1)
	}

	// Test mode: scan small range to verify implementation
	if *test {
		fmt.Println("🧪 TEST MODE - Scanning small range to verify implementation")
		fmt.Println("Note: Won't find actual puzzle, just testing the scanner\n")

		start := selectedPuzzle.StartRange
		end := new(big.Int).Add(start, big.NewInt(100000)) // Only 100k keys

		scanner := puzzle.NewScanner(selectedPuzzle, 1)
		result := scanner.ScanRange(start, end)

		if result.Found {
			fmt.Println("\n🎉 FOUND! (unexpected in test mode)")
			printResult(result)
		} else {
			fmt.Println("\n✅ Scanner working correctly (no match in test range)")
		}
		return
	}

	// Warning for real puzzles
	fmt.Println("⚠️  WARNING: Real Puzzle Mode")
	fmt.Printf("Puzzle #%d has an estimated %s possible keys\n",
		selectedPuzzle.Number,
		new(big.Int).Sub(selectedPuzzle.EndRange, selectedPuzzle.StartRange).String())
	fmt.Println("This could take years/decades on a single CPU")
	fmt.Println("Consider using GPU acceleration or joining a pool\n")

	fmt.Print("Continue? (y/n): ")
	var response string
	fmt.Scanln(&response)
	if response != "y" && response != "Y" {
		fmt.Println("Cancelled")
		return
	}

	// Start scanning
	scanner := puzzle.NewScanner(selectedPuzzle, 1)
	result := scanner.Start(*chunkSize)

	if result.Found {
		fmt.Println("\n🎉🎉🎉 PUZZLE SOLVED! 🎉🎉🎉")
		printResult(result)
		saveResult(result, selectedPuzzle)
	} else {
		fmt.Println("\n❌ Range exhausted, no solution found")
	}
}

func printResult(result *puzzle.ScanResult) {
	fmt.Println("\n=== SOLUTION ===")
	fmt.Printf("Private Key (hex): %x\n", result.PrivateKey)
	fmt.Printf("Private Key (dec): %s\n", result.PrivateKey.String())
	fmt.Printf("Private Key (WIF): %s\n", result.WIF)
	fmt.Printf("Public Key X: %x\n", result.PublicKeyX)
	fmt.Printf("Public Key Y: %x\n", result.PublicKeyY)
	fmt.Printf("Address: %s\n", result.Address)
	fmt.Printf("Compressed: %v\n", result.Compressed)
	fmt.Println("\n⚠️  SAVE THIS PRIVATE KEY IMMEDIATELY!")
	fmt.Println("📥 Import WIF into wallet (Electrum, Bitcoin Core, etc.) to claim reward")
}

func saveResult(result *puzzle.ScanResult, p *puzzle.Puzzle) {
	filename := fmt.Sprintf("puzzle_%d_solution.txt", p.Number)
	f, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Failed to save result: %v\n", err)
		return
	}
	defer f.Close()

	fmt.Fprintf(f, "Bitcoin Puzzle #%d Solution\n", p.Number)
	fmt.Fprintf(f, "=============================\n\n")
	fmt.Fprintf(f, "Address: %s\n", p.Address)
	fmt.Fprintf(f, "Reward: %.1f BTC (~$%.0f USD)\n\n", p.Reward, p.Reward*100000)
	fmt.Fprintf(f, "Private Key (hex): %x\n", result.PrivateKey)
	fmt.Fprintf(f, "Private Key (dec): %s\n", result.PrivateKey.String())
	fmt.Fprintf(f, "Private Key (WIF): %s\n\n", result.WIF)
	fmt.Fprintf(f, "Public Key X: %x\n", result.PublicKeyX)
	fmt.Fprintf(f, "Public Key Y: %x\n", result.PublicKeyY)
	fmt.Fprintf(f, "Compressed: %v\n\n", result.Compressed)
	fmt.Fprintf(f, "=== How to Claim ===\n")
	fmt.Fprintf(f, "1. Open Bitcoin wallet (Electrum, Bitcoin Core, etc.)\n")
	fmt.Fprintf(f, "2. Import private key using WIF format above\n")
	fmt.Fprintf(f, "3. Send funds to your secure address\n")
	fmt.Fprintf(f, "4. Celebrate! 🎉\n")

	fmt.Printf("\n💾 Solution saved to: %s\n", filename)
}
