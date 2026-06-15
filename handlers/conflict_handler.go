package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

// GetConflicts returns conflict records with optional filtering.
// GET /api/conflicts?status=PENDING|RESOLVED|IGNORED&type=&from=&to=
func GetConflicts(c fiber.Ctx) error {
	q := database.DB.
		Preload("SessionA").
		Preload("SessionA.Class").
		Preload("SessionB").
		Preload("SessionB.Class").
		Preload("ResolvedByUser").
		Order("created_at DESC")

	if status := c.Query("status"); status != "" {
		q = q.Where("status = ?", status)
	}
	if conflictType := c.Query("type"); conflictType != "" {
		q = q.Where("type = ?", conflictType)
	}
	if from := c.Query("from"); from != "" {
		t, err := time.Parse("2006-01-02", from)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid from date"})
		}
		q = q.Where("created_at >= ?", t)
	}
	if to := c.Query("to"); to != "" {
		t, err := time.Parse("2006-01-02", to)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid to date"})
		}
		q = q.Where("created_at <= ?", t.Add(24*time.Hour))
	}

	var records []models.ConflictRecord
	if err := q.Find(&records).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch conflicts"})
	}

	resp := make([]dto.ConflictResponse, len(records))
	for i, r := range records {
		resp[i] = conflictToResponse(r)
	}
	return c.JSON(fiber.Map{"conflicts": resp, "count": len(resp)})
}

// ResolveConflict marks a conflict as RESOLVED.
// PATCH /api/conflicts/:id/resolve
func ResolveConflict(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid conflict ID"})
	}

	var conflict models.ConflictRecord
	if err := database.DB.First(&conflict, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Conflict not found"})
	}
	if conflict.Status != models.ConflictStatusPending {
		return c.Status(400).JSON(fiber.Map{"error": "Conflict is already resolved or ignored"})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	now := time.Now()
	conflict.Status = models.ConflictStatusResolved
	conflict.ResolvedBy = &userID
	conflict.ResolvedAt = &now

	if err := database.DB.Save(&conflict).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to resolve conflict"})
	}
	return c.JSON(conflictToResponse(conflict))
}

// IgnoreConflict marks a conflict as IGNORED (acknowledged, will not be fixed).
// PATCH /api/conflicts/:id/ignore
func IgnoreConflict(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid conflict ID"})
	}

	var conflict models.ConflictRecord
	if err := database.DB.First(&conflict, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Conflict not found"})
	}
	if conflict.Status != models.ConflictStatusPending {
		return c.Status(400).JSON(fiber.Map{"error": "Conflict is already resolved or ignored"})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	now := time.Now()
	conflict.Status = models.ConflictStatusIgnored
	conflict.ResolvedBy = &userID
	conflict.ResolvedAt = &now

	if err := database.DB.Save(&conflict).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to ignore conflict"})
	}
	return c.JSON(conflictToResponse(conflict))
}

func conflictToResponse(r models.ConflictRecord) dto.ConflictResponse {
	resp := dto.ConflictResponse{
		ID:          r.ID,
		Type:        r.Type,
		Severity:    r.Severity,
		Status:      r.Status,
		Description: r.Description,
		SessionAID:  r.SessionAID,
		SessionBID:  r.SessionBID,
		ResolvedBy:  r.ResolvedBy,
		ResolvedAt:  r.ResolvedAt,
		CreatedAt:   r.CreatedAt,
	}
	if r.SessionA != nil {
		resp.SessionADate = r.SessionA.SessionDate.Format("2006-01-02")
		resp.SessionATime = r.SessionA.StartTime + " – " + r.SessionA.EndTime
		if r.SessionA.Class != nil {
			resp.SessionAClass = r.SessionA.Class.Name
		}
	}
	if r.SessionB != nil {
		resp.SessionBDate = r.SessionB.SessionDate.Format("2006-01-02")
		resp.SessionBTime = r.SessionB.StartTime + " – " + r.SessionB.EndTime
		if r.SessionB.Class != nil {
			resp.SessionBClass = r.SessionB.Class.Name
		}
	}
	if r.ResolvedByUser != nil {
		resp.ResolvedByName = r.ResolvedByUser.UserName
	}
	return resp
}
