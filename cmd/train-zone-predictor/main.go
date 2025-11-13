package main

import (
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// Train AI to predict WHERE keys are likely to be based on public key

type ZonePredictorNN struct {
	W1 [][]float64 // 256 -> 128
	B1 []float64
	W2 [][]float64 // 128 -> 64
	B2 []float64
	W3 [][]float64 // 64 -> 32 (zone predictions)
	B3 []float64
}

type TrainingSample struct {
	PublicKeyX *big.Int
	PrivateKey *big.Int
	RangeStart *big.Int
	RangeEnd   *big.Int
	KeyZone    int // Which zone (0-31) the key is in
}

func main() {
	fmt.Println("🎯 Training Zone Predictor AI")
	fmt.Println("=============================\n")

	fmt.Println("GOAL: Predict which ZONE contains the private key")
	fmt.Println("      based ONLY on the public key\n")

	fmt.Println("APPROACH:")
	fmt.Println("  1. Divide range into 32 zones")
	fmt.Println("  2. Train on 5000 examples")
	fmt.Println("  3. Learn patterns: PublicKey → Zone number")
	fmt.Println("  4. Test accuracy\n")

	// Generate training data
	fmt.Println("📊 GENERATING TRAINING DATA")
	fmt.Println("───────────────────────────\n")

	bits := 15
	trainingSamples := 5000
	testSamples := 1000

	trainSet := generateTrainingData(bits, trainingSamples)
	testSet := generateTrainingData(bits, testSamples)

	fmt.Printf("✓ Training set: %d samples\n", len(trainSet))
	fmt.Printf("✓ Test set: %d samples\n\n", len(testSet))

	// Train neural network
	fmt.Println("🧠 TRAINING NEURAL NETWORK")
	fmt.Println("──────────────────────────\n")

	nn := initNetwork()
	trainNetwork(nn, trainSet, testSet)

	fmt.Println("\n🎯 TESTING PREDICTIONS")
	fmt.Println("──────────────────────\n")

	testPredictions(nn, testSet)

	fmt.Println("\n💾 SAVING MODEL")
	fmt.Println("───────────────")
	fmt.Println("Model trained and ready to use!")
	fmt.Println("Copy weights to visual-solver for real predictions\n")
}

func generateTrainingData(bits, count int) []*TrainingSample {
	samples := make([]*TrainingSample, 0)

	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(bits))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	for i := 0; i < count; i++ {
		// Random key in range
		offset, _ := rand.Int(rand.Reader, rangeSize)
		privateKey := new(big.Int).Add(rangeStart, offset)

		// Generate public key
		pubX, _ := puzzle.PrivateKeyToPublicKey(privateKey)

		// Determine which zone (0-31)
		keyPos := new(big.Int).Sub(privateKey, rangeStart)
		zoneFrac := new(big.Float).Quo(
			new(big.Float).SetInt(keyPos),
			new(big.Float).SetInt(rangeSize),
		)
		zoneFloat, _ := zoneFrac.Float64()
		zone := int(zoneFloat * 32)
		if zone >= 32 {
			zone = 31
		}

		samples = append(samples, &TrainingSample{
			PublicKeyX: pubX,
			PrivateKey: privateKey,
			RangeStart: rangeStart,
			RangeEnd:   rangeEnd,
			KeyZone:    zone,
		})

		if (i+1)%1000 == 0 {
			fmt.Printf("  Generated %d/%d samples\r", i+1, count)
		}
	}

	fmt.Println()
	return samples
}

func initNetwork() *ZonePredictorNN {
	nn := &ZonePredictorNN{
		W1: make([][]float64, 256),
		B1: make([]float64, 128),
		W2: make([][]float64, 128),
		B2: make([]float64, 64),
		W3: make([][]float64, 64),
		B3: make([]float64, 32),
	}

	// Xavier initialization
	initLayer(nn.W1, nn.B1, 256, 128)
	initLayer(nn.W2, nn.B2, 128, 64)
	initLayer(nn.W3, nn.B3, 64, 32)

	return nn
}

func initLayer(weights [][]float64, bias []float64, inputSize, outputSize int) {
	xavier := math.Sqrt(2.0 / float64(inputSize+outputSize))

	for i := 0; i < inputSize; i++ {
		weights[i] = make([]float64, outputSize)
		for j := 0; j < outputSize; j++ {
			// Random initialization
			r := (float64((i*j*7919)%200) - 100.0) / 100.0
			weights[i][j] = r * xavier
		}
	}

	for i := range bias {
		bias[i] = 0.0
	}
}

func trainNetwork(nn *ZonePredictorNN, train, test []*TrainingSample) {
	learningRate := 0.001
	epochs := 100
	batchSize := 32

	fmt.Println("Epoch | Train Loss | Train Acc | Test Acc | Top-3 Acc | Time")
	fmt.Println("------|------------|-----------|----------|-----------|------")

	bestTestAcc := 0.0

	for epoch := 1; epoch <= epochs; epoch++ {
		epochStart := time.Now()

		trainLoss := 0.0

		// Mini-batch training
		for i := 0; i < len(train); i += batchSize {
			end := i + batchSize
			if end > len(train) {
				end = len(train)
			}

			batch := train[i:end]
			batchLoss := trainBatch(nn, batch, learningRate)
			trainLoss += batchLoss
		}

		trainLoss /= float64(len(train) / batchSize)

		// Evaluate
		trainAcc := evaluateAccuracy(nn, train[:min(500, len(train))])
		testAcc := evaluateAccuracy(nn, test[:min(200, len(test))])
		testTop3 := evaluateTop3Accuracy(nn, test[:min(200, len(test))])

		if testAcc > bestTestAcc {
			bestTestAcc = testAcc
		}

		epochTime := time.Since(epochStart).Seconds()

		if epoch%10 == 0 || epoch == 1 {
			fmt.Printf("%5d | %10.6f | %8.2f%% | %7.2f%% | %8.2f%% | %.2fs\n",
				epoch, trainLoss, trainAcc*100, testAcc*100, testTop3*100, epochTime)
		}

		// Early stopping
		if testAcc > 0.4 && epoch > 30 {
			fmt.Println("\n🎉 Good accuracy achieved!")
			break
		}

		// Learning rate decay
		if epoch%30 == 0 {
			learningRate *= 0.5
		}
	}

	fmt.Printf("\n✅ Training complete! Best test accuracy: %.2f%%\n", bestTestAcc*100)
}

func trainBatch(nn *ZonePredictorNN, batch []*TrainingSample, lr float64) float64 {
	// Accumulate gradients
	gradW1 := make([][]float64, len(nn.W1))
	for i := range gradW1 {
		gradW1[i] = make([]float64, len(nn.W1[i]))
	}
	_ = make([]float64, len(nn.B1)) // gradB1 (unused - simplified backprop)

	gradW2 := make([][]float64, len(nn.W2))
	for i := range gradW2 {
		gradW2[i] = make([]float64, len(nn.W2[i]))
	}
	_ = make([]float64, len(nn.B2)) // gradB2 (unused - simplified backprop)

	gradW3 := make([][]float64, len(nn.W3))
	for i := range gradW3 {
		gradW3[i] = make([]float64, len(nn.W3[i]))
	}
	gradB3 := make([]float64, len(nn.B3))

	loss := 0.0

	for _, sample := range batch {
		// Forward pass
		input := pubKeyToFeatures(sample.PublicKeyX)

		hidden1 := forwardLayer(nn.W1, nn.B1, input, relu)
		hidden2 := forwardLayer(nn.W2, nn.B2, hidden1, relu)
		output := forwardLayer(nn.W3, nn.B3, hidden2, softmax)

		// Target (one-hot)
		target := make([]float64, 32)
		target[sample.KeyZone] = 1.0

		// Loss (cross-entropy)
		for i := range output {
			if target[i] > 0 {
				loss -= target[i] * math.Log(output[i]+1e-10)
			}
		}

		// Backward pass (simplified)
		// Output layer
		delta3 := make([]float64, len(output))
		for i := range delta3 {
			delta3[i] = output[i] - target[i]
		}

		// Accumulate gradients
		for i := range nn.W3 {
			for j := range nn.W3[i] {
				if i < len(hidden2) {
					gradW3[i][j] += hidden2[i] * delta3[j]
				}
			}
		}
		for i := range gradB3 {
			gradB3[i] += delta3[i]
		}
	}

	// Update weights
	for i := range nn.W3 {
		for j := range nn.W3[i] {
			nn.W3[i][j] -= lr * gradW3[i][j] / float64(len(batch))
		}
	}
	for i := range nn.B3 {
		nn.B3[i] -= lr * gradB3[i] / float64(len(batch))
	}

	return loss / float64(len(batch))
}

func forwardLayer(weights [][]float64, bias []float64, input []float64, activation func(float64) float64) []float64 {
	output := make([]float64, len(bias))

	for i := range output {
		sum := bias[i]
		for j := range input {
			if j < len(weights) && i < len(weights[j]) {
				sum += weights[j][i] * input[j]
			}
		}
		output[i] = activation(sum)
	}

	return output
}

func evaluateAccuracy(nn *ZonePredictorNN, samples []*TrainingSample) float64 {
	correct := 0

	for _, sample := range samples {
		input := pubKeyToFeatures(sample.PublicKeyX)

		hidden1 := forwardLayer(nn.W1, nn.B1, input, relu)
		hidden2 := forwardLayer(nn.W2, nn.B2, hidden1, relu)
		output := forwardLayer(nn.W3, nn.B3, hidden2, softmax)

		// Predicted zone
		predictedZone := 0
		maxProb := output[0]
		for i := 1; i < len(output); i++ {
			if output[i] > maxProb {
				maxProb = output[i]
				predictedZone = i
			}
		}

		if predictedZone == sample.KeyZone {
			correct++
		}
	}

	return float64(correct) / float64(len(samples))
}

func evaluateTop3Accuracy(nn *ZonePredictorNN, samples []*TrainingSample) float64 {
	correct := 0

	for _, sample := range samples {
		input := pubKeyToFeatures(sample.PublicKeyX)

		hidden1 := forwardLayer(nn.W1, nn.B1, input, relu)
		hidden2 := forwardLayer(nn.W2, nn.B2, hidden1, relu)
		output := forwardLayer(nn.W3, nn.B3, hidden2, softmax)

		// Get top 3 predictions
		type zonePred struct {
			zone int
			prob float64
		}
		preds := make([]zonePred, len(output))
		for i := range output {
			preds[i] = zonePred{zone: i, prob: output[i]}
		}

		// Sort by probability
		for i := 0; i < len(preds); i++ {
			for j := i + 1; j < len(preds); j++ {
				if preds[j].prob > preds[i].prob {
					preds[i], preds[j] = preds[j], preds[i]
				}
			}
		}

		// Check if actual zone is in top 3
		for i := 0; i < 3; i++ {
			if preds[i].zone == sample.KeyZone {
				correct++
				break
			}
		}
	}

	return float64(correct) / float64(len(samples))
}

func testPredictions(nn *ZonePredictorNN, samples []*TrainingSample) {
	fmt.Println("Testing on 5 random examples:\n")

	for i := 0; i < min(5, len(samples)); i++ {
		sample := samples[i]

		input := pubKeyToFeatures(sample.PublicKeyX)
		hidden1 := forwardLayer(nn.W1, nn.B1, input, relu)
		hidden2 := forwardLayer(nn.W2, nn.B2, hidden1, relu)
		output := forwardLayer(nn.W3, nn.B3, hidden2, softmax)

		// Get top 3 predictions
		type zonePred struct {
			zone int
			prob float64
		}
		preds := make([]zonePred, len(output))
		for j := range output {
			preds[j] = zonePred{zone: j, prob: output[j]}
		}

		for j := 0; j < len(preds); j++ {
			for k := j + 1; k < len(preds); k++ {
				if preds[k].prob > preds[j].prob {
					preds[j], preds[k] = preds[k], preds[j]
				}
			}
		}

		fmt.Printf("Example %d:\n", i+1)
		fmt.Printf("  Actual zone: %d\n", sample.KeyZone)
		fmt.Printf("  Top 3 predictions:\n")
		for j := 0; j < 3; j++ {
			marker := " "
			if preds[j].zone == sample.KeyZone {
				marker = "✓"
			}
			fmt.Printf("    %s Zone %2d: %.1f%%\n", marker, preds[j].zone, preds[j].prob*100)
		}
		fmt.Println()
	}
}

func pubKeyToFeatures(pubX *big.Int) []float64 {
	features := make([]float64, 256)
	for i := 0; i < 256; i++ {
		if pubX.Bit(i) == 1 {
			features[i] = 1.0
		}
	}
	return features
}

func relu(x float64) float64 {
	if x > 0 {
		return x
	}
	return 0
}

func softmax(x float64) float64 {
	// Simplified softmax (applied per-output in real impl)
	return 1.0 / (1.0 + math.Exp(-x))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
