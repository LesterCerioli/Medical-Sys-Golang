package controllers

import (
	"net/http"

	"medical-sas-api/services/contracts"

	"github.com/gofiber/fiber/v2"
)

type DoctorController struct {
	DoctorService contracts.DoctorServiceContract
}

func NewDoctorController(doctorService contracts.DoctorServiceContract) *DoctorController {
	return &DoctorController{DoctorService: doctorService}
}

// CreateDoctor - Cria um novo médico
// @Summary Create a new doctor
// @Description Add a new doctor to the system
// @Tags Doctors
// @Accept json
// @Produce json
// @Param doctor body contracts.DoctorDTO true "Doctor data"
// @Success 201 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /doctors [post]
func (dc *DoctorController) CreateDoctor(c *fiber.Ctx) error {
	var doctor contracts.DoctorDTO
	if err := c.BodyParser(&doctor); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	id, err := dc.DoctorService.Create(doctor)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create doctor",
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "Doctor created successfully",
		"id":      id,
	})
}

// @Summary List all doctors
// @Description Get a list of all doctors
// @Tags Doctors
// @Produce json
// @Success 200 {array} contracts.DoctorDTO
// @Failure 500 {object} fiber.Map
// @Router /doctors [get]
func (dc *DoctorController) GetDoctorList(c *fiber.Ctx) error {
	doctors, err := dc.DoctorService.GetDoctirList()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch doctors",
		}) // <-- Note o fechamento correto aqui
	}
	return c.JSON(doctors)
}

// GetDoctorsByName - Busca médicos por nome
// @Summary Get doctors by name
// @Description Get doctors by full name (partial match)
// @Tags Doctors
// @Produce json
// @Param name path string true "Doctor name"
// @Success 200 {array} contracts.DoctorDTO
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /doctors/name/{name} [get]
func (dc *DoctorController) GetDoctorsByName(c *fiber.Ctx) error {
	name := c.Params("name")
	doctors, err := dc.DoctorService.GetByFullName(name)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch doctors",
		})
	}
	if len(doctors) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "No doctors found with that name",
		})
	}
	return c.JSON(doctors)
}

// GetDoctorsByCRM - Busca médico por CRM
// @Summary Get doctor by CRM
// @Description Get doctor by CRM registry number
// @Tags Doctors
// @Produce json
// @Param crm path string true "CRM number"
// @Success 200 {array} contracts.DoctorDTO
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /doctors/crm/{crm} [get]
func (dc *DoctorController) GetDoctorsByCRM(c *fiber.Ctx) error {
	crm := c.Params("crm")
	doctors, err := dc.DoctorService.GetByCRMRegistry(crm)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch doctors",
		})
	}
	if len(doctors) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "No doctors found with that CRM",
		})
	}
	return c.JSON(doctors)
}

// GetDoctorByCPF - Busca médico por CPF
// @Summary Get doctor by CPF
// @Description Get doctor by CPF number
// @Tags Doctors
// @Produce json
// @Param cpf path string true "CPF number"
// @Success 200 {array} contracts.DoctorDTO
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /doctors/cpf/{cpf} [get]
func (dc *DoctorController) GetDoctorByCPF(c *fiber.Ctx) error {
	cpf := c.Params("cpf")
	doctors, err := dc.DoctorService.GetByCPF(cpf)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch doctors",
		})
	}
	if len(doctors) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "No doctors found with that CPF",
		})
	}
	return c.JSON(doctors)
}

// GetDoctorsBySpecialty - Busca médicos por especialidade
// @Summary Get doctors by specialty
// @Description Get doctors by medical specialty
// @Tags Doctors
// @Produce json
// @Param specialty path string true "Medical specialty"
// @Success 200 {array} contracts.DoctorDTO
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /doctors/specialty/{specialty} [get]
func (dc *DoctorController) GetDoctorsBySpecialty(c *fiber.Ctx) error {
	specialty := c.Params("specialty")
	doctors, err := dc.DoctorService.GetBySpecialization(specialty)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch doctors",
		})
	}
	if len(doctors) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "No doctors found with that specialty",
		})
	}
	return c.JSON(doctors)
}
