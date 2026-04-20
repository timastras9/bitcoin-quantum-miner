#!/usr/bin/env python3
"""
Train a neural network to predict private keys from public information.

Goal: Test if a GNN can learn non-linear patterns between:
  - Input: Hash160 (what we see on blockchain)
  - Output: Private Key (what we want to find)

If successful, this could narrow the search space significantly!
"""

import csv
import numpy as np
import sys

# Check if we have the required ML libraries
try:
    import torch
    import torch.nn as nn
    import torch.optim as optim
    from torch.utils.data import Dataset, DataLoader
    TORCH_AVAILABLE = True
except ImportError:
    TORCH_AVAILABLE = False
    print("PyTorch not found. Install with: pip install torch")

def load_dataset(filename='key_dataset.csv', max_samples=None):
    """Load the dataset"""
    print(f"Loading dataset from {filename}...")

    data = {
        'private_keys': [],
        'hash160s': [],
        'public_x': [],
        'public_y': [],
        'sums': [],
        'diffs': [],
    }

    with open(filename, 'r') as f:
        reader = csv.DictReader(f)
        for i, row in enumerate(reader):
            if max_samples and i >= max_samples:
                break
            if 'description' in row and row['description']:
                continue

            data['private_keys'].append(int(row['private_key']))
            data['hash160s'].append(int(row['hash160_compressed']))
            data['public_x'].append(int(row['public_x']))
            data['public_y'].append(int(row['public_y']))
            data['sums'].append(int(row['sum_priv_hash160']))
            data['diffs'].append(int(row['diff_hash160_priv']))

    print(f"Loaded {len(data['private_keys'])} samples")
    return data

def normalize_data(values):
    """Normalize to [0, 1] range"""
    values = np.array(values, dtype=np.float64)
    min_val = np.min(values)
    max_val = np.max(values)
    normalized = (values - min_val) / (max_val - min_val + 1e-10)
    return normalized, min_val, max_val

def denormalize_data(normalized, min_val, max_val):
    """Convert back from [0, 1] to original range"""
    return normalized * (max_val - min_val) + min_val

class BitcoinKeyDataset(Dataset):
    """PyTorch dataset for Bitcoin keys"""

    def __init__(self, inputs, targets):
        self.inputs = torch.FloatTensor(inputs)
        self.targets = torch.FloatTensor(targets)

    def __len__(self):
        return len(self.inputs)

    def __getitem__(self, idx):
        return self.inputs[idx], self.targets[idx]

class KeyPredictorNN(nn.Module):
    """Neural network to predict private keys"""

    def __init__(self, input_size=1, hidden_sizes=[256, 512, 512, 256], output_size=1):
        super(KeyPredictorNN, self).__init__()

        layers = []
        prev_size = input_size

        for hidden_size in hidden_sizes:
            layers.append(nn.Linear(prev_size, hidden_size))
            layers.append(nn.ReLU())
            layers.append(nn.BatchNorm1d(hidden_size))
            layers.append(nn.Dropout(0.2))
            prev_size = hidden_size

        layers.append(nn.Linear(prev_size, output_size))

        self.network = nn.Sequential(*layers)

    def forward(self, x):
        return self.network(x)

def train_model(train_loader, val_loader, model, criterion, optimizer, epochs=100):
    """Train the neural network"""

    print("\n" + "="*80)
    print("TRAINING KEY PREDICTOR NEURAL NETWORK")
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
            torch.save(model.state_dict(), 'best_key_predictor.pth')

        if epoch % 10 == 0:
            print(f"Epoch {epoch:3d}/{epochs} | Train Loss: {train_loss:.6f} | Val Loss: {val_loss:.6f}")

    print(f"\nBest validation loss: {best_val_loss:.6f}")
    print("="*80)

def evaluate_predictions(model, test_loader, private_keys_norm, hash160s_norm,
                        priv_min, priv_max, hash_min, hash_max):
    """Evaluate how well the model predicts private keys"""

    print("\n" + "="*80)
    print("EVALUATING PREDICTIONS")
    print("="*80)

    model.eval()
    predictions = []
    actuals = []

    with torch.no_grad():
        for inputs, targets in test_loader:
            outputs = model(inputs)
            predictions.extend(outputs.numpy())
            actuals.extend(targets.numpy())

    predictions = np.array(predictions).flatten()
    actuals = np.array(actuals).flatten()

    # Denormalize
    pred_denorm = denormalize_data(predictions, priv_min, priv_max)
    actual_denorm = denormalize_data(actuals, priv_min, priv_max)

    # Calculate errors
    errors = np.abs(pred_denorm - actual_denorm)
    error_pct = (errors / actual_denorm) * 100

    print(f"\nPrediction Statistics:")
    print(f"  Mean absolute error:      {np.mean(errors):.6e}")
    print(f"  Median absolute error:    {np.median(errors):.6e}")
    print(f"  Mean percentage error:    {np.mean(error_pct):.2f}%")
    print(f"  Median percentage error:  {np.median(error_pct):.2f}%")

    print(f"\n  Best prediction error:    {np.min(errors):.6e} ({np.min(error_pct):.2f}%)")
    print(f"  Worst prediction error:   {np.max(errors):.6e} ({np.max(error_pct):.2f}%)")

    # Show sample predictions
    print(f"\nSample Predictions (first 5):")
    print(f"{'Predicted':<25} {'Actual':<25} {'Error %':<15}")
    print("-" * 65)
    for i in range(min(5, len(pred_denorm))):
        print(f"{pred_denorm[i]:<25.6e} {actual_denorm[i]:<25.6e} {error_pct[i]:<15.2f}")

    # Assess exploitability
    print("\n" + "="*80)
    print("EXPLOITABILITY ASSESSMENT")
    print("="*80)

    median_error_pct = np.median(error_pct)

    if median_error_pct < 0.1:
        print("\n🔥 CRITICAL: Model predicts private keys with <0.1% error!")
        print("   This BREAKS Bitcoin security!")
        print(f"   Search space reduced to ~2^{int(256 * median_error_pct / 100)} bits")
    elif median_error_pct < 1:
        print("\n⚡ Model shows <1% error - significant narrowing!")
        print(f"   Search space reduced to ~2^{int(256 * median_error_pct / 100)} bits")
    elif median_error_pct < 10:
        print("\n⚠️  Model shows <10% error - some narrowing possible")
        print(f"   Search space reduced to ~2^{int(256 * median_error_pct / 100)} bits")
    else:
        print("\n✓ Model cannot predict private keys accurately")
        print(f"   Median error: {median_error_pct:.1f}%")
        print("   This confirms Bitcoin's cryptographic security!")
        print("\n   The neural network found no exploitable patterns.")
        print("   ECDSA + hash functions successfully hide the private key.")

    return {
        'mean_error': np.mean(errors),
        'median_error': np.median(errors),
        'mean_error_pct': np.mean(error_pct),
        'median_error_pct': np.median(error_pct),
    }

def main():
    """Main training and evaluation"""

    if not TORCH_AVAILABLE:
        print("\nERROR: PyTorch is required for training.")
        print("Install with: pip install torch")
        return

    print("="*80)
    print("BITCOIN PRIVATE KEY PREDICTION USING NEURAL NETWORKS")
    print("="*80)
    print()
    print("Hypothesis: Can a neural network predict private keys from Hash160?")
    print()
    print("Approach:")
    print("  1. Load dataset of known private/public key pairs")
    print("  2. Train neural network: Hash160 → Private Key")
    print("  3. Evaluate prediction accuracy")
    print("  4. Assess if this narrows the search space")
    print()
    print("="*80)

    # Load data
    data = load_dataset('key_dataset.csv')

    # Normalize data
    print("\nNormalizing data...")
    hash160_norm, hash_min, hash_max = normalize_data(data['hash160s'])
    private_norm, priv_min, priv_max = normalize_data(data['private_keys'])

    # Reshape for PyTorch
    X = hash160_norm.reshape(-1, 1)  # Input: Hash160
    y = private_norm.reshape(-1, 1)  # Target: Private Key

    # Split into train/val/test
    n = len(X)
    train_size = int(0.7 * n)
    val_size = int(0.15 * n)

    indices = np.random.permutation(n)
    train_idx = indices[:train_size]
    val_idx = indices[train_size:train_size+val_size]
    test_idx = indices[train_size+val_size:]

    print(f"\nDataset split:")
    print(f"  Training:   {len(train_idx)} samples")
    print(f"  Validation: {len(val_idx)} samples")
    print(f"  Test:       {len(test_idx)} samples")

    # Create datasets
    train_dataset = BitcoinKeyDataset(X[train_idx], y[train_idx])
    val_dataset = BitcoinKeyDataset(X[val_idx], y[val_idx])
    test_dataset = BitcoinKeyDataset(X[test_idx], y[test_idx])

    # Create dataloaders
    train_loader = DataLoader(train_dataset, batch_size=32, shuffle=True)
    val_loader = DataLoader(val_dataset, batch_size=32, shuffle=False)
    test_loader = DataLoader(test_dataset, batch_size=32, shuffle=False)

    # Create model
    print("\nInitializing neural network...")
    model = KeyPredictorNN(input_size=1, hidden_sizes=[256, 512, 512, 256], output_size=1)
    criterion = nn.MSELoss()
    optimizer = optim.Adam(model.parameters(), lr=0.001)

    print(f"Model architecture:")
    print(model)

    # Train
    train_model(train_loader, val_loader, model, criterion, optimizer, epochs=100)

    # Load best model
    model.load_state_dict(torch.load('best_key_predictor.pth'))

    # Evaluate
    results = evaluate_predictions(model, test_loader, private_norm, hash160_norm,
                                   priv_min, priv_max, hash_min, hash_max)

    print("\n" + "="*80)
    print("TRAINING COMPLETE!")
    print("="*80)
    print(f"\nModel saved to: best_key_predictor.pth")
    print(f"Median prediction error: {results['median_error_pct']:.2f}%")

    if results['median_error_pct'] < 10:
        print("\n⚠️  INTERESTING RESULTS - Further investigation recommended!")
    else:
        print("\n✓ Bitcoin cryptography remains secure")
        print("  Neural network could not find exploitable patterns")

if __name__ == "__main__":
    main()
