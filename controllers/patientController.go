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
// @Success 201 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /patients [post]
func (pc *PatientController) CreatePatient(c *fiber.Ctx) error {
	var patient contracts.PatientDTO

	// Parse request body into PatientDTO
	if err := c.BodyParser(&patient); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	// Simulate authentication check
	/*
		if c.Get("Authorization") == "" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}
	*/

	// Simulate authorization check
	/*
		if !pc.isAuthorized(c) {
			return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
		}
	*/

	// Call the service to create a patient
	id, err := pc.PatientService.Create(patient)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create patient"})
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
// @Success 200 {array} contracts.PatientDTO
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /patients/{cpf} [get]
func (pc *PatientController) GetPatientByCPF(c *fiber.Ctx) error {
	cpf := c.Params("cpf")

	// Simulate authentication check
	/*
		if c.Get("Authorization") == "" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}
	*/

	// Simulate authorization check
	/*
		if !pc.isAuthorized(c) {
			return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
		}
	*/

	// Call the service to get patients by CPF
	patients, err := pc.PatientService.GetByCPF(cpf)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve patient"})
	}

	if len(patients) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Patient not found"})
	}

	return c.Status(http.StatusOK).JSON(patients)
}
func (pc *PatientController) GetPatientBySSN(c *fiber.Ctx) error {
	ssn := c.Params("ssn")

	// Simulate authentication check
	/*
		if c.Get("Authorization") == "" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}
	*/

	// Simulate authorization check
	/*
		if !pc.isAuthorized(c) {
			return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
		}
	*/

	// Call the service to get patients by CPF
	patients, err := pc.PatientService.GetBySSN(ssn)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve patient"})
	}

	if len(patients) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Patient not found"})
	}

	return c.Status(http.StatusOK).JSON(patients)
}

// Helper method to simulate authorization logic
/*
func (pc *PatientController) isAuthorized(c *fiber.Ctx) bool {
	// Implement your authorization logic here
	// Example: Check user roles or permissions
	return true
}
*/
