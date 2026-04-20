#!/usr/bin/env python3
"""
Analyze the sum and difference patterns between private keys and their
corresponding public keys (Hash160) to find correlations.

Key hypothesis: If sum or difference between paired keys is consistent,
we can use that to narrow the search space!
"""

import csv
import numpy as np
import statistics

def load_dataset(filename='key_dataset.csv'):
    """Load the dataset from CSV"""
    data = []
    with open(filename, 'r') as f:
        reader = csv.DictReader(f)
        for row in reader:
            if 'description' in row and row['description']:
                continue  # Skip known keys

            data.append({
                'private_key': int(row['private_key']),
                'public_x': int(row['public_x']),
                'public_y': int(row['public_y']),
                'hash160': int(row['hash160_compressed']),
                'sum_priv_hash160': int(row['sum_priv_hash160']),
                'diff_hash160_priv': int(row['diff_hash160_priv']),
                'sum_priv_pubxy': int(row['sum_priv_pubxy']),
                'diff_pubxy_priv': int(row['diff_pubxy_priv']),
            })

    return data

def analyze_sum_difference_patterns(data):
    """Analyze if sum/difference between paired keys shows consistent patterns"""

    print("="*80)
    print("KEY PAIRING ANALYSIS: Looking for Consistent Patterns")
    print("="*80)
    print(f"\nDataset: {len(data)} key pairs\n")

    # Extract the key metrics
    private_keys = [d['private_key'] for d in data]
    hash160s = [d['hash160'] for d in data]
    sums_priv_hash = [d['sum_priv_hash160'] for d in data]
    diffs_hash_priv = [d['diff_hash160_priv'] for d in data]

    pub_x = [d['public_x'] for d in data]
    pub_y = [d['public_y'] for d in data]
    pub_xy = [d['public_x'] + d['public_y'] for d in data]
    sums_priv_pubxy = [d['sum_priv_pubxy'] for d in data]

    print("="*80)
    print("1. HASH160 METRICS (Real Bitcoin - compressed addresses)")
    print("="*80)

    # Sum analysis
    avg_sum_hash = statistics.mean(sums_priv_hash)
    std_sum_hash = statistics.stdev(sums_priv_hash)
    median_sum_hash = statistics.median(sums_priv_hash)
    cv_sum_hash = (std_sum_hash / avg_sum_hash) * 100  # Coefficient of variation

    print(f"\nSum (Private + Hash160):")
    print(f"  Average:              {avg_sum_hash:.6e}")
    print(f"  Median:               {median_sum_hash:.6e}")
    print(f"  Std Deviation:        {std_sum_hash:.6e}")
    print(f"  Coefficient of Var:   {cv_sum_hash:.2f}%")

    if cv_sum_hash < 10:
        print(f"  ⚠️  LOW VARIANCE! This sum is relatively consistent!")
        print(f"  → If we know Hash160, we might predict private key!")
    else:
        print(f"  ✓  High variance - no consistent pattern in sum")

    # Difference analysis
    avg_diff_hash = statistics.mean(diffs_hash_priv)
    std_diff_hash = statistics.stdev(diffs_hash_priv)
    median_diff_hash = statistics.median(diffs_hash_priv)
    cv_diff_hash = (std_diff_hash / abs(avg_diff_hash)) * 100 if avg_diff_hash != 0 else float('inf')

    print(f"\nDifference (Hash160 - Private):")
    print(f"  Average:              {avg_diff_hash:.6e}")
    print(f"  Median:               {median_diff_hash:.6e}")
    print(f"  Std Deviation:        {std_diff_hash:.6e}")
    print(f"  Coefficient of Var:   {cv_diff_hash:.2f}%")

    if cv_diff_hash < 10:
        print(f"  ⚠️  LOW VARIANCE! This difference is relatively consistent!")
        print(f"  → If we know Hash160, we might predict private key!")
    else:
        print(f"  ✓  High variance - no consistent pattern in difference")

    # Ratio analysis
    ratios_hash = [h / p if p != 0 else 0 for h, p in zip(hash160s, private_keys)]
    avg_ratio_hash = statistics.mean(ratios_hash)
    std_ratio_hash = statistics.stdev(ratios_hash)
    cv_ratio_hash = (std_ratio_hash / avg_ratio_hash) * 100 if avg_ratio_hash != 0 else float('inf')

    print(f"\nRatio (Hash160 / Private):")
    print(f"  Average:              {avg_ratio_hash:.6f}")
    print(f"  Std Deviation:        {std_ratio_hash:.6f}")
    print(f"  Coefficient of Var:   {cv_ratio_hash:.2f}%")

    if cv_ratio_hash < 10:
        print(f"  ⚠️  LOW VARIANCE! This ratio is relatively consistent!")
        print(f"  → Hash160 ≈ {avg_ratio_hash:.6f} × Private Key")
        print(f"  → This could BREAK Bitcoin!")
    else:
        print(f"  ✓  High variance - no consistent ratio")

    print("\n" + "="*80)
    print("2. RAW PUBLIC KEY METRICS (Public X + Public Y)")
    print("="*80)

    # Public key sum analysis
    avg_sum_pub = statistics.mean(sums_priv_pubxy)
    std_sum_pub = statistics.stdev(sums_priv_pubxy)
    cv_sum_pub = (std_sum_pub / avg_sum_pub) * 100

    print(f"\nSum (Private + Public_X + Public_Y):")
    print(f"  Average:              {avg_sum_pub:.6e}")
    print(f"  Std Deviation:        {std_sum_pub:.6e}")
    print(f"  Coefficient of Var:   {cv_sum_pub:.2f}%")

    if cv_sum_pub < 10:
        print(f"  ⚠️  LOW VARIANCE! Sum is relatively consistent!")
    else:
        print(f"  ✓  High variance - no consistent pattern")

    # Public key ratio
    ratios_pub = [pxy / p if p != 0 else 0 for pxy, p in zip(pub_xy, private_keys)]
    avg_ratio_pub = statistics.mean(ratios_pub)
    std_ratio_pub = statistics.stdev(ratios_pub)
    cv_ratio_pub = (std_ratio_pub / avg_ratio_pub) * 100 if avg_ratio_pub != 0 else float('inf')

    print(f"\nRatio ((Public_X + Public_Y) / Private):")
    print(f"  Average:              {avg_ratio_pub:.6f}")
    print(f"  Std Deviation:        {std_ratio_pub:.6f}")
    print(f"  Coefficient of Var:   {cv_ratio_pub:.2f}%")

    print("\n" + "="*80)
    print("3. DISTRIBUTION ANALYSIS")
    print("="*80)

    # Check if sums cluster around certain values
    print(f"\nPrivate Key Range:")
    print(f"  Min:  {min(private_keys):.6e}")
    print(f"  Max:  {max(private_keys):.6e}")
    print(f"  Mean: {statistics.mean(private_keys):.6e}")

    print(f"\nHash160 Range:")
    print(f"  Min:  {min(hash160s):.6e}")
    print(f"  Max:  {max(hash160s):.6e}")
    print(f"  Mean: {statistics.mean(hash160s):.6e}")

    print(f"\nSum (Priv + Hash160) Range:")
    print(f"  Min:  {min(sums_priv_hash):.6e}")
    print(f"  Max:  {max(sums_priv_hash):.6e}")
    print(f"  Mean: {avg_sum_hash:.6e}")

    # Calculate range as percentage of mean
    range_sum = max(sums_priv_hash) - min(sums_priv_hash)
    range_pct = (range_sum / avg_sum_hash) * 100
    print(f"  Range % of Mean: {range_pct:.2f}%")

    print("\n" + "="*80)
    print("4. EXPLOITABILITY ASSESSMENT")
    print("="*80)

    print("\nFor a pattern to be exploitable, we need:")
    print("  • Low coefficient of variation (< 10%)")
    print("  • Consistent ratio or difference")
    print("  • Predictable relationship")
    print()

    exploitable = False

    if cv_sum_hash < 10:
        print("🚨 Sum (Private + Hash160) shows LOW variance!")
        print(f"   Mean: {avg_sum_hash:.6e}")
        print(f"   If we know Hash160, private ≈ {avg_sum_hash:.6e} - Hash160")
        exploitable = True

    if cv_diff_hash < 10:
        print("🚨 Difference (Hash160 - Private) shows LOW variance!")
        print(f"   Mean: {avg_diff_hash:.6e}")
        print(f"   If we know Hash160, private ≈ Hash160 - {avg_diff_hash:.6e}")
        exploitable = True

    if cv_ratio_hash < 10:
        print("🚨 Ratio (Hash160 / Private) shows LOW variance!")
        print(f"   Mean: {avg_ratio_hash:.6f}")
        print(f"   If we know Hash160, private ≈ Hash160 / {avg_ratio_hash:.6f}")
        exploitable = True

    if not exploitable:
        print("✓  No exploitable patterns found (expected for secure crypto)")
        print("   SHA256+RIPEMD160 successfully destroy predictable relationships")
        print()
        print("   However: A GNN might still find non-linear patterns!")
        print("   Neural networks can detect subtle correlations that")
        print("   statistical analysis misses.")

    print("\n" + "="*80)
    print("SUMMARY FOR GNN TRAINING")
    print("="*80)
    print("""
Best features to train on:
1. Input: Hash160  →  Target: Sum(Private + Hash160)
   - Then solve: Private = Sum - Hash160

2. Input: Hash160  →  Target: Difference(Hash160 - Private)
   - Then solve: Private = Hash160 - Difference

3. Input: Hash160  →  Target: Private Key directly
   - Direct prediction (hardest but most valuable)

The GNN should try to learn if there's any non-linear relationship
between Hash160 and these targets!
    """)

    return {
        'cv_sum_hash': cv_sum_hash,
        'cv_diff_hash': cv_diff_hash,
        'cv_ratio_hash': cv_ratio_hash,
        'avg_sum_hash': avg_sum_hash,
        'avg_diff_hash': avg_diff_hash,
        'avg_ratio_hash': avg_ratio_hash,
    }

if __name__ == "__main__":
    print("\nLoading dataset...\n")
    data = load_dataset()

    results = analyze_sum_difference_patterns(data)

    print("\n" + "="*80)
    print("Analysis complete!")
    print("="*80)
