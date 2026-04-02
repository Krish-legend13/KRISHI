package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Claims represents JWT claims
type Claims struct {
	UserID string `json:"userId"`
	Phone  string `json:"phone"`
	Name   string `json:"name"`
	Role   string `json:"role"` // "farmer" or "consumer"
	jwt.RegisteredClaims
}

// AuthMiddleware validates JWT token
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Authorization header required",
				"message": "Please provide a valid JWT token in Authorization header",
			})
			c.Abort()
			return
		}

		// Check if it starts with "Bearer "
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid authorization format",
				"message": "Authorization header must be: Bearer <token>",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Parse and validate token
		claims, err := ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid or expired token",
				"message": err.Error(),
			})
			c.Abort()
			return
		}

		// Set user info in context for handlers to use
		c.Set("userId", claims.UserID)
		c.Set("userPhone", claims.Phone)
		c.Set("userName", claims.Name)
		c.Set("userRole", claims.Role)
		c.Set("claims", claims)

		c.Next()
	}
}

// RequireRole middleware ensures user has specific role
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Authentication required",
			})
			c.Abort()
			return
		}

		role := userRole.(string)
		allowed := false
		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   fmt.Sprintf("Access denied. Required role: %v", allowedRoles),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// GenerateToken creates a new JWT token for user
func GenerateToken(userID, phone, name, role string) (string, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "farmchain-secret-key-2026" // Default for demo
	}

	// Create claims with user info
	claims := Claims{
		UserID: userID,
		Phone:  phone,
		Name:   name,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // 24 hours
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "FarmChain",
			Subject:   userID,
		},
	}

	// Create token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token with secret
	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates JWT token and returns claims
func ValidateToken(tokenString string) (*Claims, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "farmchain-secret-key-2026" // Default for demo
	}

	// Parse token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("token parsing failed: %w", err)
	}

	// Extract claims
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

// GetUserFromContext extracts user info from gin context
func GetUserFromContext(c *gin.Context) (userID, phone, name, role string, exists bool) {
	userIDVal, ok1 := c.Get("userId")
	phoneVal, ok2 := c.Get("userPhone")
	nameVal, ok3 := c.Get("userName")
	roleVal, ok4 := c.Get("userRole")

	if !ok1 || !ok2 || !ok3 || !ok4 {
		return "", "", "", "", false
	}

	return userIDVal.(string), phoneVal.(string), nameVal.(string), roleVal.(string), true
}

// RefreshToken generates a new token with extended expiry
func RefreshToken(oldTokenString string) (string, error) {
	// Validate old token
	claims, err := ValidateToken(oldTokenString)
	if err != nil {
		return "", fmt.Errorf("invalid token for refresh: %w", err)
	}

	// Generate new token with same user info
	return GenerateToken(claims.UserID, claims.Phone, claims.Name, claims.Role)
}

// OptionalAuth middleware that doesn't block if no token (for public endpoints with optional auth)
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			// No token provided, continue without user context
			c.Next()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			// Invalid format, continue without user context
			c.Next()
			return
		}

		tokenString := parts[1]
		claims, err := ValidateToken(tokenString)

		if err == nil {
			// Valid token, set user context
			c.Set("userId", claims.UserID)
			c.Set("userPhone", claims.Phone)
			c.Set("userName", claims.Name)
			c.Set("userRole", claims.Role)
			c.Set("claims", claims)
		}

		c.Next()
	}
}
