package middleware

import "github.com/gofiber/fiber/v3"

func AdminOnly(c fiber.Ctx) error {
	role, ok := c.Locals("role").(string)
	if !ok || role != "ADMIN" {
		return c.Status(403).JSON(fiber.Map{"error": "Access denied: Admins only"})
	}
	return c.Next()
}
