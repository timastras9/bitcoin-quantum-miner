package quantum

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"time"

	"bitcoin-quantum-miner/pkg/matrix"
)

// GraphNode represents a node in the blockchain graph (a block)
type GraphNode struct {
	ID       int64       // Block height
	Features []float64   // Node features (256-dimensional from matrix converter)
	Embedding []float64  // Learned embedding
	Neighbors []int      // Indices of neighboring nodes
}

// GraphEdge represents an edge in the blockchain graph
type GraphEdge struct {
	From   int     // Source node index
	To     int     // Target node index
	Weight float64 // Edge weight (e.g., time difference, difficulty ratio)
}

// BlockchainGraph represents the blockchain as a graph
type BlockchainGraph struct {
	Nodes []*GraphNode
	Edges []*GraphEdge
	AdjacencyList map[int][]int // For efficient neighbor lookup
}

// GCNLayer represents a Graph Convolutional Network layer
type GCNLayer struct {
	InputDim  int         `json:"input_dim"`
	OutputDim int         `json:"output_dim"`
	Weights   [][]float64 `json:"weights"`  // Weight matrix
	Bias      []float64   `json:"bias"`     // Bias vector
}

// GraphNeuralNetwork represents the full GNN model
type GraphNeuralNetwork struct {
	InputSize    int          `json:"input_size"`
	HiddenSize   int          `json:"hidden_size"`
	OutputSize   int          `json:"output_size"`
	Layers       []*GCNLayer  `json:"layers"`
	LearningRate float64      `json:"learning_rate"`
	LRDecayRate  float64      `json:"lr_decay_rate"`
	MinLR        float64      `json:"min_lr"`
	NumLayers    int          `json:"num_layers"`
}

// GNNMetrics stores detailed training metrics
type GNNMetrics struct {
	Epoch            int
	TotalLoss        float64
	DifficultyLoss   float64
	TimeLoss         float64
	NodeAccuracy     float64
	MovingAvgLoss    float64
	LearningRate     float64
	SamplesPerSecond float64
	GraphSize        int
}

// NewGraphNeuralNetwork creates a new GNN model
func NewGraphNeuralNetwork(inputSize, hiddenSize, outputSize, numLayers int) *GraphNeuralNetwork {
	gnn := &GraphNeuralNetwork{
		InputSize:    inputSize,
		HiddenSize:   hiddenSize,
		OutputSize:   outputSize,
		NumLayers:    numLayers,
		LearningRate: 0.01,  // Higher initial learning rate
		LRDecayRate:  0.95,  // Decay by 5% each epoch
		MinLR:        0.0001, // Minimum learning rate
		Layers:       make([]*GCNLayer, 0),
	}

	// Create GCN layers
	// First layer: input -> hidden
	gnn.Layers = append(gnn.Layers, NewGCNLayer(inputSize, hiddenSize))

	// Hidden layers
	for i := 1; i < numLayers-1; i++ {
		gnn.Layers = append(gnn.Layers, NewGCNLayer(hiddenSize, hiddenSize))
	}

	// Output layer: hidden -> output
	gnn.Layers = append(gnn.Layers, NewGCNLayer(hiddenSize, outputSize))

	return gnn
}

// NewGCNLayer creates a new Graph Convolutional layer
func NewGCNLayer(inputDim, outputDim int) *GCNLayer {
	layer := &GCNLayer{
		InputDim:  inputDim,
		OutputDim: outputDim,
		Weights:   randomMatrix(outputDim, inputDim),
		Bias:      randomVector(outputDim),
	}
	return layer
}

// BuildGraphFromBlocks constructs a blockchain graph from training matrices
func BuildGraphFromBlocks(matrices []matrix.TrainingMatrix) *BlockchainGraph {
	graph := &BlockchainGraph{
		Nodes:         make([]*GraphNode, len(matrices)),
		Edges:         make([]*GraphEdge, 0),
		AdjacencyList: make(map[int][]int),
	}

	// Create nodes from blocks
	for i, mat := range matrices {
		// Each matrix has multiple input vectors (sequence)
		// Take the last one as the most representative
		features := mat.Input[len(mat.Input)-1]

		graph.Nodes[i] = &GraphNode{
			ID:        int64(i),
			Features:  features,
			Embedding: make([]float64, len(features)),
			Neighbors: make([]int, 0),
		}
	}

	// Create edges (blockchain is a directed graph)
	for i := 0; i < len(matrices)-1; i++ {
		edge := &GraphEdge{
			From:   i,
			To:     i + 1,
			Weight: 1.0, // Can be enhanced with time differences, difficulty ratios, etc.
		}
		graph.Edges = append(graph.Edges, edge)

		// Update adjacency list
		graph.AdjacencyList[i] = append(graph.AdjacencyList[i], i+1)
		graph.Nodes[i].Neighbors = append(graph.Nodes[i].Neighbors, i+1)

		// Add reverse edge for bidirectional message passing
		reverseEdge := &GraphEdge{
			From:   i + 1,
			To:     i,
			Weight: 0.5, // Lower weight for backward edges
		}
		graph.Edges = append(graph.Edges, reverseEdge)
		graph.AdjacencyList[i+1] = append(graph.AdjacencyList[i+1], i)
		graph.Nodes[i+1].Neighbors = append(graph.Nodes[i+1].Neighbors, i)
	}

	return graph
}

// Forward performs forward pass through the GNN
func (gnn *GraphNeuralNetwork) Forward(graph *BlockchainGraph) [][]float64 {
	// Start with node features
	nodeEmbeddings := make([][]float64, len(graph.Nodes))
	for i, node := range graph.Nodes {
		nodeEmbeddings[i] = make([]float64, len(node.Features))
		copy(nodeEmbeddings[i], node.Features)
	}

	// Pass through each GCN layer
	for layerIdx, layer := range gnn.Layers {
		nodeEmbeddings = gnn.graphConvolution(nodeEmbeddings, graph, layer)

		// Apply activation (ReLU for hidden layers, no activation for output)
		if layerIdx < len(gnn.Layers)-1 {
			nodeEmbeddings = applyReLU(nodeEmbeddings)
		}
	}

	return nodeEmbeddings
}

// graphConvolution performs graph convolution operation
func (gnn *GraphNeuralNetwork) graphConvolution(nodeEmbeddings [][]float64, graph *BlockchainGraph, layer *GCNLayer) [][]float64 {
	newEmbeddings := make([][]float64, len(graph.Nodes))

	for i, node := range graph.Nodes {
		// Aggregate messages from neighbors
		aggregated := make([]float64, layer.InputDim)

		// Self-connection
		for j := 0; j < layer.InputDim && j < len(nodeEmbeddings[i]); j++ {
			aggregated[j] = nodeEmbeddings[i][j]
		}

		// Neighbor aggregation (mean pooling)
		if len(node.Neighbors) > 0 {
			for _, neighborIdx := range node.Neighbors {
				if neighborIdx < len(nodeEmbeddings) {
					for j := 0; j < layer.InputDim && j < len(nodeEmbeddings[neighborIdx]); j++ {
						aggregated[j] += nodeEmbeddings[neighborIdx][j]
					}
				}
			}
			// Normalize by degree (number of neighbors + self)
			degree := float64(len(node.Neighbors) + 1)
			for j := range aggregated {
				aggregated[j] /= degree
			}
		}

		// Apply linear transformation: W * aggregated + b
		newEmbeddings[i] = matrixVectorMul(layer.Weights, aggregated)
		newEmbeddings[i] = add(newEmbeddings[i], layer.Bias)
	}

	return newEmbeddings
}

// Train trains the GNN on blockchain graph
func (gnn *GraphNeuralNetwork) Train(matrices []matrix.TrainingMatrix) GNNMetrics {
	startTime := time.Now()

	// Build graph from training data
	graph := BuildGraphFromBlocks(matrices)

	// Forward pass
	nodeOutputs := gnn.Forward(graph)

	// Calculate loss
	totalLoss := 0.0
	difficultyLoss := 0.0
	timeLoss := 0.0
	validPredictions := 0

	for i := 0; i < len(matrices) && i < len(nodeOutputs); i++ {
		output := nodeOutputs[i]
		target := matrices[i].Output

		// Normalize output
		normalizedOutput := sigmoid(output)

		// Calculate component losses
		for j := 0; j < len(target) && j < len(normalizedOutput); j++ {
			diff := target[j] - normalizedOutput[j]
			loss := diff * diff
			totalLoss += loss

			if j == 0 {
				difficultyLoss += loss
			} else if j == 1 {
				timeLoss += loss
			}
		}
		validPredictions++
	}

	avgLoss := totalLoss / float64(validPredictions)
	avgDiffLoss := difficultyLoss / float64(validPredictions)
	avgTimeLoss := timeLoss / float64(validPredictions)

	// Calculate samples per second
	duration := time.Since(startTime).Seconds()
	samplesPerSec := float64(len(matrices)) / duration

	// TODO: Implement backpropagation and weight updates
	// For now, this is forward pass evaluation

	return GNNMetrics{
		TotalLoss:        avgLoss,
		DifficultyLoss:   avgDiffLoss,
		TimeLoss:         avgTimeLoss,
		NodeAccuracy:     0.0, // To be calculated
		LearningRate:     gnn.LearningRate,
		SamplesPerSecond: samplesPerSec,
		GraphSize:        len(graph.Nodes),
	}
}

// Predict makes predictions using the GNN
func (gnn *GraphNeuralNetwork) Predict(matrices []matrix.TrainingMatrix) Prediction {
	// Build graph from input data
	graph := BuildGraphFromBlocks(matrices)

	// Forward pass
	nodeOutputs := gnn.Forward(graph)

	// Use the last node's output as prediction
	lastOutput := nodeOutputs[len(nodeOutputs)-1]
	normalized := sigmoid(lastOutput)

	return Prediction{
		Difficulty:    denormalizeDifficulty(normalized[0]),
		Hashrate:      0, // Not predicted yet
		Profitability: normalized[1],
	}
}

// ApplyLRDecay applies learning rate decay
func (gnn *GraphNeuralNetwork) ApplyLRDecay() {
	gnn.LearningRate *= gnn.LRDecayRate
	if gnn.LearningRate < gnn.MinLR {
		gnn.LearningRate = gnn.MinLR
	}
}

// Save saves the GNN model to JSON
func (gnn *GraphNeuralNetwork) Save(filename string) error {
	data, err := json.MarshalIndent(gnn, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal GNN: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write GNN file: %w", err)
	}

	return nil
}

// LoadGNN loads a GNN model from JSON
func LoadGNN(filename string) (*GraphNeuralNetwork, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read GNN file: %w", err)
	}

	var gnn GraphNeuralNetwork
	err = json.Unmarshal(data, &gnn)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal GNN: %w", err)
	}

	// Set defaults if missing
	if gnn.LearningRate == 0 {
		gnn.LearningRate = 0.01
	}
	if gnn.LRDecayRate == 0 {
		gnn.LRDecayRate = 0.95
	}
	if gnn.MinLR == 0 {
		gnn.MinLR = 0.0001
	}

	return &gnn, nil
}

// Helper functions

func applyReLU(embeddings [][]float64) [][]float64 {
	result := make([][]float64, len(embeddings))
	for i := range embeddings {
		result[i] = make([]float64, len(embeddings[i]))
		for j := range embeddings[i] {
			result[i][j] = math.Max(0, embeddings[i][j])
		}
	}
	return result
}
