package dto

type SubjectRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type SubjectDependencies struct {
	CanDelete         bool     `json:"can_delete"`
	CanSafeDelete     bool     `json:"can_safe_delete"`
	ActiveTeachers    int      `json:"active_teachers"`
	ActiveClasses     int      `json:"active_classes"`
	HistoricalRecords int      `json:"historical_records"`
	BlockingItems     []string `json:"blocking_items"`
	RecommendedAction string   `json:"recommended_action"`
}
