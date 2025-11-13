package main

import (
	"fmt"
	"os"

	"bitcoin-quantum-miner/pkg/quantum"
)

func main() {
	fmt.Println("🧠 Initializing Graph Neural Network for Bitcoin Mining...")

	// Create GNN with:
	// Input: 256 dimensions (from matrix converter)
	// Hidden: 128 neurons per layer
	// Output: 3 predictions (difficulty, block_time, profitability)
	// Layers: 3 GCN layers
	gnn := quantum.NewGraphNeuralNetwork(256, 128, 3, 3)

	fmt.Println("✅ GNN created with architecture:")
	fmt.Printf("   Input size: %d\n", gnn.InputSize)
	fmt.Printf("   Hidden size: %d\n", gnn.HiddenSize)
	fmt.Printf("   Output size: %d\n", gnn.OutputSize)
	fmt.Printf("   Number of GCN layers: %d\n", gnn.NumLayers)
	fmt.Printf("   Initial learning rate: %.4f\n", gnn.LearningRate)
	fmt.Printf("   LR decay rate: %.4f\n", gnn.LRDecayRate)
	fmt.Printf("   Minimum LR: %.6f\n", gnn.MinLR)

	// Save initial model
	os.MkdirAll("models", 0755)
	err := gnn.Save("models/bitcoin_gnn_initial.json")
	if err != nil {
		fmt.Printf("❌ Failed to save GNN: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ GNN initialized and saved!")
	fmt.Println("📁 Saved to: models/bitcoin_gnn_initial.json")
	fmt.Println("\n🚀 You can now run: go run cmd/miner/main.go train-gnn --epochs 100")
}
