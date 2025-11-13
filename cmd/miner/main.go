package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"bitcoin-quantum-miner/pkg/bitcoin"
	"bitcoin-quantum-miner/pkg/matrix"
	"bitcoin-quantum-miner/pkg/quantum"
)

func main() {
	// Command-line flags
	fetchCmd := flag.NewFlagSet("fetch", flag.ExitOnError)
	fetchBlocks := fetchCmd.Int("blocks", 1000, "Number of blocks to fetch")

	trainCmd := flag.NewFlagSet("train", flag.ExitOnError)
	trainEpochs := trainCmd.Int("epochs", 100, "Number of training epochs")

	trainGNNCmd := flag.NewFlagSet("train-gnn", flag.ExitOnError)
	trainGNNEpochs := trainGNNCmd.Int("epochs", 100, "Number of training epochs")

	trainCurriculumCmd := flag.NewFlagSet("train-curriculum", flag.ExitOnError)
	trainCurriculumEpochs := trainCurriculumCmd.Int("epochs", 50, "Number of epochs per stage")

	optimizeCmd := flag.NewFlagSet("optimize", flag.ExitOnError)

	optimizeGNNCmd := flag.NewFlagSet("optimize-gnn", flag.ExitOnError)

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

	case "train-gnn":
		trainGNNCmd.Parse(os.Args[2:])
		trainGNN(*trainGNNEpochs)

	case "train-curriculum":
		trainCurriculumCmd.Parse(os.Args[2:])
		trainCurriculum(*trainCurriculumEpochs)

	case "optimize":
		optimizeCmd.Parse(os.Args[2:])
		runOptimization()

	case "optimize-gnn":
		optimizeGNNCmd.Parse(os.Args[2:])
		runGNNOptimization()

	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Bitcoin Quantum AI Miner")
	fmt.Println("\nUsage:")
	fmt.Println("  fetch             Fetch blockchain data from bitcoind")
	fmt.Println("  train             Train LSTM model on blockchain data")
	fmt.Println("  train-gnn         Train Graph Neural Network on blockchain data")
	fmt.Println("  train-curriculum  Train GNN with curriculum learning (by difficulty)")
	fmt.Println("  optimize          Run mining optimization (LSTM)")
	fmt.Println("  optimize-gnn      Run mining optimization (GNN)")
	fmt.Println("\nExamples:")
	fmt.Println("  go run main.go fetch --blocks 1000")
	fmt.Println("  go run main.go train --epochs 100")
	fmt.Println("  go run main.go train-gnn --epochs 100")
	fmt.Println("  go run main.go train-curriculum --epochs 50")
	fmt.Println("  go run main.go optimize")
	fmt.Println("  go run main.go optimize-gnn")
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

	// Load model (try trained first, then initial)
	model, err := quantum.LoadModel("models/bitcoin_miner_trained.json")
	if err != nil {
		// Fall back to initial model
		model, err = quantum.LoadModel("models/bitcoin_miner_initial.json")
		if err != nil {
			log.Fatalf("Failed to load model: %v", err)
		}
		fmt.Println("✅ Loaded initial Bitcoin mining model")
	} else {
		fmt.Println("✅ Loaded previously trained model")
	}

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
		// Print every epoch for better monitoring
		fmt.Printf("Epoch %d/%d - Loss: %.6f\n", epoch, epochs, loss)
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

func trainGNN(epochs int) {
	fmt.Printf("\n🧠 Training Graph Neural Network (%d epochs)...\n", epochs)

	// Load GNN model (try trained first, then initial)
	gnn, err := quantum.LoadGNN("models/bitcoin_gnn_trained.json")
	if err != nil {
		// Fall back to initial model
		gnn, err = quantum.LoadGNN("models/bitcoin_gnn_initial.json")
		if err != nil {
			log.Fatalf("Failed to load GNN: %v", err)
		}
		fmt.Println("✅ Loaded initial Bitcoin GNN model")
	} else {
		fmt.Println("✅ Loaded previously trained GNN model")
	}

	// Load training data
	matrices, err := matrix.LoadMatrices("data/blockchain/training_data.json")
	if err != nil {
		log.Fatalf("Failed to load training data: %v", err)
	}
	fmt.Printf("✅ Loaded %d training samples\n", len(matrices))

	// Training with comprehensive metrics
	fmt.Println("\n=== Training Metrics ===")
	fmt.Println("Epoch | Total Loss | Difficulty Loss | Time Loss | LR       | Samples/s | Graph Size")
	fmt.Println("------|------------|-----------------|-----------|----------|-----------|------------")

	movingAvgLoss := 0.0
	alpha := 0.1 // Exponential moving average smoothing factor

	for epoch := 1; epoch <= epochs; epoch++ {
		metrics := gnn.Train(matrices)
		metrics.Epoch = epoch

		// Update moving average
		if epoch == 1 {
			movingAvgLoss = metrics.TotalLoss
		} else {
			movingAvgLoss = alpha*metrics.TotalLoss + (1-alpha)*movingAvgLoss
		}
		metrics.MovingAvgLoss = movingAvgLoss

		// Print detailed metrics
		fmt.Printf("%5d | %10.6f | %15.6f | %9.6f | %.6f | %9.1f | %10d\n",
			metrics.Epoch,
			metrics.TotalLoss,
			metrics.DifficultyLoss,
			metrics.TimeLoss,
			metrics.LearningRate,
			metrics.SamplesPerSecond,
			metrics.GraphSize,
		)

		// Apply learning rate decay every 10 epochs
		if epoch%10 == 0 {
			gnn.ApplyLRDecay()
		}
	}

	// Save trained model
	err = gnn.Save("models/bitcoin_gnn_trained.json")
	if err != nil {
		log.Fatalf("Failed to save trained GNN: %v", err)
	}

	fmt.Println("\n✅ GNN training complete!")
	fmt.Printf("📉 Final Loss: %.6f (Moving Avg: %.6f)\n", movingAvgLoss, movingAvgLoss)
}

func runGNNOptimization() {
	fmt.Println("\n⚡ Bitcoin Mining Optimization with GNN\n")

	// Load trained GNN
	gnn, err := quantum.LoadGNN("models/bitcoin_gnn_trained.json")
	if err != nil {
		// Fall back to initial model
		gnn, err = quantum.LoadGNN("models/bitcoin_gnn_initial.json")
		if err != nil {
			log.Fatalf("Failed to load GNN: %v", err)
		}
		fmt.Println("⚠️  Using initial GNN model (train first for better results)")
	} else {
		fmt.Println("✅ Loaded trained GNN model")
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

	// Get recent blocks for graph analysis
	recentBlocks := make([]bitcoin.BlockData, 0, 100)
	for i := height - 100; i <= height; i++ {
		blockData, err := client.GetBlockData(i)
		if err != nil {
			continue
		}
		recentBlocks = append(recentBlocks, blockData)
	}

	// Convert to matrices for GNN
	currentState := matrix.ConvertBlocksToMatrices(recentBlocks)

	// Run GNN predictions
	fmt.Println("\n=== GNN Predictions ===")
	prediction := gnn.Predict(currentState)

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

	fmt.Println("\n✅ GNN optimization complete")
}

func trainCurriculum(epochsPerStage int) {
	fmt.Println("\n🎓 Curriculum Learning: Training GNN by Difficulty Stages\n")

	// Load or create initial GNN
	gnn, err := quantum.LoadGNN("models/bitcoin_gnn_trained.json")
	if err != nil {
		gnn, err = quantum.LoadGNN("models/bitcoin_gnn_initial.json")
		if err != nil {
			log.Fatalf("Failed to load GNN: %v", err)
		}
		fmt.Println("✅ Starting with initial GNN model")
	} else {
		fmt.Println("✅ Continuing from previously trained GNN")
	}

	// Curriculum stages
	stages := []struct {
		Name string
		File string
		Desc string
	}{
		{"Stage 1 (Easy)", "data/curriculum/stage1_easy.json", "Low difficulty, stable patterns"},
		{"Stage 2 (Medium)", "data/curriculum/stage2_medium.json", "Medium difficulty transitions"},
		{"Stage 3 (Hard)", "data/curriculum/stage3_hard.json", "High difficulty adjustments"},
		{"Stage 4 (Expert)", "data/curriculum/stage4_expert.json", "Extreme difficulty changes"},
	}

	fmt.Printf("Training strategy: %d epochs per stage\n\n", epochsPerStage)

	totalEpochs := 0
	movingAvgLoss := 0.0
	alpha := 0.1

	for stageIdx, stage := range stages {
		fmt.Printf("=== %s ===\n", stage.Name)
		fmt.Printf("%s\n\n", stage.Desc)

		// Load stage data
		matrices, err := matrix.LoadMatrices(stage.File)
		if err != nil {
			log.Fatalf("Failed to load %s: %v", stage.File, err)
		}
		fmt.Printf("✅ Loaded %d training samples\n", len(matrices))

		// Training metrics table
		fmt.Println("\nEpoch | Total Loss | Difficulty Loss | Time Loss | LR       | Samples/s")
		fmt.Println("------|------------|-----------------|-----------|----------|----------")

		// Train on this stage
		for epoch := 1; epoch <= epochsPerStage; epoch++ {
			totalEpochs++
			metrics := gnn.Train(matrices)
			metrics.Epoch = totalEpochs

			// Update moving average
			if totalEpochs == 1 {
				movingAvgLoss = metrics.TotalLoss
			} else {
				movingAvgLoss = alpha*metrics.TotalLoss + (1-alpha)*movingAvgLoss
			}

			// Print metrics
			fmt.Printf("%5d | %10.6f | %15.6f | %9.6f | %.6f | %9.1f\n",
				metrics.Epoch,
				metrics.TotalLoss,
				metrics.DifficultyLoss,
				metrics.TimeLoss,
				metrics.LearningRate,
				metrics.SamplesPerSecond,
			)

			// Apply LR decay every 10 epochs within each stage
			if epoch%10 == 0 {
				gnn.ApplyLRDecay()
			}
		}

		// Save checkpoint after each stage
		checkpointFile := fmt.Sprintf("models/bitcoin_gnn_stage%d.json", stageIdx+1)
		err = gnn.Save(checkpointFile)
		if err != nil {
			log.Printf("Warning: Failed to save checkpoint: %v", err)
		} else {
			fmt.Printf("\n📦 Checkpoint saved: %s\n", checkpointFile)
		}

		fmt.Printf("📉 Stage %d complete - Moving Avg Loss: %.6f\n\n", stageIdx+1, movingAvgLoss)
	}

	// Save final trained model
	err = gnn.Save("models/bitcoin_gnn_trained.json")
	if err != nil {
		log.Fatalf("Failed to save final model: %v", err)
	}

	fmt.Println("========================================")
	fmt.Println("✅ Curriculum Training Complete!")
	fmt.Printf("📊 Total epochs: %d\n", totalEpochs)
	fmt.Printf("📉 Final moving avg loss: %.6f\n", movingAvgLoss)
	fmt.Println("📁 Model saved: models/bitcoin_gnn_trained.json")
	fmt.Println("\n🎯 The model has learned Bitcoin difficulty patterns from easy to expert!")
	fmt.Println("🚀 Test with: go run cmd/test-predictions/main.go")
}
