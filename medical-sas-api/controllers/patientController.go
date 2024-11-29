package controllers

import (
	"medical-sas-api/services"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CreatePatientRequest struct {
	OrganizationID uuid.UUID `json:"organization_id"`
	CPF            string    `json:"cpf"`
	Name           string    `json:"name"`
	Gender         string    `json:"gender"`
	Address        string    `json:"address"`
	Contact        string    `json:"contact"`
	DOB            time.Time `json:"dob"`
}

type PatientController struct {
	PatientService *services.PatientService
}

func NewPatientController(patientService *services.PatientService) *PatientController {
	return &PatientController{PatientService: patientService}
}

// @Summary
// @Description
// @Tags Patients
// @Accept json
// @Produce json
// @Param patient body controllers.CreatePatientRequest true " "
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /patients [post]
func (pc *PatientController) CreatePatient(c *fiber.Ctx) error {
	var body CreatePatientRequest

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Entrada inválida"})
	}

	patient, err := pc.PatientService.CreatePatient(body.OrganizationID, body.CPF, body.Name, body.Gender, body.Address, body.Contact, body.DOB)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Falha ao criar paciente"})
	}

	return c.Status(fiber.StatusCreated).JSON(patient)
}

// GetPatientByCPF
// @Summary
// @Description
// @Tags Patients
// @Accept json
// @Produce json
// @Param cpf path string true "s"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /patients/{cpf} [get]
func (pc *PatientController) GetPatientByCPF(c *fiber.Ctx) error {
	cpf := c.Params("cpf")

	cpf = strings.ReplaceAll(cpf, ".", "")
	cpf = strings.ReplaceAll(cpf, "-", "")
	cpf = strings.TrimSpace(cpf)

	patient, err := pc.PatientService.GetPatientByCPF(cpf)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Paciente não encontrado"})
	}

	return c.JSON(patient)
}
