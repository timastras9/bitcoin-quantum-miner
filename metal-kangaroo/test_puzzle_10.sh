#!/bin/bash
# Test Bitcoin Puzzle #10
# Private Key: 0x3FF (1023)
# Range: 2^9 to 2^10 (512 to 1024)

echo "🧪 Testing Bitcoin Puzzle #10"
echo "Private Key (known): 0x3FF (1023)"
echo "Range: 512 to 1024"
echo ""

# First derive the public key for 0x3FF
cd /Users/tim/bitcoin-quantum-miner/metal-kangaroo

cat > get_puzzle10_pubkey.go <<'EOF'
package main

import (
	"fmt"
	"math/big"
)

func modInverse(a, m *big.Int) *big.Int {
	return new(big.Int).ModInverse(a, m)
}

func pointDouble(px, py, p *big.Int) (*big.Int, *big.Int) {
	s := new(big.Int).Mul(px, px)
	s.Mul(s, big.NewInt(3))
	s.Mul(s, modInverse(new(big.Int).Mul(py, big.NewInt(2)), p))
	s.Mod(s, p)

	x3 := new(big.Int).Mul(s, s)
	x3.Sub(x3, new(big.Int).Mul(px, big.NewInt(2)))
	x3.Mod(x3, p)

	y3 := new(big.Int).Sub(px, x3)
	y3.Mul(s, y3)
	y3.Sub(y3, py)
	y3.Mod(y3, p)

	return x3, y3
}

func pointAdd(x1, y1, x2, y2, p *big.Int) (*big.Int, *big.Int) {
	if x1.Cmp(x2) == 0 && y1.Cmp(y2) == 0 {
		return pointDouble(x1, y1, p)
	}

	s := new(big.Int).Sub(y2, y1)
	s.Mul(s, modInverse(new(big.Int).Sub(x2, x1), p))
	s.Mod(s, p)

	x3 := new(big.Int).Mul(s, s)
	x3.Sub(x3, x1)
	x3.Sub(x3, x2)
	x3.Mod(x3, p)

	y3 := new(big.Int).Sub(x1, x3)
	y3.Mul(s, y3)
	y3.Sub(y3, y1)
	y3.Mod(y3, p)

	return x3, y3
}

func scalarMult(k, gx, gy, p *big.Int) (*big.Int, *big.Int) {
	var rx, ry *big.Int
	qx, qy := new(big.Int).Set(gx), new(big.Int).Set(gy)

	for i := 0; i < k.BitLen(); i++ {
		if k.Bit(i) == 1 {
			if rx == nil {
				rx, ry = new(big.Int).Set(qx), new(big.Int).Set(qy)
			} else {
				rx, ry = pointAdd(rx, ry, qx, qy, p)
			}
		}
		qx, qy = pointDouble(qx, qy, p)
	}

	return rx, ry
}

func main() {
	P, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F", 16)
	Gx, _ := new(big.Int).SetString("79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798", 16)
	Gy, _ := new(big.Int).SetString("483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8", 16)

	// Puzzle #10: Private key = 0x3FF
	privKey := big.NewInt(0x3FF)

	// Calculate public key
	pubX, pubY := scalarMult(privKey, Gx, Gy, P)

	fmt.Printf("Puzzle #10:\n")
	fmt.Printf("Private Key: 0x%064x\n", privKey)
	fmt.Printf("Public Key X: 0x%064x\n", pubX)
	fmt.Printf("Public Key Y: 0x%064x\n", pubY)
	fmt.Printf("\nFor metal-kangaroo config:\n")
	fmt.Printf("Range start: 0x%064x (512)\n", big.NewInt(512))
	fmt.Printf("Range end:   0x%064x (1024)\n", big.NewInt(1024))
}
EOF

go run get_puzzle10_pubkey.go
