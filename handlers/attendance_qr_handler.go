package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
)

const (
	defaultGeofenceRadius = 250.0 // metres
	lateGracePeriod       = 15    // minutes after start_time before marking LATE
	defaultTokenTTLMins   = 5     // session QR token lifetime
)

// ScanAttendance is the universal QR attendance endpoint.
// It is intentionally public (no JWT) so students can scan without an account.
// POST /api/attendance/scan
func ScanAttendance(c fiber.Ctx) error {
	var req dto.ScanAttendanceRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.SessionID == uuid.Nil {
		return c.Status(400).JSON(fiber.Map{"error": "session_id is required"})
	}
	if strings.TrimSpace(req.AdmissionNo) == "" {
		return c.Status(400).JSON(fiber.Map{"error": "admission_no is required"})
	}

	// 1. Load session (with classroom for geofencing)
	var session models.ClassSession
	if err := database.DB.
		Preload("Classroom").
		First(&session, "id = ?", req.SessionID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}
	if session.Status != models.SessionStatusActive {
		return c.Status(409).JSON(fiber.Map{"error": "Session is not currently active"})
	}

	// 2. Resolve student by admission number
	var student models.Student
	if err := database.DB.
		First(&student, "admission_no = ?", strings.TrimSpace(req.AdmissionNo)).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Student not found — check your admission number"})
	}

	// 3. Determine scan method
	method := models.CheckInMethodClassroomQR
	if req.QRToken != "" {
		method = models.CheckInMethodSessionQR
	}

	// 4. Validate session QR token when provided
	if method == models.CheckInMethodSessionQR {
		var token models.SessionQRToken
		if err := database.DB.
			First(&token, "token = ? AND session_id = ?", req.QRToken, req.SessionID).Error; err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid or expired QR token"})
		}
		if token.RevokedAt != nil {
			return c.Status(400).JSON(fiber.Map{"error": "This QR token has been revoked"})
		}
		if time.Now().After(token.ExpiresAt) {
			return c.Status(400).JSON(fiber.Map{"error": "QR token has expired — ask your lecturer to refresh it"})
		}
	}

	// 5. Geofence check (only when classroom has coordinates and client sends location)
	var distMeters *float64
	if session.Classroom != nil &&
		session.Classroom.Latitude != nil && session.Classroom.Longitude != nil &&
		req.Latitude != nil && req.Longitude != nil {

		radius := defaultGeofenceRadius
		if session.Classroom.AllowedRadiusMeters != nil && *session.Classroom.AllowedRadiusMeters > 0 {
			radius = *session.Classroom.AllowedRadiusMeters
		}
		if envR := os.Getenv("ATTENDANCE_GEOFENCE_RADIUS_METERS"); envR != "" {
			if _, err := fmt.Sscanf(envR, "%f", &radius); err == nil && radius > 0 {
				// env override applied
			}
		}

		dist := haversineMeters(*session.Classroom.Latitude, *session.Classroom.Longitude,
			*req.Latitude, *req.Longitude)
		distMeters = &dist

		if dist > radius {
			return c.Status(403).JSON(fiber.Map{
				"error":            fmt.Sprintf("You appear to be %.0f m away from %s (allowed: %.0f m)", dist, session.Classroom.Name, radius),
				"distance_meters":  dist,
				"allowed_meters":   radius,
			})
		}
	}

	// 6. Prevent duplicate check-in for this session
	var existing models.Attendance
	if err := database.DB.
		First(&existing, "session_id = ? AND student_id = ?", session.ID, student.ID).Error; err == nil {
		return c.Status(409).JSON(fiber.Map{"error": "Attendance already marked for this session"})
	}

	// 7. Determine PRESENT vs LATE
	status := "PRESENT"
	if session.ActualStart != nil {
		graceDeadline := session.ActualStart.Add(time.Duration(lateGracePeriod) * time.Minute)
		if time.Now().After(graceDeadline) {
			status = "LATE"
		}
	}

	// 8. Create attendance record
	now := time.Now()
	attendance := models.Attendance{
		SessionID:     session.ID,
		StudentID:     student.ID,
		MarkedBy:      student.ID, // self-check-in; staff UUID not available on public route
		Status:        status,
		CheckInMethod: method,
		CheckInTime:   &now,
		CheckInLat:    req.Latitude,
		CheckInLng:    req.Longitude,
	}

	if err := database.DB.Create(&attendance).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to record attendance"})
	}

	return c.Status(201).JSON(dto.ScanAttendanceResponse{
		AttendanceID: attendance.ID,
		StudentName:  student.FullName,
		AdmissionNo:  student.AdmissionNo,
		Status:       status,
		CheckInTime:  now,
		Method:       method,
		Distance:     distMeters,
	})
}

// GenerateSessionQRToken creates (or replaces) a time-limited QR token for a session.
// POST /api/sessions/:id/qr-token
func GenerateSessionQRToken(c fiber.Ctx) error {
	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	var session models.ClassSession
	if err := database.DB.Preload("Class").First(&session, "id = ?", sessionID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}
	if session.Status != models.SessionStatusActive {
		return c.Status(409).JSON(fiber.Map{"error": "Session must be ACTIVE to generate a QR token"})
	}

	// Revoke any existing un-revoked tokens for this session
	now := time.Now()
	database.DB.Model(&models.SessionQRToken{}).
		Where("session_id = ? AND revoked_at IS NULL", sessionID).
		Update("revoked_at", now)

	// Parse optional TTL from query param
	ttlMins := defaultTokenTTLMins
	if t := c.Query("ttl_minutes"); t != "" {
		fmt.Sscanf(t, "%d", &ttlMins)
		if ttlMins < 1 || ttlMins > 60 {
			ttlMins = defaultTokenTTLMins
		}
	}

	tokenStr, err := generateSecureToken()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	userID, _ := c.Locals("userID").(uuid.UUID)
	qrToken := models.SessionQRToken{
		SessionID: sessionID,
		Token:     tokenStr,
		ExpiresAt: now.Add(time.Duration(ttlMins) * time.Minute),
		CreatedBy: userID,
	}

	if err := database.DB.Create(&qrToken).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to save QR token"})
	}

	return c.Status(201).JSON(buildSessionQRResponse(qrToken, session))
}

// GetSessionQRToken returns the current active QR token for a session.
// GET /api/sessions/:id/qr-token
func GetSessionQRToken(c fiber.Ctx) error {
	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	var session models.ClassSession
	if err := database.DB.Preload("Class").First(&session, "id = ?", sessionID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Session not found"})
	}

	var token models.SessionQRToken
	if err := database.DB.
		Where("session_id = ? AND revoked_at IS NULL AND expires_at > ?", sessionID, time.Now()).
		Order("created_at DESC").
		First(&token).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "No active QR token for this session"})
	}

	return c.JSON(buildSessionQRResponse(token, session))
}

// RevokeSessionQRToken invalidates the current active QR token for a session.
// DELETE /api/sessions/:id/qr-token
func RevokeSessionQRToken(c fiber.Ctx) error {
	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid session ID"})
	}

	now := time.Now()
	result := database.DB.Model(&models.SessionQRToken{}).
		Where("session_id = ? AND revoked_at IS NULL", sessionID).
		Update("revoked_at", now)

	if result.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "No active QR token to revoke"})
	}

	return c.JSON(fiber.Map{"message": "QR token revoked"})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func generateSecureToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// haversineMeters returns the great-circle distance in metres between two lat/lng points.
func haversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadius = 6371000.0
	φ1 := lat1 * math.Pi / 180
	φ2 := lat2 * math.Pi / 180
	Δφ := (lat2 - lat1) * math.Pi / 180
	Δλ := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(Δφ/2)*math.Sin(Δφ/2) + math.Cos(φ1)*math.Cos(φ2)*math.Sin(Δλ/2)*math.Sin(Δλ/2)
	return earthRadius * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func buildSessionQRResponse(t models.SessionQRToken, session models.ClassSession) dto.SessionQRTokenResponse {
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3001"
	}

	className := ""
	if session.Class != nil {
		className = session.Class.Name
	}

	attendURL := fmt.Sprintf("%s/attend?session=%s&class=%s&date=%s&token=%s",
		frontendURL,
		session.ID.String(),
		className,
		session.SessionDate.Format("2006-01-02"),
		t.Token,
	)

	return dto.SessionQRTokenResponse{
		ID:        t.ID,
		SessionID: t.SessionID,
		Token:     t.Token,
		ExpiresAt: t.ExpiresAt,
		RevokedAt: t.RevokedAt,
		AttendURL: attendURL,
	}
}
