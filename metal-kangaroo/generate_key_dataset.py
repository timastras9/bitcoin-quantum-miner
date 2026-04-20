#!/usr/bin/env python3
"""
Generate a dataset of Bitcoin public-private key pairs with various sum calculations
to analyze potential patterns.
"""

import secrets
import hashlib
import json
import csv
from typing import List, Dict

# secp256k1 parameters
P = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F
N = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141
Gx = 0x79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798
Gy = 0x483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8

def mod_inverse(a, m):
    """Calculate modular inverse using extended Euclidean algorithm"""
    if a < 0:
        a = (a % m + m) % m
    g, x, _ = extended_gcd(a, m)
    if g != 1:
        raise Exception('Modular inverse does not exist')
    return x % m

def extended_gcd(a, b):
    """Extended Euclidean Algorithm"""
    if a == 0:
        return b, 0, 1
    gcd, x1, y1 = extended_gcd(b % a, a)
    x = y1 - (b // a) * x1
    y = x1
    return gcd, x, y

def point_add(p1, p2):
    """Add two points on the elliptic curve"""
    if p1 is None:
        return p2
    if p2 is None:
        return p1

    x1, y1 = p1
    x2, y2 = p2

    if x1 == x2:
        if y1 == y2:
            return point_double(p1)
        else:
            return None  # Point at infinity

    s = ((y2 - y1) * mod_inverse(x2 - x1, P)) % P
    x3 = (s * s - x1 - x2) % P
    y3 = (s * (x1 - x3) - y1) % P

    return (x3, y3)

def point_double(p):
    """Double a point on the elliptic curve"""
    if p is None:
        return None

    x, y = p
    s = ((3 * x * x) * mod_inverse(2 * y, P)) % P
    x3 = (s * s - 2 * x) % P
    y3 = (s * (x - x3) - y) % P

    return (x3, y3)

def scalar_mult(k, point):
    """Multiply a point by a scalar using double-and-add"""
    if k == 0:
        return None
    if k == 1:
        return point

    result = None
    addend = point

    while k:
        if k & 1:
            result = point_add(result, addend)
        addend = point_double(addend)
        k >>= 1

    return result

def private_to_public(private_key):
    """Convert private key to public key (uncompressed)"""
    public_point = scalar_mult(private_key, (Gx, Gy))
    return public_point

def pubkey_to_hash160(public_key, compressed=True):
    """Convert public key to Bitcoin Hash160 (RIPEMD160(SHA256(pubkey)))"""
    px, py = public_key

    if compressed:
        # Compressed format: 02/03 + x coordinate
        prefix = b'\x02' if py % 2 == 0 else b'\x03'
        pubkey_bytes = prefix + px.to_bytes(32, 'big')
    else:
        # Uncompressed format: 04 + x + y
        pubkey_bytes = b'\x04' + px.to_bytes(32, 'big') + py.to_bytes(32, 'big')

    # SHA256 then RIPEMD160
    sha256_hash = hashlib.sha256(pubkey_bytes).digest()
    ripemd160_hash = hashlib.new('ripemd160', sha256_hash).digest()

    # Convert to integer for analysis
    return int.from_bytes(ripemd160_hash, 'big')

def base58_encode(data):
    """Encode bytes to base58"""
    alphabet = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz'

    # Convert bytes to integer
    num = int.from_bytes(data, 'big')

    # Encode to base58
    encoded = ''
    while num > 0:
        num, remainder = divmod(num, 58)
        encoded = alphabet[remainder] + encoded

    # Add '1' for each leading zero byte
    for byte in data:
        if byte == 0:
            encoded = '1' + encoded
        else:
            break

    return encoded

def hash160_to_address(hash160_bytes, version=0x00):
    """Convert Hash160 to Bitcoin address (base58check)"""
    # Version + Hash160
    versioned = bytes([version]) + hash160_bytes

    # Double SHA256 for checksum
    checksum = hashlib.sha256(hashlib.sha256(versioned).digest()).digest()[:4]

    # Encode to base58
    address = base58_encode(versioned + checksum)

    return address

def generate_key_pair():
    """Generate a random private-public key pair"""
    # Generate random private key
    private_key = secrets.randbelow(N - 1) + 1

    # Calculate public key
    public_key = private_to_public(private_key)

    return private_key, public_key

def calculate_metrics(private_key, public_key):
    """Calculate various sum and difference metrics using REAL Bitcoin hashing"""
    px, py = public_key

    # Calculate Hash160 (RIPEMD160(SHA256(pubkey))) - compressed and uncompressed
    hash160_compressed = pubkey_to_hash160(public_key, compressed=True)
    hash160_uncompressed = pubkey_to_hash160(public_key, compressed=False)

    # Generate Bitcoin address (base58check encoding)
    hash160_bytes = hash160_compressed.to_bytes(20, 'big')
    bitcoin_address = hash160_to_address(hash160_bytes, version=0x00)  # Mainnet

    # Convert address back to numeric for correlation analysis
    # We'll use the numeric value of the hash160 (before base58 encoding)
    # since base58 is just an encoding, not additional hashing
    address_numeric = hash160_compressed  # Same as hash160 for math purposes

    # HEXADECIMAL REPRESENTATIONS (Real Bitcoin format!)
    private_key_hex = format(private_key, '064x')  # 64 hex chars (32 bytes)
    public_key_compressed_hex = ('02' if py % 2 == 0 else '03') + format(px, '064x')  # 66 hex chars
    hash160_hex = format(hash160_compressed, '040x')  # 40 hex chars (20 bytes)

    metrics = {
        # Decimal integers (for calculations)
        'private_key': private_key,
        'public_x': px,
        'public_y': py,
        'hash160_compressed': hash160_compressed,
        'hash160_uncompressed': hash160_uncompressed,

        # HEXADECIMAL (Real Bitcoin wallet format!)
        'private_key_hex': private_key_hex,
        'public_key_compressed_hex': public_key_compressed_hex,
        'hash160_hex': hash160_hex,
        'bitcoin_address': bitcoin_address,  # Base58 address (e.g., 1A1zP1...)

        # Sums with Hash160 (compressed) - THIS IS THE KEY!
        'sum_priv_hash160': private_key + hash160_compressed,
        'diff_hash160_priv': hash160_compressed - private_key,
        'ratio_hash160_priv': hash160_compressed / private_key if private_key != 0 else 0,

        # Sums with address (numerically same as hash160)
        'sum_priv_address': private_key + address_numeric,
        'diff_address_priv': address_numeric - private_key,

        # Original metrics for comparison
        'sum_priv_pubx': private_key + px,
        'sum_priv_puby': private_key + py,
        'sum_priv_pubxy': private_key + px + py,

        # Differences
        'diff_pubx_priv': px - private_key,
        'diff_puby_priv': py - private_key,
        'diff_pubxy_priv': (px + py) - private_key,

        # Modular sums (within field)
        'sum_mod_p': (private_key + px + py) % P,
        'sum_mod_n': (private_key + px + py) % N,
    }

    return metrics

def generate_dataset(num_keys=1000, include_known=True):
    """Generate dataset of key pairs with metrics"""
    dataset = []

    print(f"Generating {num_keys} key pairs...")

    for i in range(num_keys):
        if i % 100 == 0:
            print(f"Progress: {i}/{num_keys}")

        private_key, public_key = generate_key_pair()
        metrics = calculate_metrics(private_key, public_key)
        dataset.append(metrics)

    # Optionally include some known puzzle keys
    if include_known:
        known_keys = [
            (1, "Known key: 1"),
            (2, "Known key: 2"),
            (0x20d45a, "Puzzle #40"),  # Example from Bitcoin puzzle
        ]

        print("Adding known keys...")
        for priv_key, description in known_keys:
            pub_key = private_to_public(priv_key)
            metrics = calculate_metrics(priv_key, pub_key)
            metrics['description'] = description
            dataset.append(metrics)

    print(f"Dataset generation complete: {len(dataset)} entries")
    return dataset

def save_to_csv(dataset, filename='key_dataset.csv'):
    """Save dataset to CSV file"""
    if not dataset:
        return

    # Collect all unique fieldnames from all rows
    fieldnames = set()
    for row in dataset:
        fieldnames.update(row.keys())
    fieldnames = sorted(list(fieldnames))

    with open(filename, 'w', newline='') as f:
        writer = csv.DictWriter(f, fieldnames=fieldnames, extrasaction='ignore')
        writer.writeheader()
        writer.writerows(dataset)

    print(f"Saved to {filename}")

def save_to_json(dataset, filename='key_dataset.json'):
    """Save dataset to JSON file"""
    with open(filename, 'w') as f:
        json.dump(dataset, f, indent=2)

    print(f"Saved to {filename}")

def analyze_dataset(dataset):
    """Perform basic statistical analysis"""
    if not dataset:
        return

    print("\n" + "="*60)
    print("DATASET ANALYSIS")
    print("="*60)

    # Calculate averages
    avg_priv = sum(d['private_key'] for d in dataset) / len(dataset)
    avg_pubx = sum(d['public_x'] for d in dataset) / len(dataset)
    avg_puby = sum(d['public_y'] for d in dataset) / len(dataset)
    avg_sum = sum(d['sum_priv_pubxy'] for d in dataset) / len(dataset)
    avg_diff = sum(d['diff_pubxy_priv'] for d in dataset) / len(dataset)

    print(f"\nNumber of samples: {len(dataset)}")
    print(f"\nAverage private key: {avg_priv:.2e}")
    print(f"Average public X:    {avg_pubx:.2e}")
    print(f"Average public Y:    {avg_puby:.2e}")
    print(f"\nAverage sum (priv + pubX + pubY): {avg_sum:.2e}")
    print(f"Average diff (pubX + pubY - priv): {avg_diff:.2e}")

    # Check for patterns
    print("\n" + "-"*60)
    print("PATTERN CHECK:")
    print("-"*60)

    # Theoretical midpoint
    midpoint = N // 2
    print(f"Theoretical midpoint of key space: {midpoint:.2e}")
    print(f"Deviation of avg private key: {((avg_priv - midpoint) / midpoint * 100):.6f}%")

    # Standard deviation
    import statistics
    std_priv = statistics.stdev(d['private_key'] for d in dataset)
    std_sum = statistics.stdev(d['sum_priv_pubxy'] for d in dataset)
    std_diff = statistics.stdev(d['diff_pubxy_priv'] for d in dataset)

    print(f"\nStandard deviation of private keys: {std_priv:.2e}")
    print(f"Standard deviation of sums:         {std_sum:.2e}")
    print(f"Standard deviation of diffs:        {std_diff:.2e}")

    print("\n" + "="*60)

if __name__ == "__main__":
    import argparse

    parser = argparse.ArgumentParser(description='Generate Bitcoin key pair dataset')
    parser.add_argument('-n', '--num-keys', type=int, default=1000,
                       help='Number of key pairs to generate (default: 1000)')
    parser.add_argument('-o', '--output', type=str, default='key_dataset',
                       help='Output filename prefix (default: key_dataset)')
    parser.add_argument('--csv', action='store_true', help='Save as CSV')
    parser.add_argument('--json', action='store_true', help='Save as JSON')
    parser.add_argument('--no-analyze', action='store_true', help='Skip analysis')

    args = parser.parse_args()

    # Generate dataset
    dataset = generate_dataset(args.num_keys)

    # Save in requested formats
    if args.csv or not args.json:
        save_to_csv(dataset, f'{args.output}.csv')

    if args.json:
        save_to_json(dataset, f'{args.output}.json')

    # Analyze
    if not args.no_analyze:
        analyze_dataset(dataset)
