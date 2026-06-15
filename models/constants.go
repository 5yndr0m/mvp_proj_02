package models

// User roles
const (
	RoleAdmin = "ADMIN"
	RoleStaff = "STAFF"
)

// User statuses
const (
	UserStatusActive   = "ACTIVE"
	UserStatusInactive = "INACTIVE"
)

// Classroom statuses
const (
	ClassroomStatusUsable   = "USABLE"
	ClassroomStatusUnusable = "UNUSABLE"
)

// Classroom occupancy
const (
	ClassroomOccupancyFree     = "FREE"
	ClassroomOccupancyOccupied = "OCCUPIED"
)

// Class statuses
const (
	ClassStatusActive   = "ACTIVE"
	ClassStatusInactive = "INACTIVE"
)

// Enrollment statuses
const (
	EnrollmentStatusEnrolled  = "ENROLLED"
	EnrollmentStatusDropped   = "DROPPED"
	EnrollmentStatusCompleted = "COMPLETED"
)

// Attendance statuses
const (
	AttendanceStatusPresent = "PRESENT"
	AttendanceStatusAbsent  = "ABSENT"
	AttendanceStatusLate    = "LATE"
)

// Expense categories
const (
	ExpenseCategoryUtilities   = "UTILITIES"
	ExpenseCategoryMaintenance = "MAINTENANCE"
	ExpenseCategorySalary      = "SALARY"
	ExpenseCategorySupplies    = "SUPPLIES"
	ExpenseCategoryOther       = "OTHER"
)

// Audit action types
const (
	AuditLogin               = "LOGIN"
	AuditLogout              = "LOGOUT"
	AuditStudentAdmission    = "STUDENT_ADMISSION"
	AuditStudentUpdated      = "STUDENT_UPDATED"
	AuditPaymentCollected    = "PAYMENT_COLLECTED"
	AuditAttendanceMarked    = "ATTENDANCE_MARKED"
	AuditSessionCreated      = "SESSION_CREATED"
	AuditSessionUpdated      = "SESSION_UPDATED"
	AuditScheduleCreated     = "SCHEDULE_CREATED"
	AuditScheduleUpdated     = "SCHEDULE_UPDATED"
	AuditTeacherAdded        = "TEACHER_ADDED"
	AuditTeacherUpdated      = "TEACHER_UPDATED"
	AuditClassAdded          = "CLASS_ADDED"
	AuditClassUpdated        = "CLASS_UPDATED"
	AuditClassroomAdded      = "CLASSROOM_ADDED"
	AuditClassroomUpdated    = "CLASSROOM_UPDATED"
	AuditEnrollmentCreated   = "ENROLLMENT_CREATED"
	AuditEnrollmentUpdated   = "ENROLLMENT_UPDATED"
	AuditPaymentRecorded     = "PAYMENT_RECORDED"
	AuditPayoutProcessed     = "PAYOUT_PROCESSED"
	AuditExpenseAdded        = "EXPENSE_ADDED"
	AuditUserAdded           = "USER_ADDED"
	AuditUserUpdated         = "USER_UPDATED"
	AuditUserToggled         = "USER_TOGGLED"
	AuditUserDeleted         = "USER_DELETED"
	AuditSubjectAdded        = "SUBJECT_ADDED"
	AuditSubjectArchived     = "SUBJECT_ARCHIVED"
	AuditSubjectRestored     = "SUBJECT_RESTORED"
	AuditSubjectDeleted      = "SUBJECT_DELETED"
	AuditTeacherToggled      = "TEACHER_TOGGLED"
	AuditScheduleDeleted     = "SCHEDULE_DELETED"
	AuditSessionsGenerated   = "SESSIONS_GENERATED"
	AuditSessionStarted      = "SESSION_STARTED"
	AuditSessionEnded        = "SESSION_ENDED"
	AuditSessionCancelled    = "SESSION_CANCELLED"
	AuditEnrollmentDropped   = "ENROLLMENT_DROPPED"
	AuditEnrollmentCompleted = "ENROLLMENT_COMPLETED"
	AuditPaymentDeleted      = "PAYMENT_DELETED"
	AuditPayoutDeleted       = "PAYOUT_DELETED"
	AuditExpenseUpdated      = "EXPENSE_UPDATED"
	AuditExpenseDeleted      = "EXPENSE_DELETED"
	AuditDraftApproved       = "DRAFT_STUDENT_APPROVED"
	AuditDraftRejected       = "DRAFT_STUDENT_REJECTED"
)
