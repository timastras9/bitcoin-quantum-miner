#!/usr/bin/env python3
"""
Verify if the recovered private key generates the target public key.
"""

# secp256k1 parameters
P = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F
N = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141
Gx = 0x79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798
Gy = 0x483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8

def mod_inverse(a, m):
    """Extended Euclidean algorithm"""
    if a < 0:
        a = (a % m + m) % m
    g, x, _ = extended_gcd(a, m)
    if g != 1:
        raise Exception('Modular inverse does not exist')
    return x % m

def extended_gcd(a, b):
    if a == 0:
        return b, 0, 1
    gcd, x1, y1 = extended_gcd(b % a, a)
    x = y1 - (b // a) * x1
    y = x1
    return gcd, x, y

def point_add(p1, p2):
    """Add two elliptic curve points"""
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
            return None

    s = ((y2 - y1) * mod_inverse(x2 - x1, P)) % P
    x3 = (s * s - x1 - x2) % P
    y3 = (s * (x1 - x3) - y1) % P

    return (x3, y3)

def point_double(p):
    """Double an elliptic curve point"""
    if p is None:
        return None

    x, y = p
    s = ((3 * x * x) * mod_inverse(2 * y, P)) % P
    x3 = (s * s - 2 * x) % P
    y3 = (s * (x - x3) - y) % P

    return (x3, y3)

def scalar_mult(k, point):
    """Multiply point by scalar using double-and-add"""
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

def verify_private_key(private_key, target_x, offset=0):
    """Verify if private_key generates target_x"""
    # Calculate public key
    public_key = scalar_mult(private_key, (Gx, Gy))

    if public_key is None:
        return False, None

    pub_x, pub_y = public_key

    match = (pub_x == target_x)

    if match:
        print(f"✅ MATCH FOUND! Offset: {offset:,}")
        print(f"   Private Key: 0x{private_key:064x}")
        print(f"   Public Key X: 0x{pub_x:064x}")
        print(f"   Public Key Y: 0x{pub_y:064x}")
        return True, (pub_x, pub_y)
    else:
        return False, (pub_x, pub_y)

# Target from collision
target_pubkey_x = 0x145d2611c823a396ef6712ce0f712f09b9b4f3135e3e0aa3230fb9b6d08d1e16

# Collision data
range_start = 0x20000000000000000000000000000000000
tame_distance = 0x101020
wild_distance = 0x101000

print("="*80)
print("VERIFYING PRIVATE KEY FROM COLLISION")
print("="*80)
print()

# Test the simplest case first (offset = 0)
print("Testing simplest case (tame started at range_start)...")
simple_key = range_start + tame_distance - wild_distance
success, pubkey = verify_private_key(simple_key, target_pubkey_x, 0)

if success:
    print("\n🎉 SUCCESS! The private key is correct!")
    print(f"\nPrivate Key (hex): 0x{simple_key:064x}")
    print(f"Private Key (dec): {simple_key}")
else:
    print(f"\n❌ Simple case failed.")
    print(f"   Got X:      0x{pubkey[0]:064x}")
    print(f"   Expected X: 0x{target_pubkey_x:064x}")
    print()
    print("Trying different tame start offsets (0 to 1,000,000)...")
    print("This may take a minute...")
    print()

    # Try different offsets
    found = False
    for offset in range(0, 1000001):
        if offset % 10000 == 0:
            print(f"  Progress: {offset:,} / 1,000,000")

        tame_start = range_start + offset
        private_key = tame_start + tame_distance - wild_distance

        success, pubkey = verify_private_key(private_key, target_pubkey_x, offset)
        if success:
            found = True
            break

    if not found:
        print("\n❌ No matching private key found in offset range 0-1,000,000")
        print("   The collision may be from a test range, not the actual puzzle.")

print()
print("="*80)
