package services

import (
	"encoding/base64"
	"fmt"

	"github.com/skip2/go-qrcode"
)

// GenerateQRCode generates a QR code as base64 string
func GenerateQRCode(data string) (string, error) {
	// Generate QR code with medium recovery level
	qr, err := qrcode.New(data, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("failed to create QR code: %w", err)
	}

	// Convert to PNG bytes (256x256 pixels)
	pngBytes, err := qr.PNG(256)
	if err != nil {
		return "", fmt.Errorf("failed to generate PNG: %w", err)
	}

	// Encode to base64 with data URL prefix
	base64Image := base64.StdEncoding.EncodeToString(pngBytes)
	dataURL := fmt.Sprintf("data:image/png;base64,%s", base64Image)

	return dataURL, nil
}

// GenerateProductQR generates QR code for a product with verification URL
func GenerateProductQR(batchID string, baseURL string) (string, error) {
	if baseURL == "" {
		baseURL = "http://localhost:5001"
	}

	verificationURL := fmt.Sprintf("%s/api/products/verify/%s", baseURL, batchID)
	return GenerateQRCode(verificationURL)
}

// GenerateQRWithSize generates QR code with custom size
func GenerateQRWithSize(data string, size int) (string, error) {
	qr, err := qrcode.New(data, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("failed to create QR code: %w", err)
	}

	pngBytes, err := qr.PNG(size)
	if err != nil {
		return "", fmt.Errorf("failed to generate PNG: %w", err)
	}

	base64Image := base64.StdEncoding.EncodeToString(pngBytes)
	dataURL := fmt.Sprintf("data:image/png;base64,%s", base64Image)

	return dataURL, nil
}

// GenerateBatchQR generates QR for batch information
func GenerateBatchQR(batchID, farmerName, productName, harvestDate string) (string, error) {
	qrData := fmt.Sprintf(
		"Batch: %s\nFarmer: %s\nProduct: %s\nHarvest: %s\nVerify: http://localhost:5001/api/products/verify/%s",
		batchID, farmerName, productName, harvestDate, batchID,
	)

	return GenerateQRCode(qrData)
}
