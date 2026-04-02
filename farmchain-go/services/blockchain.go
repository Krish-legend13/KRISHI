package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// Block represents a block in the blockchain
type Block struct {
	Index        int                    `json:"index"`
	Timestamp    time.Time              `json:"timestamp"`
	Data         map[string]interface{} `json:"data"`
	PreviousHash string                 `json:"previousHash"`
	Hash         string                 `json:"hash"`
	Nonce        int                    `json:"nonce"`
}

// Blockchain represents the chain
type Blockchain struct {
	Blocks []Block
	mu     sync.RWMutex
	mode   string // "demo" or "ganache"
}

var (
	chain *Blockchain
	once  sync.Once
)

// GetBlockchain returns the singleton blockchain instance
func GetBlockchain() *Blockchain {
	once.Do(func() {
		mode := os.Getenv("BLOCKCHAIN_MODE")
		if mode == "" {
			mode = "demo"
		}

		chain = &Blockchain{
			Blocks: []Block{createGenesisBlock()},
			mode:   mode,
		}

		// Initialize Ganache if enabled
		if mode == "ganache" {
			if err := InitGanache(); err != nil {
				fmt.Printf("Warning: Failed to initialize Ganache, falling back to demo mode: %v\n", err)
				chain.mode = "demo"
			}
		}
	})
	return chain
}

// createGenesisBlock creates the first block
func createGenesisBlock() Block {
	genesisData := map[string]interface{}{
		"message": "FarmChain Genesis Block",
		"created": time.Now().Format(time.RFC3339),
	}

	block := Block{
		Index:        0,
		Timestamp:    time.Now(),
		Data:         genesisData,
		PreviousHash: "0",
		Nonce:        0,
	}

	block.Hash = calculateHash(block)
	return block
}

// calculateHash generates hash for a block
func calculateHash(block Block) string {
	record := fmt.Sprintf("%d%s%v%s%d",
		block.Index,
		block.Timestamp.Format(time.RFC3339),
		block.Data,
		block.PreviousHash,
		block.Nonce,
	)

	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

// AddBlock adds a new block to the blockchain
func (bc *Blockchain) AddBlock(data map[string]interface{}) (Block, error) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	prevBlock := bc.Blocks[len(bc.Blocks)-1]

	newBlock := Block{
		Index:        prevBlock.Index + 1,
		Timestamp:    time.Now(),
		Data:         data,
		PreviousHash: prevBlock.Hash,
		Nonce:        0,
	}

	newBlock.Hash = calculateHash(newBlock)
	bc.Blocks = append(bc.Blocks, newBlock)

	return newBlock, nil
}

// RegisterProduct adds a product to the blockchain
func (bc *Blockchain) RegisterProduct(batchID, farmerID, productName string, price float64, additionalData map[string]interface{}) (Block, error) {
	data := map[string]interface{}{
		"type":        "PRODUCT_REGISTRATION",
		"batchId":     batchID,
		"farmerId":    farmerID,
		"productName": productName,
		"price":       price,
		"timestamp":   time.Now().Format(time.RFC3339),
	}

	// Merge additional data
	for k, v := range additionalData {
		data[k] = v
	}

	return bc.AddBlock(data)
}

// VerifyProduct checks if a product exists in the blockchain
func (bc *Blockchain) VerifyProduct(batchID string) (bool, *Block) {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	for i := len(bc.Blocks) - 1; i >= 0; i-- {
		block := bc.Blocks[i]
		if bid, ok := block.Data["batchId"].(string); ok && bid == batchID {
			return true, &block
		}
	}

	return false, nil
}

// GetBlock retrieves a block by index
func (bc *Blockchain) GetBlock(index int) (*Block, error) {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if index < 0 || index >= len(bc.Blocks) {
		return nil, fmt.Errorf("block index out of range")
	}

	return &bc.Blocks[index], nil
}

// IsChainValid validates the entire blockchain
func (bc *Blockchain) IsChainValid() bool {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	for i := 1; i < len(bc.Blocks); i++ {
		currentBlock := bc.Blocks[i]
		previousBlock := bc.Blocks[i-1]

		// Verify current block's hash
		if currentBlock.Hash != calculateHash(currentBlock) {
			return false
		}

		// Verify link to previous block
		if currentBlock.PreviousHash != previousBlock.Hash {
			return false
		}
	}

	return true
}

// GetChainLength returns the number of blocks
func (bc *Blockchain) GetChainLength() int {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	return len(bc.Blocks)
}

// GetLatestBlock returns the most recent block
func (bc *Blockchain) GetLatestBlock() Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	return bc.Blocks[len(bc.Blocks)-1]
}

// GetFullChain returns the entire blockchain
func (bc *Blockchain) GetFullChain() []Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	// Return a copy to prevent external modifications
	chainCopy := make([]Block, len(bc.Blocks))
	copy(chainCopy, bc.Blocks)
	return chainCopy
}

// GetProductHistory gets all blockchain entries for a product
func (bc *Blockchain) GetProductHistory(batchID string) []Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	var history []Block

	for _, block := range bc.Blocks {
		if bid, ok := block.Data["batchId"].(string); ok && bid == batchID {
			history = append(history, block)
		}
	}

	return history
}

// AddTransaction adds a transaction to the blockchain
func (bc *Blockchain) AddTransaction(txType, batchID, fromID, toID string, amount float64) (Block, error) {
	data := map[string]interface{}{
		"type":      txType,
		"batchId":   batchID,
		"from":      fromID,
		"to":        toID,
		"amount":    amount,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	return bc.AddBlock(data)
}

// ExportChain exports the blockchain as JSON
func (bc *Blockchain) ExportChain() ([]byte, error) {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	return json.MarshalIndent(bc.Blocks, "", "  ")
}

// GetStats returns blockchain statistics
func (bc *Blockchain) GetStats() map[string]interface{} {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	return map[string]interface{}{
		"totalBlocks":  len(bc.Blocks),
		"isValid":      bc.IsChainValid(),
		"latestBlock":  bc.Blocks[len(bc.Blocks)-1].Index,
		"genesisBlock": bc.Blocks[0].Hash,
	}
}
