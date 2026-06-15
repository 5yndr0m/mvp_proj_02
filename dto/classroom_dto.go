package dto

type ClassroomRequest struct {
	Name     string `json:"name" validate:"required"`
	Capacity int    `json:"capacity" validate:"required,gt=0"`
	IsUsable bool   `json:"is_usable"`
}

// ── Classroom Utility DTOs ────────────────────────────────────────────────────

type CreateClassroomUtilityRequest struct {
	UtilityType  string `json:"utility_type" validate:"required,oneof=AC PROJECTOR SMARTBOARD WHITEBOARD OTHER"`
	Quantity     int    `json:"quantity" validate:"required,gt=0"`
	IsFunctional bool   `json:"is_functional"`
	Notes        string `json:"notes"`
}

type UpdateClassroomUtilityRequest struct {
	Quantity     *int    `json:"quantity"`
	IsFunctional *bool   `json:"is_functional"`
	Notes        *string `json:"notes"`
}

// ── Classroom Maintenance DTOs ────────────────────────────────────────────────

type CreateMaintenanceRecordRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
}

type UpdateMaintenanceStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=REPORTED IN_PROGRESS COMPLETED"`
}
