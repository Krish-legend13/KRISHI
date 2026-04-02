package utils

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// GenerateBatchID creates unique batch ID for products
// Format: FARMER-PRODUCT-DDMMYY-RAND (e.g., RAM-TOM-010426-A3F)
func GenerateBatchID(farmerName, productName string) string {
	rand.Seed(time.Now().UnixNano())

	// Extract first 3 letters (uppercase)
	farmerCode := extractCode(farmerName, 3)
	productCode := extractCode(productName, 3)

	// Date code (DDMMYY)
	dateCode := time.Now().Format("020106")

	// Random hex code
	randomCode := fmt.Sprintf("%X", rand.Intn(4096)) // 0-FFF

	return fmt.Sprintf("%s-%s-%s-%s", farmerCode, productCode, dateCode, randomCode)
}

// extractCode extracts first N letters from string (uppercase)
func extractCode(s string, n int) string {
	// Remove spaces and special characters
	cleaned := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return r
		}
		return -1
	}, s)

	if len(cleaned) == 0 {
		return strings.Repeat("X", n)
	}

	if len(cleaned) < n {
		return strings.ToUpper(cleaned) + strings.Repeat("X", n-len(cleaned))
	}

	return strings.ToUpper(cleaned[:n])
}

// CalculateFairnessScore calculates fairness score (0-10) based on farmer's share
// Fair trade typically: 40-60% to farmer = score 8-10
func CalculateFairnessScore(farmerPrice, retailPrice float64) float64 {
	if retailPrice == 0 {
		return 0.0
	}

	farmerShare := (farmerPrice / retailPrice) * 100

	switch {
	case farmerShare >= 60:
		return 10.0
	case farmerShare >= 50:
		return 9.0
	case farmerShare >= 40:
		return 8.0
	case farmerShare >= 30:
		return 6.0
	case farmerShare >= 20:
		return 4.0
	case farmerShare >= 10:
		return 2.0
	default:
		return 1.0
	}
}

// CalculateFarmerShare calculates farmer's percentage share
func CalculateFarmerShare(farmerPrice, retailPrice float64) float64 {
	if retailPrice == 0 {
		return 0.0
	}
	return (farmerPrice / retailPrice) * 100
}

// IsFairTrade checks if trade is fair (farmer gets >= 40%)
func IsFairTrade(farmerPrice, retailPrice float64) bool {
	return CalculateFarmerShare(farmerPrice, retailPrice) >= 40.0
}

// HashPassword hashes password using bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(bytes), nil
}

// ComparePassword compares hashed password with plain text
func ComparePassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// ValidatePhone validates Indian phone number format
func ValidatePhone(phone string) bool {
	// Remove spaces and dashes
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")

	// Check if it's 10 digits
	if len(cleaned) != 10 {
		return false
	}

	// Check if all characters are digits
	for _, c := range cleaned {
		if c < '0' || c > '9' {
			return false
		}
	}

	// Indian mobile numbers start with 6, 7, 8, or 9
	firstDigit := cleaned[0]
	return firstDigit >= '6' && firstDigit <= '9'
}

// FormatIndianPhone formats phone number with country code
func FormatIndianPhone(phone string) string {
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")

	if strings.HasPrefix(cleaned, "+91") {
		return cleaned
	}

	if strings.HasPrefix(cleaned, "91") && len(cleaned) == 12 {
		return "+" + cleaned
	}

	return "+91" + cleaned
}

// CalculateMiddlemanCut calculates middleman's profit
func CalculateMiddlemanCut(farmerPrice, retailPrice float64) float64 {
	if retailPrice <= farmerPrice {
		return 0.0
	}
	return retailPrice - farmerPrice
}

// CalculateMarkup calculates markup percentage
func CalculateMarkup(cost, selling float64) float64 {
	if cost == 0 {
		return 0.0
	}
	return ((selling - cost) / cost) * 100
}

// GenerateVerificationCode generates random 6-digit OTP
func GenerateVerificationCode() string {
	rand.Seed(time.Now().UnixNano())
	code := rand.Intn(900000) + 100000 // 100000-999999
	return fmt.Sprintf("%d", code)
}

// TruncateString truncates string to max length with ellipsis
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	if maxLen <= 3 {
		return s[:maxLen]
	}

	return s[:maxLen-3] + "..."
}

// FormatCurrency formats amount in Indian Rupees
func FormatCurrency(amount float64) string {
	return fmt.Sprintf("₹ %.2f", amount)
}

// ParseCurrency parses Indian currency string to float
func ParseCurrency(s string) (float64, error) {
	// Remove currency symbols and spaces
	cleaned := strings.ReplaceAll(s, "₹", "")
	cleaned = strings.ReplaceAll(cleaned, "Rs", "")
	cleaned = strings.ReplaceAll(cleaned, "Rs.", "")
	cleaned = strings.TrimSpace(cleaned)

	var amount float64
	_, err := fmt.Sscanf(cleaned, "%f", &amount)
	if err != nil {
		return 0, fmt.Errorf("invalid currency format: %w", err)
	}

	return amount, nil
}

// CalculatePriceRecommendation recommends selling price based on market
func CalculatePriceRecommendation(basePrice, marketPrice float64) (recommended float64, advice string) {
	if marketPrice >= basePrice*1.2 {
		return marketPrice * 0.95, "Great time to sell! Market price is high."
	}

	if marketPrice >= basePrice*1.1 {
		return marketPrice * 0.98, "Good time to sell. Favorable market conditions."
	}

	if marketPrice >= basePrice {
		return marketPrice, "Moderate market. Sell if urgent, otherwise wait."
	}

	return basePrice, "Market price is low. Consider waiting for better rates."
}

// ValidateEmail validates email format (basic)
func ValidateEmail(email string) bool {
	if email == "" {
		return true // Email is optional
	}

	// Basic validation: contains @ and .
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	if !strings.Contains(parts[1], ".") {
		return false
	}

	return true
}

// SanitizeString removes potentially dangerous characters
func SanitizeString(s string) string {
	// Remove null bytes and control characters
	return strings.Map(func(r rune) rune {
		if r == 0 || (r < 32 && r != '\n' && r != '\r' && r != '\t') {
			return -1
		}
		return r
	}, s)
}
