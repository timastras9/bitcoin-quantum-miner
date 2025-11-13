package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// KeyDataset stores address/pubkey/privkey relationships
type KeyRecord struct {
	PrivateKey  string `json:"private_key"`  // Hex
	PublicKeyX  string `json:"public_key_x"` // Hex
	PublicKeyY  string `json:"public_key_y"` // Hex
	Address     string `json:"address"`
	Compressed  bool   `json:"compressed"`
}

func main() {
	fmt.Println("🔑 Generating Bitcoin Key Dataset for AI Training")
	fmt.Println("==================================================\n")

	count := 100000
	fmt.Printf("Generating %d random Bitcoin addresses...\n\n", count)

	records := make([]KeyRecord, 0, count)
	startTime := time.Now()

	for i := 0; i < count; i++ {
		// Generate random private key (256-bit)
		privateKey := generateRandomPrivateKey()

		// Derive public key
		pubX, pubY := puzzle.PrivateKeyToPublicKey(privateKey)

		// Generate address (try compressed first)
		compressed := i%2 == 0 // Alternate between compressed/uncompressed
		address := puzzle.PublicKeyToAddress(pubX, pubY, compressed)

		record := KeyRecord{
			PrivateKey: privateKey.Text(16),
			PublicKeyX: pubX.Text(16),
			PublicKeyY: pubY.Text(16),
			Address:    address,
			Compressed: compressed,
		}

		records = append(records, record)

		if (i+1)%10000 == 0 {
			elapsed := time.Since(startTime).Seconds()
			rate := float64(i+1) / elapsed
			fmt.Printf("Generated %d/%d (%.0f keys/sec)\n", i+1, count, rate)
		}
	}

	fmt.Printf("\n✅ Generated %d records in %.1f seconds\n\n", count, time.Since(startTime).Seconds())

	// Save to JSON
	fmt.Println("💾 Saving dataset...")

	os.MkdirAll("data/keys", 0755)

	// Save full dataset
	fullFile := "data/keys/bitcoin_keys_100k.json"
	if err := saveJSON(fullFile, records); err != nil {
		fmt.Printf("❌ Failed to save: %v\n", err)
		os.Exit(1)
	}

	// Split into train/test
	trainSize := 90000
	trainRecords := records[:trainSize]
	testRecords := records[trainSize:]

	trainFile := "data/keys/bitcoin_keys_train.json"
	testFile := "data/keys/bitcoin_keys_test.json"

	if err := saveJSON(trainFile, trainRecords); err != nil {
		fmt.Printf("❌ Failed to save train: %v\n", err)
		os.Exit(1)
	}

	if err := saveJSON(testFile, testRecords); err != nil {
		fmt.Printf("❌ Failed to save test: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Saved full dataset: %s (%d records)\n", fullFile, len(records))
	fmt.Printf("✅ Saved training set: %s (%d records)\n", trainFile, len(trainRecords))
	fmt.Printf("✅ Saved test set: %s (%d records)\n", testFile, len(testRecords))

	// Sample records
	fmt.Println("\n📊 Sample Records:")
	for i := 0; i < 3; i++ {
		r := records[i]
		fmt.Printf("\nRecord %d:\n", i+1)
		fmt.Printf("  Address: %s\n", r.Address)
		fmt.Printf("  Private Key: %s\n", r.PrivateKey[:16]+"...")
		fmt.Printf("  Public Key X: %s\n", r.PublicKeyX[:16]+"...")
		fmt.Printf("  Compressed: %v\n", r.Compressed)
	}

	fmt.Println("\n🎯 Dataset ready for AI training!")
	fmt.Println("Next: Train AI to predict private keys from addresses")
}

func generateRandomPrivateKey() *big.Int {
	// Generate random 256-bit number
	max := new(big.Int).Lsh(big.NewInt(1), 256)

	// Random bytes
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		panic(fmt.Sprintf("Failed to generate random number: %v", err))
	}

	// Ensure it's not zero and within secp256k1 order
	secp256k1N, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)

	if n.Cmp(big.NewInt(0)) == 0 || n.Cmp(secp256k1N) >= 0 {
		// Recurse to get valid key
		return generateRandomPrivateKey()
	}

	return n
}

func saveJSON(filename string, data interface{}) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}
