package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/services"
	"github.com/syetalabs/CMS-Backend/utils"
)

var qrService = services.NewQRService()

// GenerateQRCode handles QR code generation requests
func GenerateQRCode(c fiber.Ctx) error {
	url := c.Query("url")
	if url == "" {
		return c.Status(400).JSON(fiber.Map{"error": "URL parameter is required"})
	}

	// Generate QR code as base64
	qrCodeData, err := qrService.GenerateQRCode(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate QR code"})
	}

	return c.JSON(fiber.Map{
		"qr_code": qrCodeData,
		"url":     url,
	})
}

// ServeQRCode serves QR code as PNG image
func ServeQRCode(c fiber.Ctx) error {
	url := c.Query("url")
	if url == "" {
		return c.Status(400).JSON(fiber.Map{"error": "URL parameter is required"})
	}

	// Generate QR code as bytes
	qrCodeBytes, err := qrService.GenerateQRCodeBytes(url)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate QR code"})
	}

	// Set content type and return image
	c.Set("Content-Type", "image/png")
	c.Set("Cache-Control", "public, max-age=3600") // Cache for 1 hour
	return c.Send(qrCodeBytes)
}

// GenerateRegistrationQRCode handles registration-specific QR code generation
func GenerateRegistrationQRCode(c fiber.Ctx) error {
	url := c.Query("url")
	instituteName := c.Query("institute", utils.AcademyName())

	if url == "" {
		return c.Status(400).JSON(fiber.Map{"error": "URL parameter is required"})
	}

	// Generate registration QR code with branding
	qrCodeData, err := qrService.GenerateRegistrationQRCode(url, instituteName)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate registration QR code"})
	}

	return c.JSON(fiber.Map{
		"qr_code":        qrCodeData,
		"url":            url,
		"institute_name": instituteName,
	})
}
