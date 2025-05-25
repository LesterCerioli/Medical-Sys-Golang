package controllers

import (
	"medical-sas-api/services/contracts"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type PatientController struct {
	PatientService contracts.PatientContractService
}

func NewPatientController(patientService contracts.PatientContractService) *PatientController {
	return &PatientController{PatientService: patientService}
}

// CreatePatient handles the creation of a new patient
// @Summary Create Patient
// @Description Create a new patient in the system
// @Tags Patients
// @Accept json
// @Produce json
// @Param patient body contracts.PatientDTO true "Patient Data"
// @Success 201 {object} fiber.Map "Patient created successfully"
// @Failure 400 {object} ErrorResponse "Invalid request payload"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 500 {object} ErrorResponse "Failed to create patient"
// @Security BearerAuth
// @Router /patients [post]
func (pc *PatientController) CreatePatient(c *fiber.Ctx) error {
	var patient contracts.PatientDTO

	var patient contracts.PatientDTO

	// Parse request body into PatientDTO
	if err := c.BodyParser(&patient); err != nil {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid request payload"})
	}

	// NOTE: Authentication/Authorization checks are placeholders if real JWT middleware and RBAC are in place.
	// These would typically use claims from the JWT token.

	// Call the service to create a patient
	id, err := pc.PatientService.Create(patient)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to create patient", Details: err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "Patient created successfully", "id": id})
}

// GetPatientByCPF retrieves a patient by their CPF
// @Summary Get Patient by CPF
// @Description Retrieve a patient by CPF
// @Tags Patients
// @Accept json
// @Produce json
// @Param cpf path string true "CPF"
// @Success 200 {object} contracts.PatientDTO "Patient retrieved successfully" // Assuming GetByCPF returns a single patient or first match
// @Failure 400 {object} ErrorResponse "CPF parameter is required"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 404 {object} ErrorResponse "Patient not found"
// @Failure 500 {object} ErrorResponse "Failed to retrieve patient"
// @Security BearerAuth
// @Router /patients/{cpf} [get]
func (pc *PatientController) GetPatientByCPF(c *fiber.Ctx) error {
	cpf := c.Params("cpf")

	if cpf == "" { // Basic validation
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "CPF parameter is required"})
	}
	
	// NOTE: Authentication/Authorization checks are placeholders

	// Call the service to get patients by CPF
	patients, err := pc.PatientService.GetByCPF(cpf) // Assuming this returns a slice
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to retrieve patient", Details: err.Error()})
	}

	if len(patients) == 0 {
		return c.Status(http.StatusNotFound).JSON(ErrorResponse{Error: "Patient not found"})
	}
	
	// If GetByCPF is expected to return a single patient, you might return patients[0]
	// For now, returning the slice as per current method signature.
	// Swagger annotation @Success 200 {array} was changed to {object} contracts.PatientDTO,
	// this implies a single patient. If it's an array, it should be {array} contracts.PatientDTO.
	// Let's assume for now it should be a single patient for the /patients/{cpf} GET.
	// If the service can return multiple, the DTO and response type might need adjustment.
	// For this example, I'll return the first found patient, aligning with typical GET by unique ID.
	return c.Status(http.StatusOK).JSON(patients[0])
}

// Helper method to simulate authorization logic
/*
func (pc *PatientController) isAuthorized(c *fiber.Ctx) bool {
	// Implement your authorization logic here
	// Example: Check user roles or permissions
	return true
}
*/	
