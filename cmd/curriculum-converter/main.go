package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"

	"bitcoin-quantum-miner/pkg/bitcoin"
	"bitcoin-quantum-miner/pkg/matrix"
)

// HeaderData matches the format in bitcoin_headers.json
type HeaderData struct {
	Height       int64   `json:"height"`
	Hash         string  `json:"hash"`
	Version      int32   `json:"version"`
	PreviousHash string  `json:"previousblockhash"`
	MerkleRoot   string  `json:"merkleroot"`
	Time         int64   `json:"time"`
	Bits         string  `json:"bits"`
	Nonce        uint64  `json:"nonce"`
	Difficulty   float64 `json:"difficulty"`
	ChainWork    string  `json:"chainwork"`
}

type DifficultyStage struct {
	Name       string
	MinDiff    float64
	MaxDiff    float64
	Blocks     []bitcoin.BlockData
	Matrices   []matrix.TrainingMatrix
}

func main() {
	fmt.Println("🎓 Curriculum Learning: Converting Bitcoin Headers by Difficulty")
	fmt.Println("================================================================\n")

	// Read headers file
	headersFile := "/Users/tim/bitcoin-headers-export/bitcoin_headers.json"
	fmt.Printf("📖 Reading %s...\n", headersFile)

	data, err := os.ReadFile(headersFile)
	if err != nil {
		fmt.Printf("❌ Error reading file: %v\n", err)
		os.Exit(1)
	}

	var headers []HeaderData
	err = json.Unmarshal(data, &headers)
	if err != nil {
		fmt.Printf("❌ Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Loaded %d Bitcoin headers\n\n", len(headers))

	// Use more samples - last 50,000 blocks for better training
	sampleSize := 50000
	if len(headers) < sampleSize {
		sampleSize = len(headers)
	}
	startIdx := len(headers) - sampleSize
	selectedHeaders := headers[startIdx:]

	fmt.Printf("📊 Using %d blocks (heights %d to %d)\n\n",
		len(selectedHeaders),
		selectedHeaders[0].Height,
		selectedHeaders[len(selectedHeaders)-1].Height)

	// Convert to BlockData
	blocks := convertToBlocks(selectedHeaders)

	// Analyze difficulty distribution
	fmt.Println("🔍 Analyzing difficulty distribution...")
	minDiff, maxDiff := analyzeDifficulty(blocks)
	fmt.Printf("   Difficulty range: %.2e to %.2e\n", minDiff, maxDiff)
	fmt.Printf("   Difficulty ratio: %.2fx\n\n", maxDiff/minDiff)

	// Create curriculum stages
	stages := createCurriculumStages(blocks, minDiff, maxDiff)

	// Save each stage
	os.MkdirAll("data/curriculum", 0755)

	fmt.Println("💾 Saving curriculum stages...\n")
	for _, stage := range stages {
		filename := fmt.Sprintf("data/curriculum/%s.json", stage.Name)
		err := matrix.SaveMatrices(filename, stage.Matrices)
		if err != nil {
			fmt.Printf("❌ Failed to save %s: %v\n", stage.Name, err)
			continue
		}
		fmt.Printf("   ✅ %s: %d blocks (diff: %.2e to %.2e)\n",
			stage.Name,
			len(stage.Matrices),
			stage.MinDiff,
			stage.MaxDiff)
	}

	// Also save combined dataset
	allMatrices := matrix.ConvertBlocksToMatrices(blocks)
	err = matrix.SaveMatrices("data/blockchain/training_data_50k.json", allMatrices)
	if err != nil {
		fmt.Printf("❌ Failed to save combined: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ Curriculum learning data created!\n")
	fmt.Printf("📁 Stages saved to: data/curriculum/\n")
	fmt.Printf("📁 Combined saved to: data/blockchain/training_data_50k.json\n")
	fmt.Printf("📊 Total training samples: %d\n", len(allMatrices))
	fmt.Println("\n🎓 Training Strategy:")
	fmt.Println("   1. Stage 1 (Easy): Learn basic patterns at low difficulty")
	fmt.Println("   2. Stage 2: Understand medium difficulty transitions")
	fmt.Println("   3. Stage 3: Handle high difficulty adjustments")
	fmt.Println("   4. Stage 4 (Hard): Master extreme difficulty changes")
	fmt.Println("\n🚀 Train with: go run cmd/miner/main.go train-curriculum --epochs 50")
}

func convertToBlocks(headers []HeaderData) []bitcoin.BlockData {
	blocks := make([]bitcoin.BlockData, 0, len(headers))

	for _, h := range headers {
		// Estimate transaction count based on block height
		txCount := 1
		if h.Height > 100000 {
			txCount = 1000 + int(h.Height%2000)
		}

		blocks = append(blocks, bitcoin.BlockData{
			Height:       h.Height,
			Hash:         h.Hash,
			Time:         h.Time,
			Difficulty:   h.Difficulty,
			Nonce:        h.Nonce,
			TxCount:      txCount,
			Size:         1000000,
			Weight:       4000000,
			Version:      h.Version,
			MerkleRoot:   h.MerkleRoot,
			Bits:         h.Bits,
			PreviousHash: h.PreviousHash,
		})
	}

	return blocks
}

func analyzeDifficulty(blocks []bitcoin.BlockData) (float64, float64) {
	if len(blocks) == 0 {
		return 0, 0
	}

	minDiff := blocks[0].Difficulty
	maxDiff := blocks[0].Difficulty

	for _, block := range blocks {
		if block.Difficulty < minDiff {
			minDiff = block.Difficulty
		}
		if block.Difficulty > maxDiff {
			maxDiff = block.Difficulty
		}
	}

	return minDiff, maxDiff
}

func createCurriculumStages(blocks []bitcoin.BlockData, minDiff, maxDiff float64) []DifficultyStage {
	// Use log scale for difficulty since it grows exponentially
	logMin := math.Log10(minDiff)
	logMax := math.Log10(maxDiff)
	logRange := logMax - logMin

	// Create 4 stages of increasing difficulty
	stages := []DifficultyStage{
		{
			Name:    "stage1_easy",
			MinDiff: minDiff,
			MaxDiff: math.Pow(10, logMin+logRange*0.25),
		},
		{
			Name:    "stage2_medium",
			MinDiff: math.Pow(10, logMin+logRange*0.25),
			MaxDiff: math.Pow(10, logMin+logRange*0.50),
		},
		{
			Name:    "stage3_hard",
			MinDiff: math.Pow(10, logMin+logRange*0.50),
			MaxDiff: math.Pow(10, logMin+logRange*0.75),
		},
		{
			Name:    "stage4_expert",
			MinDiff: math.Pow(10, logMin+logRange*0.75),
			MaxDiff: maxDiff,
		},
	}

	// Assign blocks to stages
	for i := range blocks {
		diff := blocks[i].Difficulty
		for j := range stages {
			if diff >= stages[j].MinDiff && diff <= stages[j].MaxDiff {
				stages[j].Blocks = append(stages[j].Blocks, blocks[i])
				break
			}
		}
	}

	// Sort blocks within each stage by height
	for i := range stages {
		sort.Slice(stages[i].Blocks, func(a, b int) bool {
			return stages[i].Blocks[a].Height < stages[i].Blocks[b].Height
		})
		// Convert to matrices
		stages[i].Matrices = matrix.ConvertBlocksToMatrices(stages[i].Blocks)
	}

	return stages
}
