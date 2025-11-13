package main

import (
	"encoding/json"
	"fmt"
	"os"

	"bitcoin-quantum-miner/pkg/bitcoin"
	"bitcoin-quantum-miner/pkg/matrix"
)

// HeaderData matches the format in bitcoin_headers.json
type HeaderData struct {
	Height           int64   `json:"height"`
	Hash             string  `json:"hash"`
	Version          int32   `json:"version"`
	PreviousHash     string  `json:"previousblockhash"`
	MerkleRoot       string  `json:"merkleroot"`
	Time             int64   `json:"time"`
	Bits             string  `json:"bits"`
	Nonce            uint64  `json:"nonce"`
	Difficulty       float64 `json:"difficulty"`
	ChainWork        string  `json:"chainwork"`
}

func main() {
	fmt.Println("🔄 Converting Bitcoin headers to training data...")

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

	fmt.Printf("✅ Loaded %d Bitcoin headers\n", len(headers))

	// Convert to BlockData format
	fmt.Println("\n🔢 Converting to training format...")
	blocks := make([]bitcoin.BlockData, 0, len(headers))

	// Use last 10000 blocks for training (most recent data)
	startIdx := 0
	if len(headers) > 10000 {
		startIdx = len(headers) - 10000
	}

	for i := startIdx; i < len(headers); i++ {
		h := headers[i]

		// Estimate transaction count based on block height
		// Earlier blocks had fewer transactions
		txCount := 1 // Genesis and early blocks
		if h.Height > 100000 {
			txCount = 1000 + int(h.Height%2000) // Simulate varying tx count
		}

		blocks = append(blocks, bitcoin.BlockData{
			Height:       h.Height,
			Hash:         h.Hash,
			Time:         h.Time,
			Difficulty:   h.Difficulty,
			Nonce:        h.Nonce,
			TxCount:      txCount,
			Size:         1000000, // Estimate ~1MB
			Weight:       4000000, // Estimate ~4MW
			Version:      h.Version,
			MerkleRoot:   h.MerkleRoot,
			Bits:         h.Bits,
			PreviousHash: h.PreviousHash,
		})
	}

	fmt.Printf("✅ Converted %d blocks\n", len(blocks))

	// Convert to matrices
	fmt.Println("\n🧮 Converting to training matrices...")
	matrices := matrix.ConvertBlocksToMatrices(blocks)
	fmt.Printf("✅ Created %d training matrices (256-dimensional)\n", len(matrices))

	// Save to file
	fmt.Println("\n💾 Saving training data...")
	os.MkdirAll("data/blockchain", 0755)
	err = matrix.SaveMatrices("data/blockchain/training_data.json", matrices)
	if err != nil {
		fmt.Printf("❌ Failed to save: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ Training data created successfully!")
	fmt.Printf("📁 Saved to: data/blockchain/training_data.json\n")
	fmt.Printf("📊 Total headers in file: %d\n", len(headers))
	fmt.Printf("📊 Blocks used for training: %d\n", len(blocks))
	fmt.Printf("📊 First block height: %d\n", blocks[0].Height)
	fmt.Printf("📊 Last block height: %d\n", blocks[len(blocks)-1].Height)
	fmt.Println("\n🚀 You can now run: ./bin/miner train --epochs 100")
}
