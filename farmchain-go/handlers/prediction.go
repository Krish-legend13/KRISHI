package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// AI Service Configuration
const (
	AI_SERVICE_URL     = "http://localhost:8000"
	AI_SERVICE_TIMEOUT = 30 * time.Second
)

// PredictionRequest represents the input for price prediction
type PredictionRequest struct {
	State       string  `json:"state" binding:"required"`
	District    string  `json:"district" binding:"required"`
	Market      string  `json:"market" binding:"required"`
	Crop        string  `json:"crop" binding:"required"`
	Year        int     `json:"year" binding:"required,gte=2020,lte=2030"`
	Month       int     `json:"month" binding:"required,gte=1,lte=12"`
	Day         int     `json:"day" binding:"required,gte=1,lte=31"`
	PrevPrice   float64 `json:"prev_price" binding:"required,gt=0"`
	PriceChange float64 `json:"price_change" binding:"required"`
}

// PredictionResponse represents the AI service response
type PredictionResponse struct {
	PredictedPrice float64                `json:"predicted_price"`
	Confidence     string                 `json:"confidence"`
	Metadata       map[string]interface{} `json:"metadata"`
}

// AIHealthResponse represents AI service health status
type AIHealthResponse struct {
	Status string `json:"status"`
	Models struct {
		RandomForest    bool `json:"random_forest"`
		StateEncoder    bool `json:"state_encoder"`
		DistrictEncoder bool `json:"district_encoder"`
		MarketEncoder   bool `json:"market_encoder"`
		CropEncoder     bool `json:"crop_encoder"`
	} `json:"models"`
	Categories struct {
		States    int `json:"states"`
		Districts int `json:"districts"`
		Markets   int `json:"markets"`
		Crops     int `json:"crops"`
	} `json:"categories"`
}

// HTTP client for AI service with timeout
var aiClient = &http.Client{
	Timeout: AI_SERVICE_TIMEOUT,
}

// PredictPrice handles crop price prediction requests
// POST /api/predict-price
func PredictPrice(c *gin.Context) {
	var req PredictionRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	log.Printf("🔮 Prediction request: %s in %s, %s (prev: ₹%.2f, change: ₹%.2f)",
		req.Crop, req.District, req.State, req.PrevPrice, req.PriceChange)

	// Marshal request to JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to prepare prediction request",
		})
		return
	}

	// Forward request to Python AI service
	aiURL := fmt.Sprintf("%s/predict-price", AI_SERVICE_URL)
	resp, err := aiClient.Post(aiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("❌ AI service error: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "AI prediction service unavailable",
			"details": "Please ensure the AI service is running on port 8000",
			"hint":    "Run: cd farmchain-ai && python main.py",
		})
		return
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read AI service response",
		})
		return
	}

	// Check for non-200 status
	if resp.StatusCode != http.StatusOK {
		var errorResp map[string]interface{}
		if err := json.Unmarshal(body, &errorResp); err == nil {
			c.JSON(resp.StatusCode, errorResp)
		} else {
			c.JSON(resp.StatusCode, gin.H{
				"error": "AI service returned error",
				"body":  string(body),
			})
		}
		return
	}

	// Parse successful response
	var prediction PredictionResponse
	if err := json.Unmarshal(body, &prediction); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to parse AI service response",
			"details": err.Error(),
		})
		return
	}

	log.Printf("✅ Prediction: ₹%.2f (confidence: %s)", prediction.PredictedPrice, prediction.Confidence)

	// TODO: Store prediction on blockchain
	// blockchainHash := services.StorePrediction(prediction.Metadata)
	// prediction.Metadata["blockchain_hash"] = blockchainHash

	// Return prediction to frontend
	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"predicted_price": prediction.PredictedPrice,
		"confidence":      prediction.Confidence,
		"metadata":        prediction.Metadata,
		"message":         fmt.Sprintf("Predicted price for %s: ₹%.2f", req.Crop, prediction.PredictedPrice),
	})
}

// GetAIHealth checks if AI service is running and models are loaded
// GET /api/ai/health
func GetAIHealth(c *gin.Context) {
	aiURL := fmt.Sprintf("%s/health", AI_SERVICE_URL)
	resp, err := aiClient.Get(aiURL)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "unavailable",
			"error":   "AI service is not responding",
			"details": err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read health check response",
		})
		return
	}

	var health AIHealthResponse
	if err := json.Unmarshal(body, &health); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to parse health check response",
		})
		return
	}

	c.JSON(http.StatusOK, health)
}

// GetSupportedCrops returns list of crops supported by AI model
// GET /api/ai/crops
func GetSupportedCrops(c *gin.Context) {
	aiURL := fmt.Sprintf("%s/supported-crops", AI_SERVICE_URL)
	resp, err := aiClient.Get(aiURL)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "AI service unavailable",
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read response",
		})
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to parse response",
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetSupportedStates returns list of states supported by AI model
// GET /api/ai/states
func GetSupportedStates(c *gin.Context) {
	aiURL := fmt.Sprintf("%s/supported-states", AI_SERVICE_URL)
	resp, err := aiClient.Get(aiURL)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "AI service unavailable",
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read response",
		})
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to parse response",
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// TestPrediction provides a quick test endpoint with sample data
// GET /api/ai/test
func TestPrediction(c *gin.Context) {
	// Sample test request
	testReq := PredictionRequest{
		State:       "Karnataka",
		District:    "Mysuru",
		Market:      "Mysuru",
		Crop:        "Tomato",
		Year:        2026,
		Month:       4,
		Day:         2,
		PrevPrice:   2200.0,
		PriceChange: 50.0,
	}

	jsonData, _ := json.Marshal(testReq)
	aiURL := fmt.Sprintf("%s/predict-price", AI_SERVICE_URL)
	resp, err := aiClient.Post(aiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "AI service unavailable",
			"details": err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)

	c.JSON(resp.StatusCode, gin.H{
		"test_request": testReq,
		"test_result":  result,
	})
}
