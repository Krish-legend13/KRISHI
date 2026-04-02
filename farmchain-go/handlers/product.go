package handlers

import (
	"farmchain/middleware"
	"farmchain/models"
	"farmchain/services"
	"farmchain/utils"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// In-memory storage for products (replace with MongoDB in production)
var (
	products   = make(map[string]*models.Product) // key: batchID
	blockchain = services.GetBlockchain()
)

// RegisterProduct handles product registration by farmers
func RegisterProduct(c *gin.Context) {
	var input models.RegisterProductInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid input",
			"message": err.Error(),
		})
		return
	}

	// Get farmer info from context
	userID, phone, name, role, exists := middleware.GetUserFromContext(c)
	if !exists || role != "farmer" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Only farmers can register products",
		})
		return
	}

	// Get farmer details
	farmer, exists := farmers[phone]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Farmer not found",
		})
		return
	}

	// Generate unique batch ID
	batchID := utils.GenerateBatchID(name, input.Name)

	// Check if batch ID already exists (unlikely but possible)
	if _, exists := products[batchID]; exists {
		batchID = utils.GenerateBatchID(name, input.Name) // Try again
	}

	// Generate QR code
	qrCode, err := services.GenerateProductQR(batchID, "http://localhost:5001")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate QR code",
			"message": err.Error(),
		})
		return
	}

	// Create product
	product := &models.Product{
		ID:            primitive.NewObjectID(),
		BatchID:       batchID,
		Name:          input.Name,
		Category:      input.Category,
		Quantity:      input.Quantity,
		Unit:          input.Unit,
		FarmerID:      farmer.ID,
		FarmerName:    farmer.Name,
		FarmerPhone:   farmer.Phone,
		Village:       farmer.Village,
		HarvestDate:   input.HarvestDate,
		BasePrice:     input.BasePrice,
		CurrentPrice:  input.BasePrice,
		Grade:         input.Grade,
		IsOrganic:     input.IsOrganic || farmer.IsOrganic,
		QRCode:        qrCode,
		CurrentStatus: "REGISTERED",
		IsActive:      true,
		IsSold:        false,
		Rating:        0,
		TotalReviews:  0,
		Images:        input.Images,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Add certifications if organic
	if product.IsOrganic && len(farmer.Certifications) > 0 {
		product.Certifications = farmer.Certifications
	}

	// Register on blockchain
	blockchainData := map[string]interface{}{
		"batchId":     batchID,
		"productName": input.Name,
		"farmerId":    userID,
		"farmerName":  name,
		"village":     farmer.Village,
		"quantity":    input.Quantity,
		"unit":        input.Unit,
		"price":       input.BasePrice,
		"isOrganic":   product.IsOrganic,
		"harvestDate": input.HarvestDate.Format("2006-01-02"),
	}

	block, err := blockchain.RegisterProduct(
		batchID,
		userID,
		input.Name,
		input.BasePrice,
		blockchainData,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to register on blockchain",
			"message": err.Error(),
		})
		return
	}

	// Update product with blockchain info
	product.BlockchainID = block.Hash
	product.BlockNumber = block.Index
	product.TransactionHash = block.Hash
	product.ChainVerified = true

	// Add initial price history
	product.PriceHistory = []models.PricePoint{
		{
			Price:     input.BasePrice,
			Actor:     name,
			Role:      "farmer",
			Timestamp: time.Now(),
			Markup:    0,
		},
	}

	// Add supply chain entry
	product.SupplyChain = []models.SupplyStep{
		{
			Step:      "REGISTERED",
			Actor:     name,
			ActorID:   userID,
			Location:  farmer.Village,
			Timestamp: time.Now(),
			PricePaid: input.BasePrice,
			Notes:     "Product registered on FarmChain",
		},
	}

	// Store product
	products[batchID] = product

	// Update farmer stats
	farmer.TotalSales++
	farmer.UpdatedAt = time.Now()

	// Send SMS notification to farmer
	_ = smsService.SendProductRegistrationSMS(farmer.Phone, input.Name, batchID)

	// Return success
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Product registered successfully on blockchain",
		"data": gin.H{
			"product": gin.H{
				"id":         product.ID.Hex(),
				"batchId":    product.BatchID,
				"name":       product.Name,
				"category":   product.Category,
				"quantity":   product.Quantity,
				"unit":       product.Unit,
				"price":      product.BasePrice,
				"farmerName": product.FarmerName,
				"village":    product.Village,
				"isOrganic":  product.IsOrganic,
				"qrCode":     product.QRCode,
				"createdAt":  product.CreatedAt,
			},
			"blockchain": gin.H{
				"blockNumber": block.Index,
				"blockHash":   block.Hash,
				"verified":    true,
				"timestamp":   block.Timestamp,
			},
			"verification": gin.H{
				"url":    "http://localhost:5001/api/products/verify/" + batchID,
				"qrCode": product.QRCode,
			},
		},
	})
}

// GetProducts lists all products with optional filters
func GetProducts(c *gin.Context) {
	// Get query parameters for filtering
	category := c.Query("category")
	farmerName := c.Query("farmer")
	village := c.Query("village")
	isOrganic := c.Query("organic")
	status := c.Query("status")

	var filteredProducts []*models.Product

	for _, product := range products {
		// Apply filters
		if category != "" && !strings.EqualFold(product.Category, category) {
			continue
		}
		if farmerName != "" && !strings.Contains(strings.ToLower(product.FarmerName), strings.ToLower(farmerName)) {
			continue
		}
		if village != "" && !strings.Contains(strings.ToLower(product.Village), strings.ToLower(village)) {
			continue
		}
		if isOrganic == "true" && !product.IsOrganic {
			continue
		}
		if status != "" && !strings.EqualFold(product.CurrentStatus, status) {
			continue
		}

		filteredProducts = append(filteredProducts, product)
	}

	// Convert to response format
	var productList []gin.H
	for _, p := range filteredProducts {
		productList = append(productList, gin.H{
			"id":          p.ID.Hex(),
			"batchId":     p.BatchID,
			"name":        p.Name,
			"category":    p.Category,
			"quantity":    p.Quantity,
			"unit":        p.Unit,
			"price":       p.CurrentPrice,
			"farmerName":  p.FarmerName,
			"village":     p.Village,
			"isOrganic":   p.IsOrganic,
			"rating":      p.Rating,
			"status":      p.CurrentStatus,
			"harvestDate": p.HarvestDate,
			"createdAt":   p.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(productList),
		"filters": gin.H{
			"category": category,
			"farmer":   farmerName,
			"village":  village,
			"organic":  isOrganic,
			"status":   status,
		},
		"products": productList,
	})
}

// GetProductByBatchID retrieves a single product
func GetProductByBatchID(c *gin.Context) {
	batchID := c.Param("batchId")

	product, exists := products[batchID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Product not found",
			"message": "No product found with batch ID: " + batchID,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"product": gin.H{
				"id":             product.ID.Hex(),
				"batchId":        product.BatchID,
				"name":           product.Name,
				"category":       product.Category,
				"quantity":       product.Quantity,
				"unit":           product.Unit,
				"farmerName":     product.FarmerName,
				"farmerPhone":    product.FarmerPhone,
				"village":        product.Village,
				"harvestDate":    product.HarvestDate,
				"basePrice":      product.BasePrice,
				"currentPrice":   product.CurrentPrice,
				"grade":          product.Grade,
				"isOrganic":      product.IsOrganic,
				"certifications": product.Certifications,
				"rating":         product.Rating,
				"totalReviews":   product.TotalReviews,
				"status":         product.CurrentStatus,
				"qrCode":         product.QRCode,
				"images":         product.Images,
				"priceHistory":   product.PriceHistory,
				"supplyChain":    product.SupplyChain,
				"reviews":        product.Reviews,
				"createdAt":      product.CreatedAt,
			},
			"blockchain": gin.H{
				"blockNumber":     product.BlockNumber,
				"transactionHash": product.TransactionHash,
				"verified":        product.ChainVerified,
			},
		},
	})
}

// VerifyProduct verifies product on blockchain
func VerifyProduct(c *gin.Context) {
	batchID := c.Param("batchId")

	// Check if product exists
	product, exists := products[batchID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Product not found",
			"message": "No product found with batch ID: " + batchID,
		})
		return
	}

	// Verify on blockchain
	verified, block := blockchain.VerifyProduct(batchID)
	if !verified || block == nil {
		c.JSON(http.StatusOK, gin.H{
			"success":  false,
			"verified": false,
			"message":  "Product not found on blockchain",
		})
		return
	}

	// Validate blockchain integrity
	isChainValid := blockchain.IsChainValid()

	// Calculate transparency metrics
	farmerShare := utils.CalculateFarmerShare(product.BasePrice, product.CurrentPrice)
	fairnessScore := utils.CalculateFairnessScore(product.BasePrice, product.CurrentPrice)
	isFairTrade := utils.IsFairTrade(product.BasePrice, product.CurrentPrice)
	middlemanCut := utils.CalculateMiddlemanCut(product.BasePrice, product.CurrentPrice)

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"verified": true,
		"product": gin.H{
			"batchId":     product.BatchID,
			"name":        product.Name,
			"farmerName":  product.FarmerName,
			"village":     product.Village,
			"harvestDate": product.HarvestDate,
			"isOrganic":   product.IsOrganic,
		},
		"blockchain": gin.H{
			"verified":     true,
			"blockNumber":  block.Index,
			"blockHash":    block.Hash,
			"previousHash": block.PreviousHash,
			"timestamp":    block.Timestamp,
			"data":         block.Data,
			"chainValid":   isChainValid,
			"totalBlocks":  blockchain.GetChainLength(),
		},
		"transparency": gin.H{
			"farmerPrice":      product.BasePrice,
			"currentPrice":     product.CurrentPrice,
			"farmerShare":      farmerShare,
			"farmerPercentage": farmerShare,
			"middlemanCut":     middlemanCut,
			"fairnessScore":    fairnessScore,
			"isFairTrade":      isFairTrade,
			"priceHistory":     product.PriceHistory,
		},
		"supplyChain": product.SupplyChain,
		"message":     "Product verified successfully on blockchain",
	})
}

// AddReview allows consumers to add reviews
func AddReview(c *gin.Context) {
	batchID := c.Param("batchId")

	var input struct {
		Rating  float64 `json:"rating" binding:"required,min=1,max=5"`
		Comment string  `json:"comment"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid input",
			"message": err.Error(),
		})
		return
	}

	// Get user info
	userID, _, name, role, exists := middleware.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Authentication required",
		})
		return
	}

	// Check if product exists
	product, exists := products[batchID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Product not found",
		})
		return
	}

	// Create review
	review := models.Review{
		ReviewerID:   userID,
		ReviewerName: name,
		Rating:       input.Rating,
		Comment:      input.Comment,
		Timestamp:    time.Now(),
	}

	// Add review to product
	product.Reviews = append(product.Reviews, review)
	product.TotalReviews++

	// Recalculate average rating
	totalRating := 0.0
	for _, r := range product.Reviews {
		totalRating += r.Rating
	}
	product.Rating = totalRating / float64(product.TotalReviews)
	product.UpdatedAt = time.Now()

	// Update consumer stats if consumer
	if role == "consumer" {
		// This would update consumer's reviewsGiven count
		// For now, just acknowledge
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Review added successfully",
		"data": gin.H{
			"review": review,
			"product": gin.H{
				"batchId":      product.BatchID,
				"rating":       product.Rating,
				"totalReviews": product.TotalReviews,
			},
		},
	})
}
