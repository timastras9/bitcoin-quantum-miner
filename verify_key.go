package main

import (
	"fmt"
	"math/big"
	"bitcoin-quantum-miner/pkg/puzzle"
)

func main() {
	// The key you provided
	keyHex := "0000000000000000000000000000000000000000000004c5ce114686a1336e07"
	k := new(big.Int)
	k.SetString(keyHex, 16)
	
	fmt.Printf("Private Key (HEX): %064x\n", k)
	fmt.Printf("Private Key (DEC): %s\n", k.String())
	
	// Generate public key and address
	pubX, pubY := puzzle.PrivateKeyToPublicKey(k)
	fmt.Printf("Public Key X: %064x\n", pubX)
	fmt.Printf("Public Key Y: %064x\n", pubY)
	
	// Generate both compressed and uncompressed addresses
	addrUncompressed := puzzle.PublicKeyToAddress(pubX, pubY, false)
	addrCompressed := puzzle.PublicKeyToAddress(pubX, pubY, true)
	
	fmt.Printf("\nBitcoin Address (uncompressed): %s\n", addrUncompressed)
	fmt.Printf("Bitcoin Address (compressed):   %s\n", addrCompressed)
	
	fmt.Printf("\nExpected Puzzle 75 address: 1Fo65aKq8s8iquMt6weF1rku1moWVEd5Ua\n")
}
