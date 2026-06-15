package handlers

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

// CreateClassroom godoc
// @Summary      Add a classroom
// @Description  Registers a new physical classroom at the institute. Name must be unique.
// @Tags         Classrooms
// @Accept       json
// @Produce      json
// @Param        body body     dto.ClassroomRequest true "Classroom details"
// @Success      201 {object} models.Classroom
// @Failure      400 {object} fiber.Map
// @Failure      409 {object} fiber.Map "Name already exists"
// @Security     BearerAuth
// @Router       /classrooms [post]
func CreateClassroom(c fiber.Ctx) error {
	var req dto.ClassroomRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}
	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}
	classroom := models.Classroom{Name: req.Name, Capacity: req.Capacity, IsUsable: req.IsUsable, CreatedBy: userUUID}
	if err := database.DB.Create(&classroom).Error; err != nil {
		return c.Status(409).JSON(fiber.Map{"error": "Classroom name already exists or DB error"})
	}
	return c.Status(201).JSON(classroom)
}

// GetClassrooms godoc
// @Summary      List all classrooms
// @Description  Returns all classrooms including their usability status.
// @Tags         Classrooms
// @Produce      json
// @Success      200 {array}  models.Classroom
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms [get]
func GetClassrooms(c fiber.Ctx) error {
	var classrooms []models.Classroom
	if err := database.DB.Find(&classrooms).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch classrooms"})
	}
	return c.JSON(classrooms)
}

// UpdateClassroom godoc
// @Summary      Update classroom details
// @Description  Updates a classroom's name, capacity, and usability.
// @Tags         Classrooms
// @Accept       json
// @Produce      json
// @Param        id   path     string               true "Classroom UUID"
// @Param        body body     dto.ClassroomRequest true "Updated classroom details"
// @Success      200 {object} models.Classroom
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id} [put]
func UpdateClassroom(c fiber.Ctx) error {
	id := c.Params("id")
	var req dto.ClassroomRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}
	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	classroom.Name = req.Name
	classroom.Capacity = req.Capacity
	classroom.IsUsable = req.IsUsable
	if err := database.DB.Save(&classroom).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update classroom"})
	}
	return c.JSON(classroom)
}

// ToggleClassroomUsability godoc
// @Summary      Toggle classroom usability
// @Description  Marks a classroom as usable or unusable (e.g. under maintenance). Does not affect existing sessions.
// @Tags         Classrooms
// @Produce      json
// @Param        id  path     string true "Classroom UUID"
// @Success      200 {object} fiber.Map{message=string,id=string,is_usable=bool}
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/usable [patch]
func ToggleClassroomUsability(c fiber.Ctx) error {
	id := c.Params("id")
	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	classroom.IsUsable = !classroom.IsUsable
	if err := database.DB.Save(&classroom).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not update classroom"})
	}
	return c.JSON(fiber.Map{"message": "Classroom usability toggled", "id": classroom.ID, "is_usable": classroom.IsUsable})
}

// GetAvailableRooms godoc
// @Summary      Get available classrooms
// @Description  Returns usable classrooms with no session conflicting the given date and time window. Defaults to checking availability right now if no params are provided.
// @Tags         Classrooms
// @Produce      json
// @Param        date        query    string false "Date to check (YYYY-MM-DD). Defaults to today."
// @Param        start_time  query    string false "Start of window (HH:mm). Defaults to current time."
// @Param        end_time    query    string false "End of window (HH:mm). Defaults to current time + 1 min."
// @Success      200 {array}  models.Classroom
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/available [get]
func GetAvailableRooms(c fiber.Ctx) error {
	dateStr := c.Query("date")
	startStr := c.Query("start_time")
	endStr := c.Query("end_time")

	// Load Sri Lanka timezone
	sriLankaLoc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to load timezone"})
	}

	checkDate := time.Now().In(sriLankaLoc)
	if dateStr != "" {
		parsed, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid date format, use YYYY-MM-DD"})
		}
		checkDate = parsed
	}

	if startStr == "" || endStr == "" {
		now := time.Now().In(sriLankaLoc)
		startStr = now.Format("15:04")
		endMin := now.Minute() + 1
		endHour := now.Hour()
		if endMin >= 60 {
			endMin = 0
			endHour++
		}
		endStr = fmt.Sprintf("%02d:%02d", endHour, endMin)
	} else {
		if _, err := time.Parse("15:04", startStr); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid start_time format, use HH:mm"})
		}
		if _, err := time.Parse("15:04", endStr); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid end_time format, use HH:mm"})
		}
		if endStr <= startStr {
			return c.Status(400).JSON(fiber.Map{"error": "end_time must be after start_time"})
		}
	}

	// Check conflicts from sessions, schedules, AND currently active sessions
	checkDateStr := checkDate.Format("2006-01-02")
	dayOfWeek := int(checkDate.Weekday())

	// log.Printf("GetAvailableRooms: date=%s, day_of_week=%d, start_time=%s, end_time=%s",
	// 	checkDateStr, dayOfWeek, startStr, endStr)

	// If checking for current time, prioritize currently active sessions
	var occupiedFromActiveSessions []string
	if checkDateStr == time.Now().In(sriLankaLoc).Format("2006-01-02") {
		// Check for currently active sessions (real-time occupancy)
		database.DB.Model(&models.ClassSession{}).
			Select("classroom_id").
			Where("status = ?", "ACTIVE").
			Pluck("classroom_id", &occupiedFromActiveSessions)
	}

	// Check scheduled sessions for this date (excluding cancelled ones)
	var occupiedFromSessions []string
	database.DB.Model(&models.ClassSession{}).
		Select("classroom_id").
		Where("session_date = ? AND status != ?", checkDateStr, "CANCELLED").
		Where("start_time < ? AND end_time > ?", endStr, startStr).
		Pluck("classroom_id", &occupiedFromSessions)

	// log.Printf("Occupied from sessions: %v", occupiedFromSessions)

	// Check recurring schedules for this day of week (only if no conflicting session exists)
	var occupiedFromSchedules []string
	database.DB.Model(&models.ClassSchedule{}).
		Select("classroom_id").
		Where("day_of_week = ?", dayOfWeek).
		Where("start_time < ? AND end_time > ?", endStr, startStr).
		Where("classroom_id NOT IN (?)",
			database.DB.Model(&models.ClassSession{}).
				Select("classroom_id").
				Where("session_date = ? AND status != ?", checkDateStr, "CANCELLED")).
		Pluck("classroom_id", &occupiedFromSchedules)

	// log.Printf("Occupied from schedules: %v", occupiedFromSchedules)

	// Combine all lists of occupied room IDs
	occupiedRoomIDs := make(map[string]bool)

	// Active sessions take highest priority
	for _, id := range occupiedFromActiveSessions {
		occupiedRoomIDs[id] = true
	}

	for _, id := range occupiedFromSessions {
		occupiedRoomIDs[id] = true
	}
	for _, id := range occupiedFromSchedules {
		occupiedRoomIDs[id] = true
	}

	// Convert to slice for NOT IN query
	var occupiedSlice []string
	for id := range occupiedRoomIDs {
		occupiedSlice = append(occupiedSlice, id)
	}

	// log.Printf("Total occupied room IDs: %v", occupiedSlice)

	var availableRooms []models.Classroom
	if len(occupiedSlice) == 0 {
		// No conflicts, all usable rooms are available
		if err := database.DB.Where("is_usable = true").Find(&availableRooms).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Could not fetch available rooms"})
		}
	} else {
		// Exclude occupied rooms
		if err := database.DB.Where("is_usable = true AND id NOT IN ?", occupiedSlice).Find(&availableRooms).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Could not fetch available rooms"})
		}
	}

	return c.JSON(availableRooms)
}

// GetClassroomHistory godoc
// @Summary      Session history for a classroom
// @Description  Returns all sessions held in the room within a date range (defaults to last 30 days).
// @Tags         Classrooms
// @Produce      json
// @Param        id   path  string false "Classroom UUID"
// @Param        from query string false "Start date YYYY-MM-DD (default: 30 days ago)"
// @Param        to   query string false "End date YYYY-MM-DD (default: today)"
// @Success      200 {array}  models.ClassSession
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/{id}/history [get]
func GetClassroomHistory(c fiber.Ctx) error {
	id := c.Params("id")
	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}

	sriLankaLoc, _ := time.LoadLocation("Asia/Colombo")
	now := time.Now().In(sriLankaLoc)

	toDate := now
	fromDate := now.AddDate(0, 0, -30)

	if fromStr := c.Query("from"); fromStr != "" {
		if t, err := time.Parse("2006-01-02", fromStr); err == nil {
			fromDate = t
		} else {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid from date, use YYYY-MM-DD"})
		}
	}
	if toStr := c.Query("to"); toStr != "" {
		if t, err := time.Parse("2006-01-02", toStr); err == nil {
			toDate = t
		} else {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid to date, use YYYY-MM-DD"})
		}
	}

	var sessions []models.ClassSession
	database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Where("classroom_id = ? AND session_date BETWEEN ? AND ?",
			id, fromDate.Format("2006-01-02"), toDate.Format("2006-01-02")).
		Order("session_date DESC, start_time DESC").
		Find(&sessions)

	return c.JSON(sessions)
}

// GetClassroomUtilization godoc
// @Summary      Utilization stats per classroom
// @Description  Returns session counts and utilization percentages for all classrooms in a date range. Defaults to last 7 days.
// @Tags         Classrooms
// @Produce      json
// @Param        from query string false "Start date YYYY-MM-DD"
// @Param        to   query string false "End date YYYY-MM-DD"
// @Success      200 {array}  fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /classrooms/utilization [get]
func GetClassroomUtilization(c fiber.Ctx) error {
	sriLankaLoc, _ := time.LoadLocation("Asia/Colombo")
	now := time.Now().In(sriLankaLoc)

	toDate := now
	fromDate := now.AddDate(0, 0, -7)

	if fromStr := c.Query("from"); fromStr != "" {
		if t, err := time.Parse("2006-01-02", fromStr); err == nil {
			fromDate = t
		}
	}
	if toStr := c.Query("to"); toStr != "" {
		if t, err := time.Parse("2006-01-02", toStr); err == nil {
			toDate = t
		}
	}

	// Fetch all classrooms
	var classrooms []models.Classroom
	if err := database.DB.Find(&classrooms).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch classrooms"})
	}

	// Count sessions per classroom in the date range
	type sessionCount struct {
		ClassroomID string
		Count       int64
	}
	var counts []sessionCount
	database.DB.Model(&models.ClassSession{}).
		Select("classroom_id, COUNT(*) as count").
		Where("session_date BETWEEN ? AND ? AND status != ?",
			fromDate.Format("2006-01-02"), toDate.Format("2006-01-02"), "CANCELLED").
		Group("classroom_id").
		Scan(&counts)

	countMap := make(map[string]int64)
	for _, sc := range counts {
		countMap[sc.ClassroomID] = sc.Count
	}

	// Capacity hours: assume 8 usable hours/day across the date range
	days := int(toDate.Sub(fromDate).Hours()/24) + 1
	totalHours := float64(days) * 8.0
	avgSessionHours := 2.0 // assume 2-hour average session

	type UtilizationRow struct {
		ClassroomName      string  `json:"classroomName"`
		UtilizationPercent int     `json:"utilizationPercent"`
		SessionsHeld       int64   `json:"sessionsHeld"`
		TotalCapacityHours float64 `json:"totalCapacityHours"`
	}

	result := make([]UtilizationRow, 0, len(classrooms))
	for _, cr := range classrooms {
		held := countMap[cr.ID.String()]
		usedHours := float64(held) * avgSessionHours
		pct := 0
		if totalHours > 0 {
			pct = int(usedHours / totalHours * 100)
			if pct > 100 {
				pct = 100
			}
		}
		result = append(result, UtilizationRow{
			ClassroomName:      cr.Name,
			UtilizationPercent: pct,
			SessionsHeld:       held,
			TotalCapacityHours: totalHours,
		})
	}

	return c.JSON(result)
}

// CheckRoomAvailability is a helper used internally by session and schedule creation.
// Returns true if the room is free for the given date/time window.
func CheckRoomAvailability(roomID uuid.UUID, date time.Time, startTime string, endTime string) (bool, error) {
	// Ensure date is in Sri Lanka timezone
	sriLankaLoc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		return false, err
	}
	dateInSL := date.In(sriLankaLoc)

	var count int64
	err = database.DB.Model(&models.ClassSession{}).
		Where("classroom_id = ? AND session_date = ?", roomID, dateInSL.Format("2006-01-02")).
		Where("start_time < ? AND end_time > ?", endTime, startTime).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count == 0, nil
}
