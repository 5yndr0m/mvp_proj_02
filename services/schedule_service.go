package services

import (
	"time"

	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/models"
)

func CheckScheduleConflict(classID, classroomID, teacherID uuid.UUID, dayOfWeek int, startTime, endTime string) (string, bool) {
	var count int64

	// Check classroom conflict
	database.DB.Model(&models.ClassSchedule{}).
		Where("classroom_id = ? AND day_of_week = ?", classroomID, dayOfWeek).
		Where("NOT (start_time >= ? OR end_time <= ?)", endTime, startTime).
		Count(&count)

	if count > 0 {
		return "This classroom is already booked for this time slot.", true
	}

	// Check teacher conflict
	database.DB.Table("class_schedules").
		Joins("JOIN classes ON classes.id = class_schedules.class_id").
		Where("classes.teacher_id = ? AND class_schedules.day_of_week = ?", teacherID, dayOfWeek).
		Where("NOT (class_schedules.start_time >= ? OR class_schedules.end_time <= ?)", endTime, startTime).
		Count(&count)

	if count > 0 {
		return "This teacher already has another class scheduled during this time.", true
	}

	return "", false
}

func CheckScheduleConflictExcluding(classID, classroomID, teacherID uuid.UUID, dayOfWeek int, startTime, endTime string, excludeScheduleID uuid.UUID) (string, bool) {
	var count int64

	// Check classroom conflict (excluding the current schedule)
	database.DB.Model(&models.ClassSchedule{}).
		Where("classroom_id = ? AND day_of_week = ? AND id != ?", classroomID, dayOfWeek, excludeScheduleID).
		Where("NOT (start_time >= ? OR end_time <= ?)", endTime, startTime).
		Count(&count)

	if count > 0 {
		return "This classroom is already booked for this time slot.", true
	}

	// Check teacher conflict (excluding the current schedule)
	database.DB.Table("class_schedules").
		Joins("JOIN classes ON classes.id = class_schedules.class_id").
		Where("classes.teacher_id = ? AND class_schedules.day_of_week = ? AND class_schedules.id != ?", teacherID, dayOfWeek, excludeScheduleID).
		Where("NOT (class_schedules.start_time >= ? OR class_schedules.end_time <= ?)", endTime, startTime).
		Count(&count)

	if count > 0 {
		return "This teacher already has another class scheduled during this time.", true
	}

	return "", false
}

// GenerateSessionsFromSchedules creates sessions for all active schedules within the given date range
// This should be called periodically (e.g., weekly) to generate upcoming sessions
func GenerateSessionsFromSchedules(startDate, endDate time.Time, createdBy uuid.UUID) error {
	// Load Sri Lanka timezone
	sriLankaLoc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		return err
	}

	// Ensure dates are in Sri Lanka timezone
	startDate = startDate.In(sriLankaLoc)
	endDate = endDate.In(sriLankaLoc)

	// Get all active schedules
	var schedules []models.ClassSchedule
	if err := database.DB.Preload("Class").Preload("Classroom").Find(&schedules).Error; err != nil {
		return err
	}

	// Iterate through each day in the date range
	for d := startDate; d.Before(endDate) || d.Equal(endDate); d = d.AddDate(0, 0, 1) {
		dayOfWeek := int(d.Weekday())

		// Find schedules for this day of week
		for _, schedule := range schedules {
			if schedule.DayOfWeek != dayOfWeek {
				continue
			}

			// Check if classroom is still usable
			if !schedule.Classroom.IsUsable {
				continue
			}

			// Check if session already exists for this date
			var existingCount int64
			database.DB.Model(&models.ClassSession{}).
				Where("schedule_id = ? AND session_date = ?", schedule.ID, d.Format("2006-01-02")).
				Count(&existingCount)

			if existingCount > 0 {
				continue // Session already exists
			}

			// Check for room conflicts (other sessions on this date/time)
			var conflictCount int64
			database.DB.Model(&models.ClassSession{}).
				Where("classroom_id = ? AND session_date = ?", schedule.ClassroomID, d.Format("2006-01-02")).
				Where("start_time < ? AND end_time > ?", schedule.EndTime, schedule.StartTime).
				Count(&conflictCount)

			if conflictCount > 0 {
				continue // Room is occupied by another session
			}

			// Create session from schedule
			session := models.ClassSession{
				ClassID:     schedule.ClassID,
				ClassroomID: schedule.ClassroomID,
				ScheduleID:  &schedule.ID, // Link back to the schedule
				SessionDate: d,
				StartTime:   schedule.StartTime,
				EndTime:     schedule.EndTime,
				CreatedBy:   createdBy,
			}

			if err := database.DB.Create(&session).Error; err != nil {
				// Log the error but continue with other sessions
				continue
			}
		}
	}

	return nil
}

// CancelScheduledSession cancels a specific session that was generated from a schedule
// This makes the room available for that specific date/time
func CancelScheduledSession(sessionID uuid.UUID) error {
	var session models.ClassSession
	if err := database.DB.First(&session, "id = ?", sessionID).Error; err != nil {
		return err
	}

	// Only allow cancelling sessions that were generated from schedules
	if session.ScheduleID == nil {
		return database.DB.Delete(&session).Error // Delete one-off sessions completely
	}

	// For scheduled sessions, just delete them (this frees up the room for that day)
	return database.DB.Delete(&session).Error
}

// CheckScheduleRoomAvailability checks if a room is available for a schedule on a specific date
// This considers both existing sessions and other schedules
func CheckScheduleRoomAvailability(roomID uuid.UUID, date time.Time, startTime, endTime string) (bool, error) {
	// Load Sri Lanka timezone
	sriLankaLoc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		return false, err
	}

	dateInSL := date.In(sriLankaLoc)
	dayOfWeek := int(dateInSL.Weekday())

	// Check for direct session conflicts on this date
	var sessionConflicts int64
	err = database.DB.Model(&models.ClassSession{}).
		Where("classroom_id = ? AND session_date = ?", roomID, dateInSL.Format("2006-01-02")).
		Where("start_time < ? AND end_time > ?", endTime, startTime).
		Count(&sessionConflicts).Error
	if err != nil {
		return false, err
	}

	if sessionConflicts > 0 {
		return false, nil // Room is occupied by existing sessions
	}

	// Check for recurring schedule conflicts on this day of week
	var scheduleConflicts int64
	err = database.DB.Model(&models.ClassSchedule{}).
		Where("classroom_id = ? AND day_of_week = ?", roomID, dayOfWeek).
		Where("start_time < ? AND end_time > ?", endTime, startTime).
		Count(&scheduleConflicts).Error
	if err != nil {
		return false, err
	}

	return scheduleConflicts == 0, nil
}
