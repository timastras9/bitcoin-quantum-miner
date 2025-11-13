package bitcoin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// RPCClient represents a Bitcoin RPC client
type RPCClient struct {
	url      string
	username string
	password string
	client   *http.Client
}

// BlockData represents Bitcoin block information
type BlockData struct {
	Height       int64   `json:"height"`
	Hash         string  `json:"hash"`
	Time         int64   `json:"time"`
	Difficulty   float64 `json:"difficulty"`
	Nonce        uint64  `json:"nonce"`
	TxCount      int     `json:"n_tx"`
	Size         int     `json:"size"`
	Weight       int     `json:"weight"`
	Version      int32   `json:"version"`
	MerkleRoot   string  `json:"merkleroot"`
	Bits         string  `json:"bits"`
	PreviousHash string  `json:"previousblockhash"`
}

// RPCRequest represents a JSON-RPC request
type RPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      string        `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

// RPCResponse represents a JSON-RPC response
type RPCResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *RPCError       `json:"error"`
	ID     string          `json:"id"`
}

// RPCError represents a JSON-RPC error
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NewRPCClient creates a new Bitcoin RPC client
func NewRPCClient(host, username, password string) (*RPCClient, error) {
	return &RPCClient{
		url:      fmt.Sprintf("http://%s", host),
		username: username,
		password: password,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// Close closes the RPC client
func (c *RPCClient) Close() {
	// Nothing to close for HTTP client
}

// call makes an RPC call to the Bitcoin node
func (c *RPCClient) call(method string, params ...interface{}) (json.RawMessage, error) {
	req := RPCRequest{
		JSONRPC: "1.0",
		ID:      "bitcoin-quantum-miner",
		Method:  method,
		Params:  params,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", c.url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.SetBasicAuth(c.username, c.password)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make RPC call: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var rpcResp RPCResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if rpcResp.Error != nil {
		return nil, fmt.Errorf("RPC error: %s (code %d)", rpcResp.Error.Message, rpcResp.Error.Code)
	}

	return rpcResp.Result, nil
}

// GetBlockCount returns the current blockchain height
func (c *RPCClient) GetBlockCount() (int64, error) {
	result, err := c.call("getblockcount")
	if err != nil {
		return 0, err
	}

	var height int64
	if err := json.Unmarshal(result, &height); err != nil {
		return 0, fmt.Errorf("failed to unmarshal block count: %w", err)
	}

	return height, nil
}

// GetBlockHash returns the hash of a block at the given height
func (c *RPCClient) GetBlockHash(height int64) (string, error) {
	result, err := c.call("getblockhash", height)
	if err != nil {
		return "", err
	}

	var hash string
	if err := json.Unmarshal(result, &hash); err != nil {
		return "", fmt.Errorf("failed to unmarshal block hash: %w", err)
	}

	return hash, nil
}

// GetBlock returns detailed block information
func (c *RPCClient) GetBlock(hash string) (*BlockData, error) {
	// verbosity = 1 returns block data with transaction IDs
	result, err := c.call("getblock", hash, 1)
	if err != nil {
		return nil, err
	}

	var block BlockData
	if err := json.Unmarshal(result, &block); err != nil {
		return nil, fmt.Errorf("failed to unmarshal block data: %w", err)
	}

	return &block, nil
}

// GetBlockData fetches complete block data by height
func (c *RPCClient) GetBlockData(height int64) (BlockData, error) {
	hash, err := c.GetBlockHash(height)
	if err != nil {
		return BlockData{}, fmt.Errorf("failed to get block hash: %w", err)
	}

	block, err := c.GetBlock(hash)
	if err != nil {
		return BlockData{}, fmt.Errorf("failed to get block: %w", err)
	}

	return *block, nil
}

// GetDifficulty returns the current mining difficulty
func (c *RPCClient) GetDifficulty() (float64, error) {
	result, err := c.call("getdifficulty")
	if err != nil {
		return 0, err
	}

	var difficulty float64
	if err := json.Unmarshal(result, &difficulty); err != nil {
		return 0, fmt.Errorf("failed to unmarshal difficulty: %w", err)
	}

	return difficulty, nil
}

// GetMiningInfo returns mining-related information
func (c *RPCClient) GetMiningInfo() (map[string]interface{}, error) {
	result, err := c.call("getmininginfo")
	if err != nil {
		return nil, err
	}

	var info map[string]interface{}
	if err := json.Unmarshal(result, &info); err != nil {
		return nil, fmt.Errorf("failed to unmarshal mining info: %w", err)
	}

	return info, nil
}
