package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/services"
)

// CheckCollision checks whether a proposed schedule/session slot conflicts with existing bookings.
// POST /api/scheduling/check-collision
func CheckCollision(c fiber.Ctx) error {
	var req dto.CheckCollisionRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.ClassroomID == uuid.Nil || req.StartTime == "" || req.EndTime == "" {
		return c.Status(400).JSON(fiber.Map{"error": "classroom_id, start_time, and end_time are required"})
	}

	var conflicts []services.ConflictDetail

	if req.SessionDate != nil {
		// Session-based check (specific date)
		date, err := time.Parse("2006-01-02", *req.SessionDate)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid session_date format, expected YYYY-MM-DD"})
		}
		excludeID := uuid.Nil
		if req.ExcludeSessionID != nil {
			excludeID = *req.ExcludeSessionID
		}
		conflicts = services.CheckSessionCollision(
			database.DB, req.ClassroomID, date, req.StartTime, req.EndTime, excludeID,
		)
	} else {
		// Schedule-based check (recurring weekly day)
		excludeID := uuid.Nil
		if req.ExcludeScheduleID != nil {
			excludeID = *req.ExcludeScheduleID
		}
		conflicts = services.CheckScheduleCollision(
			database.DB, req.ClassroomID, req.DayOfWeek, req.StartTime, req.EndTime, excludeID,
		)
	}

	return c.JSON(dto.CollisionResult{
		HasConflict: len(conflicts) > 0,
		Conflicts:   conflicts,
	})
}

// RoomChange changes the classroom for a specific session.
// POST /api/scheduling/room-change
func RoomChange(c fiber.Ctx) error {
	var req dto.RoomChangeRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.SessionID == uuid.Nil || req.NewRoomID == uuid.Nil {
		return c.Status(400).JSON(fiber.Map{"error": "session_id and new_room_id are required"})
	}

	var session models.ClassSession
	if err := database.DB.First(&session, "id = ?", req.SessionID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}

	var newRoom models.Classroom
	if err := database.DB.First(&newRoom, "id = ?", req.NewRoomID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "New classroom not found"})
	}
	if !newRoom.IsUsable {
		return c.Status(400).JSON(fiber.Map{"error": "Selected classroom is not usable"})
	}

	// Collision check for the new room
	conflicts := services.CheckSessionCollision(
		database.DB, req.NewRoomID, session.SessionDate, session.StartTime, session.EndTime, session.ID,
	)
	if len(conflicts) > 0 {
		return c.Status(409).JSON(fiber.Map{
			"error":     "New room has a conflicting session at the same time",
			"conflicts": conflicts,
		})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	oldRoomID := session.ClassroomID

	// Record override
	override := models.ScheduleOverride{
		SessionID: session.ID,
		Type:      models.OverrideTypeRoomChange,
		OldRoomID: &oldRoomID,
		NewRoomID: &req.NewRoomID,
		Reason:    req.Reason,
		CreatedBy: userID,
	}
	database.DB.Create(&override)

	// Update session
	if err := database.DB.Model(&session).Update("classroom_id", req.NewRoomID).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update session room"})
	}

	return c.JSON(fiber.Map{"message": "Room changed successfully", "override_id": override.ID})
}

// GetOverrideHistory returns schedule override records.
// GET /api/scheduling/override-history?session_id=&class_id=&from=&to=
func GetOverrideHistory(c fiber.Ctx) error {
	q := database.DB.
		Preload("Session").
		Preload("Session.Class").
		Preload("OldRoom").
		Preload("NewRoom").
		Preload("CreatedByUser").
		Order("created_at DESC")

	if sessionID := c.Query("session_id"); sessionID != "" {
		id, err := uuid.Parse(sessionID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid session_id"})
		}
		q = q.Where("session_id = ?", id)
	}

	if classID := c.Query("class_id"); classID != "" {
		id, err := uuid.Parse(classID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid class_id"})
		}
		// Join through session to filter by class
		q = q.Joins("JOIN class_sessions ON class_sessions.id = schedule_overrides.session_id").
			Where("class_sessions.class_id = ?", id)
	}

	if from := c.Query("from"); from != "" {
		t, err := time.Parse("2006-01-02", from)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid from date"})
		}
		q = q.Where("schedule_overrides.created_at >= ?", t)
	}

	if to := c.Query("to"); to != "" {
		t, err := time.Parse("2006-01-02", to)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid to date"})
		}
		q = q.Where("schedule_overrides.created_at <= ?", t.Add(24*time.Hour))
	}

	var overrides []models.ScheduleOverride
	if err := q.Find(&overrides).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch override history"})
	}

	resp := make([]dto.OverrideResponse, len(overrides))
	for i, o := range overrides {
		r := dto.OverrideResponse{
			ID:        o.ID,
			SessionID: o.SessionID,
			Type:      o.Type,
			Reason:    o.Reason,
			CreatedBy: o.CreatedBy,
			CreatedAt: o.CreatedAt,
		}
		if o.OldDate != nil {
			d := o.OldDate.Format("2006-01-02")
			_ = d
			r.OldDate = o.OldDate
		}
		if o.NewDate != nil {
			r.NewDate = o.NewDate
		}
		r.OldStartTime = o.OldStartTime
		r.NewStartTime = o.NewStartTime
		r.OldEndTime = o.OldEndTime
		r.NewEndTime = o.NewEndTime
		if o.OldRoom != nil {
			r.OldRoomName = &o.OldRoom.Name
		}
		if o.NewRoom != nil {
			r.NewRoomName = &o.NewRoom.Name
		}
		if o.CreatedByUser != nil {
			r.CreatedByName = o.CreatedByUser.UserName
		}
		if o.Session != nil {
			r.SessionDate = o.Session.SessionDate.Format("2006-01-02")
			if o.Session.Class != nil {
				r.ClassName = o.Session.Class.Name
			}
		}
		resp[i] = r
	}

	return c.JSON(fiber.Map{"overrides": resp, "count": len(resp)})
}
