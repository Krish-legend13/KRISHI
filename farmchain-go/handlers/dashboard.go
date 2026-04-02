package handlers

import (
	"farmchain/middleware"
	"farmchain/models"
	"farmchain/services"
	"farmchain/utils"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
)

// GetFarmerDashboard returns farmer's dashboard statistics
func GetFarmerDashboard(c *gin.Context) {
	// Get farmer info from context
	_, phone, _, role, exists := middleware.GetUserFromContext(c)
	if !exists || role != "farmer" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Only farmers can access farmer dashboard",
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

	// Calculate farmer statistics
	var totalProducts int
	var activeProducts int
	var soldProducts int
	var totalEarnings float64
	var recentProducts []*models.Product

	for _, product := range products {
		if product.FarmerID == farmer.ID {
			totalProducts++

			if product.IsActive {
				activeProducts++
			}

			if product.IsSold {
				soldProducts++
				totalEarnings += product.BasePrice * product.Quantity
			}

			// Collect recent products (last 5)
			recentProducts = append(recentProducts, product)
		}
	}

	// Sort recent products by creation date (newest first)
	sort.Slice(recentProducts, func(i, j int) bool {
		return recentProducts[i].CreatedAt.After(recentProducts[j].CreatedAt)
	})

	// Limit to 5 recent products
	if len(recentProducts) > 5 {
		recentProducts = recentProducts[:5]
	}

	// Calculate average rating
	var totalRating float64
	var ratedProducts int
	for _, product := range products {
		if product.FarmerID == farmer.ID && product.TotalReviews > 0 {
			totalRating += product.Rating
			ratedProducts++
		}
	}

	averageRating := 0.0
	if ratedProducts > 0 {
		averageRating = totalRating / float64(ratedProducts)
	}

	// Fairness metrics
	fairnessScore := 0.0
	if farmer.TotalSales > 0 {
		fairnessScore = utils.CalculateFairnessScore(farmer.TotalEarnings, float64(farmer.TotalSales))
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"farmer": gin.H{
			"id":       farmer.ID,
			"name":     farmer.Name,
			"phone":    farmer.Phone,
			"village":  farmer.Village,
			"district": farmer.District,
			"state":    farmer.State,
		},
		"statistics": gin.H{
			"totalProducts":  totalProducts,
			"activeProducts": activeProducts,
			"soldProducts":   soldProducts,
			"totalEarnings":  totalEarnings,
			"averageRating":  averageRating,
			"fairnessScore":  fairnessScore,
			"isOrganic":      farmer.IsOrganic,
			"totalReviews":   ratedProducts,
		},
		"recentProducts": recentProducts,
		"joinedAt":       farmer.CreatedAt,
	})
}

// GetConsumerDashboard returns consumer's dashboard statistics
func GetConsumerDashboard(c *gin.Context) {
	// Get consumer info from context
	_, phone, _, role, exists := middleware.GetUserFromContext(c)
	if !exists || role != "consumer" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Only consumers can access consumer dashboard",
		})
		return
	}

	// Get consumer details
	consumer, exists := consumers[phone]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Consumer not found",
		})
		return
	}

	// Collect products verified/purchased by consumer
	var verifiedProducts []*models.Product
	var totalSpent float64
	var organicPurchases int
	var fairTradePurchases int

	// Note: In production, track actual purchases in a separate table
	// For now, we'll show products they've reviewed
	for _, product := range products {
		// Check if consumer reviewed this product
		hasReviewed := false
		for _, review := range product.Reviews {
			if review.ReviewerID == phone {
				hasReviewed = true
				break
			}
		}

		if hasReviewed {
			verifiedProducts = append(verifiedProducts, product)
			totalSpent += product.CurrentPrice * product.Quantity

			if product.IsOrganic {
				organicPurchases++
			}

			// Check if it's fair trade
			if utils.IsFairTrade(product.BasePrice, product.CurrentPrice) {
				fairTradePurchases++
			}
		}
	}

	// Sort by most recent
	sort.Slice(verifiedProducts, func(i, j int) bool {
		return verifiedProducts[i].UpdatedAt.After(verifiedProducts[j].UpdatedAt)
	})

	// Limit to 10 recent
	recentPurchases := verifiedProducts
	if len(recentPurchases) > 10 {
		recentPurchases = recentPurchases[:10]
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"consumer": gin.H{
			"id":    consumer.ID,
			"name":  consumer.Name,
			"phone": consumer.Phone,
			"city":  consumer.City,
		},
		"statistics": gin.H{
			"totalPurchases":     len(verifiedProducts),
			"totalSpent":         totalSpent,
			"organicPurchases":   organicPurchases,
			"fairTradePurchases": fairTradePurchases,
		},
		"recentPurchases": recentPurchases,
		"joinedAt":        consumer.CreatedAt,
	})
}

// GetMarketPrices returns current market prices and trends
func GetMarketPrices(c *gin.Context) {
	category := c.Query("category") // Optional filter

	// Aggregate prices by product name and category
	type PriceInfo struct {
		ProductName    string  `json:"productName"`
		Category       string  `json:"category"`
		AveragePrice   float64 `json:"averagePrice"`
		MinPrice       float64 `json:"minPrice"`
		MaxPrice       float64 `json:"maxPrice"`
		TotalListings  int     `json:"totalListings"`
		AvailableStock float64 `json:"availableStock"`
		AvgFarmerShare float64 `json:"avgFarmerShare"`
		FairTradeCount int     `json:"fairTradeCount"`
		OrganicCount   int     `json:"organicCount"`
	}

	priceMap := make(map[string]*PriceInfo)

	for _, product := range products {
		if !product.IsActive {
			continue
		}

		// Filter by category if provided
		if category != "" && product.Category != category {
			continue
		}

		key := product.Name + "|" + product.Category

		if info, exists := priceMap[key]; exists {
			// Update existing entry
			info.TotalListings++
			info.AvailableStock += product.Quantity

			// Update price range
			if product.CurrentPrice < info.MinPrice {
				info.MinPrice = product.CurrentPrice
			}
			if product.CurrentPrice > info.MaxPrice {
				info.MaxPrice = product.CurrentPrice
			}

			// Update average price
			info.AveragePrice = ((info.AveragePrice * float64(info.TotalListings-1)) + product.CurrentPrice) / float64(info.TotalListings)

			// Update farmer share
			farmerShare := (product.BasePrice / product.CurrentPrice) * 100
			info.AvgFarmerShare = ((info.AvgFarmerShare * float64(info.TotalListings-1)) + farmerShare) / float64(info.TotalListings)

			// Count fair trade
			if utils.IsFairTrade(product.BasePrice, product.CurrentPrice) {
				info.FairTradeCount++
			}

			// Count organic
			if product.IsOrganic {
				info.OrganicCount++
			}
		} else {
			// Create new entry
			farmerShare := (product.BasePrice / product.CurrentPrice) * 100
			fairTradeCount := 0
			if utils.IsFairTrade(product.BasePrice, product.CurrentPrice) {
				fairTradeCount = 1
			}
			organicCount := 0
			if product.IsOrganic {
				organicCount = 1
			}

			priceMap[key] = &PriceInfo{
				ProductName:    product.Name,
				Category:       product.Category,
				AveragePrice:   product.CurrentPrice,
				MinPrice:       product.CurrentPrice,
				MaxPrice:       product.CurrentPrice,
				TotalListings:  1,
				AvailableStock: product.Quantity,
				AvgFarmerShare: farmerShare,
				FairTradeCount: fairTradeCount,
				OrganicCount:   organicCount,
			}
		}
	}

	// Convert map to slice
	var marketPrices []*PriceInfo
	for _, info := range priceMap {
		marketPrices = append(marketPrices, info)
	}

	// Sort by product name
	sort.Slice(marketPrices, func(i, j int) bool {
		return marketPrices[i].ProductName < marketPrices[j].ProductName
	})

	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"count":        len(marketPrices),
		"category":     category,
		"marketPrices": marketPrices,
		"timestamp":    time.Now(),
	})
}

// GetPlatformStats returns overall platform statistics
func GetPlatformStats(c *gin.Context) {
	// Count farmers
	totalFarmers := len(farmers)
	organicFarmers := 0
	for _, farmer := range farmers {
		if farmer.IsOrganic {
			organicFarmers++
		}
	}

	// Count consumers
	totalConsumers := len(consumers)
	organicPreference := 0
	// Note: Consumer model doesn't have PreferOrganic field yet
	// Can be added later if needed

	// Count products
	totalProducts := len(products)
	activeProducts := 0
	soldProducts := 0
	organicProducts := 0
	fairTradeProducts := 0
	var totalValue float64
	var totalEarnings float64

	for _, product := range products {
		if product.IsActive {
			activeProducts++
		}
		if product.IsSold {
			soldProducts++
		}
		if product.IsOrganic {
			organicProducts++
		}
		if utils.IsFairTrade(product.BasePrice, product.CurrentPrice) {
			fairTradeProducts++
		}

		totalValue += product.CurrentPrice * product.Quantity
		totalEarnings += product.BasePrice * product.Quantity
	}

	// Blockchain statistics
	blockchain := services.GetBlockchain()
	blockchainStats := gin.H{
		"totalBlocks":   len(blockchain.Blocks),
		"isChainValid":  blockchain.IsChainValid(),
		"lastBlockTime": time.Now(), // In production, get from last block
	}

	// Calculate platform fairness score
	platformFairness := 0.0
	if totalValue > 0 {
		platformFairness = utils.CalculateFairnessScore(totalEarnings, totalValue)
	}

	// Calculate category distribution
	categoryMap := make(map[string]int)
	for _, product := range products {
		categoryMap[product.Category]++
	}

	// Village distribution
	villageMap := make(map[string]int)
	for _, farmer := range farmers {
		villageMap[farmer.Village]++
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"platform": gin.H{
			"totalFarmers":      totalFarmers,
			"organicFarmers":    organicFarmers,
			"totalConsumers":    totalConsumers,
			"organicPreference": organicPreference,
			"totalProducts":     totalProducts,
			"activeProducts":    activeProducts,
			"soldProducts":      soldProducts,
			"organicProducts":   organicProducts,
			"fairTradeProducts": fairTradeProducts,
			"totalValue":        totalValue,
			"totalEarnings":     totalEarnings,
			"platformFairness":  platformFairness,
		},
		"blockchain": blockchainStats,
		"distribution": gin.H{
			"categories": categoryMap,
			"villages":   villageMap,
		},
		"timestamp": time.Now(),
	})
}

// GetFarmerStats returns public farmer statistics (for admin/analytics)
func GetFarmerStats(c *gin.Context) {
	// Aggregate farmer statistics
	type FarmerStat struct {
		FarmerID       string  `json:"farmerId"`
		FarmerName     string  `json:"farmerName"`
		Village        string  `json:"village"`
		TotalProducts  int     `json:"totalProducts"`
		ActiveProducts int     `json:"activeProducts"`
		SoldProducts   int     `json:"soldProducts"`
		TotalEarnings  float64 `json:"totalEarnings"`
		AverageRating  float64 `json:"averageRating"`
		IsOrganic      bool    `json:"isOrganic"`
		FairnessScore  float64 `json:"fairnessScore"`
	}

	farmerStatsMap := make(map[string]*FarmerStat)

	// Initialize stats for all farmers
	for _, farmer := range farmers {
		farmerStatsMap[farmer.ID.Hex()] = &FarmerStat{
			FarmerID:       farmer.ID.Hex(),
			FarmerName:     farmer.Name,
			Village:        farmer.Village,
			TotalProducts:  0,
			ActiveProducts: 0,
			SoldProducts:   0,
			TotalEarnings:  0,
			AverageRating:  0,
			IsOrganic:      farmer.IsOrganic,
			FairnessScore:  0,
		}
	}

	// Aggregate product data
	for _, product := range products {
		farmerID := product.FarmerID.Hex()

		if stat, exists := farmerStatsMap[farmerID]; exists {
			stat.TotalProducts++

			if product.IsActive {
				stat.ActiveProducts++
			}

			if product.IsSold {
				stat.SoldProducts++
				stat.TotalEarnings += product.BasePrice * product.Quantity
			}

			// Update average rating
			if product.TotalReviews > 0 {
				currentTotal := stat.AverageRating * float64(stat.TotalProducts-1)
				stat.AverageRating = (currentTotal + product.Rating) / float64(stat.TotalProducts)
			}
		}
	}

	// Calculate fairness scores
	for _, stat := range farmerStatsMap {
		if stat.TotalEarnings > 0 {
			// Estimate total sales value (earnings / 0.5 assumes 50% farmer share)
			estimatedSales := stat.TotalEarnings * 2
			stat.FairnessScore = utils.CalculateFairnessScore(stat.TotalEarnings, estimatedSales)
		}
	}

	// Convert map to slice
	var farmerStats []*FarmerStat
	for _, stat := range farmerStatsMap {
		farmerStats = append(farmerStats, stat)
	}

	// Sort by total earnings (descending)
	sort.Slice(farmerStats, func(i, j int) bool {
		return farmerStats[i].TotalEarnings > farmerStats[j].TotalEarnings
	})

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"count":       len(farmerStats),
		"farmerStats": farmerStats,
		"timestamp":   time.Now(),
	})
}
