package controllers

import (
	"fmt"
	domain "medical-sas-api/domain/dtos" // DTOs are in package domain, imported from medical-sas-api/domain/dtos
	"medical-sas-api/services/contracts"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// MedicalRecordController handles HTTP requests for medical records.
type MedicalRecordController struct {
	medicalRecordService contracts.MedicalRecordServiceContract
}

// NewMedicalRecordController creates a new instance of MedicalRecordController.
func NewMedicalRecordController(service contracts.MedicalRecordServiceContract) *MedicalRecordController {
	return &MedicalRecordController{
		medicalRecordService: service,
	}
}

// AddConsultationEntry handles the addition of a new consultation entry to a medical record.
// Path: POST /medical-records/:id/consultations
func (mrc *MedicalRecordController) AddConsultationEntry(c *fiber.Ctx) error {
	// Parse Medical Record ID from path parameter
	idParam := c.Params("id")
	medicalRecordID, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid medical record ID format",
		})
	}

	// Parse request body
	var requestDTO domain.AddHistoryRecordRequestDTO
	if err := c.BodyParser(&requestDTO); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}

	// TODO: Add input validation for requestDTO if a validation library/mechanism is in use.
	// Example:
	// if err := validate.Struct(requestDTO); err != nil {
	//     return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	// }

	// Call the service to add the consultation entry
	historyRecordDTO, err := mrc.medicalRecordService.AddConsultationToMedicalRecord(medicalRecordID, requestDTO)
	if err != nil {
		// Check for "not found" errors (this is a common way, might need adjustment based on service error types)
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		// For other errors, return 500
		// It's good practice to log the error server-side as well
		fmt.Printf("Error in AddConsultationEntry service call: %v\n", err) // Basic logging
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to add consultation entry",
		})
	}

	// If successful, return HTTP 201 (Created)
	return c.Status(http.StatusCreated).JSON(historyRecordDTO)
}
