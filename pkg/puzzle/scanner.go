package puzzle

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"sync"
	"time"

	"golang.org/x/crypto/ripemd160"
)

// Puzzle represents a Bitcoin puzzle challenge
type Puzzle struct {
	Number      int
	Address     string
	StartRange  *big.Int
	EndRange    *big.Int
	Reward      float64 // BTC
	PublicKeyX  *big.Int
	PublicKeyY  *big.Int
}

// Scanner scans a range for puzzle solutions
type Scanner struct {
	Puzzle      *Puzzle
	Workers     int
	KeysPerSec  uint64
	TotalScanned uint64
	mutex       sync.Mutex
}

// ScanResult contains a potential solution
type ScanResult struct {
	PrivateKey  *big.Int
	PublicKeyX  *big.Int
	PublicKeyY  *big.Int
	Address     string
	Compressed  bool
	Found       bool
	WIF         string // Wallet Import Format
}

// Bitcoin puzzle addresses (known puzzles still unsolved)
var KnownPuzzles = []Puzzle{
	{
		Number:     66,
		Address:    "13zb1hQbWVsc2S7ZTZnP2G4undNNpdh5so",
		StartRange: new(big.Int).Lsh(big.NewInt(1), 65),  // 2^65
		EndRange:   new(big.Int).Lsh(big.NewInt(1), 66),  // 2^66
		Reward:     6.6,
	},
	{
		Number:     67,
		Address:    "1BY8GQbnueYofwSuFAT3USAhGjPrkxDdW9",
		StartRange: new(big.Int).Lsh(big.NewInt(1), 66),
		EndRange:   new(big.Int).Lsh(big.NewInt(1), 67),
		Reward:     6.7,
	},
	{
		Number:     68,
		Address:    "1MVDYgVaSN6iKKEsbzRUAYFrYJadLYZvvZ",
		StartRange: new(big.Int).Lsh(big.NewInt(1), 67),
		EndRange:   new(big.Int).Lsh(big.NewInt(1), 68),
		Reward:     6.8,
	},
	{
		Number:     69,
		Address:    "19vkiEajfhuZ8bs8Zu2jgmC6oqZbWqhxhG",
		StartRange: new(big.Int).Lsh(big.NewInt(1), 68),
		EndRange:   new(big.Int).Lsh(big.NewInt(1), 69),
		Reward:     6.9,
	},
	{
		Number:     70,
		Address:    "19YZECXj3SxEZMoUeJ1yiPsw8xANe7M7QR",
		StartRange: new(big.Int).Lsh(big.NewInt(1), 69),
		EndRange:   new(big.Int).Lsh(big.NewInt(1), 70),
		Reward:     7.0,
	},
}

// secp256k1 curve parameters
var (
	secp256k1N, _ = new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)
	secp256k1P, _ = new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F", 16)
	secp256k1Gx, _ = new(big.Int).SetString("79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798", 16)
	secp256k1Gy, _ = new(big.Int).SetString("483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8", 16)
)

// NewScanner creates a new puzzle scanner
func NewScanner(puzzle *Puzzle, workers int) *Scanner {
	return &Scanner{
		Puzzle:  puzzle,
		Workers: workers,
	}
}

// PrivateKeyToPublicKey derives public key from private key using secp256k1
func PrivateKeyToPublicKey(privateKey *big.Int) (*big.Int, *big.Int) {
	// Point multiplication: pubKey = privateKey * G
	// Using double-and-add algorithm

	px, py := new(big.Int).Set(secp256k1Gx), new(big.Int).Set(secp256k1Gy)
	qx, qy := big.NewInt(0), big.NewInt(0)

	// Binary representation of private key
	bits := privateKey.BitLen()

	for i := bits - 1; i >= 0; i-- {
		// Double
		qx, qy = pointDouble(qx, qy)

		// Add if bit is set
		if privateKey.Bit(i) == 1 {
			if qx.Sign() == 0 && qy.Sign() == 0 {
				qx, qy = new(big.Int).Set(px), new(big.Int).Set(py)
			} else {
				qx, qy = pointAdd(qx, qy, px, py)
			}
		}
	}

	return qx, qy
}

// pointDouble doubles a point on secp256k1
func pointDouble(x, y *big.Int) (*big.Int, *big.Int) {
	if y.Sign() == 0 {
		return big.NewInt(0), big.NewInt(0)
	}

	// s = (3*x^2) / (2*y) mod p
	three := big.NewInt(3)
	x2 := new(big.Int).Mul(x, x)
	x2.Mul(x2, three)
	x2.Mod(x2, secp256k1P)

	y2 := new(big.Int).Lsh(y, 1)
	y2Inv := new(big.Int).ModInverse(y2, secp256k1P)

	s := new(big.Int).Mul(x2, y2Inv)
	s.Mod(s, secp256k1P)

	// x3 = s^2 - 2*x mod p
	s2 := new(big.Int).Mul(s, s)
	x3 := new(big.Int).Sub(s2, x)
	x3.Sub(x3, x)
	x3.Mod(x3, secp256k1P)

	// y3 = s*(x - x3) - y mod p
	y3 := new(big.Int).Sub(x, x3)
	y3.Mul(s, y3)
	y3.Sub(y3, y)
	y3.Mod(y3, secp256k1P)

	return x3, y3
}

// pointAdd adds two points on secp256k1
func pointAdd(x1, y1, x2, y2 *big.Int) (*big.Int, *big.Int) {
	if x1.Sign() == 0 && y1.Sign() == 0 {
		return new(big.Int).Set(x2), new(big.Int).Set(y2)
	}
	if x2.Sign() == 0 && y2.Sign() == 0 {
		return new(big.Int).Set(x1), new(big.Int).Set(y1)
	}
	if x1.Cmp(x2) == 0 {
		if y1.Cmp(y2) == 0 {
			return pointDouble(x1, y1)
		}
		return big.NewInt(0), big.NewInt(0)
	}

	// s = (y2 - y1) / (x2 - x1) mod p
	dy := new(big.Int).Sub(y2, y1)
	dx := new(big.Int).Sub(x2, x1)
	dxInv := new(big.Int).ModInverse(dx, secp256k1P)

	s := new(big.Int).Mul(dy, dxInv)
	s.Mod(s, secp256k1P)

	// x3 = s^2 - x1 - x2 mod p
	s2 := new(big.Int).Mul(s, s)
	x3 := new(big.Int).Sub(s2, x1)
	x3.Sub(x3, x2)
	x3.Mod(x3, secp256k1P)

	// y3 = s*(x1 - x3) - y1 mod p
	y3 := new(big.Int).Sub(x1, x3)
	y3.Mul(s, y3)
	y3.Sub(y3, y1)
	y3.Mod(y3, secp256k1P)

	return x3, y3
}

// AddPoints is the exported version of pointAdd for use by other packages
func AddPoints(x1, y1, x2, y2 *big.Int) (*big.Int, *big.Int) {
	return pointAdd(x1, y1, x2, y2)
}

// DecompressPublicKey decompresses a public key from X coordinate and prefix
// prefix: 0x02 for even Y, 0x03 for odd Y
// Returns (X, Y) coordinates on secp256k1 curve
func DecompressPublicKey(xHex string, prefix byte) (*big.Int, *big.Int, error) {
	x, ok := new(big.Int).SetString(xHex, 16)
	if !ok {
		return nil, nil, fmt.Errorf("invalid hex string for X coordinate")
	}

	// Curve equation: y² = x³ + 7 (mod p)
	// Calculate y² = x³ + 7 mod p
	x3 := new(big.Int).Exp(x, big.NewInt(3), secp256k1P)
	ySq := new(big.Int).Add(x3, big.NewInt(7))
	ySq.Mod(ySq, secp256k1P)

	// For secp256k1, p % 4 = 3, so we can use: y = (y²)^((p+1)/4) mod p
	exp := new(big.Int).Add(secp256k1P, big.NewInt(1))
	exp.Div(exp, big.NewInt(4))
	y := new(big.Int).Exp(ySq, exp, secp256k1P)

	// Check if we need the other root
	// If y is even and we want odd (prefix 0x03), or y is odd and we want even (prefix 0x02),
	// then use p - y instead
	yIsEven := y.Bit(0) == 0
	wantEven := prefix == 0x02

	if yIsEven != wantEven {
		y = new(big.Int).Sub(secp256k1P, y)
	}

	// Verify the point is on the curve
	yCheck := new(big.Int).Exp(y, big.NewInt(2), secp256k1P)
	if yCheck.Cmp(ySq) != 0 {
		return nil, nil, fmt.Errorf("decompressed point not on curve")
	}

	return x, y, nil
}

// PublicKeyToAddress converts public key to Bitcoin address
func PublicKeyToAddress(pubX, pubY *big.Int, compressed bool) string {
	var pubKeyBytes []byte

	if compressed {
		// Compressed: 02/03 + x coordinate
		pubKeyBytes = make([]byte, 33)
		if pubY.Bit(0) == 0 {
			pubKeyBytes[0] = 0x02
		} else {
			pubKeyBytes[0] = 0x03
		}
		copy(pubKeyBytes[1:], pubX.Bytes())
	} else {
		// Uncompressed: 04 + x + y
		pubKeyBytes = make([]byte, 65)
		pubKeyBytes[0] = 0x04
		copy(pubKeyBytes[1:33], pubX.Bytes())
		copy(pubKeyBytes[33:], pubY.Bytes())
	}

	// SHA256
	sha := sha256.Sum256(pubKeyBytes)

	// RIPEMD160
	ripemd := ripemd160.New()
	ripemd.Write(sha[:])
	hash160 := ripemd.Sum(nil)

	// Add version byte (0x00 for mainnet)
	versioned := append([]byte{0x00}, hash160...)

	// Double SHA256 for checksum
	checksum1 := sha256.Sum256(versioned)
	checksum2 := sha256.Sum256(checksum1[:])

	// Add checksum
	address := append(versioned, checksum2[:4]...)

	// Base58 encode
	return base58Encode(address)
}

// PrivateKeyToWIF converts private key to Wallet Import Format
func PrivateKeyToWIF(privateKey *big.Int, compressed bool) string {
	// Start with version byte (0x80 for mainnet)
	keyBytes := privateKey.Bytes()

	// Ensure 32 bytes
	if len(keyBytes) < 32 {
		padding := make([]byte, 32-len(keyBytes))
		keyBytes = append(padding, keyBytes...)
	}

	payload := append([]byte{0x80}, keyBytes...)

	// Add compression flag if compressed
	if compressed {
		payload = append(payload, 0x01)
	}

	// Double SHA256 for checksum
	checksum1 := sha256.Sum256(payload)
	checksum2 := sha256.Sum256(checksum1[:])

	// Append checksum (first 4 bytes)
	wif := append(payload, checksum2[:4]...)

	return base58Encode(wif)
}

// base58Encode encodes bytes to Base58
func base58Encode(input []byte) string {
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

	// Convert to big int
	x := new(big.Int).SetBytes(input)

	// Encode
	answer := make([]byte, 0, len(input)*2)
	zero := big.NewInt(0)
	fiftyEight := big.NewInt(58)

	for x.Cmp(zero) > 0 {
		mod := new(big.Int)
		x.DivMod(x, fiftyEight, mod)
		answer = append(answer, alphabet[mod.Int64()])
	}

	// Add leading zeros
	for _, b := range input {
		if b == 0 {
			answer = append(answer, alphabet[0])
		} else {
			break
		}
	}

	// Reverse
	for i := 0; i < len(answer)/2; i++ {
		answer[i], answer[len(answer)-1-i] = answer[len(answer)-1-i], answer[i]
	}

	return string(answer)
}

// ScanRange scans a range of private keys for puzzle solution
func (s *Scanner) ScanRange(start, end *big.Int) *ScanResult {
	fmt.Printf("🔍 Scanning puzzle #%d (%s)\n", s.Puzzle.Number, s.Puzzle.Address)
	fmt.Printf("💰 Reward: %.1f BTC\n", s.Puzzle.Reward)
	fmt.Printf("📊 Range: %s to %s\n", start.Text(16), end.Text(16))
	fmt.Printf("🔢 Total keys: %s\n\n", new(big.Int).Sub(end, start).String())

	startTime := time.Now()
	key := new(big.Int).Set(start)
	one := big.NewInt(1)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	count := uint64(0)

	for key.Cmp(end) < 0 {
		// Derive public key and address
		pubX, pubY := PrivateKeyToPublicKey(key)

		// Try both compressed and uncompressed
		for _, compressed := range []bool{true, false} {
			address := PublicKeyToAddress(pubX, pubY, compressed)

			if address == s.Puzzle.Address {
				wif := PrivateKeyToWIF(key, compressed)
				return &ScanResult{
					PrivateKey: new(big.Int).Set(key),
					PublicKeyX: pubX,
					PublicKeyY: pubY,
					Address:    address,
					Compressed: compressed,
					WIF:        wif,
					Found:      true,
				}
			}
		}

		count++
		s.TotalScanned++

		// Progress update
		select {
		case <-ticker.C:
			elapsed := time.Since(startTime).Seconds()
			keysPerSec := float64(count) / elapsed
			progress := float64(new(big.Int).Sub(key, start).Uint64()) / float64(new(big.Int).Sub(end, start).Uint64()) * 100

			fmt.Printf("⚡ %.0f keys/sec | 📈 %.4f%% | 🔑 %d scanned | ⏱️  %.1fs\n",
				keysPerSec, progress, count, elapsed)
		default:
		}

		key.Add(key, one)
	}

	return &ScanResult{Found: false}
}

// Start begins scanning with multiple workers
func (s *Scanner) Start(chunkSize int64) *ScanResult {
	// Split range into chunks for workers
	chunk := big.NewInt(chunkSize)

	current := new(big.Int).Set(s.Puzzle.StartRange)

	for current.Cmp(s.Puzzle.EndRange) < 0 {
		end := new(big.Int).Add(current, chunk)
		if end.Cmp(s.Puzzle.EndRange) > 0 {
			end = s.Puzzle.EndRange
		}

		result := s.ScanRange(current, end)
		if result.Found {
			return result
		}

		current.Set(end)
	}

	return &ScanResult{Found: false}
}
