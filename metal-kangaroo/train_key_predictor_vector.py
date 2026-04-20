#!/usr/bin/env python3
"""
Train a neural network using VECTOR/MATRIX embeddings of Bitcoin keys.

Instead of single scalar values, we represent keys as:
  - Vector: Split into chunks (better pattern recognition)
  - Matrix: 16x16 grid (quantum-inspired, 256 bits)

This gives the neural network more structure to learn from!
"""

import csv
import numpy as np
import sys

try:
    import torch
    import torch.nn as nn
    import torch.optim as optim
    from torch.utils.data import Dataset, DataLoader
    TORCH_AVAILABLE = True
except ImportError:
    TORCH_AVAILABLE = False
    # Create dummy base classes when PyTorch is not available
    class Dataset:
        pass
    class Module:
        pass
    print("PyTorch not found. Install with: pip install torch")
    print("To install PyTorch, visit: https://pytorch.org/get-started/locally/")

def int_to_vector(value, vector_size=32, bits_per_element=8):
    """
    Convert integer to vector representation.

    vector_size=32, bits_per_element=8 → 32 bytes (256 bits)
    """
    # Convert to bytes (32 bytes = 256 bits)
    byte_array = value.to_bytes(32, 'big')

    # Convert bytes to vector
    vector = np.array([b for b in byte_array], dtype=np.float32)

    # Normalize to [0, 1]
    vector = vector / 255.0

    return vector

def int_to_matrix(value, rows=16, cols=16):
    """
    Convert integer to matrix representation.

    16x16 matrix = 256 bits (quantum-inspired!)
    """
    # Get bit representation
    bits = format(value, '0256b')  # 256 bits

    # Convert to matrix
    matrix = np.zeros((rows, cols), dtype=np.float32)

    for i, bit in enumerate(bits):
        row = i // cols
        col = i % cols
        matrix[row, col] = float(bit)

    return matrix

def vector_to_int(vector):
    """Convert vector back to integer"""
    # Denormalize
    byte_array = (vector * 255.0).astype(np.uint8)

    # Convert to int
    return int.from_bytes(byte_array.tobytes(), 'big')

def matrix_to_int(matrix):
    """Convert matrix back to integer"""
    # Flatten and convert to bit string
    bits = ''.join(['1' if x > 0.5 else '0' for x in matrix.flatten()])

    # Convert to int
    return int(bits, 2)

def load_dataset_vectors(filename='key_dataset.csv', max_samples=None, use_matrix=False):
    """Load dataset as vectors or matrices"""
    print(f"Loading dataset from {filename}...")

    private_keys = []
    hash160s = []

    with open(filename, 'r') as f:
        reader = csv.DictReader(f)
        for i, row in enumerate(reader):
            if max_samples and i >= max_samples:
                break
            if 'description' in row and row['description']:
                continue

            priv_key = int(row['private_key'])
            hash160 = int(row['hash160_compressed'])

            if use_matrix:
                # Matrix representation (16x16)
                hash160s.append(int_to_matrix(hash160, 16, 16))
                private_keys.append(int_to_matrix(priv_key, 16, 16))
            else:
                # Vector representation (32 bytes)
                hash160s.append(int_to_vector(hash160))
                private_keys.append(int_to_vector(priv_key))

    print(f"Loaded {len(private_keys)} samples")

    if use_matrix:
        # Stack matrices
        hash160s = np.array(hash160s)  # Shape: (N, 16, 16)
        private_keys = np.array(private_keys)  # Shape: (N, 16, 16)
    else:
        # Stack vectors
        hash160s = np.array(hash160s)  # Shape: (N, 32)
        private_keys = np.array(private_keys)  # Shape: (N, 32)

    return hash160s, private_keys

class BitcoinKeyVectorDataset(Dataset):
    """PyTorch dataset for vector/matrix representations"""

    def __init__(self, inputs, targets):
        self.inputs = torch.FloatTensor(inputs)
        self.targets = torch.FloatTensor(targets)

    def __len__(self):
        return len(self.inputs)

    def __getitem__(self, idx):
        return self.inputs[idx], self.targets[idx]

if TORCH_AVAILABLE:
    BaseModel = nn.Module
else:
    BaseModel = Module

class VectorKeyPredictor(BaseModel):
    """Neural network for vector inputs (32 bytes)"""

    def __init__(self, input_size=32, output_size=32):
        if TORCH_AVAILABLE:
            super(VectorKeyPredictor, self).__init__()

        self.network = nn.Sequential(
            # Encoder
            nn.Linear(input_size, 128),
            nn.ReLU(),
            nn.BatchNorm1d(128),
            nn.Dropout(0.2),

            nn.Linear(128, 256),
            nn.ReLU(),
            nn.BatchNorm1d(256),
            nn.Dropout(0.2),

            nn.Linear(256, 512),
            nn.ReLU(),
            nn.BatchNorm1d(512),
            nn.Dropout(0.2),

            # Decoder
            nn.Linear(512, 256),
            nn.ReLU(),
            nn.BatchNorm1d(256),
            nn.Dropout(0.2),

            nn.Linear(256, 128),
            nn.ReLU(),
            nn.BatchNorm1d(128),
            nn.Dropout(0.2),

            nn.Linear(128, output_size),
            nn.Sigmoid()  # Output in [0, 1]
        )

    def forward(self, x):
        return self.network(x)

class MatrixKeyPredictor(nn.Module):
    """Neural network for matrix inputs (16x16) - QUANTUM-INSPIRED!"""

    def __init__(self):
        super(MatrixKeyPredictor, self).__init__()

        # Convolutional layers (treat like image)
        self.conv_layers = nn.Sequential(
            nn.Conv2d(1, 32, kernel_size=3, padding=1),
            nn.ReLU(),
            nn.BatchNorm2d(32),

            nn.Conv2d(32, 64, kernel_size=3, padding=1),
            nn.ReLU(),
            nn.BatchNorm2d(64),

            nn.Conv2d(64, 128, kernel_size=3, padding=1),
            nn.ReLU(),
            nn.BatchNorm2d(128),
        )

        # Fully connected layers
        self.fc_layers = nn.Sequential(
            nn.Linear(128 * 16 * 16, 1024),
            nn.ReLU(),
            nn.Dropout(0.3),

            nn.Linear(1024, 512),
            nn.ReLU(),
            nn.Dropout(0.3),

            nn.Linear(512, 16 * 16),
            nn.Sigmoid()
        )

    def forward(self, x):
        # Add channel dimension
        x = x.unsqueeze(1)  # (N, 1, 16, 16)

        # Convolutional layers
        x = self.conv_layers(x)

        # Flatten
        x = x.view(x.size(0), -1)

        # Fully connected
        x = self.fc_layers(x)

        # Reshape to matrix
        x = x.view(-1, 16, 16)

        return x

def train_model(train_loader, val_loader, model, criterion, optimizer, epochs=100):
    """Train the neural network"""

    print("\n" + "="*80)
    print("TRAINING VECTOR/MATRIX KEY PREDICTOR")
    print("="*80)

    best_val_loss = float('inf')

    for epoch in range(epochs):
        # Training
        model.train()
        train_loss = 0.0
        for inputs, targets in train_loader:
            optimizer.zero_grad()
            outputs = model(inputs)
            loss = criterion(outputs, targets)
            loss.backward()
            optimizer.step()
            train_loss += loss.item()

        train_loss /= len(train_loader)

        # Validation
        model.eval()
        val_loss = 0.0
        with torch.no_grad():
            for inputs, targets in val_loader:
                outputs = model(inputs)
                loss = criterion(outputs, targets)
                val_loss += loss.item()

        val_loss /= len(val_loader)

        if val_loss < best_val_loss:
            best_val_loss = val_loss
            torch.save(model.state_dict(), 'best_vector_predictor.pth')

        if epoch % 10 == 0:
            print(f"Epoch {epoch:3d}/{epochs} | Train Loss: {train_loss:.6f} | Val Loss: {val_loss:.6f}")

    print(f"\nBest validation loss: {best_val_loss:.6f}")
    print("="*80)

def evaluate_vector_predictions(model, test_loader, use_matrix=False):
    """Evaluate predictions for vector/matrix representations"""

    print("\n" + "="*80)
    print("EVALUATING VECTOR/MATRIX PREDICTIONS")
    print("="*80)

    model.eval()

    predictions = []
    actuals = []

    with torch.no_grad():
        for inputs, targets in test_loader:
            outputs = model(inputs)
            predictions.extend(outputs.cpu().numpy())
            actuals.extend(targets.cpu().numpy())

    predictions = np.array(predictions)
    actuals = np.array(actuals)

    # Convert back to integers
    pred_ints = []
    actual_ints = []

    if use_matrix:
        for pred, actual in zip(predictions, actuals):
            pred_ints.append(matrix_to_int(pred))
            actual_ints.append(matrix_to_int(actual))
    else:
        for pred, actual in zip(predictions, actuals):
            pred_ints.append(vector_to_int(pred))
            actual_ints.append(vector_to_int(actual))

    pred_ints = np.array(pred_ints, dtype=np.float64)
    actual_ints = np.array(actual_ints, dtype=np.float64)

    # Calculate errors
    errors = np.abs(pred_ints - actual_ints)
    error_pct = (errors / actual_ints) * 100

    print(f"\nPrediction Statistics:")
    print(f"  Mean absolute error:      {np.mean(errors):.6e}")
    print(f"  Median absolute error:    {np.median(errors):.6e}")
    print(f"  Mean percentage error:    {np.mean(error_pct):.2f}%")
    print(f"  Median percentage error:  {np.median(error_pct):.2f}%")

    print(f"\n  Best prediction error:    {np.min(errors):.6e} ({np.min(error_pct):.2f}%)")
    print(f"  Worst prediction error:   {np.max(errors):.6e} ({np.max(error_pct):.2f}%)")

    # Show samples
    print(f"\nSample Predictions (first 5):")
    print(f"{'Predicted':<25} {'Actual':<25} {'Error %':<15}")
    print("-" * 65)
    for i in range(min(5, len(pred_ints))):
        print(f"{pred_ints[i]:<25.6e} {actual_ints[i]:<25.6e} {error_pct[i]:<15.2f}")

    # Assess
    print("\n" + "="*80)
    print("EXPLOITABILITY ASSESSMENT")
    print("="*80)

    median_error_pct = np.median(error_pct)

    if median_error_pct < 0.1:
        print("\n🔥 CRITICAL: Vector embedding found exploitable patterns!")
        print(f"   Median error: {median_error_pct:.2f}%")
        print("   This could narrow the Bitcoin search space significantly!")
    elif median_error_pct < 1:
        print("\n⚡ Vector embedding shows <1% error!")
        print(f"   Median error: {median_error_pct:.2f}%")
        print("   Significant narrowing of search space possible")
    elif median_error_pct < 10:
        print("\n⚠️  Vector embedding shows <10% error")
        print(f"   Median error: {median_error_pct:.2f}%")
        print("   Some narrowing possible")
    else:
        print("\n✓ Vector embedding: no exploitable patterns")
        print(f"   Median error: {median_error_pct:.1f}%")
        print("   Bitcoin remains secure even with vector representations")

    return {
        'median_error_pct': median_error_pct,
        'mean_error_pct': np.mean(error_pct),
    }

def main():
    """Main training"""

    if not TORCH_AVAILABLE:
        print("\nERROR: PyTorch required")
        return

    print("="*80)
    print("BITCOIN KEY PREDICTION WITH VECTOR/MATRIX EMBEDDINGS")
    print("="*80)
    print()
    print("Approach: Instead of treating keys as single scalars,")
    print("we split them into vectors/matrices for better pattern detection!")
    print()

    # Choose representation
    use_matrix = True  # Set to False for vector (32 bytes), True for matrix (16x16)

    if use_matrix:
        print("Using MATRIX representation: 16x16 grid (quantum-inspired!)")
    else:
        print("Using VECTOR representation: 32 bytes (256 bits)")

    print()
    print("="*80)

    # Load data
    hash160s, private_keys = load_dataset_vectors('key_dataset.csv', use_matrix=use_matrix)

    print(f"\nData shape:")
    print(f"  Hash160:     {hash160s.shape}")
    print(f"  Private Key: {private_keys.shape}")

    # Split
    n = len(hash160s)
    train_size = int(0.7 * n)
    val_size = int(0.15 * n)

    indices = np.random.permutation(n)
    train_idx = indices[:train_size]
    val_idx = indices[train_size:train_size+val_size]
    test_idx = indices[train_size+val_size:]

    print(f"\nDataset split:")
    print(f"  Training:   {len(train_idx)}")
    print(f"  Validation: {len(val_idx)}")
    print(f"  Test:       {len(test_idx)}")

    # Create datasets
    train_dataset = BitcoinKeyVectorDataset(hash160s[train_idx], private_keys[train_idx])
    val_dataset = BitcoinKeyVectorDataset(hash160s[val_idx], private_keys[val_idx])
    test_dataset = BitcoinKeyVectorDataset(hash160s[test_idx], private_keys[test_idx])

    # Dataloaders
    train_loader = DataLoader(train_dataset, batch_size=32, shuffle=True)
    val_loader = DataLoader(val_dataset, batch_size=32, shuffle=False)
    test_loader = DataLoader(test_dataset, batch_size=32, shuffle=False)

    # Create model
    print("\nInitializing neural network...")

    if use_matrix:
        model = MatrixKeyPredictor()
    else:
        model = VectorKeyPredictor(input_size=32, output_size=32)

    print(model)

    criterion = nn.MSELoss()
    optimizer = optim.Adam(model.parameters(), lr=0.001)

    # Train
    train_model(train_loader, val_loader, model, criterion, optimizer, epochs=100)

    # Load best
    model.load_state_dict(torch.load('best_vector_predictor.pth'))

    # Evaluate
    results = evaluate_vector_predictions(model, test_loader, use_matrix=use_matrix)

    print("\n" + "="*80)
    print("TRAINING COMPLETE!")
    print("="*80)
    print(f"\nMedian error: {results['median_error_pct']:.2f}%")

    if results['median_error_pct'] < 10:
        print("\n⚠️  Interesting results with vector embeddings!")
    else:
        print("\n✓ Bitcoin remains secure even with vector embeddings")

if __name__ == "__main__":
    main()
