package quantum

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"

	"bitcoin-quantum-miner/pkg/matrix"
)

// QuantumLSTM represents a quantum-inspired LSTM neural network
type QuantumLSTM struct {
	InputSize    int         `json:"input_size"`
	HiddenSize   int         `json:"hidden_size"`
	OutputSize   int         `json:"output_size"`
	Weights      *Weights    `json:"weights"`
	State        *LSTMState  `json:"-"` // Not serialized
	LearningRate float64     `json:"learning_rate"`
	LRDecayRate  float64     `json:"lr_decay_rate"`
	MinLR        float64     `json:"min_lr"`
}

// Weights stores all neural network weights
type Weights struct {
	// Input gate
	Wxi [][]float64 `json:"wxi"`
	Whi [][]float64 `json:"whi"`
	Bi  []float64   `json:"bi"`

	// Forget gate
	Wxf [][]float64 `json:"wxf"`
	Whf [][]float64 `json:"whf"`
	Bf  []float64   `json:"bf"`

	// Cell gate
	Wxc [][]float64 `json:"wxc"`
	Whc [][]float64 `json:"whc"`
	Bc  []float64   `json:"bc"`

	// Output gate
	Wxo [][]float64 `json:"wxo"`
	Who [][]float64 `json:"who"`
	Bo  []float64   `json:"bo"`

	// Output layer
	Why [][]float64 `json:"why"`
	By  []float64   `json:"by"`
}

// LSTMState stores the hidden and cell states
type LSTMState struct {
	H []float64 // Hidden state
	C []float64 // Cell state
}

// Prediction represents AI predictions
type Prediction struct {
	Difficulty    float64
	Hashrate      float64
	Profitability float64
}

// TrainingMetrics stores detailed training metrics
type TrainingMetrics struct {
	Epoch            int
	TotalLoss        float64
	DifficultyLoss   float64
	TimeLoss         float64
	TxCountLoss      float64
	MovingAvgLoss    float64
	LearningRate     float64
	SamplesPerSecond float64
}

// NewQuantumLSTM creates a new quantum LSTM model
func NewQuantumLSTM(inputSize, hiddenSize, outputSize int) *QuantumLSTM {
	model := &QuantumLSTM{
		InputSize:    inputSize,
		HiddenSize:   hiddenSize,
		OutputSize:   outputSize,
		Weights:      initializeWeights(inputSize, hiddenSize, outputSize),
		LearningRate: 0.01,  // Higher initial learning rate
		LRDecayRate:  0.95,  // Decay by 5% each epoch
		MinLR:        0.0001, // Minimum learning rate
		State: &LSTMState{
			H: make([]float64, hiddenSize),
			C: make([]float64, hiddenSize),
		},
	}
	return model
}

// initializeWeights initializes all weights with Xavier initialization
func initializeWeights(inputSize, hiddenSize, outputSize int) *Weights {
	return &Weights{
		Wxi: randomMatrix(hiddenSize, inputSize),
		Whi: randomMatrix(hiddenSize, hiddenSize),
		Bi:  randomVector(hiddenSize),

		Wxf: randomMatrix(hiddenSize, inputSize),
		Whf: randomMatrix(hiddenSize, hiddenSize),
		Bf:  randomVector(hiddenSize),

		Wxc: randomMatrix(hiddenSize, inputSize),
		Whc: randomMatrix(hiddenSize, hiddenSize),
		Bc:  randomVector(hiddenSize),

		Wxo: randomMatrix(hiddenSize, inputSize),
		Who: randomMatrix(hiddenSize, hiddenSize),
		Bo:  randomVector(hiddenSize),

		Why: randomMatrix(outputSize, hiddenSize),
		By:  randomVector(outputSize),
	}
}

// LoadModel loads a pre-trained model from JSON
func LoadModel(filename string) (*QuantumLSTM, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read model file: %w", err)
	}

	var model QuantumLSTM
	err = json.Unmarshal(data, &model)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal model: %w", err)
	}

	// Initialize state
	model.State = &LSTMState{
		H: make([]float64, model.HiddenSize),
		C: make([]float64, model.HiddenSize),
	}

	// Set default learning rate parameters if not present
	if model.LearningRate == 0 {
		model.LearningRate = 0.01
	}
	if model.LRDecayRate == 0 {
		model.LRDecayRate = 0.95
	}
	if model.MinLR == 0 {
		model.MinLR = 0.0001
	}

	return &model, nil
}

// Save saves the model to a JSON file
func (m *QuantumLSTM) Save(filename string) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal model: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write model file: %w", err)
	}

	return nil
}

// Forward performs a forward pass through the LSTM
func (m *QuantumLSTM) Forward(input []float64) []float64 {
	// Input gate
	i := sigmoid(add(
		add(matrixVectorMul(m.Weights.Wxi, input), matrixVectorMul(m.Weights.Whi, m.State.H)),
		m.Weights.Bi,
	))

	// Forget gate
	f := sigmoid(add(
		add(matrixVectorMul(m.Weights.Wxf, input), matrixVectorMul(m.Weights.Whf, m.State.H)),
		m.Weights.Bf,
	))

	// Cell gate
	cTilde := tanh(add(
		add(matrixVectorMul(m.Weights.Wxc, input), matrixVectorMul(m.Weights.Whc, m.State.H)),
		m.Weights.Bc,
	))

	// Update cell state
	m.State.C = add(
		hadamard(f, m.State.C),
		hadamard(i, cTilde),
	)

	// Output gate
	o := sigmoid(add(
		add(matrixVectorMul(m.Weights.Wxo, input), matrixVectorMul(m.Weights.Who, m.State.H)),
		m.Weights.Bo,
	))

	// Update hidden state
	m.State.H = hadamard(o, tanh(m.State.C))

	// Output layer
	output := add(matrixVectorMul(m.Weights.Why, m.State.H), m.Weights.By)

	return output
}

// Predict makes a prediction from training matrix
func (m *QuantumLSTM) Predict(trainingMatrix matrix.TrainingMatrix) Prediction {
	// Reset state
	m.State.H = make([]float64, m.HiddenSize)
	m.State.C = make([]float64, m.HiddenSize)

	// Process input sequence
	var output []float64
	for _, input := range trainingMatrix.Input {
		output = m.Forward(input)
	}

	// Convert output to prediction
	return Prediction{
		Difficulty:    denormalizeDifficulty(output[0]),
		Hashrate:      0, // Not predicted yet
		Profitability: sigmoid([]float64{output[1]})[0], // Normalize to [0, 1]
	}
}

// Train trains the model on a batch of matrices (simplified)
func (m *QuantumLSTM) Train(matrices []matrix.TrainingMatrix) float64 {
	totalLoss := 0.0

	for _, mat := range matrices {
		// Reset state for each sequence
		m.State.H = make([]float64, m.HiddenSize)
		m.State.C = make([]float64, m.HiddenSize)

		// Forward pass
		var output []float64
		for _, input := range mat.Input {
			output = m.Forward(input)
		}

		// Calculate loss (Mean Squared Error) on NORMALIZED values
		// mat.Output is already normalized [0,1], output is raw network output
		// We need to normalize network output to [0,1] range using sigmoid
		normalizedOutput := sigmoid(output)

		loss := 0.0
		for i := 0; i < len(mat.Output) && i < len(normalizedOutput); i++ {
			diff := mat.Output[i] - normalizedOutput[i]
			loss += diff * diff
		}
		totalLoss += loss

		// TODO: Implement backpropagation here for real training
		// For now, this is just forward pass evaluation
	}

	return totalLoss / float64(len(matrices))
}

// Helper functions

func randomMatrix(rows, cols int) [][]float64 {
	matrix := make([][]float64, rows)
	scale := math.Sqrt(2.0 / float64(cols)) // Xavier initialization
	for i := range matrix {
		matrix[i] = make([]float64, cols)
		for j := range matrix[i] {
			matrix[i][j] = (rand.Float64()*2 - 1) * scale
		}
	}
	return matrix
}

func randomVector(size int) []float64 {
	vec := make([]float64, size)
	for i := range vec {
		vec[i] = (rand.Float64()*2 - 1) * 0.01
	}
	return vec
}

func sigmoid(x []float64) []float64 {
	result := make([]float64, len(x))
	for i, v := range x {
		result[i] = 1.0 / (1.0 + math.Exp(-v))
	}
	return result
}

func tanh(x []float64) []float64 {
	result := make([]float64, len(x))
	for i, v := range x {
		result[i] = math.Tanh(v)
	}
	return result
}

func matrixVectorMul(matrix [][]float64, vector []float64) []float64 {
	result := make([]float64, len(matrix))
	for i := range matrix {
		sum := 0.0
		for j := range vector {
			if j < len(matrix[i]) {
				sum += matrix[i][j] * vector[j]
			}
		}
		result[i] = sum
	}
	return result
}

func add(a, b []float64) []float64 {
	result := make([]float64, len(a))
	for i := range a {
		result[i] = a[i]
		if i < len(b) {
			result[i] += b[i]
		}
	}
	return result
}

func hadamard(a, b []float64) []float64 {
	result := make([]float64, len(a))
	for i := range a {
		result[i] = a[i] * b[i]
	}
	return result
}

func denormalizeDifficulty(normalized float64) float64 {
	// Reverse the log-scale normalization
	logMin := math.Log10(1e12)
	logMax := math.Log10(1e14)
	logValue := normalized*(logMax-logMin) + logMin
	return math.Pow(10, logValue)
}
