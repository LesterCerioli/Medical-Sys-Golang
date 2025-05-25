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
// @Success 201 {object} fiber.Map "Appointment created successfully"
// @Failure 400 {object} ErrorResponse "Invalid request payload"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 500 {object} ErrorResponse "Failed to create appointment"
// @Security BearerAuth
// @Router /appointments [post]
func (ac *AppointmentController) CreateAppointment(c *fiber.Ctx) error {
	var appointment contracts.AppointmentDTO

	// Parse request body into AppointmentDTO
	if err := c.BodyParser(&appointment); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	// Parse request body into AppointmentDTO
	if err := c.BodyParser(&appointment); err != nil {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid request payload"})
	}

	// NOTE: Actual authentication is handled by JWT middleware.
	// The c.Get("Authorization") check below is redundant if middleware is active.
	// Simulate authorization check (this would typically use claims from JWT)
	if !ac.isAuthorized(c) { // This is a placeholder for real authorization logic
		return c.Status(http.StatusForbidden).JSON(ErrorResponse{Error: "Forbidden - User does not have access to perform this action"})
	}

	// Call the service to create an appointment
	id, err := ac.AppointmentService.Create(appointment)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to create appointment", Details: err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "Appointment created successfully", "id": id})
}

// GetAppointmentByID retrieves an appointment by its ID
// @Summary Get Appointment by ID
// @Description Retrieve an appointment by its ID. (This endpoint is currently commented out in the code)
// @Tags Appointments
// @Accept json
// @Produce json
// @Param id path string true "Appointment ID"
// @Success 200 {object} contracts.AppointmentDTO
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 404 {object} ErrorResponse "Appointment not found"
// @Failure 500 {object} ErrorResponse "Failed to retrieve appointment"
// @Security BearerAuth
// @Router /appointments/{id} [get]

// Helper method to simulate authorization logic
func (ac *AppointmentController) isAuthorized(c *fiber.Ctx) bool {
	// Implement your authorization logic here
	// Example: Check user roles or permissions
	return true
}
