package services

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/color"
	"image/png"

	"github.com/skip2/go-qrcode"
)

type QRService struct{}

func NewQRService() *QRService {
	return &QRService{}
}

// GenerateQRCode generates a QR code for the given URL and returns it as a base64 encoded PNG
func (q *QRService) GenerateQRCode(url string) (string, error) {
	// Generate QR code
	qr, err := qrcode.New(url, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("failed to generate QR code: %w", err)
	}

	// Set custom colors and size
	qr.BackgroundColor = color.RGBA{255, 255, 255, 255} // White background
	qr.ForegroundColor = color.RGBA{0, 0, 0, 255}       // Black foreground

	// Generate PNG image
	img := qr.Image(256) // 256x256 pixels

	// Convert to bytes
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("failed to encode QR code as PNG: %w", err)
	}

	// Convert to base64
	base64Str := base64.StdEncoding.EncodeToString(buf.Bytes())

	return "data:image/png;base64," + base64Str, nil
}

// GenerateQRCodeBytes generates a QR code and returns the raw PNG bytes
func (q *QRService) GenerateQRCodeBytes(url string) ([]byte, error) {
	// Generate QR code
	qr, err := qrcode.New(url, qrcode.Medium)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	// Set custom colors and size
	qr.BackgroundColor = color.RGBA{255, 255, 255, 255} // White background
	qr.ForegroundColor = color.RGBA{0, 0, 0, 255}       // Black foreground

	// Generate PNG image
	img := qr.Image(256) // 256x256 pixels

	// Convert to bytes
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("failed to encode QR code as PNG: %w", err)
	}

	return buf.Bytes(), nil
}

// GenerateRegistrationQRCode generates a QR code specifically for student registration with custom styling
func (q *QRService) GenerateRegistrationQRCode(registrationURL, instituteName string) (string, error) {
	// Generate QR code with higher error correction for better readability
	qr, err := qrcode.New(registrationURL, qrcode.High)
	if err != nil {
		return "", fmt.Errorf("failed to generate registration QR code: %w", err)
	}

	// Set colors for better contrast
	qr.BackgroundColor = color.RGBA{255, 255, 255, 255} // White background
	qr.ForegroundColor = color.RGBA{37, 99, 235, 255}   // Blue foreground (matching typical academy colors)

	// Generate larger image for better scanning
	img := qr.Image(300) // 300x300 pixels

	// Convert to bytes
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("failed to encode registration QR code as PNG: %w", err)
	}

	// Convert to base64
	base64Str := base64.StdEncoding.EncodeToString(buf.Bytes())

	return "data:image/png;base64," + base64Str, nil
}
