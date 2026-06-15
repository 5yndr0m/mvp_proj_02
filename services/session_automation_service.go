package services

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/models"
)

// SessionAutomationService handles automatic starting and ending of sessions
type SessionAutomationService struct {
	sriLankaLoc *time.Location
}

// NewSessionAutomationService creates a new session automation service
func NewSessionAutomationService() (*SessionAutomationService, error) {
	loc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		return nil, fmt.Errorf("failed to load Sri Lanka timezone: %w", err)
	}
	return &SessionAutomationService{sriLankaLoc: loc}, nil
}

// StartScheduledSessions checks for sessions that should start now and starts them
func (s *SessionAutomationService) StartScheduledSessions() error {
	now := time.Now().In(s.sriLankaLoc)
	currentDate := now.Format("2006-01-02")
	currentTime := now.Format("15:04")

	log.Printf("Checking for sessions to start at %s %s", currentDate, currentTime)

	// Find sessions that should start now (within 1 minute window)
	var sessionsToStart []models.ClassSession
	err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		Where("session_date = ? AND start_time <= ? AND start_time > ? AND status = ?",
			currentDate, currentTime, s.subtractMinutes(currentTime, 1), models.SessionStatusScheduled).
		Find(&sessionsToStart).Error

	if err != nil {
		return fmt.Errorf("failed to fetch sessions to start: %w", err)
	}

	for _, session := range sessionsToStart {
		err = s.StartSession(session.ID)
		if err != nil {
			log.Printf("Failed to start session %s: %v", session.ID, err)
			continue
		}
		log.Printf("Session started: %s - %s at %s (Room: %s)",
			session.Class.Subject.Name, session.Class.Teacher.FullName,
			session.StartTime, session.Classroom.Name)
	}

	return nil
}

// EndActiveSessions checks for sessions that should end now and ends them
func (s *SessionAutomationService) EndActiveSessions() error {
	now := time.Now().In(s.sriLankaLoc)
	currentDate := now.Format("2006-01-02")
	currentTime := now.Format("15:04")

	log.Printf("Checking for sessions to end at %s %s", currentDate, currentTime)

	// Find sessions that should end now (within 1 minute window)
	var sessionsToEnd []models.ClassSession
	err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		Where("session_date = ? AND end_time <= ? AND end_time > ? AND status = ?",
			currentDate, currentTime, s.subtractMinutes(currentTime, 1), models.SessionStatusActive).
		Find(&sessionsToEnd).Error

	if err != nil {
		return fmt.Errorf("failed to fetch sessions to end: %w", err)
	}

	for _, session := range sessionsToEnd {
		err = s.EndSession(session.ID)
		if err != nil {
			log.Printf("Failed to end session %s: %v", session.ID, err)
			continue
		}
		log.Printf("Session ended: %s - %s at %s (Room: %s)",
			session.Class.Subject.Name, session.Class.Teacher.FullName,
			session.EndTime, session.Classroom.Name)
	}

	return nil
}

// StartSession manually starts a specific session
func (s *SessionAutomationService) StartSession(sessionID uuid.UUID) error {
	var session models.ClassSession
	err := database.DB.First(&session, "id = ?", sessionID).Error
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	if session.Status != models.SessionStatusScheduled {
		return fmt.Errorf("session is not in SCHEDULED status, current status: %s", session.Status)
	}

	now := time.Now().In(s.sriLankaLoc)
	session.Status = models.SessionStatusActive
	session.ActualStart = &now

	err = database.DB.Save(&session).Error
	if err != nil {
		return fmt.Errorf("failed to start session: %w", err)
	}

	// Send notification to staff/admin
	go s.sendSessionStartNotification(session)

	return nil
}

// EndSession manually ends a specific session
func (s *SessionAutomationService) EndSession(sessionID uuid.UUID) error {
	var session models.ClassSession
	err := database.DB.First(&session, "id = ?", sessionID).Error
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	if session.Status != models.SessionStatusActive {
		return fmt.Errorf("session is not ACTIVE, current status: %s", session.Status)
	}

	now := time.Now().In(s.sriLankaLoc)
	session.Status = models.SessionStatusCompleted
	session.ActualEnd = &now

	err = database.DB.Save(&session).Error
	if err != nil {
		return fmt.Errorf("failed to end session: %w", err)
	}

	// Send notification to staff/admin
	go s.sendSessionEndNotification(session)

	return nil
}

// GetActiveSessionsInRoom returns all currently active sessions in a specific room
func (s *SessionAutomationService) GetActiveSessionsInRoom(roomID uuid.UUID) ([]models.ClassSession, error) {
	var sessions []models.ClassSession
	err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Where("classroom_id = ? AND status = ?", roomID, models.SessionStatusActive).
		Find(&sessions).Error

	return sessions, err
}

// GetTodayActiveSessions returns all currently active sessions for today
func (s *SessionAutomationService) GetTodayActiveSessions() ([]models.ClassSession, error) {
	today := time.Now().In(s.sriLankaLoc).Format("2006-01-02")
	var sessions []models.ClassSession
	err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		Where("session_date = ? AND status = ?", today, models.SessionStatusActive).
		Find(&sessions).Error

	return sessions, err
}

// IsRoomCurrentlyOccupied checks if a room is currently occupied by an active session
func (s *SessionAutomationService) IsRoomCurrentlyOccupied(roomID uuid.UUID) (bool, *models.ClassSession, error) {
	var session models.ClassSession
	err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Where("classroom_id = ? AND status = ?", roomID, models.SessionStatusActive).
		First(&session).Error

	if err != nil {
		if err.Error() == "record not found" {
			return false, nil, nil
		}
		return false, nil, err
	}

	return true, &session, nil
}

// GetUpcomingSessionsInRoom gets sessions scheduled to start in the next specified minutes for a room
func (s *SessionAutomationService) GetUpcomingSessionsInRoom(roomID uuid.UUID, withinMinutes int) ([]models.ClassSession, error) {
	now := time.Now().In(s.sriLankaLoc)
	currentDate := now.Format("2006-01-02")
	currentTime := now.Format("15:04")
	futureTime := s.addMinutes(currentTime, withinMinutes)

	var sessions []models.ClassSession
	err := database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Where("classroom_id = ? AND session_date = ? AND start_time > ? AND start_time <= ? AND status = ?",
			roomID, currentDate, currentTime, futureTime, models.SessionStatusScheduled).
		Order("start_time ASC").
		Find(&sessions).Error

	return sessions, err
}

// RunAutomationCycle runs one complete cycle of session automation (start + end)
func (s *SessionAutomationService) RunAutomationCycle() error {
	log.Println("Running session automation cycle...")

	// Start scheduled sessions
	err := s.StartScheduledSessions()
	if err != nil {
		log.Printf("Error starting scheduled sessions: %v", err)
	}

	// End active sessions
	err = s.EndActiveSessions()
	if err != nil {
		log.Printf("Error ending active sessions: %v", err)
	}

	return nil
}

// Helper function to subtract minutes from time string (HH:mm format)
func (s *SessionAutomationService) subtractMinutes(timeStr string, minutes int) string {
	t, err := time.Parse("15:04", timeStr)
	if err != nil {
		return timeStr
	}
	result := t.Add(-time.Duration(minutes) * time.Minute)
	return result.Format("15:04")
}

// Helper function to add minutes to time string (HH:mm format)
func (s *SessionAutomationService) addMinutes(timeStr string, minutes int) string {
	t, err := time.Parse("15:04", timeStr)
	if err != nil {
		return timeStr
	}
	result := t.Add(time.Duration(minutes) * time.Minute)
	return result.Format("15:04")
}

// sendSessionStartNotification sends notification when a session starts
func (s *SessionAutomationService) sendSessionStartNotification(session models.ClassSession) {
	// Load full session details
	database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		First(&session, "id = ?", session.ID)

	message := fmt.Sprintf("🟢 SESSION STARTED\n"+
		"Class: %s\n"+
		"Teacher: %s\n"+
		"Room: %s\n"+
		"Time: %s - %s\n"+
		"Started at: %s",
		session.Class.Subject.Name,
		session.Class.Teacher.FullName,
		session.Classroom.Name,
		session.StartTime, session.EndTime,
		session.ActualStart.Format("15:04:05"))

	// Log for now (you can integrate with your notification system)
	log.Printf("NOTIFICATION: %s", message)

	// TODO: Integrate with your existing notification service
	// You could call your WhatsApp/Email service here to notify admins
}

// sendSessionEndNotification sends notification when a session ends
func (s *SessionAutomationService) sendSessionEndNotification(session models.ClassSession) {
	// Load full session details
	database.DB.
		Preload("Class.Teacher").
		Preload("Class.Subject").
		Preload("Classroom").
		First(&session, "id = ?", session.ID)

	duration := session.ActualEnd.Sub(*session.ActualStart)

	message := fmt.Sprintf("🔴 SESSION ENDED\n"+
		"Class: %s\n"+
		"Teacher: %s\n"+
		"Room: %s\n"+
		"Scheduled: %s - %s\n"+
		"Ended at: %s\n"+
		"Duration: %.0f minutes",
		session.Class.Subject.Name,
		session.Class.Teacher.FullName,
		session.Classroom.Name,
		session.StartTime, session.EndTime,
		session.ActualEnd.Format("15:04:05"),
		duration.Minutes())

	// Log for now (you can integrate with your notification system)
	log.Printf("NOTIFICATION: %s", message)

	// TODO: Integrate with your existing notification service
}
