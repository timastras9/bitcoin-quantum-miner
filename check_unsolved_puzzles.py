#!/usr/bin/env python3
"""
Find valuable unsolved puzzles harder than Puzzle 24
Focus on those with public keys (fast Kangaroo method)
"""

# Known unsolved puzzles from the Bitcoin puzzle transaction
UNSOLVED_PUZZLES = [
    # Format: (puzzle_num, address, has_public_key, estimated_prize_btc)
    
    # Puzzles 25-70 (no public keys - need brute force)
    (66, "13zb1hQbWVsc2S7ZTZnP2G4undNNpdh5so", False, 6.6),
    (67, "1BY8GQbnueYofwSuFAT3USAhGjPrkxDdW9", False, 6.7),
    (68, "1MVDYgVaSN6iKKEsbzRUAYFrYJadLYZvvZ", False, 6.8),
    (69, "19vkiEajfhuZ8bs8Zu2jgmC6oqZbWqhxhG", False, 6.9),
    (70, "19YZECXj3SxEZMoUeJ1yiPsw8xANe7M7QR", False, 7.0),
    
    # These are the BIG prizes with addresses only (unsolved)
    (71, "1PWo3JeB9jrGwfHDNpdGK54CRas7fsVzXU", False, 7.1),
    (72, "1JTK7s9YVYywfm5XUH7RNhHJH1LshCaRFR", False, 7.2),
    (73, "12VVRNPi4SJqUTsp6FmqDqY5sGosDtysn4", False, 7.3),
    (74, "1NLbHuJebVwUZ1XqDjsAyfTRUPwDQbemfv", False, 7.4),
    (75, "1Fo65aKq8s8iquMt6weF1rku1moWVEd5Ua", False, 7.5),
    (76, "1AoeP37TmHdFh8uN72fu9AqgtLrUwcv2wJ", False, 7.6),
    (77, "1FTpAbQa4h8trvhQXjXnmNhqdiGBd1oraE", False, 7.7),
    (78, "14JHoRAdmJg3XR4RjMDh6Wed6ft6hzbQe9", False, 7.8),
    (79, "19EEC52krRUK1RkUAEZmQdjTyHT7Gp1TYT", False, 7.9),
    (80, "1L8oha63q5h3VRGvBouqSxqKU9dLmvdCqC", False, 8.0),
    
    # Higher puzzles (every 5th)
    (85, "1PXAyUB8ZoH3WD8n5zoAthYjN15yN5CVq5", False, 8.5),
    (90, "1AcAmB6jmtU6AiEcXkmiNE9TNVPsj9DULf", False, 9.0),
    (95, "1EzVHtmbN4fs4MiNk3ppEnKKhsmXYJ4s74", False, 9.5),
    (100, "1HsMJxNiV7TLxmoF6uJNkydxPFDog4NQum", False, 10.0),
]

print("🎯 UNSOLVED BITCOIN PUZZLES (Harder than #24)")
print("=" * 70)
print("\n⚠️  CHALLENGE: None have public keys - all need address checking!")
print("   This means we MUST use brute force (checking addresses)")
print()

btc_price = 45000
print(f"Puzzle | Address | BTC | USD (${btc_price:,}/BTC) | Difficulty")
print("-" * 70)

for num, addr, has_pk, prize in UNSOLVED_PUZZLES:
    difficulty = f"2^{num} range"
    usd_value = prize * btc_price
    pk_status = "✅ PubKey" if has_pk else "❌ Addr only"
    print(f"{num:3d}    | {addr[:20]}... | {prize:4.1f} | ${usd_value:>9,.0f} | {difficulty}")

print()
print("📊 RECOMMENDATION:")
print("   Start with Puzzle 66-70 (easier, still valuable)")
print("   Then move to 74-80 (harder but bigger prizes)")
print()
print("⚡ STRATEGY:")
print("   Use GPU hybrid: EC ops on GPU + address check on CPU")
print("   Expected: ~10-20M keys/sec (1000x faster than pure CPU)")
