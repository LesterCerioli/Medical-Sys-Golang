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

// CreateAppointment handles the creation of a new appointment
// @Summary Create Appointment
// @Description Create a new appointment in the system
// @Tags Appointments
// @Accept json
// @Produce json
// @Param appointment body contracts.AppointmentDTO true "Appointment Data"
// @Success 201 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /appointments [post]
func (ac *AppointmentController) CreateAppointment(c *fiber.Ctx) error {
	var appointment contracts.AppointmentDTO

	// Parse request body into AppointmentDTO
	if err := c.BodyParser(&appointment); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	// Simulate authentication check
	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	// Simulate authorization check
	//if !ac.isAuthorized(c) {
	//return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
	//}

	// Call the service to create an appointment
	id, err := ac.AppointmentService.Create(appointment)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create appointment"})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "Appointment created successfully", "id": id})
}

// GetAppointmentByID retrieves an appointment by its ID
// @Summary Get Appointment by ID
// @Description Retrieve an appointment by its ID
// @Tags Appointments
// @Accept json
// @Produce json
// @Param id path string true "Appointment ID"
// @Success 200 {object} contracts.AppointmentDTO
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /appointments/{id} [get]

// Helper method to simulate authorization logic
//func (ac *AppointmentController) isAuthorized(c *fiber.Ctx) bool {
// Implement your authorization logic here
// Example: Check user roles or permissions
//return true
//}
