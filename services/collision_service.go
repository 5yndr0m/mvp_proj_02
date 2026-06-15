package services

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/models"
	"gorm.io/gorm"
)

// ConflictDetail describes a single detected scheduling conflict.
type ConflictDetail struct {
	Type        string    `json:"type"`         // DOUBLE_BOOKING | TEACHER_OVERLAP | ROOM_CONFLICT
	Severity    string    `json:"severity"`     // HIGH | MEDIUM | LOW
	SessionID   uuid.UUID `json:"session_id"`
	ClassName   string    `json:"class_name"`
	Day         int       `json:"day"`          // used for schedule checks
	Date        *string   `json:"date"`         // used for session checks (YYYY-MM-DD)
	StartTime   string    `json:"start_time"`
	EndTime     string    `json:"end_time"`
	RoomName    string    `json:"room_name"`
	Description string    `json:"description"`
}

// timesOverlap returns true when [startA, endA) and [startB, endB) share any time.
// Times are "HH:MM" strings.
func timesOverlap(startA, endA, startB, endB string) bool {
	return startA < endB && endA > startB
}

// CheckScheduleCollision checks whether a recurring schedule slot conflicts with
// existing sessions or other schedules on the same day in the same room.
// excludeScheduleID may be empty (zero UUID) to skip nothing — used for updates.
func CheckScheduleCollision(
	db *gorm.DB,
	classroomID uuid.UUID,
	dayOfWeek int,
	startTime, endTime string,
	excludeScheduleID uuid.UUID,
) []ConflictDetail {
	var conflicts []ConflictDetail

	// Check against existing schedules with the same room and day
	var schedules []models.ClassSchedule
	q := db.Preload("Class").Preload("Classroom").
		Where("classroom_id = ? AND day_of_week = ?", classroomID, dayOfWeek)
	if excludeScheduleID != uuid.Nil {
		q = q.Where("id != ?", excludeScheduleID)
	}
	q.Find(&schedules)

	for _, s := range schedules {
		if timesOverlap(startTime, endTime, s.StartTime, s.EndTime) {
			className := ""
			roomName := ""
			if s.Class != nil {
				className = s.Class.Name
			}
			if s.Classroom != nil {
				roomName = s.Classroom.Name
			}
			conflicts = append(conflicts, ConflictDetail{
				Type:        models.ConflictTypeRoomConflict,
				Severity:    models.ConflictSeverityHigh,
				SessionID:   s.ID,
				ClassName:   className,
				Day:         dayOfWeek,
				StartTime:   s.StartTime,
				EndTime:     s.EndTime,
				RoomName:    roomName,
				Description: fmt.Sprintf("Room already booked for %s on day %d from %s to %s", className, dayOfWeek, s.StartTime, s.EndTime),
			})
		}
	}

	return conflicts
}

// CheckSessionCollision checks whether a concrete session (on a specific date) conflicts
// with other sessions in the same room on that date.
// excludeSessionID may be uuid.Nil to exclude nothing.
func CheckSessionCollision(
	db *gorm.DB,
	classroomID uuid.UUID,
	sessionDate time.Time,
	startTime, endTime string,
	excludeSessionID uuid.UUID,
) []ConflictDetail {
	var conflicts []ConflictDetail

	var sessions []models.ClassSession
	q := db.Preload("Class").Preload("Classroom").
		Where("classroom_id = ? AND session_date = ? AND status != ?",
			classroomID, sessionDate.Format("2006-01-02"), models.SessionStatusCancelled)
	if excludeSessionID != uuid.Nil {
		q = q.Where("id != ?", excludeSessionID)
	}
	q.Find(&sessions)

	for _, s := range sessions {
		if timesOverlap(startTime, endTime, s.StartTime, s.EndTime) {
			className := ""
			roomName := ""
			if s.Class != nil {
				className = s.Class.Name
			}
			if s.Classroom != nil {
				roomName = s.Classroom.Name
			}
			dateStr := s.SessionDate.Format("2006-01-02")
			conflicts = append(conflicts, ConflictDetail{
				Type:        models.ConflictTypeRoomConflict,
				Severity:    models.ConflictSeverityHigh,
				SessionID:   s.ID,
				ClassName:   className,
				Date:        &dateStr,
				StartTime:   s.StartTime,
				EndTime:     s.EndTime,
				RoomName:    roomName,
				Description: fmt.Sprintf("Room already occupied by %s on %s from %s to %s", className, dateStr, s.StartTime, s.EndTime),
			})
		}
	}

	return conflicts
}

// AddMinutesToTime adds N minutes to a "HH:MM" string and returns the result.
func AddMinutesToTime(t string, minutes int) (string, error) {
	parsed, err := time.Parse("15:04", t)
	if err != nil {
		return "", fmt.Errorf("invalid time format %q: %w", t, err)
	}
	result := parsed.Add(time.Duration(minutes) * time.Minute)
	return result.Format("15:04"), nil
}
