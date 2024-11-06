package controllers

import (
	"medical-sas-api/services"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PatientController struct {
	Service *services.PatientService
}

func (controller *PatientController) CreatePatient(c *fiber.Ctx) error {
	var req struct {
		OrganizationID uuid.UUID `json:"organization_id"`
		Name           string    `json:"name"`
		DOB            time.Time `json:"dob"`
		Gender         string    `json:"gender"`
		Address        string    `json:"address"`
		Contact        string    `json:"contact"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	patient, err := controller.Service.CreatePatient(req.OrganizationID, req.Name, req.Gender, req.Address, req.Contact, req.DOB)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(patient)
}

func (controller *PatientController) GetPatientByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid UUID"})
	}
	patient, err := controller.Service.GetPatientByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Patient not found"})
	}
	return c.JSON(patient)
}
