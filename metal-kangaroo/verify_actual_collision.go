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
	fmt.Println("VERIFYING ACTUAL COLLISION FROM metal-kangaroo")
	fmt.Println("=" + string(make([]byte, 79)))
	fmt.Println()

	// Target public key (what we're searching for - Bitcoin puzzle #66)
	targetX, _ := new(big.Int).SetString("145d2611c823a396ef6712ce0f712f09b9b4f3135e3e0aa3230fb9b6d08d1e16", 16)

	// Private key calculated from collision (FULL 256 bits)
	privateKey, _ := new(big.Int).SetString("00000000000000000000000000000200000000000000000000000000000a358e", 16)

	fmt.Printf("Target Public Key X: 0x%064x\n", targetX)
	fmt.Printf("Private Key:         0x%064x\n", privateKey)
	fmt.Println()

	// Calculate public key from private key
	G := &Point{X: Gx, Y: Gy}
	publicKey := scalarMult(privateKey, G)

	if publicKey == nil {
		fmt.Println("❌ ERROR: Scalar multiplication returned nil")
		return
	}

	fmt.Printf("Calculated Public Key:\n")
	fmt.Printf("  X: 0x%064x\n", publicKey.X)
	fmt.Printf("  Y: 0x%064x\n", publicKey.Y)
	fmt.Println()

	// Check if X coordinates match
	if publicKey.X.Cmp(targetX) == 0 {
		fmt.Println("✅ SUCCESS! Private key verification PASSED!")
		fmt.Println()
		fmt.Println("The private key correctly generates the target public key!")
		fmt.Println("This is the solution to Bitcoin puzzle #66!")
		fmt.Println()

		// Generate WIF
		wifCompressed := privateKeyToWIF(privateKey, true)
		wifUncompressed := privateKeyToWIF(privateKey, false)

		fmt.Println("Private Key Formats:")
		fmt.Println("-------------------")
		fmt.Printf("Hex:                0x%064x\n", privateKey)
		fmt.Printf("Decimal:            %s\n", privateKey.String())
		fmt.Println("WIF (compressed):  ", wifCompressed)
		fmt.Println("WIF (uncompressed):", wifUncompressed)
		fmt.Println()

		// Generate address
		addressCompressed := publicKeyToAddress(publicKey, true)
		addressUncompressed := publicKeyToAddress(publicKey, false)

		fmt.Println("Bitcoin Addresses:")
		fmt.Println("-----------------")
		fmt.Println("Compressed:  ", addressCompressed)
		fmt.Println("Uncompressed:", addressUncompressed)

	} else {
		fmt.Println("❌ VERIFICATION FAILED!")
		fmt.Printf("Expected X: 0x%064x\n", targetX)
		fmt.Printf("Got X:      0x%064x\n", publicKey.X)
		fmt.Println()
		fmt.Println("The private key does NOT match the target public key.")
		fmt.Println("This means the collision detection or private key calculation has an error.")
	}

	fmt.Println()
	fmt.Println("=" + string(make([]byte, 79)))
}
