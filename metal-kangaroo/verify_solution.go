package main

import (
	"crypto/sha256"
	"fmt"
	"math/big"

	"golang.org/x/crypto/ripemd160"
)

// secp256k1 curve parameters
var (
	// Field prime
	P, _ = new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F", 16)
	// Curve order
	N, _ = new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)
	// Generator point
	Gx, _ = new(big.Int).SetString("79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798", 16)
	Gy, _ = new(big.Int).SetString("483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8", 16)
)

type Point struct {
	X, Y *big.Int
}

func modInverse(a, m *big.Int) *big.Int {
	return new(big.Int).ModInverse(a, m)
}

func pointAdd(p1, p2 *Point) *Point {
	if p1 == nil {
		return p2
	}
	if p2 == nil {
		return p1
	}

	x1, y1 := p1.X, p1.Y
	x2, y2 := p2.X, p2.Y

	if x1.Cmp(x2) == 0 {
		if y1.Cmp(y2) == 0 {
			return pointDouble(p1)
		}
		return nil // Point at infinity
	}

	// s = (y2 - y1) / (x2 - x1) mod P
	dy := new(big.Int).Sub(y2, y1)
	dx := new(big.Int).Sub(x2, x1)
	s := new(big.Int).Mul(dy, modInverse(dx, P))
	s.Mod(s, P)

	// x3 = s^2 - x1 - x2 mod P
	x3 := new(big.Int).Mul(s, s)
	x3.Sub(x3, x1)
	x3.Sub(x3, x2)
	x3.Mod(x3, P)

	// y3 = s(x1 - x3) - y1 mod P
	y3 := new(big.Int).Sub(x1, x3)
	y3.Mul(s, y3)
	y3.Sub(y3, y1)
	y3.Mod(y3, P)

	return &Point{X: x3, Y: y3}
}

func pointDouble(p *Point) *Point {
	if p == nil {
		return nil
	}

	x, y := p.X, p.Y

	// s = (3 * x^2) / (2 * y) mod P
	num := new(big.Int).Mul(x, x)
	num.Mul(num, big.NewInt(3))

	den := new(big.Int).Mul(y, big.NewInt(2))

	s := new(big.Int).Mul(num, modInverse(den, P))
	s.Mod(s, P)

	// x3 = s^2 - 2*x mod P
	x3 := new(big.Int).Mul(s, s)
	x3.Sub(x3, new(big.Int).Mul(x, big.NewInt(2)))
	x3.Mod(x3, P)

	// y3 = s(x - x3) - y mod P
	y3 := new(big.Int).Sub(x, x3)
	y3.Mul(s, y3)
	y3.Sub(y3, y)
	y3.Mod(y3, P)

	return &Point{X: x3, Y: y3}
}

func scalarMult(k *big.Int, point *Point) *Point {
	if k.Sign() == 0 {
		return nil
	}
	if k.Cmp(big.NewInt(1)) == 0 {
		return &Point{X: new(big.Int).Set(point.X), Y: new(big.Int).Set(point.Y)}
	}

	result := (*Point)(nil)
	addend := &Point{X: new(big.Int).Set(point.X), Y: new(big.Int).Set(point.Y)}
	kCopy := new(big.Int).Set(k)

	for kCopy.Sign() > 0 {
		if new(big.Int).And(kCopy, big.NewInt(1)).Sign() != 0 {
			result = pointAdd(result, addend)
		}
		addend = pointDouble(addend)
		kCopy.Rsh(kCopy, 1)
	}

	return result
}

func verifyPrivateKey(privateKey, targetX *big.Int, offset int64) (bool, *Point) {
	G := &Point{X: Gx, Y: Gy}
	publicKey := scalarMult(privateKey, G)

	if publicKey == nil {
		return false, nil
	}

	match := publicKey.X.Cmp(targetX) == 0

	if match {
		fmt.Printf("✅ MATCH FOUND! Offset: %d\n", offset)
		fmt.Printf("   Private Key: 0x%064x\n", privateKey)
		fmt.Printf("   Public Key X: 0x%064x\n", publicKey.X)
		fmt.Printf("   Public Key Y: 0x%064x\n", publicKey.Y)
	}

	return match, publicKey
}

func privateKeyToWIF(privKey *big.Int, compressed bool) string {
	// Add 0x80 prefix for mainnet
	extended := append([]byte{0x80}, privKey.Bytes()...)

	// Pad to 32 bytes if needed
	if len(extended) < 33 {
		padding := make([]byte, 33-len(extended))
		extended = append([]byte{0x80}, append(padding, privKey.Bytes()...)...)
	}

	// Add compression flag
	if compressed {
		extended = append(extended, 0x01)
	}

	// Double SHA256 for checksum
	hash1 := sha256.Sum256(extended)
	hash2 := sha256.Sum256(hash1[:])
	checksum := hash2[:4]

	// Append checksum
	extended = append(extended, checksum...)

	// Base58 encode
	return base58Encode(extended)
}

func base58Encode(data []byte) string {
	alphabet := "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

	// Convert to big int
	num := new(big.Int).SetBytes(data)

	// Encode
	encoded := ""
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)

	for num.Cmp(zero) > 0 {
		num.DivMod(num, base, mod)
		encoded = string(alphabet[mod.Int64()]) + encoded
	}

	// Add '1' for each leading zero byte
	for _, b := range data {
		if b == 0 {
			encoded = "1" + encoded
		} else {
			break
		}
	}

	return encoded
}

func publicKeyToAddress(pubkey *Point, compressed bool) string {
	var pubKeyBytes []byte

	if compressed {
		// Compressed: 02/03 + x coordinate
		prefix := byte(0x02)
		if new(big.Int).Mod(pubkey.Y, big.NewInt(2)).Cmp(big.NewInt(1)) == 0 {
			prefix = 0x03
		}
		xBytes := pubkey.X.Bytes()
		// Pad to 32 bytes
		if len(xBytes) < 32 {
			padding := make([]byte, 32-len(xBytes))
			xBytes = append(padding, xBytes...)
		}
		pubKeyBytes = append([]byte{prefix}, xBytes...)
	} else {
		// Uncompressed: 04 + x + y
		xBytes := pubkey.X.Bytes()
		yBytes := pubkey.Y.Bytes()
		if len(xBytes) < 32 {
			padding := make([]byte, 32-len(xBytes))
			xBytes = append(padding, xBytes...)
		}
		if len(yBytes) < 32 {
			padding := make([]byte, 32-len(yBytes))
			yBytes = append(padding, yBytes...)
		}
		pubKeyBytes = append([]byte{0x04}, xBytes...)
		pubKeyBytes = append(pubKeyBytes, yBytes...)
	}

	// SHA256
	sha := sha256.Sum256(pubKeyBytes)

	// RIPEMD160
	ripe := ripemd160.New()
	ripe.Write(sha[:])
	hash160 := ripe.Sum(nil)

	// Add version byte (0x00 for mainnet)
	versioned := append([]byte{0x00}, hash160...)

	// Double SHA256 for checksum
	hash1 := sha256.Sum256(versioned)
	hash2 := sha256.Sum256(hash1[:])
	checksum := hash2[:4]

	// Append checksum and base58 encode
	address := append(versioned, checksum...)
	return base58Encode(address)
}

func main() {
	fmt.Println("=" + string(make([]byte, 79)))
	fmt.Println("VERIFYING PRIVATE KEY FROM COLLISION (Go)")
	fmt.Println("=" + string(make([]byte, 79)))
	fmt.Println()

	// Target from collision
	targetX, _ := new(big.Int).SetString("145d2611c823a396ef6712ce0f712f09b9b4f3135e3e0aa3230fb9b6d08d1e16", 16)

	// Collision data
	rangeStart, _ := new(big.Int).SetString("20000000000000000000000000000000000", 16)
	tameDistance, _ := new(big.Int).SetString("101020", 16)
	wildDistance, _ := new(big.Int).SetString("101000", 16)

	// Calculate private key: range_start + tame_distance - wild_distance
	fmt.Println("Testing simplest case (tame started at range_start)...")

	privateKey := new(big.Int).Add(rangeStart, tameDistance)
	privateKey.Sub(privateKey, wildDistance)

	success, pubkey := verifyPrivateKey(privateKey, targetX, 0)

	if success {
		fmt.Println("\n🎉 SUCCESS! The private key is correct!")
		fmt.Printf("\nPrivate Key (hex): 0x%064x\n", privateKey)
		fmt.Printf("Private Key (dec): %s\n", privateKey.String())
		fmt.Println()

		// Generate WIF
		wifCompressed := privateKeyToWIF(privateKey, true)
		wifUncompressed := privateKeyToWIF(privateKey, false)

		fmt.Println("WIF (compressed):  ", wifCompressed)
		fmt.Println("WIF (uncompressed):", wifUncompressed)
		fmt.Println()

		// Generate address
		address := publicKeyToAddress(pubkey, true)
		fmt.Println("Bitcoin Address:   ", address)

	} else {
		fmt.Println("\n❌ Simple case failed.")
		if pubkey != nil {
			fmt.Printf("   Got X:      0x%064x\n", pubkey.X)
		}
		fmt.Printf("   Expected X: 0x%064x\n", targetX)
		fmt.Println()
		fmt.Println("Trying different tame start offsets (0 to 1,000,000)...")
		fmt.Println("This will be FAST with Go!")
		fmt.Println()

		// Try different offsets
		found := false
		for offset := int64(0); offset <= 1000000; offset++ {
			if offset%100000 == 0 {
				fmt.Printf("  Progress: %d / 1,000,000\n", offset)
			}

			tameStart := new(big.Int).Add(rangeStart, big.NewInt(offset))
			testKey := new(big.Int).Add(tameStart, tameDistance)
			testKey.Sub(testKey, wildDistance)

			success, pubkey := verifyPrivateKey(testKey, targetX, offset)
			if success {
				found = true

				fmt.Println("\n🎉 SUCCESS! The private key is correct!")
				fmt.Printf("\nPrivate Key (hex): 0x%064x\n", testKey)
				fmt.Printf("Private Key (dec): %s\n", testKey.String())
				fmt.Println()

				wifCompressed := privateKeyToWIF(testKey, true)
				wifUncompressed := privateKeyToWIF(testKey, false)

				fmt.Println("WIF (compressed):  ", wifCompressed)
				fmt.Println("WIF (uncompressed):", wifUncompressed)
				fmt.Println()

				address := publicKeyToAddress(pubkey, true)
				fmt.Println("Bitcoin Address:   ", address)

				break
			}
		}

		if !found {
			fmt.Println("\n❌ No matching private key found in offset range 0-1,000,000")
			fmt.Println("   The collision may be from a test range, not the actual puzzle.")
		}
	}

	fmt.Println()
	fmt.Println("=" + string(make([]byte, 79)))
}
