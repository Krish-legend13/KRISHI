package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Product represents a product in the supply chain
type Product struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	BatchID     string             `bson:"batchId" json:"batchId" binding:"required"`
	Name        string             `bson:"name" json:"name" binding:"required"`
	Category    string             `bson:"category" json:"category" binding:"required"`
	Quantity    float64            `bson:"quantity" json:"quantity" binding:"required"`
	Unit        string             `bson:"unit" json:"unit" binding:"required"`
	FarmerID    primitive.ObjectID `bson:"farmerId" json:"farmerId"`
	FarmerName  string             `bson:"farmerName" json:"farmerName"`
	FarmerPhone string             `bson:"farmerPhone" json:"farmerPhone"`
	Village     string             `bson:"village" json:"village"`
	HarvestDate time.Time          `bson:"harvestDate" json:"harvestDate"`

	// Pricing
	BasePrice    float64      `bson:"basePrice" json:"basePrice"`
	CurrentPrice float64      `bson:"currentPrice" json:"currentPrice"`
	PriceHistory []PricePoint `bson:"priceHistory,omitempty" json:"priceHistory,omitempty"`

	// Quality
	Grade          string   `bson:"grade,omitempty" json:"grade,omitempty"`
	IsOrganic      bool     `bson:"isOrganic" json:"isOrganic"`
	Certifications []string `bson:"certifications,omitempty" json:"certifications,omitempty"`

	// Blockchain
	BlockchainID    string `bson:"blockchainId" json:"blockchainId"`
	BlockNumber     int    `bson:"blockNumber,omitempty" json:"blockNumber,omitempty"`
	TransactionHash string `bson:"transactionHash,omitempty" json:"transactionHash,omitempty"`
	ChainVerified   bool   `bson:"chainVerified" json:"chainVerified"`

	// Supply Chain
	CurrentStatus string       `bson:"currentStatus" json:"currentStatus"`
	Location      Location     `bson:"location,omitempty" json:"location,omitempty"`
	SupplyChain   []SupplyStep `bson:"supplyChain,omitempty" json:"supplyChain,omitempty"`

	// QR Code
	QRCode string `bson:"qrCode" json:"qrCode"`

	// Reviews & Rating
	Rating       float64  `bson:"rating" json:"rating"`
	TotalReviews int      `bson:"totalReviews" json:"totalReviews"`
	Reviews      []Review `bson:"reviews,omitempty" json:"reviews,omitempty"`

	// Photos
	Images []string `bson:"images,omitempty" json:"images,omitempty"`

	// Metadata
	IsActive  bool       `bson:"isActive" json:"isActive"`
	IsSold    bool       `bson:"isSold" json:"isSold"`
	SoldAt    *time.Time `bson:"soldAt,omitempty" json:"soldAt,omitempty"`
	SoldTo    string     `bson:"soldTo,omitempty" json:"soldTo,omitempty"`
	CreatedAt time.Time  `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time  `bson:"updatedAt" json:"updatedAt"`
}

// PricePoint represents a price at a point in time
type PricePoint struct {
	Price     float64   `bson:"price" json:"price"`
	Actor     string    `bson:"actor" json:"actor"`
	Role      string    `bson:"role" json:"role"`
	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
	Markup    float64   `bson:"markup,omitempty" json:"markup,omitempty"`
}

// SupplyStep represents a step in supply chain
type SupplyStep struct {
	Step      string    `bson:"step" json:"step"`
	Actor     string    `bson:"actor" json:"actor"`
	ActorID   string    `bson:"actorId" json:"actorId"`
	Location  string    `bson:"location" json:"location"`
	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
	PricePaid float64   `bson:"pricePaid,omitempty" json:"pricePaid,omitempty"`
	Notes     string    `bson:"notes,omitempty" json:"notes,omitempty"`
}

// Review represents a consumer review
type Review struct {
	ReviewerID   string    `bson:"reviewerId" json:"reviewerId"`
	ReviewerName string    `bson:"reviewerName" json:"reviewerName"`
	Rating       float64   `bson:"rating" json:"rating"`
	Comment      string    `bson:"comment,omitempty" json:"comment,omitempty"`
	Timestamp    time.Time `bson:"timestamp" json:"timestamp"`
}

// RegisterProductInput represents input for product registration
type RegisterProductInput struct {
	Name        string    `json:"name" binding:"required"`
	Category    string    `json:"category" binding:"required"`
	Quantity    float64   `json:"quantity" binding:"required"`
	Unit        string    `json:"unit" binding:"required"`
	BasePrice   float64   `json:"basePrice" binding:"required"`
	HarvestDate time.Time `json:"harvestDate" binding:"required"`
	Grade       string    `json:"grade"`
	IsOrganic   bool      `json:"isOrganic"`
	Images      []string  `json:"images"`
}

// VerifyProductResponse represents blockchain verification response
type VerifyProductResponse struct {
	Success      bool             `json:"success"`
	Product      *Product         `json:"product"`
	Blockchain   BlockchainInfo   `json:"blockchain"`
	SupplyChain  []SupplyStep     `json:"supplyChain"`
	Transparency TransparencyInfo `json:"transparency"`
}

// BlockchainInfo represents blockchain verification details
type BlockchainInfo struct {
	Verified        bool      `json:"verified"`
	BlockNumber     int       `json:"blockNumber"`
	BlockchainID    string    `json:"blockchainId"`
	TransactionHash string    `json:"transactionHash"`
	Timestamp       time.Time `json:"timestamp"`
	IsValid         bool      `json:"isValid"`
}

// TransparencyInfo shows price breakdown
type TransparencyInfo struct {
	FarmerShare      float64 `json:"farmerShare"`
	FarmerPercentage float64 `json:"farmerPercentage"`
	RetailPrice      float64 `json:"retailPrice"`
	MiddlemanCut     float64 `json:"middlemanCut"`
	FairnessScore    float64 `json:"fairnessScore"` // 0-10 scale
	IsFairTrade      bool    `json:"isFairTrade"`
}
