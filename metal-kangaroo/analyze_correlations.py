#!/usr/bin/env python3
"""
Analyze correlations between public keys and sums to determine
if a GNN could learn to predict the sum (and thus the private key).
"""

import csv
import numpy as np
from typing import List, Tuple

def load_dataset(filename='key_dataset.csv'):
    """Load the dataset from CSV"""
    data = []
    with open(filename, 'r') as f:
        reader = csv.DictReader(f)
        for row in reader:
            if 'description' in row and row['description']:
                continue  # Skip known keys for now

            data.append({
                'private_key': int(row['private_key']),
                'public_x': int(row['public_x']),
                'public_y': int(row['public_y']),
                'hash160': int(row['hash160_compressed']),
                'sum_hash160': int(row['sum_priv_hash160']),
                'diff_hash160': int(row['diff_hash160_priv']),
                'sum': int(row['sum_priv_pubxy']),
                'diff': int(row['diff_pubxy_priv']),
            })

    return data

def analyze_correlations(data):
    """Analyze correlations between public key components and sums"""
    print("="*70)
    print("CORRELATION ANALYSIS - REAL WORLD BITCOIN")
    print("="*70)
    print(f"\nDataset size: {len(data)} samples\n")

    # Extract arrays for analysis
    priv_keys = np.array([d['private_key'] for d in data], dtype=np.float64)
    pub_x = np.array([d['public_x'] for d in data], dtype=np.float64)
    pub_y = np.array([d['public_y'] for d in data], dtype=np.float64)
    hash160 = np.array([d['hash160'] for d in data], dtype=np.float64)
    sum_hash160 = np.array([d['sum_hash160'] for d in data], dtype=np.float64)
    sums = np.array([d['sum'] for d in data], dtype=np.float64)
    diffs = np.array([d['diff'] for d in data], dtype=np.float64)

    print("="*70)
    print("BITCOIN HASH160 CORRELATIONS (WHAT WE SEE IN THE REAL WORLD)")
    print("="*70)

    # THIS IS THE CRITICAL ONE - Hash160 vs Private Key
    corr_hash160_priv = np.corrcoef(hash160, priv_keys)[0, 1]
    print(f"Correlation(Hash160, private_key):         {corr_hash160_priv:.10f}")

    # Hash160 vs sum
    corr_hash160_sum = np.corrcoef(hash160, sum_hash160)[0, 1]
    print(f"Correlation(Hash160, sum_priv+hash160):    {corr_hash160_sum:.10f}")

    print("\n" + "="*70)
    print("RAW PUBLIC KEY CORRELATIONS (FOR COMPARISON)")
    print("="*70)

    # Correlation between public_x and sum
    corr_x_sum = np.corrcoef(pub_x, sums)[0, 1]
    print(f"Correlation(public_x, sum):                {corr_x_sum:.10f}")

    # Correlation between public_y and sum
    corr_y_sum = np.corrcoef(pub_y, sums)[0, 1]
    print(f"Correlation(public_y, sum):                {corr_y_sum:.10f}")

    # Correlation between (public_x + public_y) and sum
    pub_xy_sum = pub_x + pub_y
    corr_xy_sum = np.corrcoef(pub_xy_sum, sums)[0, 1]
    print(f"Correlation(public_x+y, sum):              {corr_xy_sum:.10f}")

    # Correlation between public_x and private_key
    corr_x_priv = np.corrcoef(pub_x, priv_keys)[0, 1]
    print(f"\nCorrelation(public_x, private_key):        {corr_x_priv:.10f}")

    # Correlation between public_y and private_key
    corr_y_priv = np.corrcoef(pub_y, priv_keys)[0, 1]
    print(f"Correlation(public_y, private_key):        {corr_y_priv:.10f}")

    print("\n" + "="*70)
    print("INTERPRETATION:")
    print("="*70)

    if abs(corr_hash160_priv) > 0.5:
        print("🚨 CRITICAL: STRONG CORRELATION FOUND IN HASH160!")
        print("   A GNN could potentially predict private key from Hash160!")
        print("   This would BREAK Bitcoin security!")
    elif abs(corr_hash160_priv) > 0.01:
        print("⚡ WEAK CORRELATION IN HASH160")
        print("   Some pattern exists, but likely not exploitable.")
    else:
        print("✓  NO CORRELATION IN HASH160 (EXPECTED)")
        print("   Hash160 and private key are statistically independent.")
        print("   SHA256+RIPEMD160 are doing their job as one-way functions!")

    print("\n" + "="*70)
    print("WHY THIS MATTERS:")
    print("="*70)
    print("""
In the REAL Bitcoin world:
- We see Hash160 values (from addresses on the blockchain)
- We want to find the private key
- Hash160 = RIPEMD160(SHA256(PublicKey))

If a GNN can learn: Hash160 → Private Key
Then we could break Bitcoin!

The raw public key coordinates show correlation with sums because
the sum CONTAINS those coordinates. But Hash160 should destroy
any correlation due to the one-way hash functions.

    """)

    print("="*70)
    print("NEXT STEPS:")
    print("="*70)
    print("""
1. Train a GNN with input: Hash160
   Target: Private Key

2. If it works:
   - You've broken Bitcoin (unlikely!)

3. If it doesn't work (expected):
   - Try: Hash160 → Sum(private + hash160)
   - See if GNN can find non-linear patterns

Dataset ready: key_dataset.csv
    """)

    return {
        'corr_hash160_priv': corr_hash160_priv,
        'corr_hash160_sum': corr_hash160_sum,
        'corr_x_sum': corr_x_sum,
        'corr_y_sum': corr_y_sum,
        'corr_xy_sum': corr_xy_sum,
        'corr_x_priv': corr_x_priv,
        'corr_y_priv': corr_y_priv,
    }

def check_simple_patterns(data, num_samples=10):
    """Check for simple arithmetic patterns"""
    print("\n" + "="*70)
    print("CHECKING SIMPLE PATTERNS (first 10 samples):")
    print("="*70)

    print(f"\n{'Private Key':<25} {'Public X':<25} {'Sum':<25} {'Ratio':<15}")
    print("-" * 95)

    for i, d in enumerate(data[:num_samples]):
        ratio = d['sum'] / (d['public_x'] + d['public_y']) if (d['public_x'] + d['public_y']) > 0 else 0

        priv_str = f"{d['private_key']:.6e}"
        pubx_str = f"{d['public_x']:.6e}"
        sum_str = f"{d['sum']:.6e}"
        ratio_str = f"{ratio:.6f}"

        print(f"{priv_str:<25} {pubx_str:<25} {sum_str:<25} {ratio_str:<15}")

    # Check if ratios are consistent
    ratios = []
    for d in data[:100]:
        if (d['public_x'] + d['public_y']) > 0:
            ratio = d['sum'] / (d['public_x'] + d['public_y'])
            ratios.append(ratio)

    if ratios:
        avg_ratio = np.mean(ratios)
        std_ratio = np.std(ratios)
        print(f"\nAverage ratio (sum / public_xy): {avg_ratio:.6f}")
        print(f"Std dev of ratio:                {std_ratio:.6f}")

        if std_ratio < 0.01:
            print("\n⚠️  CONSISTENT RATIO FOUND! This could be exploitable!")
        else:
            print("\n✓  Ratios vary widely - no simple pattern detected")

if __name__ == "__main__":
    print("\nLoading dataset...")
    data = load_dataset()

    print(f"Loaded {len(data)} key pairs\n")

    # Analyze correlations
    correlations = analyze_correlations(data)

    # Check simple patterns
    check_simple_patterns(data)

    print("\n" + "="*70)
    print("Analysis complete!")
    print("="*70)
