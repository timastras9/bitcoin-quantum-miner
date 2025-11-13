package main

import (
	"fmt"
	"math"
	"os"

	"bitcoin-quantum-miner/pkg/matrix"
	"bitcoin-quantum-miner/pkg/quantum"
)

func main() {
	fmt.Println("🎯 Testing GNN Prediction Accuracy\n")

	// Load trained GNN
	gnn, err := quantum.LoadGNN("models/bitcoin_gnn_trained.json")
	if err != nil {
		// Fall back to initial model
		gnn, err = quantum.LoadGNN("models/bitcoin_gnn_initial.json")
		if err != nil {
			fmt.Printf("❌ Failed to load GNN: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("📊 Testing with initial GNN model (untrained)")
	} else {
		fmt.Println("📊 Testing with trained GNN model")
	}

	// Load test data
	matrices, err := matrix.LoadMatrices("data/blockchain/training_data.json")
	if err != nil {
		fmt.Printf("❌ Failed to load data: %v\n", err)
		os.Exit(1)
	}

	// Use last 100 samples for testing
	testSize := 100
	if len(matrices) < testSize {
		testSize = len(matrices)
	}
	testData := matrices[len(matrices)-testSize:]

	fmt.Printf("Testing on %d samples...\n\n", len(testData))

	// Test predictions
	totalDiffError := 0.0
	totalTimeError := 0.0
	correctDiffPredictions := 0
	correctTimePredictions := 0

	for i := 0; i < len(testData); i++ {
		// Need at least a few blocks for graph context
		contextSize := 10
		if i < contextSize {
			continue
		}

		// Get context window
		context := matrices[i-contextSize : i+1]

		// Predict
		prediction := gnn.Predict(context)

		// Get actual values (from target)
		actual := testData[i].Output

		// Calculate errors
		// Denormalize difficulty for meaningful comparison
		predictedDiff := denormalizeDifficulty(prediction.Difficulty)
		actualDiff := denormalizeDifficulty(actual[0])
		diffError := math.Abs(predictedDiff-actualDiff) / actualDiff

		// Time and profitability are already normalized [0,1]
		timeError := math.Abs(actual[1] - prediction.Profitability)

		totalDiffError += diffError
		totalTimeError += timeError

		// Count as "correct" if within 10% for difficulty, 20% for time
		if diffError < 0.10 {
			correctDiffPredictions++
		}
		if timeError < 0.20 {
			correctTimePredictions++
		}
	}

	// Calculate averages
	validSamples := len(testData) - 10 // Excluding context window
	avgDiffError := totalDiffError / float64(validSamples)
	avgTimeError := totalTimeError / float64(validSamples)

	diffAccuracy := float64(correctDiffPredictions) / float64(validSamples) * 100
	timeAccuracy := float64(correctTimePredictions) / float64(validSamples) * 100

	// Display results
	fmt.Println("=== Accuracy Results ===")
	fmt.Printf("Samples tested: %d\n\n", validSamples)

	fmt.Println("Difficulty Prediction:")
	fmt.Printf("  Average error: %.2f%%\n", avgDiffError*100)
	fmt.Printf("  Accuracy (±10%%): %.2f%% (%d/%d)\n", diffAccuracy, correctDiffPredictions, validSamples)

	fmt.Println("\nTime/Profitability Prediction:")
	fmt.Printf("  Average error: %.2f%%\n", avgTimeError*100)
	fmt.Printf("  Accuracy (±20%%): %.2f%% (%d/%d)\n", timeAccuracy, correctTimePredictions, validSamples)

	// Overall assessment
	fmt.Println("\n=== Assessment ===")
	overallAccuracy := (diffAccuracy + timeAccuracy) / 2.0
	fmt.Printf("Overall accuracy: %.2f%%\n", overallAccuracy)

	if overallAccuracy > 80 {
		fmt.Println("🟢 Excellent - Model is making good predictions")
	} else if overallAccuracy > 50 {
		fmt.Println("🟡 Moderate - Model needs more training")
	} else {
		fmt.Println("🔴 Poor - Model needs backpropagation implementation or more training")
	}

	if overallAccuracy < 30 {
		fmt.Println("\n💡 Note: Without backpropagation, the model uses random weights.")
		fmt.Println("   Implement gradient descent to actually learn from the data.")
	}
}

func denormalizeDifficulty(normalized float64) float64 {
	// Reverse the log-scale normalization
	logMin := math.Log10(1e12)
	logMax := math.Log10(1e14)
	logValue := normalized*(logMax-logMin) + logMin
	return math.Pow(10, logValue)
}
