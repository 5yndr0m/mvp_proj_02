package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"gorm.io/gorm"
)

// GetTeacherFinancialSummary
// @Summary      Teacher financial summary
// @Description  Returns per-class revenue and payout breakdown for a teacher in a given month (YYYY-MM). Optional class_id query param restricts to a single class.
// @Tags         Financial
// @Produce      json
// @Param        teacherId   path     string  true  "Teacher ID (UUID)"
// @Param        month       query    string  false "Month in YYYY-MM (defaults to last month)"
// @Param        class_id    query    string  false "Optional class id to filter"
// @Success      200 {object} dto.TeacherFinancialSummaryResponse
// @Failure      400 {object} fiber.Map
// @Failure      404 {object} fiber.Map
// @Failure      500 {object} fiber.Map
// @Router       /teachers/{teacherId}/financial-summary [get]
func GetTeacherFinancialSummary(c fiber.Ctx) error {
	teacherIdStr := c.Params("teacherId")
	if teacherIdStr == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "teacherId is required"})
	}

	teacherUUID, err := uuid.Parse(teacherIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid teacherId format"})
	}

	month := c.Query("month", "")
	if month == "" {
		// default to last month if not provided
		t := time.Now().AddDate(0, -1, 0)
		month = t.Format("2006-01")
	}

	classIDStr := c.Query("class_id", "")
	var classUUID *uuid.UUID
	if classIDStr != "" {
		cid, parseErr := uuid.Parse(classIDStr)
		if parseErr != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid class_id format"})
		}
		classUUID = &cid
	}

	// Load teacher info
	var teacher models.Teacher
	if err := database.DB.First(&teacher, "id = ?", teacherUUID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "teacher not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
	}

	// Aggregation: revenue and paid-student count per class for the teacher for the given month.
	// We also query enrollments separately to include enrolled student counts (distinct enrollment records).
	// Use COALESCE(payment_month, payment_date) to determine month; compare using to_char(...,'YYYY-MM')
	rowsQuery := `
SELECT
  c.id AS class_id,
  c.name AS class_name,
  COALESCE(c.payout_percentage, 0) AS payout_percentage,
  COALESCE(SUM(spr.amount), 0) AS revenue,
  COALESCE(COUNT(DISTINCT spr.student_id), 0) AS paid_students
FROM classes c
LEFT JOIN student_payment_records spr
  ON spr.class_id = c.id
  AND spr.payment_type = 'CLASS_PAYMENT'
  AND to_char(COALESCE(spr.payment_month, spr.payment_date), 'YYYY-MM') = ?
WHERE c.teacher_id = ?
`
	var params []interface{}
	params = append(params, month, teacherUUID)

	if classUUID != nil {
		rowsQuery += " AND c.id = ?\n"
		params = append(params, *classUUID)
	}

	rowsQuery += "GROUP BY c.id, c.name, c.payout_percentage ORDER BY c.name;"

	// Define a scanning struct for payments
	type clsRow struct {
		ClassID          uuid.UUID `gorm:"column:class_id"`
		ClassName        string    `gorm:"column:class_name"`
		PayoutPercentage float64   `gorm:"column:payout_percentage"`
		Revenue          float64   `gorm:"column:revenue"`
		PaidStudents     int64     `gorm:"column:paid_students"`
	}

	var clsRows []clsRow
	if err := database.DB.Raw(rowsQuery, params...).Scan(&clsRows).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("aggregation error: %v", err)})
	}

	// Now query enrollment counts per class (distinct enrolled students).
	enrollQuery := `
SELECT
  c.id AS class_id,
  COALESCE(COUNT(DISTINCT e.student_id), 0) AS enrolled_count
FROM classes c
LEFT JOIN enrollments e
  ON e.class_id = c.id
WHERE c.teacher_id = ?
`
	enrollParams := []interface{}{teacherUUID}
	if classUUID != nil {
		enrollQuery += " AND c.id = ?\n"
		enrollParams = append(enrollParams, *classUUID)
	}
	enrollQuery += "GROUP BY c.id;"

	type enrollRow struct {
		ClassID       uuid.UUID `gorm:"column:class_id"`
		EnrolledCount int64     `gorm:"column:enrolled_count"`
	}

	var enrollRows []enrollRow
	if err := database.DB.Raw(enrollQuery, enrollParams...).Scan(&enrollRows).Error; err != nil {
		// If enrollments query fails, proceed but log error in response message
		// (Don't fail the whole request; return what we can)
		enrollRows = []enrollRow{}
	}

	// Build a map for quick lookup of enrolled counts
	enrolledMap := make(map[string]int64, len(enrollRows))
	for _, er := range enrollRows {
		enrolledMap[er.ClassID.String()] = er.EnrolledCount
	}

	// Build DTO response
	resp := dto.TeacherFinancialSummaryResponse{
		Teacher: dto.TeacherInfo{
			ID:       teacher.ID.String(),
			FullName: teacher.FullName,
		},
		Month:       month,
		Classes:     make([]dto.ClassFinancialSummary, 0, len(clsRows)),
		GeneratedAt: time.Now(),
	}

	var totals dto.FinancialTotals
	for _, r := range clsRows {
		payoutAmt := r.Revenue * (r.PayoutPercentage / 100.0)
		enrolled := int(enrolledMap[r.ClassID.String()])
		paid := int(r.PaidStudents)

		resp.Classes = append(resp.Classes, dto.ClassFinancialSummary{
			ClassID:          r.ClassID.String(),
			ClassName:        r.ClassName,
			PayoutPercentage: r.PayoutPercentage,
			StudentCount:     paid,     // legacy: paid students (distinct)
			EnrolledStudents: enrolled, // from enrollments
			PaidStudents:     paid,     // explicit paid students field
			Revenue:          r.Revenue,
			PayoutAmount:     payoutAmt,
		})
		totals.TotalRevenue += r.Revenue
		totals.TotalPayout += payoutAmt
		totals.TotalStudents += paid
		totals.TotalEnrolledStudents += enrolled
		totals.TotalPaidStudents += paid
	}

	// For backward compatibility keep TotalStudents as TotalPaidStudents
	if totals.TotalStudents == 0 {
		totals.TotalStudents = totals.TotalPaidStudents
	}

	resp.Totals = totals

	return c.JSON(resp)
}
