package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// callerUUID extracts the authenticated user's UUID from the Fiber context.
// It returns an error response and false if the value is missing or malformed,
// so callers can do:
//
//	userID, ok := callerUUID(c)
//	if !ok { return nil }
func callerUUID(c fiber.Ctx) (uuid.UUID, bool) {
	raw, ok := c.Locals("user_id").(string)
	if !ok || raw == "" {
		c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		return uuid.Nil, false
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid user context"})
		return uuid.Nil, false
	}
	return id, true
}
