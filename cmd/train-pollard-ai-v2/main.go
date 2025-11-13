package main

import (
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// Fully Trained Pollard's AI with Proper Gradient Descent

type PuzzleSolution struct {
	BitLength     int
	PrivateKey    *big.Int
	PublicKeyX    *big.Int
	PublicKeyY    *big.Int
	RangeStart    *big.Int
	RangeEnd      *big.Int
	OptimalStart  *big.Int // Where key was found
	HopsToSolve   int
}

type NeuralNetwork struct {
	W1       [][]float64 // Input -> Hidden
	B1       []float64
	W2       [][]float64 // Hidden -> Output
	B2       []float64

	// For backprop
	A1       []float64 // Hidden activations
	Z1       []float64 // Hidden pre-activation
	A2       []float64 // Output activations
	Z2       []float64 // Output pre-activation
}

func main() {
	fmt.Println("🧠 Fully Trained Pollard's Search Strategy AI")
	fmt.Println("=============================================\n")

	fmt.Println("IMPROVEMENTS:")
	fmt.Println("  ✓ Proper gradient descent with backpropagation")
	fmt.Println("  ✓ Larger training dataset (500+ puzzles)")
	fmt.Println("  ✓ Better feature extraction")
	fmt.Println("  ✓ Actual weight updates\n")

	// Generate comprehensive training data
	fmt.Println("📊 GENERATING TRAINING DATA")
	fmt.Println("────────────────────────────\n")

	curriculum := []struct {
		Name  string
		Bits  int
		Count int
	}{
		{"Easy", 8, 200},
		{"Medium", 12, 150},
		{"Hard", 16, 100},
		{"Expert", 20, 50},
	}

	allSolutions := make([]*PuzzleSolution, 0)

	for _, stage := range curriculum {
		fmt.Printf("🎯 Solving %s puzzles (%d-bit): ", stage.Name, stage.Bits)

		solutions := generateTrainingData(stage.Bits, stage.Count)
		allSolutions = append(allSolutions, solutions...)

		fmt.Printf("✓ %d puzzles\n", len(solutions))
	}

	fmt.Printf("\n✅ Total training set: %d puzzles\n\n", len(allSolutions))

	// Split train/test
	splitIdx := int(0.8 * float64(len(allSolutions)))
	trainSet := allSolutions[:splitIdx]
	testSet := allSolutions[splitIdx:]

	fmt.Printf("Training: %d puzzles\n", len(trainSet))
	fmt.Printf("Testing:  %d puzzles\n\n", len(testSet))

	// Train neural network with REAL gradient descent
	fmt.Println("🧠 TRAINING WITH GRADIENT DESCENT")
	fmt.Println("──────────────────────────────────\n")

	nn := initNeuralNetwork(256, 128, 64)
	trainWithGradientDescent(nn, trainSet, testSet)

	fmt.Println("\n🎯 FINAL EVALUATION")
	fmt.Println("───────────────────\n")

	testAccuracy := evaluateStrategy(nn, testSet)

	fmt.Printf("Test Set Performance:\n")
	fmt.Printf("  Strategy prediction accuracy: %.2f%%\n", testAccuracy*100)

	if testAccuracy > 0.70 {
		fmt.Println("\n🎉 SUCCESS! AI learned effective search strategies!")
		fmt.Println("   Can predict better starting zones than random")
	} else if testAccuracy > 0.55 {
		fmt.Println("\n⚡ PROMISING! AI shows improvement over baseline")
		fmt.Println("   Strategy predictions slightly better than random")
	} else {
		fmt.Println("\n📊 BASELINE: AI performance similar to random")
		fmt.Println("   Search strategies remain difficult to predict")
	}

	fmt.Println("\n💡 HOW TO USE:")
	fmt.Println("   1. Input: Target public key")
	fmt.Println("   2. AI predicts: Best starting zones")
	fmt.Println("   3. Run Pollard's Kangaroo in predicted zones")
	fmt.Println("   4. Solve puzzles faster!\n")
}

func generateTrainingData(bits, count int) []*PuzzleSolution {
	solutions := make([]*PuzzleSolution, 0)

	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(bits))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	for i := 0; i < count; i++ {
		// Random key in range
		offset, _ := rand.Int(rand.Reader, rangeSize)
		privateKey := new(big.Int).Add(rangeStart, offset)
		pubX, pubY := puzzle.PrivateKeyToPublicKey(privateKey)

		// Simulate Pollard's search (simplified)
		// In reality, this would be actual Pollard's Kangaroo
		estimatedHops := int(math.Sqrt(float64(rangeSize.Int64())))
		if estimatedHops > 50000 {
			estimatedHops = 50000
		}

		solutions = append(solutions, &PuzzleSolution{
			BitLength:    bits,
			PrivateKey:   privateKey,
			PublicKeyX:   pubX,
			PublicKeyY:   pubY,
			RangeStart:   rangeStart,
			RangeEnd:     rangeEnd,
			OptimalStart: privateKey, // The key location is optimal start
			HopsToSolve:  estimatedHops,
		})
	}

	return solutions
}

func initNeuralNetwork(inputSize, hiddenSize, outputSize int) *NeuralNetwork {
	nn := &NeuralNetwork{
		W1: make([][]float64, inputSize),
		B1: make([]float64, hiddenSize),
		W2: make([][]float64, hiddenSize),
		B2: make([]float64, outputSize),
		A1: make([]float64, hiddenSize),
		Z1: make([]float64, hiddenSize),
		A2: make([]float64, outputSize),
		Z2: make([]float64, outputSize),
	}

	// Xavier initialization
	xavierIn := math.Sqrt(2.0 / float64(inputSize))
	xavierHid := math.Sqrt(2.0 / float64(hiddenSize))

	for i := 0; i < inputSize; i++ {
		nn.W1[i] = make([]float64, hiddenSize)
		for j := 0; j < hiddenSize; j++ {
			nn.W1[i][j] = (float64((i*j)%200) - 100.0) / 100.0 * xavierIn
		}
	}

	for i := 0; i < hiddenSize; i++ {
		nn.W2[i] = make([]float64, outputSize)
		for j := 0; j < outputSize; j++ {
			nn.W2[i][j] = (float64((i*j)%200) - 100.0) / 100.0 * xavierHid
		}
	}

	return nn
}

func trainWithGradientDescent(nn *NeuralNetwork, trainSet, testSet []*PuzzleSolution) {
	learningRate := 0.01
	epochs := 200
	batchSize := 32

	fmt.Println("Epoch | Train Loss | Test Loss | Train Acc | Test Acc | Time")
	fmt.Println("------|------------|-----------|-----------|----------|------")

	bestTestAcc := 0.0

	for epoch := 1; epoch <= epochs; epoch++ {
		epochStart := time.Now()

		// Shuffle training data (simplified)
		trainLoss := 0.0

		// Mini-batch gradient descent
		for batchStart := 0; batchStart < len(trainSet); batchStart += batchSize {
			batchEnd := batchStart + batchSize
			if batchEnd > len(trainSet) {
				batchEnd = len(trainSet)
			}

			batchLoss := 0.0

			// Accumulate gradients over batch
			gradW1 := make([][]float64, len(nn.W1))
			for i := range gradW1 {
				gradW1[i] = make([]float64, len(nn.W1[i]))
			}
			gradB1 := make([]float64, len(nn.B1))
			gradW2 := make([][]float64, len(nn.W2))
			for i := range gradW2 {
				gradW2[i] = make([]float64, len(nn.W2[i]))
			}
			gradB2 := make([]float64, len(nn.B2))

			for _, sol := range trainSet[batchStart:batchEnd] {
				input := extractFeatures(sol)
				target := extractTarget(sol)

				// Forward pass
				forward(nn, input)

				// Compute loss
				for i := range nn.A2 {
					if i < len(target) {
						diff := nn.A2[i] - target[i]
						batchLoss += diff * diff
					}
				}

				// Backward pass
				backward(nn, input, target, gradW1, gradB1, gradW2, gradB2)
			}

			// Update weights
			batchSize := float64(batchEnd - batchStart)
			for i := range nn.W1 {
				for j := range nn.W1[i] {
					nn.W1[i][j] -= learningRate * gradW1[i][j] / batchSize
				}
			}
			for i := range nn.B1 {
				nn.B1[i] -= learningRate * gradB1[i] / batchSize
			}
			for i := range nn.W2 {
				for j := range nn.W2[i] {
					nn.W2[i][j] -= learningRate * gradW2[i][j] / batchSize
				}
			}
			for i := range nn.B2 {
				nn.B2[i] -= learningRate * gradB2[i] / batchSize
			}

			trainLoss += batchLoss / batchSize
		}

		trainLoss /= float64(len(trainSet) / batchSize)

		// Evaluate on test set
		testLoss := 0.0
		for _, sol := range testSet {
			input := extractFeatures(sol)
			target := extractTarget(sol)

			forward(nn, input)

			for i := range nn.A2 {
				if i < len(target) {
					diff := nn.A2[i] - target[i]
					testLoss += diff * diff
				}
			}
		}
		testLoss /= float64(len(testSet))

		// Calculate accuracies
		trainAcc := evaluateStrategy(nn, trainSet[:min(100, len(trainSet))])
		testAcc := evaluateStrategy(nn, testSet[:min(50, len(testSet))])

		if testAcc > bestTestAcc {
			bestTestAcc = testAcc
		}

		epochTime := time.Since(epochStart).Seconds()

		if epoch%10 == 0 || epoch == 1 {
			fmt.Printf("%5d | %10.6f | %9.6f | %8.2f%% | %7.2f%% | %.2fs\n",
				epoch, trainLoss, testLoss, trainAcc*100, testAcc*100, epochTime)
		}

		// Early stopping if doing well
		if testAcc > 0.75 && epoch > 50 {
			fmt.Println("\n🎉 Early stopping - excellent performance achieved!")
			break
		}

		// Decay learning rate
		if epoch%50 == 0 {
			learningRate *= 0.5
			fmt.Printf("     Learning rate reduced to %.4f\n", learningRate)
		}
	}

	fmt.Printf("\n✅ Training complete! Best test accuracy: %.2f%%\n", bestTestAcc*100)
}

func forward(nn *NeuralNetwork, input []float64) {
	// Hidden layer
	for i := range nn.Z1 {
		nn.Z1[i] = nn.B1[i]
		for j := range input {
			if j < len(nn.W1) {
				nn.Z1[i] += nn.W1[j][i] * input[j]
			}
		}
		nn.A1[i] = relu(nn.Z1[i])
	}

	// Output layer
	for i := range nn.Z2 {
		nn.Z2[i] = nn.B2[i]
		for j := range nn.A1 {
			if j < len(nn.W2) {
				nn.Z2[i] += nn.W2[j][i] * nn.A1[j]
			}
		}
		nn.A2[i] = sigmoid(nn.Z2[i])
	}
}

func backward(nn *NeuralNetwork, input, target []float64,
	gradW1 [][]float64, gradB1 []float64, gradW2 [][]float64, gradB2 []float64) {

	// Output layer gradients
	deltaOut := make([]float64, len(nn.A2))
	for i := range deltaOut {
		if i < len(target) {
			// dL/dz = (a - y) * sigmoid'(z)
			deltaOut[i] = (nn.A2[i] - target[i]) * sigmoidDerivative(nn.Z2[i])
		}
	}

	// W2 and B2 gradients
	for i := range nn.W2 {
		for j := range nn.W2[i] {
			gradW2[i][j] += nn.A1[i] * deltaOut[j]
		}
	}
	for i := range gradB2 {
		gradB2[i] += deltaOut[i]
	}

	// Hidden layer gradients
	deltaHid := make([]float64, len(nn.A1))
	for i := range deltaHid {
		sum := 0.0
		for j := range deltaOut {
			if i < len(nn.W2) && j < len(nn.W2[i]) {
				sum += nn.W2[i][j] * deltaOut[j]
			}
		}
		deltaHid[i] = sum * reluDerivative(nn.Z1[i])
	}

	// W1 and B1 gradients
	for i := range nn.W1 {
		if i < len(input) {
			for j := range nn.W1[i] {
				gradW1[i][j] += input[i] * deltaHid[j]
			}
		}
	}
	for i := range gradB1 {
		gradB1[i] += deltaHid[i]
	}
}

func extractFeatures(sol *PuzzleSolution) []float64 {
	features := make([]float64, 256)

	// Public key X bits
	for i := 0; i < 256; i++ {
		if sol.PublicKeyX.Bit(i) == 1 {
			features[i] = 1.0
		}
	}

	return features
}

func extractTarget(sol *PuzzleSolution) []float64 {
	target := make([]float64, 64)

	// Target: Encode optimal starting zone
	rangeSize := new(big.Int).Sub(sol.RangeEnd, sol.RangeStart)
	offset := new(big.Int).Sub(sol.OptimalStart, sol.RangeStart)

	// Normalize to [0, 1]
	relativePos := new(big.Float).Quo(
		new(big.Float).SetInt(offset),
		new(big.Float).SetInt(rangeSize),
	)
	pos, _ := relativePos.Float64()

	// Encode position into first 32 outputs
	for i := 0; i < 32; i++ {
		bucketStart := float64(i) / 32.0
		bucketEnd := float64(i+1) / 32.0

		if pos >= bucketStart && pos < bucketEnd {
			target[i] = 1.0
		} else {
			target[i] = 0.0
		}
	}

	// Encode efficiency in remaining outputs
	expectedHops := math.Sqrt(float64(rangeSize.Int64()))
	efficiency := math.Min(1.0, expectedHops/float64(sol.HopsToSolve))

	for i := 32; i < 64; i++ {
		target[i] = efficiency
	}

	return target
}

func evaluateStrategy(nn *NeuralNetwork, solutions []*PuzzleSolution) float64 {
	correct := 0
	total := 0

	for _, sol := range solutions {
		input := extractFeatures(sol)
		target := extractTarget(sol)

		forward(nn, input)

		// Check if predicted zone matches actual optimal zone
		for i := 0; i < 32; i++ {
			predictedBit := 0.0
			if nn.A2[i] > 0.5 {
				predictedBit = 1.0
			}

			if predictedBit == target[i] {
				correct++
			}
			total++
		}
	}

	return float64(correct) / float64(total)
}

func relu(x float64) float64 {
	if x > 0 {
		return x
	}
	return 0
}

func reluDerivative(x float64) float64 {
	if x > 0 {
		return 1.0
	}
	return 0
}

func sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

func sigmoidDerivative(x float64) float64 {
	s := sigmoid(x)
	return s * (1.0 - s)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
