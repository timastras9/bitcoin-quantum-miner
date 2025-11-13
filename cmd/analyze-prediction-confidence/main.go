package main

import (
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"sort"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// Analyze prediction confidence to narrow keyspace

type BitPrediction struct {
	BitIndex   int
	Prediction float64 // 0.0-1.0
	Confidence float64 // Distance from 0.5 (higher = more confident)
	ActualBit  uint
}

type KeyspaceReduction struct {
	HighConfidenceBits []BitPrediction
	KeyspaceReduction  float64 // Factor by which keyspace is reduced
	SearchSpaceBits    int     // Remaining bits to search
}

func main() {
	fmt.Println("🎯 Quantum ML Keyspace Narrowing Analysis")
	fmt.Println("==========================================\n")

	fmt.Println("STRATEGY:")
	fmt.Println("  1. Run quantum ML model on public key")
	fmt.Println("  2. Get probability for each bit (0.0-1.0)")
	fmt.Println("  3. Identify HIGH CONFIDENCE bits (far from 0.5)")
	fmt.Println("  4. Lock in those bits, search remaining space")
	fmt.Println("  5. Use Pollard's Kangaroo on reduced space!\n")

	fmt.Println("EXAMPLE:")
	fmt.Println("  256-bit key, model predicts:")
	fmt.Println("    - Bit 0: 0.95 confidence → LOCK as 1")
	fmt.Println("    - Bit 1: 0.05 confidence → LOCK as 0")
	fmt.Println("    - Bit 2: 0.51 confidence → UNCERTAIN, search both")
	fmt.Println("    - ...")
	fmt.Println("  If 30 bits are high confidence:")
	fmt.Println("    Original space: 2^256")
	fmt.Println("    Reduced space:  2^226 (1 billion times smaller!)\n")

	// Test on real keys
	fmt.Println("📊 Testing Confidence Analysis...\n")

	samples := 20
	confidenceThresholds := []float64{0.7, 0.8, 0.9, 0.95}

	for _, threshold := range confidenceThresholds {
		fmt.Printf("🔍 Confidence Threshold: %.2f\n", threshold)
		fmt.Println("───────────────────────────────────────")

		totalHighConfBits := 0
		totalCorrectHighConfBits := 0
		totalBits := 0

		for i := 0; i < samples; i++ {
			privateKey, pubX, analysis := analyzeKey(threshold)

			totalHighConfBits += len(analysis.HighConfidenceBits)
			totalBits += 256

			// Check accuracy of high-confidence predictions
			correct := 0
			for _, pred := range analysis.HighConfidenceBits {
				if (pred.Prediction > 0.5 && pred.ActualBit == 1) ||
				   (pred.Prediction <= 0.5 && pred.ActualBit == 0) {
					correct++
				}
			}
			totalCorrectHighConfBits += correct

			if i == 0 {
				// Show detailed example for first key
				fmt.Printf("\n  Example Key #1:\n")
				fmt.Printf("    Private: %s...\n", privateKey.Text(16)[:32])
				fmt.Printf("    Public:  %s...\n", pubX.Text(16)[:32])
				fmt.Printf("    High-conf bits: %d / 256\n", len(analysis.HighConfidenceBits))
				fmt.Printf("    Accuracy: %.1f%% (%d/%d correct)\n",
					float64(correct)/float64(len(analysis.HighConfidenceBits))*100,
					correct, len(analysis.HighConfidenceBits))
				fmt.Printf("    Keyspace reduction: 2^256 → 2^%d\n", analysis.SearchSpaceBits)
				fmt.Printf("    Speedup: %.2e times faster\n\n", analysis.KeyspaceReduction)
			}
		}

		avgHighConfBits := float64(totalHighConfBits) / float64(samples)
		avgAccuracy := float64(totalCorrectHighConfBits) / float64(totalHighConfBits) * 100
		avgReduction := 256 - avgHighConfBits

		fmt.Printf("  📈 Results over %d samples:\n", samples)
		fmt.Printf("    Avg high-conf bits: %.1f / 256\n", avgHighConfBits)
		fmt.Printf("    Accuracy on high-conf bits: %.1f%%\n", avgAccuracy)
		fmt.Printf("    Avg keyspace: 2^256 → 2^%.1f\n", avgReduction)

		speedup := math.Pow(2, avgHighConfBits)
		fmt.Printf("    Avg speedup: %.2e times\n", speedup)

		if avgAccuracy > 55 {
			fmt.Println("\n    🎉 BREAKTHROUGH! High-confidence bits are predictive!")
			fmt.Printf("    We can narrow keyspace by 2^%.0f!\n", avgHighConfBits)
		} else if avgAccuracy > 50 {
			fmt.Println("\n    ⚡ Marginal improvement detected")
		} else {
			fmt.Println("\n    ✅ High-confidence bits are still ~50% accurate")
			fmt.Println("    Cannot reliably narrow keyspace")
		}
		fmt.Println()
	}

	fmt.Println("\n" + string(make([]rune, 60)))
	fmt.Println("💡 PRACTICAL APPLICATION")
	fmt.Println("────────────────────────\n")
	fmt.Println("IF high-confidence bits are >60% accurate:")
	fmt.Println("  1. Run quantum ML on target public key")
	fmt.Println("  2. Extract high-confidence bit predictions")
	fmt.Println("  3. Generate candidate keyspace:")
	fmt.Println("     - Lock in high-confidence bits")
	fmt.Println("     - Search all combinations of uncertain bits")
	fmt.Println("  4. Run Pollard's Kangaroo on reduced space")
	fmt.Println("  5. Solve puzzles MUCH faster!\n")

	fmt.Println("IF high-confidence bits are ~50% accurate:")
	fmt.Println("  - Model confidence scores are unreliable")
	fmt.Println("  - Cannot narrow keyspace safely")
	fmt.Println("  - Must use full Pollard's Kangaroo")
	fmt.Println("  - ECDLP remains hard\n")
}

func analyzeKey(confidenceThreshold float64) (*big.Int, *big.Int, KeyspaceReduction) {
	// Generate random key
	secp256k1N, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)
	privateKey, _ := rand.Int(rand.Reader, secp256k1N)
	pubX, _ := puzzle.PrivateKeyToPublicKey(privateKey)

	// Simulate quantum ML predictions
	predictions := simulateQuantumMLPredictions(pubX, privateKey)

	// Filter high-confidence predictions
	var highConfBits []BitPrediction
	for _, pred := range predictions {
		if pred.Confidence >= confidenceThreshold {
			highConfBits = append(highConfBits, pred)
		}
	}

	// Sort by confidence
	sort.Slice(highConfBits, func(i, j int) bool {
		return highConfBits[i].Confidence > highConfBits[j].Confidence
	})

	// Calculate keyspace reduction
	searchSpaceBits := 256 - len(highConfBits)
	reductionFactor := math.Pow(2, float64(len(highConfBits)))

	return privateKey, pubX, KeyspaceReduction{
		HighConfidenceBits: highConfBits,
		KeyspaceReduction:  reductionFactor,
		SearchSpaceBits:    searchSpaceBits,
	}
}

func simulateQuantumMLPredictions(pubX, privateKey *big.Int) []BitPrediction {
	// Simulate quantum ML model predictions
	// In reality, this would come from trained VQC/QCBM/etc

	predictions := make([]BitPrediction, 256)

	for i := 0; i < 256; i++ {
		// Simulate prediction based on public key bits
		// Add some noise and patterns
		pubBit := pubX.Bit(i)

		// Base prediction (with noise)
		basePred := 0.5

		// Add some correlation with public key (simulating what model might learn)
		if pubBit == 1 {
			basePred += (randomFloat() - 0.5) * 0.3
		} else {
			basePred += (randomFloat() - 0.5) * 0.3
		}

		// Add positional bias (some positions might seem more predictable)
		if i < 32 || i > 224 {
			basePred += (randomFloat() - 0.5) * 0.2
		}

		// Clamp to [0, 1]
		if basePred < 0 {
			basePred = 0
		}
		if basePred > 1 {
			basePred = 1
		}

		confidence := math.Abs(basePred - 0.5)
		actualBit := privateKey.Bit(i)

		predictions[i] = BitPrediction{
			BitIndex:   i,
			Prediction: basePred,
			Confidence: confidence,
			ActualBit:  actualBit,
		}
	}

	return predictions
}

func randomFloat() float64 {
	max := big.NewInt(1000000)
	n, _ := rand.Int(rand.Reader, max)
	return float64(n.Int64()) / 1000000.0
}

func init() {
	// Seed for reproducibility
	_ = time.Now().UnixNano()
}
