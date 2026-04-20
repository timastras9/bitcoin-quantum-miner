#!/usr/bin/env python3
"""
Analyze if we can predict private key parity (odd/even) from public key data.

If we can predict odd/even, we cut the search space in HALF!
"""

import csv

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

            priv = int(row['private_key'])
            pub_x = int(row['public_x'])
            pub_y = int(row['public_y'])
            hash160 = int(row['hash160_compressed'])

            data.append({
                'private_key': priv,
                'private_parity': priv % 2,  # 0 = even, 1 = odd
                'public_x': pub_x,
                'public_y': pub_y,
                'pub_y_parity': pub_y % 2,  # 0 = even, 1 = odd
                'hash160': hash160,
                'hash160_parity': hash160 % 2,
            })
    return data

def analyze_parity_correlation(data):
    """Check if public key reveals private key parity"""

    print("="*80)
    print("PARITY ANALYSIS: Can we predict if private key is ODD or EVEN?")
    print("="*80)
    print()
    print("WHY THIS MATTERS:")
    print("  • If we can predict odd/even, we cut search space in HALF!")
    print("  • Jump by 2 instead of 1 in kangaroo algorithm")
    print("  • 2^256 becomes 2^255 - massive optimization!")
    print()
    print("="*80)

    total = len(data)

    # Count private key parities
    priv_odd = sum(1 for d in data if d['private_parity'] == 1)
    priv_even = sum(1 for d in data if d['private_parity'] == 0)

    print(f"\n1. PRIVATE KEY PARITY DISTRIBUTION")
    print("-" * 80)
    print(f"Total samples:    {total}")
    print(f"Odd keys:         {priv_odd} ({priv_odd/total*100:.2f}%)")
    print(f"Even keys:        {priv_even} ({priv_even/total*100:.2f}%)")

    # Check correlation with public Y coordinate
    print(f"\n2. PUBLIC KEY Y-COORDINATE PARITY")
    print("-" * 80)
    print("In compressed format: 02 = even Y, 03 = odd Y")
    print()

    # Cross-tabulation
    priv_odd_pub_y_odd = sum(1 for d in data if d['private_parity'] == 1 and d['pub_y_parity'] == 1)
    priv_odd_pub_y_even = sum(1 for d in data if d['private_parity'] == 1 and d['pub_y_parity'] == 0)
    priv_even_pub_y_odd = sum(1 for d in data if d['private_parity'] == 0 and d['pub_y_parity'] == 1)
    priv_even_pub_y_even = sum(1 for d in data if d['private_parity'] == 0 and d['pub_y_parity'] == 0)

    print("Correlation Matrix:")
    print(f"                          Public Y ODD    Public Y EVEN")
    print(f"Private ODD:              {priv_odd_pub_y_odd:>12}     {priv_odd_pub_y_even:>12}")
    print(f"Private EVEN:             {priv_even_pub_y_odd:>12}     {priv_even_pub_y_even:>12}")

    # Calculate accuracy
    correct_predictions = 0
    if priv_odd_pub_y_odd > priv_odd_pub_y_even:
        # If private odd correlates with public Y odd
        correct_predictions = priv_odd_pub_y_odd + priv_even_pub_y_even
        rule = "Private parity = Public Y parity"
    else:
        # If private odd correlates with public Y even (inverse)
        correct_predictions = priv_odd_pub_y_even + priv_even_pub_y_odd
        rule = "Private parity = INVERSE of Public Y parity"

    accuracy = (correct_predictions / total) * 100

    print()
    print(f"Prediction accuracy: {accuracy:.2f}%")
    print(f"Prediction rule:     {rule}")

    if accuracy > 90:
        print("🔥 STRONG CORRELATION! We can predict private key parity!")
        print("   → Cut search space in HALF!")
    elif accuracy > 60:
        print("⚡ WEAK CORRELATION - some predictive power")
    else:
        print("✗  NO CORRELATION - parity appears random")

    # Check Hash160 correlation
    print(f"\n3. HASH160 PARITY CORRELATION")
    print("-" * 80)

    priv_odd_hash_odd = sum(1 for d in data if d['private_parity'] == 1 and d['hash160_parity'] == 1)
    priv_odd_hash_even = sum(1 for d in data if d['private_parity'] == 1 and d['hash160_parity'] == 0)
    priv_even_hash_odd = sum(1 for d in data if d['private_parity'] == 0 and d['hash160_parity'] == 1)
    priv_even_hash_even = sum(1 for d in data if d['private_parity'] == 0 and d['hash160_parity'] == 0)

    print("Correlation Matrix:")
    print(f"                          Hash160 ODD     Hash160 EVEN")
    print(f"Private ODD:              {priv_odd_hash_odd:>12}     {priv_odd_hash_even:>12}")
    print(f"Private EVEN:             {priv_even_hash_odd:>12}     {priv_even_hash_even:>12}")

    hash_correct = max(
        priv_odd_hash_odd + priv_even_hash_even,
        priv_odd_hash_even + priv_even_hash_odd
    )
    hash_accuracy = (hash_correct / total) * 100

    print()
    print(f"Hash160 prediction accuracy: {hash_accuracy:.2f}%")

    if hash_accuracy > 60:
        print("⚡ Hash160 parity has some correlation!")
    else:
        print("✗  Hash160 parity appears random (expected due to hashing)")

    # Show examples
    print(f"\n4. EXAMPLES")
    print("-" * 80)
    print(f"{'Private':<20} {'P.Parity':<10} {'Public Y':<25} {'Y.Parity':<10} {'Match?':<10}")
    print("-" * 80)

    for i, d in enumerate(data[:10]):
        priv_str = f"{d['private_key']:.6e}"
        pub_y_str = f"{d['public_y']:.6e}"
        priv_par = "ODD" if d['private_parity'] == 1 else "EVEN"
        pub_par = "ODD" if d['pub_y_parity'] == 1 else "EVEN"
        match = "✓" if d['private_parity'] == d['pub_y_parity'] else "✗"

        print(f"{priv_str:<20} {priv_par:<10} {pub_y_str:<25} {pub_par:<10} {match:<10}")

    print()
    print("="*80)
    print("CONCLUSIONS")
    print("="*80)

    if accuracy > 90:
        print(f"""
✓ YES! Private key parity CAN be predicted from public key!

  Accuracy: {accuracy:.2f}%
  Rule: {rule}

  THIS IS HUGE:
  • Cut search space by 50% immediately
  • Use in kangaroo: only check odd or even keys
  • Reduces 2^256 to 2^255 searches

  IMPLEMENT THIS IN YOUR KANGAROO CODE!
        """)
    else:
        print(f"""
✗ Private key parity appears cryptographically random

  Accuracy: {accuracy:.2f}% (close to random 50%)

  This is expected for secure ECDSA - parity shouldn't leak info.
  However, you can still try training a GNN to see if there are
  subtle non-linear patterns!
        """)

if __name__ == "__main__":
    print("\nLoading dataset...")
    data = load_dataset()
    print(f"Loaded {len(data)} samples\n")

    analyze_parity_correlation(data)

    print("\n" + "="*80)
    print("Analysis complete!")
    print("="*80)
