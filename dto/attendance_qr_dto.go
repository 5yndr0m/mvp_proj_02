package dto

import (
	"time"

	"github.com/google/uuid"
)

// ScanAttendanceRequest is sent by the student's device from the /attend page.
// Supports all three QR methods:
//   - CLASSROOM_QR — student scanned printed room QR (no token)
//   - SESSION_QR   — student scanned projector QR (token required)
//   - STUDENT_QR   — staff scanned student's personal QR (admission_no required)
type ScanAttendanceRequest struct {
	AdmissionNo string     `json:"admission_no"` // required for CLASSROOM_QR and SESSION_QR
	SessionID   uuid.UUID  `json:"session_id"`   // required for all methods
	QRToken     string     `json:"qr_token"`     // required for SESSION_QR
	Latitude    *float64   `json:"latitude"`
	Longitude   *float64   `json:"longitude"`
	Accuracy    *float64   `json:"accuracy"`
}

// ScanAttendanceResponse is returned after a successful scan.
type ScanAttendanceResponse struct {
	AttendanceID uuid.UUID `json:"attendance_id"`
	StudentName  string    `json:"student_name"`
	AdmissionNo  string    `json:"admission_no"`
	Status       string    `json:"status"`
	CheckInTime  time.Time `json:"check_in_time"`
	Method       string    `json:"method"`
	Distance     *float64  `json:"distance_meters,omitempty"` // populated when geofence was checked
}

// SessionQRTokenResponse is returned when a staff member generates a session QR token.
type SessionQRTokenResponse struct {
	ID        uuid.UUID  `json:"id"`
	SessionID uuid.UUID  `json:"session_id"`
	Token     string     `json:"token"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	// AttendURL is the full URL to embed in the QR image (built by the handler).
	AttendURL string `json:"attend_url"`
}
