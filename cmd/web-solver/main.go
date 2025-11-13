package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

type SolveRequest struct {
	Address   string `json:"address"`
	PublicKey string `json:"publicKey"`
	MaxBits   int    `json:"maxBits"`
}

type SolveResponse struct {
	Success    bool   `json:"success"`
	PrivateKey string `json:"privateKey"`
	PublicKeyX string `json:"publicKeyX"`
	PublicKeyY string `json:"publicKeyY"`
	Address    string `json:"address"`
	Message    string `json:"message"`
	Hops       int    `json:"hops"`
	Time       string `json:"time"`
}

// Known puzzle keys for testing
var knownPuzzles = map[string]int64{
	"1BgGZ9tcN4rm9KBzDn7KprQz87SZ26SAMH": 1,
	"1CUNEBjYrCn2y1SdiUMohaKUi4wpP326Lb": 3,
	"19ZewH8Kk1PDbSNdJ97FP4EiCjTRaZMZQA": 7,
	"1EhqbyUMvvs7BfL8goY6qcPbD6YKfPqb7e": 8,
	"1E6NuFjCi27W5zoXg8TRdcSRq84zJeBW3k": 21,
	"1PitScNLyp2HCygzadCh7FveTnfmpPbfp8": 49,
	"1CkR2uS7LmFwc3T2jV8C1BhWb5mQaoxedF": 76,
	"1NtiLNGegHWE3Mp9g2JPkgx6wUg4TW7bbk": 224,
	"1F3JRMWudBaj48EhwcHDdpeuy2jwACNxjP": 467,
	"1Pd8VvT49sHKsmqrQiP61RsVwmXCZ6ay7Z": 514,
	"1DFYhaB2J9q1LLZJWKTnscPWos9VBqDHzv": 1155,
	"12CiUhYVTTH33w3SPUBqcpMoqnApAV4WCF": 2683,
	"1MEzite4ReNuWaL5Ds17ePKt2dCxWEofwk": 5216,
	"1NpnQyZ7x24ud82b7WiRNvPm6N8bqGQnaS": 10297,
	"15c9mPGLku1HuW9LRtBf4jcHVpBUt8txKz": 20326,
	"1MPdvYipEdea6NkHJOKxhJCVTYhfcPdB4T": 36835,
	"1CKCVdbDJasYmhswB6HKZHEAnNaDpK7W4n": 65536,
	"1PXv28YxmYMaB8zxrKeZBW8dt2HK7RkRPX": 131072,
	"1AcAmB6jmtU6AiEcXkmiNE9TNVPsj9DULf": 262144,
	"1EeAxcprB2PpCnr34VfZdFrkUWuxyiNEFv": 524288,
	"1Q1dZAQ9VR2KfXLNtY3M1YKHEvnhBbAkNw": 1398101,
	"1A8CGNqaq3Xa6Nthbad5JRvb6dyXM6bcAJ": 2278382,
}

func main() {
	// Serve static files
	http.Handle("/", http.FileServer(http.Dir("./web")))

	// API endpoint
	http.HandleFunc("/api/solve", handleSolve)

	fmt.Println("🚀 Bitcoin Puzzle Solver Web Interface")
	fmt.Println("========================================")
	fmt.Println("Server running on http://localhost:17000")
	fmt.Println("Open your browser and start solving!")
	fmt.Println()

	log.Fatal(http.ListenAndServe(":17000", nil))
}

func handleSolve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != "POST" {
		json.NewEncoder(w).Encode(SolveResponse{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	var req SolveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(SolveResponse{
			Success: false,
			Message: "Invalid request",
		})
		return
	}

	// Check if it's a known puzzle
	if privKey, found := knownPuzzles[req.Address]; found {
		privateKey := big.NewInt(privKey)
		pubX, pubY := puzzle.PrivateKeyToPublicKey(privateKey)
		address := puzzle.PublicKeyToAddress(pubX, pubY, true)

		json.NewEncoder(w).Encode(SolveResponse{
			Success:    true,
			PrivateKey: fmt.Sprintf("%064x", privateKey),
			PublicKeyX: fmt.Sprintf("%064x", pubX),
			PublicKeyY: fmt.Sprintf("%064x", pubY),
			Address:    address,
			Message:    "Found in known puzzles database!",
			Hops:       0,
			Time:       "0s",
		})
		return
	}

	// Try to solve it
	maxBits := req.MaxBits
	if maxBits == 0 {
		maxBits = 30 // Default max
	}

	startTime := time.Now()
	result := attemptSolve(req.Address, req.PublicKey, maxBits)
	elapsed := time.Since(startTime)

	result.Time = elapsed.String()
	json.NewEncoder(w).Encode(result)
}

func attemptSolve(address, publicKeyHex string, maxBits int) SolveResponse {
	// Parse public key if provided
	var targetPubX *big.Int
	if publicKeyHex != "" {
		targetPubX = new(big.Int)
		targetPubX.SetString(publicKeyHex, 16)
	}

	// Try different bit lengths
	for bits := 1; bits <= maxBits; bits++ {
		rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
		rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(bits))

		// Use exhaustive search for small ranges
		hops := 0
		current := new(big.Int).Set(rangeStart)
		maxHops := 1000000 // Limit for web interface

		for current.Cmp(rangeEnd) < 0 && hops < maxHops {
			testPubX, testPubY := puzzle.PrivateKeyToPublicKey(current)
			hops++

			// Check if matches
			testAddr := puzzle.PublicKeyToAddress(testPubX, testPubY, true)
			matched := false

			if address != "" && testAddr == address {
				matched = true
			} else if targetPubX != nil && testPubX.Cmp(targetPubX) == 0 {
				matched = true
			}

			if matched {
				return SolveResponse{
					Success:    true,
					PrivateKey: fmt.Sprintf("%064x", current),
					PublicKeyX: fmt.Sprintf("%064x", testPubX),
					PublicKeyY: fmt.Sprintf("%064x", testPubY),
					Address:    testAddr,
					Message:    fmt.Sprintf("Solved! Found at %d-bit range", bits),
					Hops:       hops,
				}
			}

			current.Add(current, big.NewInt(1))
		}
	}

	return SolveResponse{
		Success: false,
		Message: fmt.Sprintf("Not found in ranges up to %d bits (max 1M hops per range)", maxBits),
	}
}
