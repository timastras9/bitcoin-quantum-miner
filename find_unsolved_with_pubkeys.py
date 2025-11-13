#!/usr/bin/env python3
"""
Find unsolved puzzles > 75 that have PUBLIC KEYS
(Public keys make solving ~million times faster via Pollard's Kangaroo)
"""

# Known unsolved puzzles with their details
# Source: Bitcoin puzzle transaction analysis
PUZZLES = {
    # Format: puzzle_num: (address, has_pubkey, status, prize_btc)
    
    # Already solved (up to 70)
    **{i: ("solved", False, "SOLVED", i*0.01) for i in range(1, 71)},
    
    # Unsolved puzzles 71-160
    71: ("1PWo3JeB9jrGwfHDNpdGK54CRas7fsVzXU", False, "UNSOLVED", 7.1),
    72: ("1JTK7s9YVYywfm5XUH7RNhHJH1LshCaRFR", False, "UNSOLVED", 7.2),
    73: ("12VVRNPi4SJqUTsp6FmqDqY5sGosDtysn4", False, "UNSOLVED", 7.3),
    74: ("1NLbHuJebVwUZ1XqDjsAyfTRUPwDQbemfv", False, "UNSOLVED", 7.4),
    75: ("1Fo65aKq8s8iquMt6weF1rku1moWVEd5Ua", False, "UNSOLVED", 7.5),
    76: ("1AoeP37TmHdFh8uN72fu9AqgtLrUwcv2wJ", False, "UNSOLVED", 7.6),
    77: ("1FTpAbQa4h8trvhQXjXnmNhqdiGBd1oraE", False, "UNSOLVED", 7.7),
    78: ("14JHoRAdmJg3XR4RjMDh6Wed6ft6hzbQe9", False, "UNSOLVED", 7.8),
    79: ("19EEC52krRUK1RkUAEZmQdjTyHT7Gp1TYT", False, "UNSOLVED", 7.9),
    80: ("1L8oha63q5h3VRGvBouqSxqKU9dLmvdCqC", False, "UNSOLVED", 8.0),
    
    # Every 5th puzzle
    85: ("1PXAyUB8ZoH3WD8n5zoAthYjN15yN5CVq5", False, "UNSOLVED", 8.5),
    90: ("1AcAmB6jmtU6AiEcXkmiNE9TNVPsj9DULf", False, "UNSOLVED", 9.0),
    95: ("1EzVHtmbN4fs4MiNk3ppEnKKhsmXYJ4s74", False, "UNSOLVED", 9.5),
    100: ("1HsMJxNiV7TLxmoF6uJNkydxPFDog4NQum", False, "UNSOLVED", 10.0),
    105: ("15JhYXn6Mx3oF4Y7PcTAv2wVVAuCFFQNiP", False, "UNSOLVED", 10.5),
    110: ("1JVnST957hGztonaWK6FougdtjxzHzRMMg", False, "UNSOLVED", 11.0),
    115: ("128z5d7nN7PkCuX5qoA4Ys6pmxUYnEy86k", False, "UNSOLVED", 11.5),
    120: ("12jbtzBb54r97TCwW3G1gCFoumpckRAPdY", False, "UNSOLVED", 12.0),
    125: ("19EewAHBGKfdd4P52qH1D9aoFaFiJNmF", False, "UNSOLVED", 12.5),
    130: ("1M1N4p9vnLxVj7HpUXFjXJ4tLBx8GnEeFq", False, "UNSOLVED", 13.0),
    135: ("16RGFo6hjq9ym6Pj7N5H7L1NR1rVPJyw2v", True, "UNSOLVED", 13.5),  # WE HAVE PUBKEY!
    140: ("1JTnW3xW4X2bpwpJfkxMKMLqNADGtJT", False, "UNSOLVED", 14.0),
    145: ("1AgrDtQaTwkEwuQMKMEp6", False, "UNSOLVED", 14.5),
    150: ("1Pj", False, "UNSOLVED", 15.0),
    155: ("1G", False, "UNSOLVED", 15.5),
    160: ("1", False, "UNSOLVED", 16.0),
}

print("🎯 UNSOLVED PUZZLES > 75 (Harder than your solved key)")
print("=" * 70)

# Filter unsolved puzzles > 75
unsolved = [(num, addr, has_pk, prize) 
            for num, (addr, has_pk, status, prize) in PUZZLES.items() 
            if status == "UNSOLVED" and num > 75]

# Separate those with/without public keys
with_pubkey = [p for p in unsolved if p[2]]
without_pubkey = [p for p in unsolved if not p[2]]

print(f"\n✅ PUZZLES WITH PUBLIC KEYS (Fast Kangaroo method):")
print("-" * 70)
if with_pubkey:
    for num, addr, has_pk, prize in with_pubkey:
        btc_price = 45000
        print(f"  Puzzle {num:3d}: {prize:5.1f} BTC (${prize*btc_price:>9,.0f}) - {addr}")
else:
    print("  None with public keys available")

print(f"\n❌ PUZZLES WITHOUT PUBLIC KEYS (Slow brute force):")
print("-" * 70)
for num, addr, has_pk, prize in without_pubkey[:10]:  # Show first 10
    btc_price = 45000
    print(f"  Puzzle {num:3d}: {prize:5.1f} BTC (${prize*btc_price:>9,.0f}) - {addr}")

print(f"\n💡 RECOMMENDATION:")
print(f"   Focus on Puzzle 135 (already running!)")
print(f"   It's the only unsolved puzzle > 75 with a public key")
print(f"   Prize: 13.5 BTC (~$608,000)")
