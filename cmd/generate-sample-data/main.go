package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	"bitcoin-quantum-miner/pkg/bitcoin"
	"bitcoin-quantum-miner/pkg/matrix"
)

func main() {
	fmt.Println("🎲 Generating sample blockchain data...")

	// Generate 1000 blocks of sample data
	blocks := generateSampleBlocks(1000)

	fmt.Printf("✅ Generated %d sample blocks\n", len(blocks))

	// Convert to matrices
	fmt.Println("\n🔢 Converting to training matrices...")
	matrices := matrix.ConvertBlocksToMatrices(blocks)
	fmt.Printf("✅ Created %d training matrices\n", len(matrices))

	// Save to file
	os.MkdirAll("data/blockchain", 0755)
	err := matrix.SaveMatrices("data/blockchain/training_data.json", matrices)
	if err != nil {
		fmt.Printf("❌ Failed to save matrices: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ Sample blockchain data created successfully!")
	fmt.Println("📁 Saved to: data/blockchain/training_data.json")
	fmt.Println("\n🚀 You can now run: ./bin/miner train --epochs 50")
}

func generateSampleBlocks(count int) []bitcoin.BlockData {
	blocks := make([]bitcoin.BlockData, count)

	// Start with realistic parameters
	baseTime := time.Now().Unix() - int64(count*600) // ~10 min per block
	baseDifficulty := 50000000000000.0
	previousHash := generateHash("genesis")

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < count; i++ {
		// Simulate difficulty adjustments every 2016 blocks
		difficulty := baseDifficulty
		if i > 0 && i%2016 == 0 {
			// Adjust difficulty by ±5%
			adjustment := 0.95 + rand.Float64()*0.1
			baseDifficulty *= adjustment
			difficulty = baseDifficulty
		}

		// Generate block hash
		blockData := fmt.Sprintf("block-%d-%d", i, baseTime+int64(i*600))
		hash := generateHash(blockData)

		// Generate merkle root
		merkleData := fmt.Sprintf("merkle-%d", i)
		merkleRoot := generateHash(merkleData)

		blocks[i] = bitcoin.BlockData{
			Height:       int64(800000 + i), // Start from a realistic block height
			Hash:         hash,
			Time:         baseTime + int64(i*600), // ~10 minutes per block
			Difficulty:   difficulty,
			Nonce:        rand.Uint64(),
			TxCount:      1000 + rand.Intn(2000), // 1000-3000 transactions
			Size:         500000 + rand.Intn(500000), // 500KB-1MB
			Weight:       2000000 + rand.Intn(2000000), // 2-4 MW
			Version:      0x20000000,
			MerkleRoot:   merkleRoot,
			Bits:         fmt.Sprintf("%08x", 0x17034219+rand.Intn(1000)),
			PreviousHash: previousHash,
		}

		previousHash = hash
	}

	return blocks
}

func generateHash(data string) string {
	hash := sha256.Sum256([]byte(data))
	// Make it look like a Bitcoin hash (starts with zeros)
	hashBytes := hash[:]
	hashBytes[0] = 0x00
	hashBytes[1] = 0x00
	hashBytes[2] = 0x00
	return hex.EncodeToString(hashBytes)
}
