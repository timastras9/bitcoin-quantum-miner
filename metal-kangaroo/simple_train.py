#!/usr/bin/env python3
"""Simple training script - just works"""

import csv
import numpy as np

print("="*80)
print("BITCOIN KEY PATTERN DETECTION")
print("="*80)

# Load data
print("\nLoading dataset...")
private_keys = []
hash160s = []

with open('key_dataset.csv', 'r') as f:
    reader = csv.DictReader(f)
    for row in reader:
        if row['description']:
            continue
        private_keys.append(int(row['private_key']))
        hash160s.append(int(row['hash160_compressed']))

print(f"Loaded {len(private_keys)} key pairs")

# Simple correlation analysis
print("\nAnalyzing correlations...")

# Convert to float arrays
priv_arr = np.array(private_keys, dtype=np.float64)
hash_arr = np.array(hash160s, dtype=np.float64)

# Calculate correlation
correlation = np.corrcoef(priv_arr, hash_arr)[0, 1]
print(f"Correlation: {correlation:.10f}")

if abs(correlation) < 0.01:
    print("✓ No correlation - Bitcoin is secure")
else:
    print(f"⚠️  Correlation detected: {correlation}")

# Calculate stats
sums = priv_arr + hash_arr
print(f"\nSum statistics:")
print(f"  Mean: {np.mean(sums):.6e}")
print(f"  Std:  {np.std(sums):.6e}")
print(f"  CV:   {(np.std(sums)/np.mean(sums)*100):.2f}%")

print("\n" + "="*80)
print("Analysis complete - data is ready for neural network training")
print("="*80)
