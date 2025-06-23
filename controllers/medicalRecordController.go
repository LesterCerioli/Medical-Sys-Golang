package controllers

import (
	"time"

	domain "medical-sas-api/domain/dtos" // This is your import with "domain" alias
	"medical-sas-api/services/contracts"

	"github.com/gofiber/fiber/v2"
)

type MedicalRecordController struct {
	medicalRecordService contracts.MedicalRecordServiceContract
}

func NewMedicalRecordController(service contracts.MedicalRecordServiceContract) *MedicalRecordController {
	return &MedicalRecordController{
		medicalRecordService: service,
	}
}

// Update all Swagger annotations to use "domain" instead of "dtos"
// CreateMedicalRecord handles the creation of a new medical record
// @Summary Create a new medical record
// @Description Create a new medical record with patient, doctor, diagnosis, treatment, and notes
// @Tags Medical Records
// @Accept json
// @Produce json
// @Param record body domain.MedicalRecordRequestDTO true "Medical Record Data" // Changed dtos -> domain
// @Success 201 {object} domain.MedicalRecordResponseDTO // Changed dtos -> domain
// @Failure 400 {object} domain.ErrorResponse // Changed dtos -> domain
// @Failure 500 {object} domain.ErrorResponse // Changed dtos -> domain
// @Router /medical-records [post]
func (c *MedicalRecordController) CreateMedicalRecord(ctx *fiber.Ctx) error {
	var request domain.MedicalRecordRequestDTO

	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	recordID, err := c.medicalRecordService.Create(request)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create medical record",
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":      recordID,
		"message": "Medical record created successfully",
	})
}

// GetMedicalRecords handles fetching all medical records
// @Summary Get all medical records
// @Description Retrieve a list of all medical records
// @Tags Medical Records
// @Produce json
// @Success 200 {array} dtos.MedicalRecordResponseDTO
// @Failure 500 {object} dtos.ErrorResponse
// @Router /medical-records [get]
func (c *MedicalRecordController) GetMedicalRecords(ctx *fiber.Ctx) error {
	records, err := c.medicalRecordService.GetMedicalRecordList()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch medical records",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(records)
}

// GetMedicalRecordsByPatientName handles fetching medical records by patient name
// @Summary Get medical records by patient name
// @Description Retrieve medical records for a specific patient by name (case insensitive)
// @Tags Medical Records
// @Produce json
// @Param name path string true "Patient Name"
// @Success 200 {array} dtos.MedicalRecordResponseDTO
// @Failure 400 {object} dtos.ErrorResponse
// @Failure 404 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /medical-records/patient/{name} [get]
func (c *MedicalRecordController) GetMedicalRecordsByPatientName(ctx *fiber.Ctx) error {
	patientName := ctx.Params("name")
	if patientName == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Patient name is required",
		})
	}

	records, err := c.medicalRecordService.GetByPatientName(patientName)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch medical records",
		})
	}

	if len(records) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No records found for this patient",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(records)
}

// GetMedicalRecordsByCreatedDate handles fetching medical records by creation date
// @Summary Get medical records by creation date
// @Description Retrieve medical records created on a specific date (YYYY-MM-DD format)
// @Tags Medical Records
// @Produce json
// @Param date path string true "Creation Date (YYYY-MM-DD)"
// @Success 200 {array} dtos.MedicalRecordResponseDTO
// @Failure 400 {object} dtos.ErrorResponse
// @Failure 404 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /medical-records/created/{date} [get]
func (c *MedicalRecordController) GetMedicalRecordsByCreatedDate(ctx *fiber.Ctx) error {
	dateParam := ctx.Params("date")
	if dateParam == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Date parameter is required",
		})
	}

	date, err := time.Parse("2006-01-02", dateParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	records, err := c.medicalRecordService.GetByCreatedAt(date)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch medical records",
		})
	}

	if len(records) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No records found for this date",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(records)
}

// GetMedicalRecordsByUpdatedDate handles fetching medical records by update date
// @Summary Get medical records by update date
// @Description Retrieve medical records updated on a specific date (YYYY-MM-DD format)
// @Tags Medical Records
// @Produce json
// @Param date path string true "Update Date (YYYY-MM-DD)"
// @Success 200 {array} dtos.MedicalRecordResponseDTO
// @Failure 400 {object} dtos.ErrorResponse
// @Failure 404 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /medical-records/updated/{date} [get]
func (c *MedicalRecordController) GetMedicalRecordsByUpdatedDate(ctx *fiber.Ctx) error {
	dateParam := ctx.Params("date")
	if dateParam == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Date parameter is required",
		})
	}

	date, err := time.Parse("2006-01-02", dateParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid date format. Use YYYY-MM-DD",
		})
	}

	records, err := c.medicalRecordService.GetByUpdatedAt(date)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch medical records",
		})
	}

	if len(records) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No records found for this date",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(records)
}

// RegisterRoutes sets up all the medical record routes
func (c *MedicalRecordController) RegisterRoutes(router fiber.Router) {
	medicalRecords := router.Group("/medical-records")
	{
		medicalRecords.Post("", c.CreateMedicalRecord)
		medicalRecords.Get("", c.GetMedicalRecords)
		medicalRecords.Get("/patient/:name", c.GetMedicalRecordsByPatientName)
		medicalRecords.Get("/created/:date", c.GetMedicalRecordsByCreatedDate)
		medicalRecords.Get("/updated/:date", c.GetMedicalRecordsByUpdatedDate)
	}
}
