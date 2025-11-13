package matrix

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"

	"github.com/nsicorp/bitcoin-quantum-miner/pkg/bitcoin"
)

// TrainingMatrix represents a matrix for AI training
type TrainingMatrix struct {
	Input  [][]float64 `json:"input"`   // Input features
	Output []float64   `json:"output"`  // Target outputs
	Height int64       `json:"height"`  // Block height for reference
}

// ConvertBlocksToMatrices converts Bitcoin blocks to training matrices
func ConvertBlocksToMatrices(blocks []bitcoin.BlockData) []TrainingMatrix {
	matrices := make([]TrainingMatrix, 0, len(blocks))

	for i := 0; i < len(blocks)-1; i++ {
		current := blocks[i]
		next := blocks[i+1]

		// Convert current block to input features
		input := blockToFeatures(current)

		// Use next block for target outputs (what we're trying to predict)
		output := []float64{
			normalizeLogScale(next.Difficulty, 1e12, 1e14), // Predict next difficulty
			float64(next.Time-current.Time) / 600.0,        // Predict block time (normalized to 10 min)
			float64(next.TxCount) / 5000.0,                 // Predict transaction count
		}

		matrices = append(matrices, TrainingMatrix{
			Input:  [][]float64{input},
			Output: output,
			Height: current.Height,
		})
	}

	return matrices
}

// blockToFeatures converts a single block to feature vector
func blockToFeatures(block bitcoin.BlockData) []float64 {
	features := make([]float64, 0, 256)

	// 1. Basic block features (10 values)
	features = append(features,
		float64(block.Height)/1000000.0,                     // Normalized height
		float64(block.Time)/1e10,                            // Normalized timestamp
		normalizeLogScale(block.Difficulty, 1e12, 1e14),     // Log-scaled difficulty
		float64(block.Nonce)/1e10,                           // Normalized nonce
		float64(block.TxCount)/5000.0,                       // Normalized tx count
		float64(block.Size)/1e6,                             // Normalized block size
		float64(block.Weight)/4e6,                           // Normalized weight
		float64(block.Version)/100.0,                        // Version
		hashComplexity(block.Hash),                          // Hash complexity score
		hashComplexity(block.PreviousHash),                  // Previous hash complexity
	)

	// 2. Block hash as feature vector (128 values)
	// Convert hex hash to decimal values
	hashFeatures := hexHashToFeatures(block.Hash, 128)
	features = append(features, hashFeatures...)

	// 3. Merkle root as feature vector (64 values)
	merkleFeatures := hexHashToFeatures(block.MerkleRoot, 64)
	features = append(features, merkleFeatures...)

	// 4. Time-based features (20 values)
	hour := (block.Time / 3600) % 24
	dayOfWeek := (block.Time / 86400) % 7

	for i := 0; i < 24; i++ {
		if int64(i) == hour {
			features = append(features, 1.0) // One-hot encoding for hour
		} else {
			features = append(features, 0.0)
		}
	}

	// 5. Difficulty trend features (10 values)
	// These would ideally use historical context, but for now use current block
	difficultyBits := hexHashToFeatures(block.Bits, 8)
	features = append(features, difficultyBits...)
	features = append(features, float64(dayOfWeek)/7.0)
	features = append(features, math.Sin(float64(hour)*2*math.Pi/24))

	// Pad to exactly 256 features
	for len(features) < 256 {
		features = append(features, 0.0)
	}

	return features[:256]
}

// hexHashToFeatures converts a hex hash to normalized feature vector
func hexHashToFeatures(hexHash string, targetSize int) []float64 {
	features := make([]float64, targetSize)

	// Remove "0x" prefix if present
	if len(hexHash) >= 2 && hexHash[:2] == "0x" {
		hexHash = hexHash[2:]
	}

	// Decode hex to bytes
	hashBytes, err := hex.DecodeString(hexHash)
	if err != nil {
		// If decode fails, return zero vector
		return features
	}

	// Convert bytes to float64 features
	step := len(hashBytes) / targetSize
	if step < 1 {
		step = 1
	}

	for i := 0; i < targetSize && i*step < len(hashBytes); i++ {
		// Take every Nth byte and normalize to [0, 1]
		features[i] = float64(hashBytes[i*step]) / 255.0
	}

	return features
}

// hashComplexity calculates a complexity score for a hash (number of leading zeros)
func hashComplexity(hexHash string) float64 {
	leadingZeros := 0
	for _, char := range hexHash {
		if char == '0' {
			leadingZeros++
		} else {
			break
		}
	}
	return float64(leadingZeros) / 64.0 // Normalize to [0, 1]
}

// normalizeLogScale applies logarithmic normalization
func normalizeLogScale(value, min, max float64) float64 {
	if value <= 0 {
		return 0
	}
	logValue := math.Log10(value)
	logMin := math.Log10(min)
	logMax := math.Log10(max)

	normalized := (logValue - logMin) / (logMax - logMin)
	if normalized < 0 {
		return 0
	}
	if normalized > 1 {
		return 1
	}
	return normalized
}

// SaveMatrices saves training matrices to a JSON file
func SaveMatrices(filename string, matrices []TrainingMatrix) error {
	data, err := json.MarshalIndent(matrices, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal matrices: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// LoadMatrices loads training matrices from a JSON file
func LoadMatrices(filename string) ([]TrainingMatrix, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var matrices []TrainingMatrix
	err = json.Unmarshal(data, &matrices)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal matrices: %w", err)
	}

	return matrices, nil
}
