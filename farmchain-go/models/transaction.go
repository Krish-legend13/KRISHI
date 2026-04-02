package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Transaction represents a transaction in the system
type Transaction struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Type        string             `bson:"type" json:"type"` // sale, transfer, verification
	BatchID     string             `bson:"batchId" json:"batchId"`
	ProductID   primitive.ObjectID `bson:"productId" json:"productId"`
	ProductName string             `bson:"productName" json:"productName"`

	// Parties involved
	FromID   string `bson:"fromId" json:"fromId"`
	FromName string `bson:"fromName" json:"fromName"`
	FromRole string `bson:"fromRole" json:"fromRole"`
	ToID     string `bson:"toId" json:"toId"`
	ToName   string `bson:"toName" json:"toName"`
	ToRole   string `bson:"toRole" json:"toRole"`

	// Transaction details
	Quantity    float64 `bson:"quantity" json:"quantity"`
	Unit        string  `bson:"unit" json:"unit"`
	Price       float64 `bson:"price" json:"price"`
	TotalAmount float64 `bson:"totalAmount" json:"totalAmount"`

	// Blockchain
	BlockchainID    string `bson:"blockchainId" json:"blockchainId"`
	BlockNumber     int    `bson:"blockNumber,omitempty" json:"blockNumber,omitempty"`
	TransactionHash string `bson:"transactionHash,omitempty" json:"transactionHash,omitempty"`

	// Location
	Location string `bson:"location,omitempty" json:"location,omitempty"`

	// Status
	Status string `bson:"status" json:"status"` // pending, completed, cancelled
	Notes  string `bson:"notes,omitempty" json:"notes,omitempty"`

	// Timestamps
	CreatedAt   time.Time  `bson:"createdAt" json:"createdAt"`
	CompletedAt *time.Time `bson:"completedAt,omitempty" json:"completedAt,omitempty"`
}

// CreateTransactionInput represents input for creating a transaction
type CreateTransactionInput struct {
	Type     string  `json:"type" binding:"required"`
	BatchID  string  `json:"batchId" binding:"required"`
	ToID     string  `json:"toId" binding:"required"`
	ToName   string  `json:"toName" binding:"required"`
	ToRole   string  `json:"toRole" binding:"required"`
	Quantity float64 `json:"quantity" binding:"required"`
	Price    float64 `json:"price" binding:"required"`
	Location string  `json:"location"`
	Notes    string  `json:"notes"`
}
