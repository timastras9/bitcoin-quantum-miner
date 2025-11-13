package main

import (
	"fmt"
	"os"

	"bitcoin-quantum-miner/pkg/matrix"
	"bitcoin-quantum-miner/pkg/quantum"
)

func main() {
	fmt.Println("🎯 Testing GNN Predictions with Examples\n")

	// Load trained GNN
	gnn, err := quantum.LoadGNN("models/bitcoin_gnn_trained.json")
	if err != nil {
		fmt.Printf("❌ Failed to load GNN: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ Loaded trained GNN model\n")

	// Load test data
	matrices, err := matrix.LoadMatrices("data/blockchain/training_data.json")
	if err != nil {
		fmt.Printf("❌ Failed to load data: %v\n", err)
		os.Exit(1)
	}

	// Test on last 10 blocks
	fmt.Println("=== Prediction Examples ===")
	fmt.Println("Showing last 10 blocks from training data\n")

	contextSize := 20 // Use 20 blocks of context
	numExamples := 10

	for i := len(matrices) - numExamples; i < len(matrices); i++ {
		if i < contextSize {
			continue
		}

		// Get context window
		context := matrices[i-contextSize : i+1]

		// Predict
		prediction := gnn.Predict(context)

		// Get actual values (denormalized)
		actual := matrices[i].Output

		// Denormalize values for display
		actualDiff := denormalizeDifficulty(actual[0])
		predictedDiff := prediction.Difficulty

		actualTime := denormalizeBlockTime(actual[1])
		predictedTime := denormalizeBlockTime(prediction.Profitability)

		// Calculate errors
		diffError := ((predictedDiff - actualDiff) / actualDiff) * 100
		timeError := ((predictedTime - actualTime) / actualTime) * 100

		fmt.Printf("Block #%d:\n", i)
		fmt.Printf("  Difficulty:\n")
		fmt.Printf("    Actual:    %.2e\n", actualDiff)
		fmt.Printf("    Predicted: %.2e\n", predictedDiff)
		fmt.Printf("    Error:     %+.2f%%\n", diffError)

		fmt.Printf("  Block Time:\n")
		fmt.Printf("    Actual:    %.0f seconds\n", actualTime)
		fmt.Printf("    Predicted: %.0f seconds\n", predictedTime)
		fmt.Printf("    Error:     %+.2f%%\n", timeError)

		// Color-coded assessment
		if abs(diffError) < 5 && abs(timeError) < 10 {
			fmt.Printf("  Assessment: 🟢 Excellent prediction!\n\n")
		} else if abs(diffError) < 15 && abs(timeError) < 25 {
			fmt.Printf("  Assessment: 🟡 Good prediction\n\n")
		} else {
			fmt.Printf("  Assessment: 🔴 Needs improvement\n\n")
		}
	}

	// Summary statistics
	fmt.Println("=== Summary ===")
	fmt.Println("Difficulty range in Bitcoin: ~1e12 to ~1e14")
	fmt.Println("Block time average: ~600 seconds (10 minutes)")
	fmt.Println("\nNote: Better predictions require more training epochs")
}

func denormalizeDifficulty(normalized float64) float64 {
	// Reverse the log-scale normalization
	logMin := 1e12
	logMax := 1e14
	// Linear interpolation in normalized space
	return logMin + normalized*(logMax-logMin)
}

func denormalizeBlockTime(normalized float64) float64 {
	// Assuming block time normalized to [0,1] from range [0, 1800]
	// Bitcoin block times typically 0-30 minutes
	return normalized * 1800.0
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
