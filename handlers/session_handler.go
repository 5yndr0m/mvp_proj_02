package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/services"
	"github.com/syetalabs/CMS-Backend/utils"
)

// CreateSession godoc
// @Summary      Create a class session
// @Description  Creates a single class occurrence on a specific date. If ScheduleID is provided, the session is treated as a scheduled occurrence. If nil, it is a one-off session (e.g. an extra class or a classroom change for that day). A classroom conflict check is always performed.
// @Tags         Sessions
// @Accept       json
// @Produce      json
// @Param        body body     dto.CreateSessionRequest true "Session details"
// @Success      201 {object} models.ClassSession
// @Failure      400 {object} fiber.Map "Validation or unusable classroom"
// @Failure      404 {object} fiber.Map "Class or classroom not found"
// @Failure      409 {object} fiber.Map "Classroom already booked"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions [post]
func CreateSession(c fiber.Ctx) error {
	var req dto.CreateSessionRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(errors)
	}

	// Verify class exists
	var class models.Class
	if err := database.DB.First(&class, "id = ?", req.ClassID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Class not found"})
	}

	// Verify classroom exists and is usable
	var classroom models.Classroom
	if err := database.DB.First(&classroom, "id = ?", req.ClassroomID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Classroom not found"})
	}
	if !classroom.IsUsable {
		return c.Status(400).JSON(fiber.Map{"error": "Classroom is not usable"})
	}

	sessionDate, err := time.Parse("2006-01-02", req.SessionDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session_date format, use YYYY-MM-DD"})
	}

	// Check that the classroom is free on this date and time window
	available, err := CheckRoomAvailability(req.ClassroomID, sessionDate, req.StartTime, req.EndTime)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not check room availability"})
	}
	if !available {
		return c.Status(409).JSON(fiber.Map{"error": "Classroom is already booked for this date and time"})
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	session := models.ClassSession{
		ClassID:     req.ClassID,
		ClassroomID: req.ClassroomID,
		ScheduleID:  req.ScheduleID, // nil for one-off sessions
		SessionDate: sessionDate,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		CreatedBy:   userUUID,
	}

	if err := database.DB.Create(&session).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create session"})
	}

	database.DB.Preload("Class.Teacher").Preload("Classroom").First(&session, "id = ?", session.ID)
	return c.Status(201).JSON(session)
}

// GetSessionsByClass godoc
// @Summary      Get sessions for a class
// @Description  Returns all sessions for a given class, ordered by date descending.
// @Tags         Sessions
// @Produce      json
// @Param        classId path     string true "Class UUID"
// @Success      200 {array}  models.ClassSession
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/class/{classId} [get]
func GetSessionsByClass(c fiber.Ctx) error {
	classID := c.Params("classId")
	var sessions []models.ClassSession

	if err := database.DB.
		Preload("Classroom").
		Where("class_id = ?", classID).
		Order("session_date DESC").
		Find(&sessions).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch sessions"})
	}

	return c.JSON(sessions)
}

// GetTodaySessions godoc
// @Summary      Get today's sessions
// @Description  Returns all class sessions scheduled for today across all classes, ordered by start time. Used by the dashboard.
// @Tags         Sessions
// @Produce      json
// @Success      200 {array}  models.ClassSession
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/today [get]
func GetTodaySessions(c fiber.Ctx) error {
	// Load Sri Lanka timezone
	sriLankaLoc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to load timezone"})
	}

	today := time.Now().In(sriLankaLoc).Format("2006-01-02")
	var sessions []models.ClassSession

	if err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		Where("session_date = ?", today).
		Order("start_time ASC").
		Find(&sessions).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch today's sessions"})
	}

	return c.JSON(sessions)
}

// StartSessionManually godoc
// @Summary      Manually start a session
// @Description  Manually starts a scheduled session before its scheduled time. Updates room availability immediately.
// @Tags         Sessions
// @Produce      json
// @Param        id  path     string true "Session UUID"
// @Success      200 {object} fiber.Map{message=string,session=models.ClassSession}
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      409 {object} fiber.Map "Session not in correct status"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/{id}/start [patch]
func StartSessionManually(c fiber.Ctx) error {
	sessionID := c.Params("id")
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	sessionService, err := services.NewSessionAutomationService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize session service"})
	}

	err = sessionService.StartSession(sessionUUID)
	if err != nil {
		if err.Error() == "session not found: record not found" {
			return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
		}
		return c.Status(409).JSON(fiber.Map{"error": err.Error()})
	}

	// Get updated session
	var session models.ClassSession
	database.DB.Preload("Class.Teacher").Preload("Class.Subject").Preload("Classroom").
		First(&session, "id = ?", sessionUUID)

	return c.JSON(fiber.Map{
		"message": "Session started manually",
		"session": session,
	})
}

// EndSessionManually godoc
// @Summary      Manually end a session
// @Description  Manually ends an active session before its scheduled end time. Frees up room availability immediately.
// @Tags         Sessions
// @Produce      json
// @Param        id  path     string true "Session UUID"
// @Success      200 {object} fiber.Map{message=string,session=models.ClassSession}
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      409 {object} fiber.Map "Session not active"
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/{id}/end [patch]
func EndSessionManually(c fiber.Ctx) error {
	sessionID := c.Params("id")
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	sessionService, err := services.NewSessionAutomationService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize session service"})
	}

	err = sessionService.EndSession(sessionUUID)
	if err != nil {
		if err.Error() == "session not found: record not found" {
			return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
		}
		return c.Status(409).JSON(fiber.Map{"error": err.Error()})
	}

	// Get updated session
	var session models.ClassSession
	database.DB.Preload("Class.Teacher").Preload("Class.Subject").Preload("Classroom").
		First(&session, "id = ?", sessionUUID)

	return c.JSON(fiber.Map{
		"message": "Session ended manually",
		"session": session,
	})
}

// GetActiveSessions godoc
// @Summary      Get all currently active sessions
// @Description  Returns all sessions that are currently in progress across all classrooms.
// @Tags         Sessions
// @Produce      json
// @Success      200 {array}  models.ClassSession
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/active [get]
func GetActiveSessions(c fiber.Ctx) error {
	sessionService, err := services.NewSessionAutomationService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize session service"})
	}

	sessions, err := sessionService.GetTodayActiveSessions()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch active sessions"})
	}

	return c.JSON(sessions)
}

// GetRoomStatus godoc
// @Summary      Get real-time room status
// @Description  Returns the current status of a specific room - whether it's occupied, by whom, and upcoming sessions.
// @Tags         Sessions
// @Produce      json
// @Param        roomId path     string true "Classroom UUID"
// @Success      200 {object} fiber.Map{occupied=bool,current_session=models.ClassSession,upcoming_sessions=[]models.ClassSession}
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/room/{roomId}/status [get]
func GetRoomStatus(c fiber.Ctx) error {
	roomID := c.Params("roomId")
	roomUUID, err := uuid.Parse(roomID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid room ID"})
	}

	sessionService, err := services.NewSessionAutomationService()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize session service"})
	}

	// Check if room is currently occupied
	occupied, currentSession, err := sessionService.IsRoomCurrentlyOccupied(roomUUID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not check room status"})
	}

	// Get upcoming sessions in the next 2 hours
	upcomingSessions, err := sessionService.GetUpcomingSessionsInRoom(roomUUID, 120)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch upcoming sessions"})
	}

	response := fiber.Map{
		"occupied":          occupied,
		"upcoming_sessions": upcomingSessions,
	}

	if occupied && currentSession != nil {
		response["current_session"] = currentSession
	}

	return c.JSON(response)
}

// GenerateSessionsFromSchedules godoc
// @Summary      Generate sessions from schedules
// @Description  Creates sessions for all active schedules within a specified date range. This should be called periodically to generate upcoming sessions from recurring schedules.
// @Tags         Sessions
// @Accept       json
// @Produce      json
// @Param        body body     dto.GenerateSessionsRequest true "Date range for session generation"
// @Success      200 {object} fiber.Map{message=string,sessions_created=int}
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/generate [post]
func GenerateSessionsFromSchedules(c fiber.Ctx) error {
	var req dto.GenerateSessionsRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid start_date format, use YYYY-MM-DD"})
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid end_date format, use YYYY-MM-DD"})
	}

	if endDate.Before(startDate) {
		return c.Status(400).JSON(fiber.Map{"error": "end_date must be after start_date"})
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	// Count sessions before generation
	var beforeCount int64
	database.DB.Model(&models.ClassSession{}).
		Where("session_date >= ? AND session_date <= ?", req.StartDate, req.EndDate).
		Count(&beforeCount)

	err = services.GenerateSessionsFromSchedules(startDate, endDate, userUUID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate sessions"})
	}

	// Count sessions after generation
	var afterCount int64
	database.DB.Model(&models.ClassSession{}).
		Where("session_date >= ? AND session_date <= ?", req.StartDate, req.EndDate).
		Count(&afterCount)

	sessionsCreated := afterCount - beforeCount

	return c.JSON(fiber.Map{
		"message":          "Sessions generated successfully",
		"sessions_created": sessionsCreated,
	})
}

// GetSessionsByDateRange godoc
// @Summary      Get sessions within a date range
// @Description  Returns all sessions scheduled within the specified date range, ordered by date and start time.
// @Tags         Sessions
// @Produce      json
// @Param        start_date query string true "Start date in YYYY-MM-DD format"
// @Param        end_date   query string true "End date in YYYY-MM-DD format"
// @Success      200 {array}  models.ClassSession
// @Failure      400 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/range [get]
func GetSessionsByDateRange(c fiber.Ctx) error {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "start_date and end_date query parameters are required"})
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid start_date format, use YYYY-MM-DD"})
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid end_date format, use YYYY-MM-DD"})
	}

	if endDate.Before(startDate) {
		return c.Status(400).JSON(fiber.Map{"error": "end_date must be after or equal to start_date"})
	}

	var sessions []models.ClassSession

	if err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		Where("session_date >= ? AND session_date <= ?", startDate, endDate).
		Order("session_date ASC, start_time ASC").
		Find(&sessions).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not fetch sessions"})
	}

	return c.JSON(sessions)
}

// CancelSession godoc
// @Summary      Cancel a session
// @Description  Cancels a specific session. If it's a session generated from a schedule, it frees up the room for that specific date/time. If it's a one-off session, it gets deleted completely.
// @Tags         Sessions
// @Produce      json
// @Param        id  path     string true "Session UUID"
// @Success      200 {object} fiber.Map{message=string}
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Security     BearerAuth
// @Router       /sessions/{id}/cancel [delete]
func CancelSession(c fiber.Ctx) error {
	sessionID := c.Params("id")
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	err = services.CancelScheduledSession(sessionUUID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}

	return c.JSON(fiber.Map{"message": "Session cancelled successfully"})
}

// DelaySession shifts a session's start and end time forward by N minutes.
// PATCH /api/sessions/:id/delay
func DelaySession(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	var req dto.DelaySessionRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.Minutes <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "minutes must be a positive integer"})
	}

	var session models.ClassSession
	if err := database.DB.First(&session, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}
	if session.Status == models.SessionStatusCompleted || session.Status == models.SessionStatusCancelled {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot delay a completed or cancelled session"})
	}

	newStart, err := services.AddMinutesToTime(session.StartTime, req.Minutes)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid start time on session"})
	}
	newEnd, err := services.AddMinutesToTime(session.EndTime, req.Minutes)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid end time on session"})
	}

	// Collision check in same room
	conflicts := services.CheckSessionCollision(
		database.DB, session.ClassroomID, session.SessionDate, newStart, newEnd, session.ID,
	)
	if len(conflicts) > 0 {
		return c.Status(409).JSON(fiber.Map{
			"error":     "Delayed time conflicts with another session in the same room",
			"conflicts": conflicts,
		})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	oldStart := session.StartTime
	oldEnd := session.EndTime

	override := models.ScheduleOverride{
		SessionID:    session.ID,
		Type:         models.OverrideTypeDelay,
		OldStartTime: &oldStart,
		NewStartTime: &newStart,
		OldEndTime:   &oldEnd,
		NewEndTime:   &newEnd,
		Reason:       req.Reason,
		CreatedBy:    userID,
	}
	database.DB.Create(&override)

	if err := database.DB.Model(&session).Updates(map[string]interface{}{
		"start_time": newStart,
		"end_time":   newEnd,
	}).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update session"})
	}

	session.StartTime = newStart
	session.EndTime = newEnd
	return c.JSON(session)
}

// RescheduleSession moves a session to a different date and/or time.
// PATCH /api/sessions/:id/reschedule
func RescheduleSession(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	var req dto.RescheduleSessionRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.NewDate == "" || req.NewStartTime == "" || req.NewEndTime == "" {
		return c.Status(400).JSON(fiber.Map{"error": "new_date, new_start_time, and new_end_time are required"})
	}

	newDate, err := time.Parse("2006-01-02", req.NewDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid new_date format, expected YYYY-MM-DD"})
	}

	var session models.ClassSession
	if err := database.DB.First(&session, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}
	if session.Status == models.SessionStatusCompleted || session.Status == models.SessionStatusCancelled {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot reschedule a completed or cancelled session"})
	}

	// Collision check at new date/time/room
	conflicts := services.CheckSessionCollision(
		database.DB, session.ClassroomID, newDate, req.NewStartTime, req.NewEndTime, session.ID,
	)
	if len(conflicts) > 0 {
		return c.Status(409).JSON(fiber.Map{
			"error":     "New time slot conflicts with another session",
			"conflicts": conflicts,
		})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	oldDate := session.SessionDate
	oldStart := session.StartTime
	oldEnd := session.EndTime

	override := models.ScheduleOverride{
		SessionID:    session.ID,
		Type:         models.OverrideTypeReschedule,
		OldDate:      &oldDate,
		NewDate:      &newDate,
		OldStartTime: &oldStart,
		NewStartTime: &req.NewStartTime,
		OldEndTime:   &oldEnd,
		NewEndTime:   &req.NewEndTime,
		Reason:       req.Reason,
		CreatedBy:    userID,
	}
	database.DB.Create(&override)

	if err := database.DB.Model(&session).Updates(map[string]interface{}{
		"session_date": newDate,
		"start_time":   req.NewStartTime,
		"end_time":     req.NewEndTime,
	}).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to reschedule session"})
	}

	session.SessionDate = newDate
	session.StartTime = req.NewStartTime
	session.EndTime = req.NewEndTime
	return c.JSON(session)
}

// ExtendSession extends a session's end time by N extra minutes.
// PATCH /api/sessions/:id/extend
func ExtendSession(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	var req dto.ExtendSessionRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.ExtraMinutes <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "extra_minutes must be a positive integer"})
	}

	var session models.ClassSession
	if err := database.DB.First(&session, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}
	if session.Status == models.SessionStatusCompleted || session.Status == models.SessionStatusCancelled {
		return c.Status(400).JSON(fiber.Map{"error": "Cannot extend a completed or cancelled session"})
	}

	newEnd, err := services.AddMinutesToTime(session.EndTime, req.ExtraMinutes)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid end time on session"})
	}

	// Collision check — same start, longer end
	conflicts := services.CheckSessionCollision(
		database.DB, session.ClassroomID, session.SessionDate, session.StartTime, newEnd, session.ID,
	)
	if len(conflicts) > 0 {
		return c.Status(409).JSON(fiber.Map{
			"error":     "Extended end time conflicts with another session in the same room",
			"conflicts": conflicts,
		})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	oldEnd := session.EndTime

	override := models.ScheduleOverride{
		SessionID:  session.ID,
		Type:       models.OverrideTypeExtend,
		OldEndTime: &oldEnd,
		NewEndTime: &newEnd,
		Reason:     req.Reason,
		CreatedBy:  userID,
	}
	database.DB.Create(&override)

	if err := database.DB.Model(&session).Update("end_time", newEnd).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to extend session"})
	}

	session.EndTime = newEnd
	return c.JSON(session)
}
