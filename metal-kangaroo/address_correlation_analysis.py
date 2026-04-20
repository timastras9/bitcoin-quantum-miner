#!/usr/bin/env python3
"""
Analyze correlations between Bitcoin addresses and private keys.
Check if the sum or difference shows any patterns.
"""

import csv
import numpy as np
import statistics

def load_dataset(filename='key_dataset.csv', max_samples=None):
    """Load the dataset"""
    data = []
    with open(filename, 'r') as f:
        reader = csv.DictReader(f)
        for i, row in enumerate(reader):
            if max_samples and i >= max_samples:
                break
            if 'description' in row and row['description']:
                continue

            data.append({
                'private_key': int(row['private_key']),
                'hash160': int(row['hash160_compressed']),
                'sum_priv_address': int(row['sum_priv_address']),
                'diff_address_priv': int(row['diff_address_priv']),
                'bitcoin_address': row['bitcoin_address'],
            })
    return data

def analyze_address_correlations(data):
    """Analyze correlations with Bitcoin addresses"""

    print("="*80)
    print("BITCOIN ADDRESS CORRELATION ANALYSIS")
    print("="*80)
    print()
    print("Testing: Can we predict private key from address sum/difference?")
    print()
    print("In Bitcoin:")
    print("  • Address = Base58(Version + Hash160 + Checksum)")
    print("  • Hash160 = RIPEMD160(SHA256(PublicKey))")
    print("  • PublicKey = PrivateKey × G (elliptic curve)")
    print()
    print("If sum(Private + Address) is consistent → we can solve for Private!")
    print()
    print("="*80)

    total = len(data)

    # Extract values
    private_keys = np.array([d['private_key'] for d in data], dtype=np.float64)
    hash160s = np.array([d['hash160'] for d in data], dtype=np.float64)
    sums = np.array([d['sum_priv_address'] for d in data], dtype=np.float64)
    diffs = np.array([d['diff_address_priv'] for d in data], dtype=np.float64)

    print(f"\n1. DATASET STATISTICS")
    print("-" * 80)
    print(f"Total samples:        {total}")
    print(f"\nPrivate Key range:")
    print(f"  Min:   {np.min(private_keys):.6e}")
    print(f"  Max:   {np.max(private_keys):.6e}")
    print(f"  Mean:  {np.mean(private_keys):.6e}")
    print(f"  Std:   {np.std(private_keys):.6e}")

    print(f"\nAddress (Hash160) range:")
    print(f"  Min:   {np.min(hash160s):.6e}")
    print(f"  Max:   {np.max(hash160s):.6e}")
    print(f"  Mean:  {np.mean(hash160s):.6e}")
    print(f"  Std:   {np.std(hash160s):.6e}")

    print(f"\n2. SUM ANALYSIS (Private + Address)")
    print("-" * 80)

    sum_mean = np.mean(sums)
    sum_std = np.std(sums)
    sum_min = np.min(sums)
    sum_max = np.max(sums)
    sum_cv = (sum_std / sum_mean) * 100

    print(f"Sum statistics:")
    print(f"  Mean:              {sum_mean:.6e}")
    print(f"  Std deviation:     {sum_std:.6e}")
    print(f"  Min:               {sum_min:.6e}")
    print(f"  Max:               {sum_max:.6e}")
    print(f"  Coeff of Var:      {sum_cv:.2f}%")

    if sum_cv < 1:
        print(f"\n  🔥 EXTREMELY LOW VARIANCE!")
        print(f"     Sum is almost constant!")
        print(f"     Private ≈ {sum_mean:.6e} - Address")
    elif sum_cv < 10:
        print(f"\n  ⚡ LOW VARIANCE - Pattern detected!")
        print(f"     Private ≈ {sum_mean:.6e} - Address (±{sum_cv:.1f}%)")
    else:
        print(f"\n  ✗  High variance - no consistent sum pattern")

    print(f"\n3. DIFFERENCE ANALYSIS (Address - Private)")
    print("-" * 80)

    diff_mean = np.mean(diffs)
    diff_std = np.std(diffs)
    diff_min = np.min(diffs)
    diff_max = np.max(diffs)
    diff_cv = (diff_std / abs(diff_mean)) * 100 if diff_mean != 0 else float('inf')

    print(f"Difference statistics:")
    print(f"  Mean:              {diff_mean:.6e}")
    print(f"  Std deviation:     {diff_std:.6e}")
    print(f"  Min:               {diff_min:.6e}")
    print(f"  Max:               {diff_max:.6e}")
    print(f"  Coeff of Var:      {diff_cv:.2f}%")

    if diff_cv < 1:
        print(f"\n  🔥 EXTREMELY LOW VARIANCE!")
        print(f"     Difference is almost constant!")
        print(f"     Private ≈ Address - {diff_mean:.6e}")
    elif diff_cv < 10:
        print(f"\n  ⚡ LOW VARIANCE - Pattern detected!")
        print(f"     Private ≈ Address - {diff_mean:.6e} (±{diff_cv:.1f}%)")
    else:
        print(f"\n  ✗  High variance - no consistent difference pattern")

    print(f"\n4. CORRELATION ANALYSIS")
    print("-" * 80)

    # Correlation between address and private key
    corr_addr_priv = np.corrcoef(hash160s, private_keys)[0, 1]
    print(f"\nPearson correlation:")
    print(f"  Address ↔ Private:     {corr_addr_priv:.10f}")

    # Correlation between address and sum
    corr_addr_sum = np.corrcoef(hash160s, sums)[0, 1]
    print(f"  Address ↔ Sum:         {corr_addr_sum:.10f}")

    if abs(corr_addr_priv) > 0.5:
        print(f"\n  🚨 STRONG CORRELATION!")
        print(f"     Private key may be predictable from address!")
    elif abs(corr_addr_priv) > 0.1:
        print(f"\n  ⚡ WEAK CORRELATION detected")
    else:
        print(f"\n  ✓  No linear correlation (expected)")

    print(f"\n5. SAMPLE DATA")
    print("-" * 80)
    print(f"{'Address':<36} {'Private (sci)':<15} {'Sum (sci)':<15} {'Diff (sci)':<15}")
    print("-" * 80)

    for i in range(min(5, len(data))):
        d = data[i]
        addr_short = d['bitcoin_address']
        priv = d['private_key']
        sum_val = d['sum_priv_address']
        diff_val = d['diff_address_priv']

        print(f"{addr_short:<36} {priv:.6e} {sum_val:.6e} {diff_val:.6e}")

    print(f"\n6. EXPLOITABILITY ASSESSMENT")
    print("="*80)

    exploitable = False

    if sum_cv < 1:
        print("\n🔥 CRITICAL: Sum shows VERY LOW variance!")
        print(f"   If we know Address (visible on blockchain)")
        print(f"   Private ≈ {sum_mean:.6e} - Address")
        print(f"   Variance: ±{sum_cv:.2f}%")
        print(f"\n   THIS COULD BREAK BITCOIN!")
        exploitable = True

    if diff_cv < 1:
        print("\n🔥 CRITICAL: Difference shows VERY LOW variance!")
        print(f"   If we know Address (visible on blockchain)")
        print(f"   Private ≈ Address - ({diff_mean:.6e})")
        print(f"   Variance: ±{diff_cv:.2f}%")
        print(f"\n   THIS COULD BREAK BITCOIN!")
        exploitable = True

    if not exploitable:
        print("\n✓ No exploitable patterns found")
        print("  • Sum varies widely (CV = {:.1f}%)".format(sum_cv))
        print("  • Difference varies widely (CV = {:.1f}%)".format(diff_cv))
        print("  • No linear correlation detected")
        print()
        print("  This is EXPECTED behavior for secure ECDSA:")
        print("  • Hash functions (SHA256, RIPEMD160) are one-way")
        print("  • Elliptic curve operations hide private key")
        print("  • No mathematical shortcut should exist")
        print()
        print("  HOWEVER: Try training a GNN!")
        print("  Neural networks can sometimes find non-linear patterns")
        print("  that linear statistics miss.")

    print("\n" + "="*80)
    print("CONCLUSION")
    print("="*80)

    if exploitable:
        print("\n⚠️  PATTERNS DETECTED - Further investigation needed!")
    else:
        print("\n✓ Bitcoin cryptography appears secure from this analysis")
        print("\nNext step: Train GNN to test for non-linear patterns")

    return {
        'sum_cv': sum_cv,
        'diff_cv': diff_cv,
        'corr_addr_priv': corr_addr_priv,
        'sum_mean': sum_mean,
        'diff_mean': diff_mean,
    }

if __name__ == "__main__":
    print("\nLoading dataset...")
    data = load_dataset()
    print(f"Loaded {len(data)} samples\n")

    results = analyze_address_correlations(data)

    print("\n" + "="*80)
    print("Analysis complete!")
    print("="*80)
