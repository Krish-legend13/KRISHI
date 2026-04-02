package handlers

import (
	"farmchain/middleware"
	"farmchain/models"
	"farmchain/services"
	"farmchain/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// In-memory storage for demo (replace with MongoDB in production)
var (
	farmers    = make(map[string]*models.Farmer)
	consumers  = make(map[string]*models.Consumer)
	smsService = services.NewSMSService()
)

// RegisterFarmer handles farmer registration
func RegisterFarmer(c *gin.Context) {
	var input models.RegisterFarmerInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid input",
			"message": err.Error(),
		})
		return
	}

	// Validate phone number
	if !utils.ValidatePhone(input.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid phone number",
			"message": "Phone number must be a valid 10-digit Indian number",
		})
		return
	}

	// Check if farmer already exists
	if _, exists := farmers[input.Phone]; exists {
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"error":   "Farmer already exists",
			"message": "A farmer with this phone number is already registered",
		})
		return
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to process password",
		})
		return
	}

	// Create farmer
	farmer := &models.Farmer{
		ID:            primitive.NewObjectID(),
		Name:          input.Name,
		Phone:         input.Phone,
		Password:      hashedPassword,
		Village:       input.Village,
		District:      input.District,
		State:         input.State,
		IsOrganic:     input.IsOrganic,
		Rating:        0,
		TotalReviews:  0,
		TotalSales:    0,
		TotalEarnings: 0,
		Role:          "farmer",
		IsVerified:    false,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Store farmer
	farmers[input.Phone] = farmer

	// Generate JWT token
	token, err := middleware.GenerateToken(
		farmer.ID.Hex(),
		farmer.Phone,
		farmer.Name,
		"farmer",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate token",
		})
		return
	}

	// Send welcome SMS
	_ = smsService.SendWelcomeSMS(farmer.Phone, farmer.Name)

	// Return success with token
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Farmer registered successfully",
		"data": gin.H{
			"farmer": gin.H{
				"id":         farmer.ID.Hex(),
				"name":       farmer.Name,
				"phone":      farmer.Phone,
				"village":    farmer.Village,
				"district":   farmer.District,
				"state":      farmer.State,
				"isOrganic":  farmer.IsOrganic,
				"role":       farmer.Role,
				"isVerified": farmer.IsVerified,
				"createdAt":  farmer.CreatedAt,
			},
			"token": token,
		},
	})
}

// RegisterConsumer handles consumer registration
func RegisterConsumer(c *gin.Context) {
	var input models.RegisterConsumerInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid input",
			"message": err.Error(),
		})
		return
	}

	// Validate phone number
	if !utils.ValidatePhone(input.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid phone number",
			"message": "Phone number must be a valid 10-digit Indian number",
		})
		return
	}

	// Validate email if provided
	if input.Email != "" && !utils.ValidateEmail(input.Email) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid email address",
		})
		return
	}

	// Check if consumer already exists
	if _, exists := consumers[input.Phone]; exists {
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"error":   "Consumer already exists",
			"message": "A consumer with this phone number is already registered",
		})
		return
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to process password",
		})
		return
	}

	// Create consumer
	consumer := &models.Consumer{
		ID:             primitive.NewObjectID(),
		Name:           input.Name,
		Phone:          input.Phone,
		Email:          input.Email,
		Password:       hashedPassword,
		City:           input.City,
		State:          input.State,
		TotalPurchases: 0,
		TotalSpent:     0,
		ReviewsGiven:   0,
		Role:           "consumer",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Store consumer
	consumers[input.Phone] = consumer

	// Generate JWT token
	token, err := middleware.GenerateToken(
		consumer.ID.Hex(),
		consumer.Phone,
		consumer.Name,
		"consumer",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate token",
		})
		return
	}

	// Send welcome SMS
	_ = smsService.SendWelcomeSMS(consumer.Phone, consumer.Name)

	// Return success with token
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Consumer registered successfully",
		"data": gin.H{
			"consumer": gin.H{
				"id":        consumer.ID.Hex(),
				"name":      consumer.Name,
				"phone":     consumer.Phone,
				"email":     consumer.Email,
				"city":      consumer.City,
				"state":     consumer.State,
				"role":      consumer.Role,
				"createdAt": consumer.CreatedAt,
			},
			"token": token,
		},
	})
}

// Login handles login for both farmers and consumers
func Login(c *gin.Context) {
	var input models.LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid input",
			"message": err.Error(),
		})
		return
	}

	// Validate phone
	if !utils.ValidatePhone(input.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid phone number",
		})
		return
	}

	// Check role and find user
	if input.Role == "farmer" {
		farmer, exists := farmers[input.Phone]
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid credentials",
				"message": "Farmer not found with this phone number",
			})
			return
		}

		// Verify password
		if err := utils.ComparePassword(farmer.Password, input.Password); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid credentials",
				"message": "Incorrect password",
			})
			return
		}

		// Generate token
		token, err := middleware.GenerateToken(
			farmer.ID.Hex(),
			farmer.Phone,
			farmer.Name,
			"farmer",
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to generate token",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Login successful",
			"data": gin.H{
				"user": gin.H{
					"id":            farmer.ID.Hex(),
					"name":          farmer.Name,
					"phone":         farmer.Phone,
					"village":       farmer.Village,
					"role":          farmer.Role,
					"totalSales":    farmer.TotalSales,
					"totalEarnings": farmer.TotalEarnings,
				},
				"token": token,
			},
		})
		return
	}

	if input.Role == "consumer" {
		consumer, exists := consumers[input.Phone]
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid credentials",
				"message": "Consumer not found with this phone number",
			})
			return
		}

		// Verify password
		if err := utils.ComparePassword(consumer.Password, input.Password); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid credentials",
				"message": "Incorrect password",
			})
			return
		}

		// Generate token
		token, err := middleware.GenerateToken(
			consumer.ID.Hex(),
			consumer.Phone,
			consumer.Name,
			"consumer",
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to generate token",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Login successful",
			"data": gin.H{
				"user": gin.H{
					"id":             consumer.ID.Hex(),
					"name":           consumer.Name,
					"phone":          consumer.Phone,
					"email":          consumer.Email,
					"city":           consumer.City,
					"role":           consumer.Role,
					"totalPurchases": consumer.TotalPurchases,
					"totalSpent":     consumer.TotalSpent,
				},
				"token": token,
			},
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"error":   "Invalid role",
		"message": "Role must be either 'farmer' or 'consumer'",
	})
}

// GetMe returns current user profile
func GetMe(c *gin.Context) {
	_, phone, _, role, exists := middleware.GetUserFromContext(c)

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Unauthorized",
		})
		return
	}

	if role == "farmer" {
		farmer, exists := farmers[phone]
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   "Farmer not found",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"user": gin.H{
					"id":            farmer.ID.Hex(),
					"name":          farmer.Name,
					"phone":         farmer.Phone,
					"village":       farmer.Village,
					"district":      farmer.District,
					"state":         farmer.State,
					"isOrganic":     farmer.IsOrganic,
					"rating":        farmer.Rating,
					"totalReviews":  farmer.TotalReviews,
					"totalSales":    farmer.TotalSales,
					"totalEarnings": farmer.TotalEarnings,
					"role":          farmer.Role,
					"isVerified":    farmer.IsVerified,
					"createdAt":     farmer.CreatedAt,
				},
			},
		})
		return
	}

	if role == "consumer" {
		consumer, exists := consumers[phone]
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   "Consumer not found",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"user": gin.H{
					"id":             consumer.ID.Hex(),
					"name":           consumer.Name,
					"phone":          consumer.Phone,
					"email":          consumer.Email,
					"city":           consumer.City,
					"state":          consumer.State,
					"totalPurchases": consumer.TotalPurchases,
					"totalSpent":     consumer.TotalSpent,
					"reviewsGiven":   consumer.ReviewsGiven,
					"role":           consumer.Role,
					"createdAt":      consumer.CreatedAt,
				},
			},
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"error":   "Invalid role",
	})
}

// GetStats returns authentication statistics
func GetAuthStats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"totalFarmers":   len(farmers),
			"totalConsumers": len(consumers),
			"totalUsers":     len(farmers) + len(consumers),
		},
	})
}
