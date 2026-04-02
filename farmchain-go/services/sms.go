package services

import (
	"fmt"
	"log"
	"os"
)

// SMSService handles SMS operations
type SMSService struct {
	AccountSID string
	AuthToken  string
	FromNumber string
	MockMode   bool
}

// NewSMSService creates a new SMS service
func NewSMSService() *SMSService {
	accountSID := os.Getenv("TWILIO_ACCOUNT_SID")
	authToken := os.Getenv("TWILIO_AUTH_TOKEN")
	fromNumber := os.Getenv("TWILIO_PHONE_NUMBER")

	// If credentials not provided, use mock mode
	mockMode := accountSID == "" || authToken == ""

	return &SMSService{
		AccountSID: accountSID,
		AuthToken:  authToken,
		FromNumber: fromNumber,
		MockMode:   mockMode,
	}
}

// SendSMS sends an SMS message
func (s *SMSService) SendSMS(to, message string) error {
	if s.MockMode {
		log.Printf("[MOCK SMS] To: %s, Message: %s", to, message)
		return nil
	}

	// In production, integrate with Twilio API
	// For now, mock mode for demo
	log.Printf("[SMS] Sent to %s: %s", to, message)
	return nil
}

// SendProductRegistrationSMS sends notification when product is registered
func (s *SMSService) SendProductRegistrationSMS(farmerPhone, productName, batchID string) error {
	message := fmt.Sprintf(
		"FarmChain: Your %s has been registered successfully! Batch ID: %s. Track at: http://localhost:5001/api/products/verify/%s",
		productName, batchID, batchID,
	)

	return s.SendSMS(farmerPhone, message)
}

// SendVerificationSMS sends verification code
func (s *SMSService) SendVerificationSMS(phone, code string) error {
	message := fmt.Sprintf("FarmChain verification code: %s. Valid for 10 minutes.", code)
	return s.SendSMS(phone, message)
}

// SendPriceAlertSMS sends price alert to farmer
func (s *SMSService) SendPriceAlertSMS(farmerPhone, productName string, currentPrice, recommendedPrice float64) error {
	message := fmt.Sprintf(
		"FarmChain Price Alert: %s market price is %.2f INR/kg (recommended: %.2f). Good time to sell!",
		productName, currentPrice, recommendedPrice,
	)

	return s.SendSMS(farmerPhone, message)
}

// SendTransactionSMS sends transaction confirmation
func (s *SMSService) SendTransactionSMS(phone, productName, buyerName string, amount float64) error {
	message := fmt.Sprintf(
		"FarmChain: %s sold to %s for Rs. %.2f. Payment will be credited soon.",
		productName, buyerName, amount,
	)

	return s.SendSMS(phone, message)
}

// SendWelcomeSMS sends welcome message to new user
func (s *SMSService) SendWelcomeSMS(phone, name string) error {
	message := fmt.Sprintf(
		"Welcome to FarmChain, %s! Your account is active. Track your products at: http://localhost:5001",
		name,
	)

	return s.SendSMS(phone, message)
}
