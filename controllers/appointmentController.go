package controllers

import (
	"medical-sas-api/services/contracts"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type AppointmentController struct {
	AppointmentService contracts.AppointmentServiceContract
}

func NewAppointmentController(appointmentService contracts.AppointmentServiceContract) *AppointmentController {
	return &AppointmentController{AppointmentService: appointmentService}
}

// CreateAppointment - Criação de um novo agendamento
// @Summary Create Appointment
// @Description Cria um novo agendamento no sistema
// @Tags Appointments
// @Accept json
// @Produce json
// @Param appointment body contracts.AppointmentDTO true "Dados do Agendamento"
// @Success 201 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /appointments [post]
func (ac *AppointmentController) CreateAppointment(c *fiber.Ctx) error {
	var appointment contracts.AppointmentDTO

	// Parse request body
	if err := c.BodyParser(&appointment); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	//if !ac.isAuthorized(c) {
	//return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
	//}

	id, err := ac.AppointmentService.Create(appointment)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create appointment"})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "Appointment created successfully", "id": id})
}

// FindAppointmentsByPatient - Busca agendamentos por nome do paciente
// @Summary Find Appointments by Patient Name
// @Description Retorna uma lista de agendamentos filtrados pelo nome do paciente
// @Tags Appointments
// @Accept json
// @Produce json
// @Param name query string true "Nome do Paciente"
// @Success 200 {array} contracts.AppointmentDTO
// @Failure 400 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /appointments/patient [get]
func (ac *AppointmentController) FindAppointmentsByPatient(c *fiber.Ctx) error {
	name := c.Query("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Patient name is required"})
	}

	appointments, err := ac.AppointmentService.FindByName(name)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve appointments"})
	}

	return c.Status(http.StatusOK).JSON(appointments)
}

// FindAppointmentsByDoctor - Busca agendamentos por nome do médico
// @Summary Find Appointments by Doctor Name
// @Description Retorna uma lista de agendamentos filtrados pelo nome do médico
// @Tags Appointments
// @Accept json
// @Produce json
// @Param doctor query string true "Nome do Médico"
// @Success 200 {array} contracts.AppointmentDTO
// @Failure 400 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /appointments/doctor [get]
func (ac *AppointmentController) FindAppointmentsByDoctor(c *fiber.Ctx) error {
	doctorName := c.Query("doctor")
	if doctorName == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Doctor name is required"})
	}

	appointments, err := ac.AppointmentService.FindByDoctorName(doctorName)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve appointments"})
	}

	return c.Status(http.StatusOK).JSON(appointments)
}

// FindAllAppointments - Lista todos os agendamentos
// @Summary Get All Appointments
// @Description Retorna uma lista de todos os agendamentos cadastrados no sistema
// @Tags Appointments
// @Accept json
// @Produce json
// @Success 200 {array} contracts.AppointmentDTO
// @Failure 500 {object} fiber.Map
// @Router /appointments [get]
func (ac *AppointmentController) FindAllAppointments(c *fiber.Ctx) error {
	appointments, err := ac.AppointmentService.GetAll()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve appointments"})
	}

	return c.Status(http.StatusOK).JSON(appointments)
}

// isAuthorized - Método auxiliar para checagem de autorização
//func (ac *AppointmentController) isAuthorized(c *fiber.Ctx) bool {

//return true
//}
