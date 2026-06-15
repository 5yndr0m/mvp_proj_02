package handlers

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/syetalabs/CMS-Backend/database"
	"github.com/syetalabs/CMS-Backend/dto"
	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/services"
	"github.com/syetalabs/CMS-Backend/utils"
)

// GetEmailStats returns aggregate email statistics from the email_logs table
func GetEmailStats(c fiber.Ctx) error {
	var stats dto.EmailStatsResponse

	database.DB.Model(&models.EmailLog{}).Count(&stats.TotalEmails)
	database.DB.Model(&models.EmailLog{}).Where("status = ?", models.EmailStatusSent).Count(&stats.SentEmails)
	database.DB.Model(&models.EmailLog{}).Where("status = ?", models.EmailStatusFailed).Count(&stats.FailedEmails)
	database.DB.Model(&models.EmailLog{}).Where("status = ?", models.EmailStatusPending).Count(&stats.PendingEmails)

	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	database.DB.Model(&models.EmailLog{}).Where("created_at >= ?", sevenDaysAgo).Count(&stats.LastWeekCount)

	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	database.DB.Model(&models.EmailLog{}).Where("created_at >= ?", thirtyDaysAgo).Count(&stats.LastMonthCount)

	if stats.TotalEmails > 0 {
		stats.SuccessRate = float64(stats.SentEmails) / float64(stats.TotalEmails) * 100
	} else {
		stats.SuccessRate = 0
	}

	return c.Status(http.StatusOK).JSON(stats)
}

// GetGuardians returns students with guardian communication details and optional filters
func GetGuardians(c fiber.Ctx) error {
	query := database.DB.Model(&models.Student{})

	if classID := c.Query("class_id"); classID != "" {
		query = query.Joins("JOIN enrollments ON enrollments.student_id = students.id").
			Where("enrollments.class_id = ? AND enrollments.status = 'ACTIVE'", classID)
	}

	if emailConsent := c.Query("email_consent"); emailConsent != "" {
		if emailConsent == "true" {
			query = query.Where("guardian_email_consent = ?", true)
		} else if emailConsent == "false" {
			query = query.Where("guardian_email_consent = ?", false)
		}
	}

	if search := c.Query("search"); search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"full_name ILIKE ? OR guardian_name ILIKE ? OR guardian_email ILIKE ?",
			like, like, like,
		)
	}

	var students []models.Student
	if err := query.Find(&students).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch guardians",
		})
	}

	responses := make([]dto.GuardianCommunicationResponse, 0, len(students))
	for _, student := range students {
		resp := dto.GuardianCommunicationResponse{
			StudentID:       student.ID.String(),
			StudentName:     student.FullName,
			GuardianName:    student.GuardianName,
			GuardianEmail:   student.GuardianEmail,
			GuardianContact: student.GuardianContact,
			EmailConsent:    student.GuardianEmailConsent,
			WhatsAppConsent: student.GuardianWhatsAppConsent,
		}

		var lastLog models.EmailLog
		if err := database.DB.Where("recipient_id = ?", student.ID).
			Order("created_at DESC").
			First(&lastLog).Error; err == nil {
			ts := lastLog.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
			resp.LastEmailSent = &ts
		}

		var count int64
		database.DB.Model(&models.EmailLog{}).Where("recipient_id = ?", student.ID).Count(&count)
		resp.TotalEmailsSent = count

		responses = append(responses, resp)
	}

	return c.Status(http.StatusOK).JSON(responses)
}

// SendBulkAnnouncement sends a bulk announcement email to guardians or specific recipients
func SendBulkAnnouncement(c fiber.Ctx) error {
	var req dto.SendBulkAnnouncementRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(http.StatusBadRequest).JSON(errors)
	}

	userUUID, ok := callerUUID(c)
	if !ok {
		return nil
	}

	emailSet := make(map[string]struct{})

	if len(req.ClassIDs) > 0 {
		var enrollments []models.Enrollment
		if err := database.DB.Preload("Student").
			Where("class_id IN ? AND status = 'ACTIVE'", req.ClassIDs).
			Find(&enrollments).Error; err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to fetch enrollments",
			})
		}
		for _, enrollment := range enrollments {
			if enrollment.Student == nil {
				continue
			}
			if req.OnlyWithEmail && !enrollment.Student.GuardianEmailConsent {
				continue
			}
			if enrollment.Student.GuardianEmail != "" {
				emailSet[enrollment.Student.GuardianEmail] = struct{}{}
			}
		}
	}

	for _, email := range req.Recipients {
		if email != "" {
			emailSet[email] = struct{}{}
		}
	}

	recipients := make([]string, 0, len(emailSet))
	for email := range emailSet {
		recipients = append(recipients, email)
	}

	totalRecipients := len(recipients)
	emailsSent := 0
	emailsFailed := 0

	bulkSvc := services.NewEmailService()

	for _, recipientEmail := range recipients {
		emailLog := models.EmailLog{
			RecipientEmail: recipientEmail,
			RecipientType:  models.RecipientTypeBulk,
			Subject:        req.Subject,
			Body:           req.Body,
			IsHTML:         req.IsHTML,
			EmailType:      models.EmailTypeBulkAnnouncement,
			Purpose:        "Bulk announcement: " + req.Subject,
			Status:         models.EmailStatusPending,
			SentBy:         userUUID,
		}

		if err := database.DB.Create(&emailLog).Error; err != nil {
			emailsFailed++
			continue
		}

		emailReq := services.EmailRequest{
			To:      []string{recipientEmail},
			Subject: req.Subject,
			Body:    req.Body,
			IsHTML:  req.IsHTML,
		}

		if sendErr := bulkSvc.SendEmail(emailReq); sendErr != nil {
			emailLog.Status = models.EmailStatusFailed
			emailLog.ErrorMessage = sendErr.Error()
			database.DB.Save(&emailLog)
			emailsFailed++
		} else {
			now := time.Now()
			emailLog.Status = models.EmailStatusSent
			emailLog.SentAt = &now
			database.DB.Save(&emailLog)
			emailsSent++
		}

		time.Sleep(300 * time.Millisecond)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":          "Bulk announcement processed",
		"emails_sent":      emailsSent,
		"emails_failed":    emailsFailed,
		"total_recipients": totalRecipients,
	})
}

// UpdateCommunicationPreferences updates a student's guardian communication consent settings
func UpdateCommunicationPreferences(c fiber.Ctx) error {
	studentID := c.Params("id")
	if studentID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Student ID is required",
		})
	}

	var req dto.UpdateCommunicationPreferencesRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	var student models.Student
	if err := database.DB.First(&student, "id = ?", studentID).Error; err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Student not found",
		})
	}

	if req.EmailConsent != nil {
		student.GuardianEmailConsent = *req.EmailConsent
	}
	if req.WhatsAppConsent != nil {
		student.GuardianWhatsAppConsent = *req.WhatsAppConsent
	}

	if err := database.DB.Save(&student).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update communication preferences",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":                    "Communication preferences updated",
		"student_id":                 student.ID.String(),
		"guardian_email_consent":     student.GuardianEmailConsent,
		"guardian_whatsapp_consent":  student.GuardianWhatsAppConsent,
	})
}
