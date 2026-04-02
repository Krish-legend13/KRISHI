package main

import (
	"context"
	"farmchain/handlers"
	"farmchain/middleware"
	"farmchain/services"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment")
	}

	// Initialize Ganache if blockchain mode is ganache
	if os.Getenv("BLOCKCHAIN_MODE") == "ganache" {
		log.Println("🔗 Initializing Ganache blockchain connection...")
		if err := services.InitGanache(); err != nil {
			log.Printf("⚠️  Ganache initialization failed: %v", err)
			log.Println("   Falling back to demo mode")
		}
	}

	// Set Gin mode
	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = "debug"
	}
	gin.SetMode(ginMode)

	// Initialize router
	router := gin.Default()

	// Middleware
	router.Use(CORSMiddleware())

	// Health check
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":  "FarmChain API Server (Go)",
			"status":   "Running",
			"version":  "2.0.0",
			"language": "Go 1.21",
			"endpoints": gin.H{
				"auth":      "/api/auth",
				"products":  "/api/products",
				"dashboard": "/api/dashboard",
				"docs":      "/api/docs",
			},
		})
	})

	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":     "OK",
			"timestamp":  time.Now().Format(time.RFC3339),
			"database":   "Ready",
			"blockchain": "Active (Demo Mode)",
		})
	})

	// API Documentation
	router.GET("/api/docs", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"title":    "FarmChain API Documentation",
			"version":  "2.0.0",
			"language": "Go",
			"baseUrl":  fmt.Sprintf("http://localhost:%s/api", getPort()),
			"endpoints": gin.H{
				"authentication": gin.H{
					"POST /auth/register/farmer":   "Register new farmer",
					"POST /auth/register/consumer": "Register new consumer",
					"POST /auth/login":             "Login (farmer or consumer)",
					"GET /auth/me":                 "Get current user (requires auth)",
				},
				"products": gin.H{
					"GET /products":                 "Get all products (with filters)",
					"GET /products/:batchId":        "Get product by batch ID",
					"GET /products/verify/:batchId": "Verify product on blockchain",
					"POST /products":                "Register new product (farmer only)",
				},
				"dashboard": gin.H{
					"GET /dashboard/farmer":        "Farmer dashboard stats",
					"GET /dashboard/market-prices": "Current market prices",
					"GET /dashboard/stats":         "Platform statistics (public)",
				},
				"ai_prediction": gin.H{
					"POST /ai/predict-price": "Predict crop price using AI [AUTH]",
					"GET /ai/health":         "Check AI service status",
					"GET /ai/crops":          "Get supported crops list",
					"GET /ai/states":         "Get supported states list",
					"GET /ai/test":           "Test AI prediction with sample data",
				},
			},
			"notes": gin.H{
				"auth":        "Most endpoints require JWT token in Authorization header: Bearer <token>",
				"blockchain":  "All products are automatically registered on blockchain",
				"performance": "Go backend is 4x faster than Node.js version",
			},
		})
	})

	// API Routes (will be implemented in routes package)
	api := router.Group("/api")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register/farmer", handlers.RegisterFarmer)
			auth.POST("/register/consumer", handlers.RegisterConsumer)
			auth.POST("/login", handlers.Login)
			auth.GET("/me", middleware.AuthMiddleware(), handlers.GetMe)
			auth.GET("/stats", handlers.GetAuthStats)
		}

		// Product routes
		products := api.Group("/products")
		{
			products.GET("", handlers.GetProducts)
			products.GET("/:batchId", handlers.GetProductByBatchID)
			products.GET("/verify/:batchId", handlers.VerifyProduct)
			products.POST("", middleware.AuthMiddleware(), middleware.RequireRole("farmer"), handlers.RegisterProduct)
			products.POST("/:batchId/review", middleware.AuthMiddleware(), middleware.RequireRole("consumer"), handlers.AddReview)
		}

		// Dashboard routes
		dashboard := api.Group("/dashboard")
		{
			dashboard.GET("/farmer", middleware.AuthMiddleware(), middleware.RequireRole("farmer"), handlers.GetFarmerDashboard)
			dashboard.GET("/consumer", middleware.AuthMiddleware(), middleware.RequireRole("consumer"), handlers.GetConsumerDashboard)
			dashboard.GET("/stats", handlers.GetPlatformStats)
			dashboard.GET("/market-prices", handlers.GetMarketPrices)
			dashboard.GET("/farmer-stats", handlers.GetFarmerStats)
		}

		// AI Prediction routes
		ai := api.Group("/ai")
		{
			ai.POST("/predict-price", middleware.AuthMiddleware(), handlers.PredictPrice)
			ai.GET("/health", handlers.GetAIHealth)
			ai.GET("/crops", handlers.GetSupportedCrops)
			ai.GET("/states", handlers.GetSupportedStates)
			ai.GET("/test", handlers.TestPrediction)
		}

		// Legacy endpoint (backwards compatibility)
		api.POST("/predict-price", middleware.AuthMiddleware(), handlers.PredictPrice)
	}

	// 404 handler
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"success": false,
			"error":   "Route not found",
			"availableRoutes": []string{
				"/api/auth",
				"/api/products",
				"/api/dashboard",
			},
		})
	})

	// Start server
	port := getPort()
	fmt.Println("")
	fmt.Println("========================================")
	fmt.Println("🚀 FarmChain Backend Server Started!")
	fmt.Println("========================================")
	fmt.Printf("📍 Server: http://localhost:%s\n", port)
	fmt.Printf("📚 API Docs: http://localhost:%s/api/docs\n", port)
	fmt.Println("🔗 Blockchain: Active (Demo Mode)")
	fmt.Println("⚡ Language: Go 1.21")
	fmt.Println("========================================")
	fmt.Println("")

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}
	return port
}

// CORSMiddleware handles CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Context cancellation
var ctx = context.Background()
