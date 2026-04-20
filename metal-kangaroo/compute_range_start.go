package main

import (
	"fmt"
	"math/big"
)

func modInverse(a, m *big.Int) *big.Int {
	return new(big.Int).ModInverse(a, m)
}

func pointDouble(px, py, p *big.Int) (*big.Int, *big.Int) {
	// s = (3 * px^2) / (2 * py) mod p
	s := new(big.Int).Mul(px, px)
	s.Mul(s, big.NewInt(3))
	s.Mul(s, modInverse(new(big.Int).Mul(py, big.NewInt(2)), p))
	s.Mod(s, p)

	// x3 = s^2 - 2 * px mod p
	x3 := new(big.Int).Mul(s, s)
	x3.Sub(x3, new(big.Int).Mul(px, big.NewInt(2)))
	x3.Mod(x3, p)

	// y3 = s * (px - x3) - py mod p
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

	// s = (y2 - y1) / (x2 - x1) mod p
	s := new(big.Int).Sub(y2, y1)
	s.Mul(s, modInverse(new(big.Int).Sub(x2, x1), p))
	s.Mod(s, p)

	// x3 = s^2 - x1 - x2 mod p
	x3 := new(big.Int).Mul(s, s)
	x3.Sub(x3, x1)
	x3.Sub(x3, x2)
	x3.Mod(x3, p)

	// y3 = s * (x1 - x3) - y1 mod p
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

	// Compute 512 * G (range start for Puzzle #10)
	k := big.NewInt(512)
	pubX, pubY := scalarMult(k, Gx, Gy, P)

	fmt.Printf("512 * G:\n")
	fmt.Printf("X: %064x\n", pubX)
	fmt.Printf("Y: %064x\n", pubY)
}
