package main

import (
	"fmt"
	"os"

	"bitcoin-quantum-miner/pkg/quantum"
)

func main() {
	fmt.Println("🧠 Initializing Quantum LSTM Model for Bitcoin Mining...")

	// Create model with:
	// Input: 256 dimensions (from matrix converter)
	// Hidden: 128 neurons (good balance)
	// Output: 3 predictions (difficulty, block_time, profitability)
	model := quantum.NewQuantumLSTM(256, 128, 3)

	fmt.Println("✅ Model created with architecture:")
	fmt.Printf("   Input size: %d\n", model.InputSize)
	fmt.Printf("   Hidden size: %d\n", model.HiddenSize)
	fmt.Printf("   Output size: %d\n", model.OutputSize)

	// Save initial model
	os.MkdirAll("models", 0755)
	err := model.Save("models/bitcoin_miner_initial.json")
	if err != nil {
		fmt.Printf("❌ Failed to save model: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ Model initialized and saved!")
	fmt.Println("📁 Saved to: models/bitcoin_miner_initial.json")
	fmt.Println("\n🚀 You can now run: ./bin/miner train --epochs 100")
}
