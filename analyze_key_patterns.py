#!/usr/bin/env python3
"""
Analyze patterns in solved puzzle keys
Maybe the creator had biases in how they chose keys?
"""

# Some known solved keys (from your prize_keys.txt)
SOLVED_KEYS = {
    21: 0x155555,
    22: 0x22c3ee,
    # Add more from prize_keys.txt
}

print("🔍 ANALYZING SOLVED KEY PATTERNS")
print("=" * 70)

# Let's check your solved puzzles
import re

with open("prize_keys.txt", "r") as f:
    content = f.read()
    
# Extract all private keys
keys = re.findall(r'Private Key \(HEX\): ([0-9a-f]{64})', content)
puzzles = re.findall(r'PUZZLE #(\d+)', content)

print(f"\n📊 Found {len(keys)} solved puzzles\n")

# Analyze patterns
print("Puzzle | Private Key (hex) | Decimal | Bit Density")
print("-" * 70)

for i, (puzzle, key_hex) in enumerate(zip(puzzles[:10], keys[:10])):
    key_int = int(key_hex, 16)
    bit_length = key_int.bit_length()
    ones = bin(key_int).count('1')
    bit_density = ones / bit_length if bit_length > 0 else 0
    
    # Show last 16 hex chars (the meaningful part)
    short_key = key_hex[-16:]
    print(f"{puzzle:3s}    | ...{short_key} | {key_int:>20,} | {bit_density:.2%}")

print(f"\n💡 REALISTIC AI APPROACH:")
print(f"   Train AI on solved keys to find:")
print(f"   • Bit density patterns")
print(f"   • Position biases within ranges")
print(f"   • Statistical anomalies in key selection")
print(f"   • This won't break crypto, but might find puzzle-specific patterns")
