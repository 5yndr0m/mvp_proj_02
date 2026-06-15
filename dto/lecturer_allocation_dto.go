package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateAllocationRequest struct {
	TeacherID            uuid.UUID `json:"teacher_id" validate:"required"`
	SubjectID            uuid.UUID `json:"subject_id" validate:"required"`
	SemesterID           uuid.UUID `json:"semester_id" validate:"required"`
	WeeklyHoursAllocated float64   `json:"weekly_hours_allocated" validate:"min=0"`
	TotalHoursAllocated  float64   `json:"total_hours_allocated" validate:"min=0"`
}

type UpdateAllocationRequest struct {
	WeeklyHoursAllocated *float64 `json:"weekly_hours_allocated"`
	TotalHoursAllocated  *float64 `json:"total_hours_allocated"`
}

type AllocationResponse struct {
	ID                   uuid.UUID `json:"id"`
	TeacherID            uuid.UUID `json:"teacher_id"`
	TeacherName          string    `json:"teacher_name"`
	SubjectID            uuid.UUID `json:"subject_id"`
	SubjectName          string    `json:"subject_name"`
	SemesterID           uuid.UUID `json:"semester_id"`
	SemesterName         string    `json:"semester_name"`
	WeeklyHoursAllocated float64   `json:"weekly_hours_allocated"`
	TotalHoursAllocated  float64   `json:"total_hours_allocated"`
	ConductedHours       float64   `json:"conducted_hours"` // derived from ClassSession data
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// LecturerHoursEntry is one row in the hours breakdown response.
type LecturerHoursEntry struct {
	SubjectID   uuid.UUID `json:"subject_id"`
	SubjectName string    `json:"subject_name"`
	Allocated   float64   `json:"allocated"`
	Conducted   float64   `json:"conducted"`
	Remaining   float64   `json:"remaining"`
	PercentDone float64   `json:"percent_done"`
}

type LecturerHoursResponse struct {
	TeacherID      uuid.UUID            `json:"teacher_id"`
	TeacherName    string               `json:"teacher_name"`
	SemesterID     *uuid.UUID           `json:"semester_id,omitempty"`
	SemesterName   string               `json:"semester_name,omitempty"`
	Subjects       []LecturerHoursEntry `json:"subjects"`
	TotalAllocated float64              `json:"total_allocated"`
	TotalConducted float64              `json:"total_conducted"`
}

// LecturerEffectivenessEntry is per-subject per-exam-type average.
type LecturerEffectivenessEntry struct {
	SubjectID   uuid.UUID `json:"subject_id"`
	SubjectName string    `json:"subject_name"`
	ExamType    string    `json:"exam_type"`
	AvgScore    float64   `json:"avg_score"`
	MaxScore    float64   `json:"max_score"`
	AvgPercent  float64   `json:"avg_percent"`
	Count       int       `json:"count"`
}

type LecturerEffectivenessResponse struct {
	TeacherID   uuid.UUID                    `json:"teacher_id"`
	TeacherName string                       `json:"teacher_name"`
	Results     []LecturerEffectivenessEntry `json:"results"`
}
