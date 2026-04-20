package main

import (
	"fmt"
	"math/big"
)

func main() {
	// secp256k1 parameters
	P, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F", 16)

	// X coordinate from puzzle #135
	X, _ := new(big.Int).SetString("145d2611c823a396ef6712ce0f712f09b9b4f3135e3e0aa3230fb9b6d08d1e16", 16)

	// Calculate y^2 = x^3 + 7 (mod P)
	x3 := new(big.Int).Exp(X, big.NewInt(3), P)
	y2 := new(big.Int).Add(x3, big.NewInt(7))
	y2.Mod(y2, P)

	// Calculate sqrt(y^2) mod P using Tonelli-Shanks or P's special form
	// For secp256k1, P = 2^256 - 2^32 - 977, we can use: y = y2^((P+1)/4) mod P
	exp := new(big.Int).Add(P, big.NewInt(1))
	exp.Div(exp, big.NewInt(4))
	Y := new(big.Int).Exp(y2, exp, P)

	// Check if Y is even (for prefix 02) or odd (for prefix 03)
	if new(big.Int).Mod(Y, big.NewInt(2)).Cmp(big.NewInt(0)) != 0 {
		// Y is odd, negate it to get the even Y
		Y.Sub(P, Y)
	}

	fmt.Printf("X: %064x\n", X)
	fmt.Printf("Y: %064x\n", Y)

	// Verify: y^2 = x^3 + 7 (mod P)
	ySquared := new(big.Int).Exp(Y, big.NewInt(2), P)
	if ySquared.Cmp(y2) == 0 {
		fmt.Println("\n✅ Y coordinate is correct!")
	} else {
		fmt.Println("\n❌ Y coordinate verification failed!")
	}
}
