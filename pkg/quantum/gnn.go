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

	// Gradients (not serialized)
	WeightGrad [][]float64 `json:"-"`
	BiasGrad   []float64   `json:"-"`
}

// ForwardCache stores intermediate values for backpropagation
type ForwardCache struct {
	Layers          [][][]float64 // Layer outputs for each layer
	PreActivations  [][][]float64 // Pre-activation values (before ReLU)
	Aggregated      [][][]float64 // Aggregated messages for each layer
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
	_, outputs := gnn.ForwardWithCache(graph)
	return outputs
}

// ForwardWithCache performs forward pass and caches intermediate values for backprop
func (gnn *GraphNeuralNetwork) ForwardWithCache(graph *BlockchainGraph) (*ForwardCache, [][]float64) {
	cache := &ForwardCache{
		Layers:         make([][][]float64, len(gnn.Layers)+1),
		PreActivations: make([][][]float64, len(gnn.Layers)),
		Aggregated:     make([][][]float64, len(gnn.Layers)),
	}

	// Start with node features
	nodeEmbeddings := make([][]float64, len(graph.Nodes))
	for i, node := range graph.Nodes {
		nodeEmbeddings[i] = make([]float64, len(node.Features))
		copy(nodeEmbeddings[i], node.Features)
	}
	cache.Layers[0] = copyEmbeddings(nodeEmbeddings)

	// Pass through each GCN layer
	for layerIdx, layer := range gnn.Layers {
		aggregated, preActivation := gnn.graphConvolutionWithCache(nodeEmbeddings, graph, layer)
		cache.Aggregated[layerIdx] = aggregated
		cache.PreActivations[layerIdx] = preActivation

		nodeEmbeddings = preActivation

		// Apply activation (ReLU for hidden layers, no activation for output)
		if layerIdx < len(gnn.Layers)-1 {
			nodeEmbeddings = applyReLU(nodeEmbeddings)
		}

		cache.Layers[layerIdx+1] = copyEmbeddings(nodeEmbeddings)
	}

	return cache, nodeEmbeddings
}

// graphConvolutionWithCache performs graph convolution and caches intermediate values
func (gnn *GraphNeuralNetwork) graphConvolutionWithCache(nodeEmbeddings [][]float64, graph *BlockchainGraph, layer *GCNLayer) ([][]float64, [][]float64) {
	aggregated := make([][]float64, len(graph.Nodes))
	newEmbeddings := make([][]float64, len(graph.Nodes))

	for i, node := range graph.Nodes {
		// Aggregate messages from neighbors
		agg := make([]float64, layer.InputDim)

		// Self-connection
		for j := 0; j < layer.InputDim && j < len(nodeEmbeddings[i]); j++ {
			agg[j] = nodeEmbeddings[i][j]
		}

		// Neighbor aggregation (mean pooling)
		if len(node.Neighbors) > 0 {
			for _, neighborIdx := range node.Neighbors {
				if neighborIdx < len(nodeEmbeddings) {
					for j := 0; j < layer.InputDim && j < len(nodeEmbeddings[neighborIdx]); j++ {
						agg[j] += nodeEmbeddings[neighborIdx][j]
					}
				}
			}
			// Normalize by degree (number of neighbors + self)
			degree := float64(len(node.Neighbors) + 1)
			for j := range agg {
				agg[j] /= degree
			}
		}

		aggregated[i] = agg

		// Apply linear transformation: W * aggregated + b
		newEmbeddings[i] = matrixVectorMul(layer.Weights, agg)
		newEmbeddings[i] = add(newEmbeddings[i], layer.Bias)
	}

	return aggregated, newEmbeddings
}

// Train trains the GNN on blockchain graph with backpropagation
func (gnn *GraphNeuralNetwork) Train(matrices []matrix.TrainingMatrix) GNNMetrics {
	startTime := time.Now()

	// Initialize gradients
	gnn.initGradients()

	// Build graph from training data
	graph := BuildGraphFromBlocks(matrices)

	// Forward pass with caching
	cache, nodeOutputs := gnn.ForwardWithCache(graph)

	// Calculate loss and output gradients
	totalLoss := 0.0
	difficultyLoss := 0.0
	timeLoss := 0.0
	validPredictions := 0

	// Output gradients (dL/dOutput for each node)
	outputGrads := make([][]float64, len(nodeOutputs))

	for i := 0; i < len(matrices) && i < len(nodeOutputs); i++ {
		output := nodeOutputs[i]
		target := matrices[i].Output

		// Normalize output with sigmoid
		normalizedOutput := sigmoid(output)

		// Initialize gradient for this node
		outputGrads[i] = make([]float64, len(output))

		// Calculate loss and gradients
		for j := 0; j < len(target) && j < len(normalizedOutput); j++ {
			diff := target[j] - normalizedOutput[j]
			loss := diff * diff
			totalLoss += loss

			if j == 0 {
				difficultyLoss += loss
			} else if j == 1 {
				timeLoss += loss
			}

			// Gradient of MSE loss: dL/dy = 2 * (y - target)
			// Chain rule through sigmoid: dL/dx = dL/dy * dy/dx = 2 * (y - target) * sigmoid'(x)
			sigmoidDeriv := normalizedOutput[j] * (1 - normalizedOutput[j])
			outputGrads[i][j] = 2 * (normalizedOutput[j] - target[j]) * sigmoidDeriv
		}
		validPredictions++
	}

	// Backpropagation through the network
	gnn.backward(graph, cache, outputGrads)

	// Apply gradients with learning rate
	gnn.applyGradients(float64(validPredictions))

	avgLoss := totalLoss / float64(validPredictions)
	avgDiffLoss := difficultyLoss / float64(validPredictions)
	avgTimeLoss := timeLoss / float64(validPredictions)

	// Calculate samples per second
	duration := time.Since(startTime).Seconds()
	samplesPerSec := float64(len(matrices)) / duration

	return GNNMetrics{
		TotalLoss:        avgLoss,
		DifficultyLoss:   avgDiffLoss,
		TimeLoss:         avgTimeLoss,
		NodeAccuracy:     0.0,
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

// Backpropagation methods

// initGradients initializes gradient arrays for all layers
func (gnn *GraphNeuralNetwork) initGradients() {
	for _, layer := range gnn.Layers {
		layer.WeightGrad = make([][]float64, len(layer.Weights))
		for i := range layer.WeightGrad {
			layer.WeightGrad[i] = make([]float64, len(layer.Weights[i]))
		}
		layer.BiasGrad = make([]float64, len(layer.Bias))
	}
}

// backward performs backpropagation through the network
func (gnn *GraphNeuralNetwork) backward(graph *BlockchainGraph, cache *ForwardCache, outputGrads [][]float64) {
	// Start from output layer and propagate backwards
	currentGrads := outputGrads

	for layerIdx := len(gnn.Layers) - 1; layerIdx >= 0; layerIdx-- {
		layer := gnn.Layers[layerIdx]

		// Apply ReLU gradient for hidden layers
		if layerIdx < len(gnn.Layers)-1 {
			preActivation := cache.PreActivations[layerIdx]
			for i := range currentGrads {
				for j := range currentGrads[i] {
					// ReLU derivative: 1 if x > 0, else 0
					if j < len(preActivation[i]) && preActivation[i][j] <= 0 {
						currentGrads[i][j] = 0
					}
				}
			}
		}

		// Compute gradients for this layer
		aggregated := cache.Aggregated[layerIdx]

		// Weight gradients: dL/dW = dL/dy * dy/dW = grad * aggregated^T
		for i := range layer.WeightGrad {
			for j := range layer.WeightGrad[i] {
				grad := 0.0
				for nodeIdx := range currentGrads {
					if nodeIdx < len(currentGrads) && i < len(currentGrads[nodeIdx]) &&
						nodeIdx < len(aggregated) && j < len(aggregated[nodeIdx]) {
						grad += currentGrads[nodeIdx][i] * aggregated[nodeIdx][j]
					}
				}
				layer.WeightGrad[i][j] += grad
			}
		}

		// Bias gradients: dL/db = dL/dy
		for i := range layer.BiasGrad {
			grad := 0.0
			for nodeIdx := range currentGrads {
				if i < len(currentGrads[nodeIdx]) {
					grad += currentGrads[nodeIdx][i]
				}
			}
			layer.BiasGrad[i] += grad
		}

		// Propagate gradients to previous layer
		if layerIdx > 0 {
			nextGrads := make([][]float64, len(graph.Nodes))
			for nodeIdx := range nextGrads {
				nextGrads[nodeIdx] = make([]float64, layer.InputDim)

				// Gradient through weight matrix: dL/dx = W^T * dL/dy
				for i := 0; i < layer.InputDim; i++ {
					grad := 0.0
					for j := 0; j < layer.OutputDim && j < len(currentGrads[nodeIdx]); j++ {
						if j < len(layer.Weights) && i < len(layer.Weights[j]) {
							grad += layer.Weights[j][i] * currentGrads[nodeIdx][j]
						}
					}
					nextGrads[nodeIdx][i] = grad
				}

				// Propagate through aggregation (distribute to neighbors)
				node := graph.Nodes[nodeIdx]
				degree := float64(len(node.Neighbors) + 1)
				for i := range nextGrads[nodeIdx] {
					nextGrads[nodeIdx][i] /= degree
				}

				// Add neighbor contributions
				for _, neighborIdx := range node.Neighbors {
					if neighborIdx < len(nextGrads) {
						neighborNode := graph.Nodes[neighborIdx]
						neighborDegree := float64(len(neighborNode.Neighbors) + 1)
						for i := range nextGrads[nodeIdx] {
							if i < len(nextGrads[neighborIdx]) {
								nextGrads[neighborIdx][i] += nextGrads[nodeIdx][i] / neighborDegree
							}
						}
					}
				}
			}
			currentGrads = nextGrads
		}
	}
}

// applyGradients updates weights using computed gradients
func (gnn *GraphNeuralNetwork) applyGradients(batchSize float64) {
	for _, layer := range gnn.Layers {
		// Update weights: W = W - lr * (1/N) * dL/dW
		for i := range layer.Weights {
			for j := range layer.Weights[i] {
				layer.Weights[i][j] -= gnn.LearningRate * layer.WeightGrad[i][j] / batchSize
			}
		}

		// Update biases: b = b - lr * (1/N) * dL/db
		for i := range layer.Bias {
			layer.Bias[i] -= gnn.LearningRate * layer.BiasGrad[i] / batchSize
		}
	}
}

// Helper functions

func copyEmbeddings(embeddings [][]float64) [][]float64 {
	result := make([][]float64, len(embeddings))
	for i := range embeddings {
		result[i] = make([]float64, len(embeddings[i]))
		copy(result[i], embeddings[i])
	}
	return result
}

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
