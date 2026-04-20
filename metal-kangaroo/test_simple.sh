#!/bin/bash
# Test on Bitcoin Puzzle #10: Private key = 0x3FF (1023 in decimal)
# Range: 2^9 to 2^10 (512 to 1024)

echo "Testing Bitcoin Puzzle #10"
echo "Private Key: 0x3FF (1023)"
echo "Range: 2^9 to 2^10"
echo ""

# First, let's verify the public key for 0x3FF
cd /Users/tim/bitcoin-quantum-miner/metal-kangaroo

cat > test_puzzle_10.go <<'EOF'
package main

import (
	"fmt"
	"math/big"
)

func main() {
	P, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F", 16)
	Gx, _ := new(big.Int).SetString("79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798", 16)
	Gy, _ := new(big.Int).SetString("483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8", 16)

	// Puzzle #10: Private key = 0x3FF
	privKey := big.NewInt(0x3FF)

	// For now just print - full EC mult would be needed
	fmt.Printf("Puzzle #10:\n")
	fmt.Printf("Private Key: 0x%064x\n", privKey)
	fmt.Printf("Private Key (dec): %s\n", privKey.String())
	fmt.Printf("\nRange: 2^9 to 2^10\n")
	fmt.Printf("Start: 0x%064x\n", big.NewInt(512))
	fmt.Printf("End:   0x%064x\n", big.NewInt(1024))
}
EOF

go run test_puzzle_10.go
