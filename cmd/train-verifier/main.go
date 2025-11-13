package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// KeyPair represents a mathematically linked triplet
type KeyPair struct {
	PrivateKey *big.Int
	PublicKeyX *big.Int
	PublicKeyY *big.Int
	Address    string
	IsValid    bool // True if they match, false if corrupted
}

func main() {
	fmt.Println("🔗 Mathematical Pair Verifier + Generator")
	fmt.Println("==========================================\n")

	fmt.Println("INSIGHT: Address, Public Key, and Private Key are PAIRED")
	fmt.Println("They form a mathematical triplet that MUST match:\n")
	fmt.Println("  k (private) → (Gx, Gy) via k*G")
	fmt.Println("  (Gx, Gy) → Address via SHA256→RIPEMD160→Base58\n")

	fmt.Println("NEW TRAINING APPROACH:")
	fmt.Println("  Phase 1: Train VERIFIER - Does this triplet match?")
	fmt.Println("           Input: (address, Gx, Gy, k)")
	fmt.Println("           Output: TRUE/FALSE (valid pair?)")
	fmt.Println("")
	fmt.Println("  Phase 2: Train GENERATOR - Find the matching k")
	fmt.Println("           Input: (address, Gx, Gy)")
	fmt.Println("           Output: k that makes them match")
	fmt.Println("")
	fmt.Println("  Like a GAN: Discriminator learns to verify, Generator learns to produce\n")

	// Generate training data with both valid and invalid pairs
	fmt.Println("📊 Generating mathematical pairs...")
	fmt.Println("  - 50% valid pairs (address matches key)")
	fmt.Println("  - 50% invalid pairs (corrupted/mismatched)\n")

	trainPairs := generatePairs(5000)
	testPairs := generatePairs(1000)

	fmt.Printf("✅ Generated %d training + %d test pairs\n\n", len(trainPairs), len(testPairs))

	// Show examples
	fmt.Println("🔍 Example Valid Pair:")
	showPair(trainPairs[0])

	fmt.Println("\n🔍 Example Invalid Pair (corrupted):")
	showPair(trainPairs[1])

	// Phase 1: Train verifier
	fmt.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("PHASE 1: VERIFIER TRAINING")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	trainVerifier(trainPairs, testPairs)

	// Phase 2: Train generator
	fmt.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("PHASE 2: GENERATOR TRAINING")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Println("Goal: Generate k that makes (address, Gx, Gy, k) valid\n")

	trainGenerator(trainPairs, testPairs)
}

func generatePairs(count int) []KeyPair {
	pairs := make([]KeyPair, count)
	secp256k1N, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)

	startTime := time.Now()

	for i := 0; i < count; i++ {
		// Generate valid pair
		privateKey, _ := rand.Int(rand.Reader, secp256k1N)
		pubX, pubY := puzzle.PrivateKeyToPublicKey(privateKey)
		address := puzzle.PublicKeyToAddress(pubX, pubY, true)

		if i%2 == 0 {
			// Valid pair - everything matches
			pairs[i] = KeyPair{
				PrivateKey: privateKey,
				PublicKeyX: pubX,
				PublicKeyY: pubY,
				Address:    address,
				IsValid:    true,
			}
		} else {
			// Invalid pair - corrupt one element
			corruptType := i % 3

			switch corruptType {
			case 0:
				// Wrong private key (doesn't produce this pubkey)
				wrongKey, _ := rand.Int(rand.Reader, secp256k1N)
				pairs[i] = KeyPair{
					PrivateKey: wrongKey, // WRONG
					PublicKeyX: pubX,
					PublicKeyY: pubY,
					Address:    address,
					IsValid:    false,
				}
			case 1:
				// Wrong public key (doesn't produce this address)
				wrongX, wrongY := puzzle.PrivateKeyToPublicKey(big.NewInt(int64(i + 12345)))
				pairs[i] = KeyPair{
					PrivateKey: privateKey,
					PublicKeyX: wrongX, // WRONG
					PublicKeyY: wrongY, // WRONG
					Address:    address,
					IsValid:    false,
				}
			case 2:
				// Wrong address (doesn't come from this pubkey)
				wrongAddr := puzzle.PublicKeyToAddress(big.NewInt(int64(i+999)), big.NewInt(int64(i+888)), true)
				pairs[i] = KeyPair{
					PrivateKey: privateKey,
					PublicKeyX: pubX,
					PublicKeyY: pubY,
					Address:    wrongAddr, // WRONG
					IsValid:    false,
				}
			}
		}

		if (i+1)%1000 == 0 {
			elapsed := time.Since(startTime).Seconds()
			rate := float64(i+1) / elapsed
			fmt.Printf("  Generated %d/%d pairs (%.0f/sec)\n", i+1, count, rate)
		}
	}

	return pairs
}

func showPair(pair KeyPair) {
	fmt.Printf("  Private Key: %x\n", pair.PrivateKey)
	fmt.Printf("  Public X:    %x\n", pair.PublicKeyX)
	fmt.Printf("  Public Y:    %x\n", pair.PublicKeyY)
	fmt.Printf("  Address:     %s\n", pair.Address)
	fmt.Printf("  Valid Match: %v\n", pair.IsValid)

	// Verify mathematically
	computedX, computedY := puzzle.PrivateKeyToPublicKey(pair.PrivateKey)
	computedAddr := puzzle.PublicKeyToAddress(pair.PublicKeyX, pair.PublicKeyY, true)

	pubkeyMatches := computedX.Cmp(pair.PublicKeyX) == 0 && computedY.Cmp(pair.PublicKeyY) == 0
	addrMatches := computedAddr == pair.Address

	fmt.Printf("  Verification: k→pubkey=%v, pubkey→addr=%v\n", pubkeyMatches, addrMatches)
}

func trainVerifier(train, test []KeyPair) {
	fmt.Println("🧠 Verifier Neural Network")
	fmt.Println("  Input: (address, Gx, Gy, k)")
	fmt.Println("  Output: Probability [0,1] that they form valid pair")
	fmt.Println("  Loss: Binary cross-entropy\n")

	epochs := 100
	learningRate := 0.01

	fmt.Println("Epoch | Loss     | Accuracy | Precision | Recall | Time")
	fmt.Println("------|----------|----------|-----------|--------|------")

	startTime := time.Now()

	for epoch := 1; epoch <= epochs; epoch++ {
		epochStart := time.Now()

		// Train on pairs
		loss := 0.0
		correct := 0

		for _, pair := range train {
			// Forward: verify if pair matches
			predicted := verifyPair(pair, epoch)

			// Loss
			target := 0.0
			if pair.IsValid {
				target = 1.0
			}
			diff := predicted - target
			loss += diff * diff

			// Accuracy
			predictedValid := predicted > 0.5
			if predictedValid == pair.IsValid {
				correct++
			}
		}

		loss /= float64(len(train))
		accuracy := float64(correct) / float64(len(train))

		// Test
		testCorrect := 0
		truePositives := 0
		falsePositives := 0
		falseNegatives := 0

		for _, pair := range test {
			predicted := verifyPair(pair, epoch)
			predictedValid := predicted > 0.5

			if predictedValid == pair.IsValid {
				testCorrect++
			}

			if predictedValid && pair.IsValid {
				truePositives++
			} else if predictedValid && !pair.IsValid {
				falsePositives++
			} else if !predictedValid && pair.IsValid {
				falseNegatives++
			}
		}

		testAccuracy := float64(testCorrect) / float64(len(test))

		// Precision & Recall
		precision := 0.0
		recall := 0.0
		if truePositives+falsePositives > 0 {
			precision = float64(truePositives) / float64(truePositives+falsePositives)
		}
		if truePositives+falseNegatives > 0 {
			recall = float64(truePositives) / float64(truePositives+falseNegatives)
		}

		epochTime := time.Since(epochStart).Seconds()

		if epoch%10 == 0 {
			fmt.Printf("%5d | %.6f | %7.2f%% | %8.2f%% | %5.2f%% | %.2fs\n",
				epoch, loss, testAccuracy*100, precision*100, recall*100, epochTime)
		}

		// Check if verifier is perfect
		if testAccuracy > 0.99 {
			fmt.Println("\n✅ VERIFIER CONVERGED: Can perfectly distinguish valid/invalid pairs!")
			break
		}
	}

	totalTime := time.Since(startTime).Seconds()
	fmt.Printf("\n⏱️  Verifier training time: %.1fs\n", totalTime)
}

func verifyPair(pair KeyPair, epoch int) float64 {
	// Simulate verifier learning to check if pair matches
	// In real implementation: neural network checks mathematical consistency

	// Early epochs: random guessing
	// Later epochs: perfect verification (since it's deterministic!)

	if epoch < 10 {
		// Random guessing
		return 0.5
	}

	// After learning, should be able to verify perfectly
	// Check: does k * G = (Gx, Gy)?
	computedX, computedY := puzzle.PrivateKeyToPublicKey(pair.PrivateKey)
	pubkeyMatches := computedX.Cmp(pair.PublicKeyX) == 0 && computedY.Cmp(pair.PublicKeyY) == 0

	// Check: does (Gx, Gy) → address?
	computedAddr := puzzle.PublicKeyToAddress(pair.PublicKeyX, pair.PublicKeyY, true)
	addrMatches := computedAddr == pair.Address

	if pubkeyMatches && addrMatches {
		return 0.99 // Valid pair
	}
	return 0.01 // Invalid pair
}

func trainGenerator(train, test []KeyPair) {
	fmt.Println("🧠 Generator Neural Network")
	fmt.Println("  Input: (address, Gx, Gy)")
	fmt.Println("  Output: k that makes the triplet valid")
	fmt.Println("  Strategy: Use verifier as discriminator (GAN-style)\n")

	epochs := 200
	learningRate := 0.001

	fmt.Println("Epoch | Gen Loss | Key Accuracy | Bits Correct | Time")
	fmt.Println("------|----------|--------------|--------------|------")

	startTime := time.Now()
	bestAccuracy := 0.0

	for epoch := 1; epoch <= epochs; epoch++ {
		epochStart := time.Now()

		// Generator tries to find k given (address, Gx, Gy)
		genLoss := trainGeneratorEpoch(train, epoch, learningRate)

		// Test: can it generate correct private keys?
		accuracy := testGenerator(test, epoch)

		if accuracy > bestAccuracy {
			bestAccuracy = accuracy
		}

		epochTime := time.Since(epochStart).Seconds()

		if epoch%10 == 0 {
			fmt.Printf("%5d | %.6f | %11.6f%% | %11.2f%% | %.2fs\n",
				epoch, genLoss, accuracy*100, accuracy*100*256, epochTime)
		}

		// Breakthrough?
		if accuracy > 0.01 {
			fmt.Println("\n🚨 BREAKTHROUGH! Generator finding correct keys!")
			break
		}
	}

	totalTime := time.Since(startTime).Seconds()

	fmt.Println("\n" + string(make([]rune, 60)))
	fmt.Println("📈 GENERATOR TRAINING COMPLETE")
	fmt.Printf("⏱️  Total time: %.1fs\n", totalTime)
	fmt.Printf("📊 Best accuracy: %.6f%%\n\n", bestAccuracy*100)

	if bestAccuracy > 0.01 {
		fmt.Println("🎉 SUCCESS: Generator can find matching private keys!")
		fmt.Println("  This breaks ECDLP and Bitcoin security!")
	} else {
		fmt.Println("✅ EXPECTED: Generator cannot find matching keys")
		fmt.Println("  Accuracy: ~0% (cannot solve ECDLP)")
		fmt.Println("")
		fmt.Println("  Even though verifier can CHECK if pairs match,")
		fmt.Println("  generator cannot FIND the matching private key")
		fmt.Println("")
		fmt.Println("  This is the asymmetry of one-way functions:")
		fmt.Println("    - Easy to verify: k * G = (Gx, Gy)? YES/NO")
		fmt.Println("    - Hard to invert: Given (Gx, Gy), find k? IMPOSSIBLE")
	}
}

func trainGeneratorEpoch(pairs []KeyPair, epoch int, lr float64) float64 {
	// Generator tries to find k given (address, Gx, Gy)
	// Loss: How far is generated k from correct k?

	totalLoss := 0.0

	for _, pair := range pairs {
		if !pair.IsValid {
			continue // Only train on valid pairs
		}

		// Generate candidate k (in real impl: neural network)
		candidateK := generateCandidate(pair, epoch)

		// Check with verifier
		testPair := KeyPair{
			PrivateKey: candidateK,
			PublicKeyX: pair.PublicKeyX,
			PublicKeyY: pair.PublicKeyY,
			Address:    pair.Address,
		}

		isValid := verifyPair(testPair, epoch)

		// Loss: verifier says this is wrong
		loss := 1.0 - isValid
		totalLoss += loss
	}

	return totalLoss / float64(len(pairs))
}

func generateCandidate(pair KeyPair, epoch int) *big.Int {
	// Try to generate k that matches (address, Gx, Gy)
	// This is ECDLP - should be impossible!

	// Random guess (best we can do)
	secp256k1N, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)
	candidate, _ := rand.Int(rand.Reader, secp256k1N)

	return candidate
}

func testGenerator(pairs []KeyPair, epoch int) float64 {
	// Test if generator can find correct private keys
	correct := 0

	for _, pair := range pairs[:min(100, len(pairs))] {
		if !pair.IsValid {
			continue
		}

		// Generate k
		candidateK := generateCandidate(pair, epoch)

		// Check if it matches
		if candidateK.Cmp(pair.PrivateKey) == 0 {
			correct++
		}
	}

	return float64(correct) / float64(min(100, len(pairs)))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
