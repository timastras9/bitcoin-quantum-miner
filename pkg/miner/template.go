package miner

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"

	"bitcoin-quantum-miner/pkg/bitcoin"
)

// Transaction represents a Bitcoin transaction from mempool
type Transaction struct {
	TxID   string  // Transaction ID (hex)
	Size   int     // Size in bytes
	Fee    int64   // Fee in satoshis
	FeeRate float64 // Fee per byte (sat/vB)
	RawTx  []byte  // Raw transaction data
}

// BlockTemplate represents a candidate block to mine
type BlockTemplate struct {
	Version       int32
	PreviousHash  string
	MerkleRoot    string
	Time          uint32
	Bits          string
	Nonce         uint32
	Transactions  []Transaction
	Height        int64
	Target        []byte
	Coinbase      []byte
}

// MerkleTree builds merkle root from transactions
func BuildMerkleRoot(txIDs []string) (string, error) {
	if len(txIDs) == 0 {
		return "", fmt.Errorf("no transactions")
	}

	// Convert hex txids to bytes
	hashes := make([][]byte, len(txIDs))
	for i, txid := range txIDs {
		hash, err := hex.DecodeString(txid)
		if err != nil {
			return "", fmt.Errorf("invalid txid: %w", err)
		}
		// Reverse bytes (Bitcoin uses little-endian)
		for j := 0; j < len(hash)/2; j++ {
			hash[j], hash[len(hash)-1-j] = hash[len(hash)-1-j], hash[j]
		}
		hashes[i] = hash
	}

	// Build merkle tree
	for len(hashes) > 1 {
		// If odd number, duplicate last hash
		if len(hashes)%2 == 1 {
			hashes = append(hashes, hashes[len(hashes)-1])
		}

		nextLevel := make([][]byte, len(hashes)/2)
		for i := 0; i < len(hashes); i += 2 {
			// Concatenate pair and double-SHA256
			combined := append(hashes[i], hashes[i+1]...)
			hash1 := sha256.Sum256(combined)
			hash2 := sha256.Sum256(hash1[:])
			nextLevel[i/2] = hash2[:]
		}
		hashes = nextLevel
	}

	// Reverse back to big-endian for display
	root := hashes[0]
	for i := 0; i < len(root)/2; i++ {
		root[i], root[len(root)-1-i] = root[len(root)-1-i], root[i]
	}

	return hex.EncodeToString(root), nil
}

// CreateCoinbaseTx creates coinbase transaction
func CreateCoinbaseTx(height int64, minerAddress string, reward int64, extraNonce uint32) ([]byte, string, error) {
	// Simplified coinbase - in production use proper transaction building
	coinbase := make([]byte, 0, 100)

	// Version (4 bytes)
	version := make([]byte, 4)
	binary.LittleEndian.PutUint32(version, 1)
	coinbase = append(coinbase, version...)

	// Input count (1 input)
	coinbase = append(coinbase, 0x01)

	// Previous output (null for coinbase)
	coinbase = append(coinbase, make([]byte, 32)...) // null hash
	coinbase = append(coinbase, 0xff, 0xff, 0xff, 0xff) // null index

	// Script length
	scriptSig := buildCoinbaseScriptSig(height, extraNonce)
	coinbase = append(coinbase, byte(len(scriptSig)))
	coinbase = append(coinbase, scriptSig...)

	// Sequence
	coinbase = append(coinbase, 0xff, 0xff, 0xff, 0xff)

	// Output count (1 output)
	coinbase = append(coinbase, 0x01)

	// Output value (block reward + fees)
	value := make([]byte, 8)
	binary.LittleEndian.PutUint64(value, uint64(reward))
	coinbase = append(coinbase, value...)

	// Output script (simplified P2PKH to miner address)
	// In production: parse address and create proper scriptPubKey
	outputScript := []byte{0x76, 0xa9, 0x14} // OP_DUP OP_HASH160 <20 bytes> OP_EQUALVERIFY OP_CHECKSIG
	outputScript = append(outputScript, make([]byte, 20)...) // placeholder address hash
	outputScript = append(outputScript, 0x88, 0xac)

	coinbase = append(coinbase, byte(len(outputScript)))
	coinbase = append(coinbase, outputScript...)

	// Locktime
	coinbase = append(coinbase, 0x00, 0x00, 0x00, 0x00)

	// Calculate TXID (double SHA256)
	hash1 := sha256.Sum256(coinbase)
	hash2 := sha256.Sum256(hash1[:])

	// Reverse for display
	txid := hash2[:]
	for i := 0; i < len(txid)/2; i++ {
		txid[i], txid[len(txid)-1-i] = txid[len(txid)-1-i], txid[i]
	}

	return coinbase, hex.EncodeToString(txid), nil
}

func buildCoinbaseScriptSig(height int64, extraNonce uint32) []byte {
	script := make([]byte, 0, 32)

	// Block height (BIP34)
	heightBytes := encodeHeight(height)
	script = append(script, byte(len(heightBytes)))
	script = append(script, heightBytes...)

	// Extra nonce for uniqueness
	nonceBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(nonceBytes, extraNonce)
	script = append(script, nonceBytes...)

	// Arbitrary data
	script = append(script, []byte("/Bitcoin-Quantum-AI-Miner/")...)

	return script
}

func encodeHeight(height int64) []byte {
	if height == 0 {
		return []byte{0}
	}

	result := make([]byte, 0, 8)
	for height > 0 {
		result = append(result, byte(height&0xff))
		height >>= 8
	}
	return result
}

// SelectTransactions uses AI/heuristics to select optimal transactions
func SelectTransactions(mempool []Transaction, maxWeight int) []Transaction {
	// Sort by fee rate (descending)
	sorted := make([]Transaction, len(mempool))
	copy(sorted, mempool)

	// Simple insertion sort by fee rate
	for i := 1; i < len(sorted); i++ {
		key := sorted[i]
		j := i - 1
		for j >= 0 && sorted[j].FeeRate < key.FeeRate {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}

	// Greedy selection up to weight limit
	selected := make([]Transaction, 0)
	totalWeight := 0

	for _, tx := range sorted {
		if totalWeight+tx.Size <= maxWeight {
			selected = append(selected, tx)
			totalWeight += tx.Size
		}
	}

	return selected
}

// CreateBlockTemplate builds a block template ready for mining
func CreateBlockTemplate(client *bitcoin.RPCClient, minerAddress string) (*BlockTemplate, error) {
	// Get blockchain info
	height, err := client.GetBlockCount()
	if err != nil {
		return nil, fmt.Errorf("failed to get block count: %w", err)
	}

	// Get previous block
	prevBlock, err := client.GetBlockData(height)
	if err != nil {
		return nil, fmt.Errorf("failed to get previous block: %w", err)
	}

	// In production: fetch mempool transactions via RPC
	// For now: create template with just coinbase

	// Create coinbase transaction
	blockReward := int64(625000000) // 6.25 BTC in satoshis
	coinbaseTx, coinbaseTxID, err := CreateCoinbaseTx(height+1, minerAddress, blockReward, uint32(time.Now().Unix()))
	if err != nil {
		return nil, fmt.Errorf("failed to create coinbase: %w", err)
	}

	// Build merkle root (just coinbase for now)
	merkleRoot, err := BuildMerkleRoot([]string{coinbaseTxID})
	if err != nil {
		return nil, fmt.Errorf("failed to build merkle root: %w", err)
	}

	template := &BlockTemplate{
		Version:      0x20000000, // Version 2 with BIP34
		PreviousHash: prevBlock.Hash,
		MerkleRoot:   merkleRoot,
		Time:         uint32(time.Now().Unix()),
		Bits:         prevBlock.Bits,
		Nonce:        0,
		Height:       height + 1,
		Coinbase:     coinbaseTx,
		Transactions: []Transaction{},
	}

	return template, nil
}
