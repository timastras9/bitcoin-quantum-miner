package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/nsicorp/bitcoin-quantum-miner/pkg/bitcoin"
	"github.com/nsicorp/bitcoin-quantum-miner/pkg/matrix"
	"github.com/nsicorp/bitcoin-quantum-miner/pkg/quantum"
)

func main() {
	// Command-line flags
	fetchCmd := flag.NewFlagSet("fetch", flag.ExitOnError)
	fetchBlocks := fetchCmd.Int("blocks", 1000, "Number of blocks to fetch")

	trainCmd := flag.NewFlagSet("train", flag.ExitOnError)
	trainEpochs := trainCmd.Int("epochs", 100, "Number of training epochs")

	optimizeCmd := flag.NewFlagSet("optimize", flag.ExitOnError)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "fetch":
		fetchCmd.Parse(os.Args[2:])
		fetchBlockchainData(*fetchBlocks)

	case "train":
		trainCmd.Parse(os.Args[2:])
		trainModel(*trainEpochs)

	case "optimize":
		optimizeCmd.Parse(os.Args[2:])
		runOptimization()

	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Bitcoin Quantum AI Miner")
	fmt.Println("\nUsage:")
	fmt.Println("  fetch     Fetch blockchain data from bitcoind")
	fmt.Println("  train     Train AI model on blockchain data")
	fmt.Println("  optimize  Run mining optimization")
	fmt.Println("\nExamples:")
	fmt.Println("  go run main.go fetch --blocks 1000")
	fmt.Println("  go run main.go train --epochs 100")
	fmt.Println("  go run main.go optimize")
}

func fetchBlockchainData(numBlocks int) {
	fmt.Printf("\n🔗 Fetching %d blocks from Bitcoin node...\n", numBlocks)

	// Initialize Bitcoin RPC client
	client, err := bitcoin.NewRPCClient("localhost:8332", "bitcoin", "password")
	if err != nil {
		log.Fatalf("Failed to connect to bitcoind: %v", err)
	}
	defer client.Close()

	// Get current blockchain height
	height, err := client.GetBlockCount()
	if err != nil {
		log.Fatalf("Failed to get block count: %v", err)
	}
	fmt.Printf("Current blockchain height: %d\n", height)

	// Fetch blocks
	fmt.Println("\nFetching block data...")
	blocks := make([]bitcoin.BlockData, 0, numBlocks)

	startHeight := height - int64(numBlocks)
	if startHeight < 0 {
		startHeight = 0
	}

	for i := startHeight; i <= height; i++ {
		if (i-startHeight)%100 == 0 {
			fmt.Printf("Progress: %d/%d blocks\n", i-startHeight, numBlocks)
		}

		blockData, err := client.GetBlockData(i)
		if err != nil {
			log.Printf("Warning: Failed to get block %d: %v", i, err)
			continue
		}

		blocks = append(blocks, blockData)
	}

	fmt.Printf("\n✅ Fetched %d blocks successfully\n", len(blocks))

	// Convert to matrices
	fmt.Println("\n🔢 Converting to training matrices...")
	matrices := matrix.ConvertBlocksToMatrices(blocks)
	fmt.Printf("✅ Created %d training matrices\n", len(matrices))

	// Save to file
	err = matrix.SaveMatrices("data/blockchain/training_data.json", matrices)
	if err != nil {
		log.Fatalf("Failed to save matrices: %v", err)
	}

	fmt.Println("\n✅ Blockchain data fetched and saved!")
}

func trainModel(epochs int) {
	fmt.Printf("\n🧠 Training Quantum LSTM AI Model (%d epochs)...\n", epochs)

	// Load pre-trained model
	model, err := quantum.LoadModel("models/hybrid_chat_model.json")
	if err != nil {
		log.Fatalf("Failed to load model: %v", err)
	}
	fmt.Println("✅ Loaded pre-trained quantum model")

	// Load training data
	matrices, err := matrix.LoadMatrices("data/blockchain/training_data.json")
	if err != nil {
		log.Fatalf("Failed to load training data: %v", err)
	}
	fmt.Printf("✅ Loaded %d training samples\n", len(matrices))

	// Train model
	fmt.Println("\nTraining...")
	for epoch := 1; epoch <= epochs; epoch++ {
		loss := model.Train(matrices)
		if epoch%10 == 0 {
			fmt.Printf("Epoch %d/%d - Loss: %.6f\n", epoch, epochs, loss)
		}
	}

	// Save trained model
	err = model.Save("models/bitcoin_miner_trained.json")
	if err != nil {
		log.Fatalf("Failed to save trained model: %v", err)
	}

	fmt.Println("\n✅ Model training complete!")
}

func runOptimization() {
	fmt.Println("\n⚡ Bitcoin Mining Optimization AI\n")

	// Load trained model
	model, err := quantum.LoadModel("models/bitcoin_miner_trained.json")
	if err != nil {
		// Fall back to pre-trained model
		model, err = quantum.LoadModel("models/hybrid_chat_model.json")
		if err != nil {
			log.Fatalf("Failed to load model: %v", err)
		}
		fmt.Println("⚠️  Using pre-trained model (train first for better results)")
	} else {
		fmt.Println("✅ Loaded Bitcoin-specific trained model")
	}

	// Connect to Bitcoin node
	client, err := bitcoin.NewRPCClient("localhost:8332", "bitcoin", "password")
	if err != nil {
		log.Fatalf("Failed to connect to bitcoind: %v", err)
	}
	defer client.Close()

	// Get current network state
	height, err := client.GetBlockCount()
	if err != nil {
		log.Fatalf("Failed to get block count: %v", err)
	}

	fmt.Println("=== Current Network State ===")
	fmt.Printf("Block Height: %d\n", height)

	// Get recent blocks for analysis
	recentBlocks := make([]bitcoin.BlockData, 0, 100)
	for i := height - 100; i <= height; i++ {
		blockData, err := client.GetBlockData(i)
		if err != nil {
			continue
		}
		recentBlocks = append(recentBlocks, blockData)
	}

	// Convert to matrix
	currentState := matrix.ConvertBlocksToMatrices(recentBlocks)

	// Run AI predictions
	fmt.Println("\n=== AI Predictions ===")
	prediction := model.Predict(currentState[len(currentState)-1])

	fmt.Printf("Next Block Difficulty: %.2f\n", prediction.Difficulty)
	fmt.Printf("Estimated Hashrate: %.2f EH/s\n", prediction.Hashrate/1e18)
	fmt.Printf("Mining Profitability Score: %.2f%%\n", prediction.Profitability*100)

	// Mining recommendations
	fmt.Println("\n=== Mining Recommendations ===")
	if prediction.Profitability > 0.7 {
		fmt.Println("🟢 OPTIMAL MINING WINDOW")
		fmt.Println("   Recommendation: Mine now - high profitability predicted")
	} else if prediction.Profitability > 0.4 {
		fmt.Println("🟡 MODERATE CONDITIONS")
		fmt.Println("   Recommendation: Standard mining operations")
	} else {
		fmt.Println("🔴 SUBOPTIMAL CONDITIONS")
		fmt.Println("   Recommendation: Consider waiting - difficulty may adjust soon")
	}

	fmt.Println("\n✅ Optimization complete")
}
