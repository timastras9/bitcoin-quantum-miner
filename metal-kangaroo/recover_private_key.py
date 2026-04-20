#!/usr/bin/env python3
"""
Recover private key from Pollard's Kangaroo collision data.

Formula: Private_Key = Tame_Start + Tame_Distance - Wild_Distance
"""

import hashlib

# Collision data
tame_distance = 0x101020  # is_tame=1
wild_distance = 0x101000  # is_tame=0

# Range from current_run.txt
range_start = 0x20000000000000000000000000000000000
range_end = 0x40000000000000000000000000000000000

# Target public key
target_pubkey_x = 0x145d2611c823a396ef6712ce0f712f09b9b4f3135e3e0aa3230fb9b6d08d1e16

print("="*80)
print("RECOVERING PRIVATE KEY FROM COLLISION")
print("="*80)
print()
print(f"Tame distance: 0x{tame_distance:x} ({tame_distance:,} jumps)")
print(f"Wild distance: 0x{wild_distance:x} ({wild_distance:,} jumps)")
print(f"Difference:    0x{tame_distance - wild_distance:x} ({tame_distance - wild_distance} jumps)")
print()
print(f"Range start: 0x{range_start:x}")
print(f"Range end:   0x{range_end:x}")
print()

# Tame kangaroos start at: range_start + random_offset (0 to 1,000,000)
# Since we don't know the exact offset, we'll try a range of possibilities

print("Calculating possible private keys...")
print("(Tame kangaroos start at range_start + random offset up to 1,000,000)")
print()

# The most likely case: tame started at range_start (or very close)
# Private_Key = Tame_Start + Tame_Distance - Wild_Distance

candidates = []

# Try different tame start offsets
for offset in range(0, 1000001, 10000):  # Check every 10k offsets
    tame_start = range_start + offset
    private_key = tame_start + tame_distance - wild_distance

    # Check if it's in range
    if range_start <= private_key <= range_end:
        candidates.append((offset, private_key))

print(f"Found {len(candidates)} candidate private keys in range")
print()

# Most likely candidates (smallest offsets)
print("Top 10 most likely private keys:")
print("-" * 80)

for i, (offset, priv_key) in enumerate(candidates[:10]):
    print(f"{i+1}. Offset: {offset:,}")
    print(f"   Private Key: 0x{priv_key:064x}")
    print(f"   Private Key: {priv_key}")
    print()

# The simplest case (offset = 0)
simplest_key = range_start + tame_distance - wild_distance
print("="*80)
print("MOST LIKELY SOLUTION (assuming tame started at range_start):")
print("="*80)
print(f"Private Key (hex): 0x{simplest_key:064x}")
print(f"Private Key (dec): {simplest_key}")
print()

# Calculate WIF format
def private_key_to_wif(private_key, compressed=True):
    """Convert private key to WIF format"""
    # Add 0x80 prefix for mainnet
    extended = b'\x80' + private_key.to_bytes(32, 'big')

    # Add compression flag
    if compressed:
        extended += b'\x01'

    # Double SHA256 for checksum
    checksum = hashlib.sha256(hashlib.sha256(extended).digest()).digest()[:4]

    # Base58 encode
    return base58_encode(extended + checksum)

def base58_encode(data):
    """Encode bytes to base58"""
    alphabet = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz'
    num = int.from_bytes(data, 'big')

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

print("WIF (compressed):  ", private_key_to_wif(simplest_key, compressed=True))
print("WIF (uncompressed):", private_key_to_wif(simplest_key, compressed=False))
print()

print("="*80)
print("TO VERIFY:")
print("="*80)
print("You can verify this private key by:")
print("1. Import it into a Bitcoin wallet")
print("2. Check if it generates the target public key")
print(f"3. Target pubkey X should be: {target_pubkey_x:064x}")
print()
print("If the simple solution doesn't work, the tame kangaroo had a random offset.")
print("You'll need to brute-force offsets 0-1,000,000 and check each one.")
print("="*80)
