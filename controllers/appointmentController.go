package controllers

import (
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

type AppointmentController struct {
	AppointmentService contracts.AppointmentServiceContract
	AuthService        *implementations.AuthTokenService
}

func NewAppointmentController(
	appointmentService contracts.AppointmentServiceContract,
	authService *implementations.AuthTokenService,
) *AppointmentController {
	return &AppointmentController{
		AppointmentService: appointmentService,
		AuthService:        authService,
	}
}
func (ac *AppointmentController) AuthMiddleware(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Authorization header is required"})
	}

	
	token := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token = authHeader[7:]
	}

	if err := ac.AuthService.ValidateToken(token); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":  "Invalid token",
			"reason": err.Error(),
		})
	}

	return c.Next()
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

	if err := c.BodyParser(&appointment); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	if !ac.isAuthorized(c) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
	}

	id, err := ac.AppointmentService.Create(appointment)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create appointment"})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "Appointment created successfully", "id": id})
}

// GetAppointmentsByDateTime retrieves appointments by date and time
// @Summary Get Appointments by DateTime
// @Description Retrieve appointments for a specific date and time
// @Tags Appointments
// @Accept json
// @Produce json
// @Param datetime query string true "Date and time in RFC3339 format"
// @Success 200 {array} contracts.AppointmentDTO
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /appointments [get]
func (ac *AppointmentController) GetAppointmentsByDateTime(c *fiber.Ctx) error {
	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	if !ac.isAuthorized(c) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
	}

	datetimeStr := c.Query("datetime")
	if datetimeStr == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "datetime parameter is required"})
	}

	datetime, err := time.Parse(time.RFC3339, datetimeStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid datetime format, use RFC3339"})
	}

	appointments, err := ac.AppointmentService.FindByDateTime(datetime)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve appointments"})
	}

	return c.Status(http.StatusOK).JSON(appointments)
}

// GetAllAppointments retrieves all appointments
// @Summary List All Appointments
// @Description Retrieve all appointments in the system
// @Tags Appointments
// @Accept json
// @Produce json
// @Success 200 {array} contracts.AppointmentDTO
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /appointments [get]  // Rota principal para lista completa
func (ac *AppointmentController) GetAllAppointments(c *fiber.Ctx) error {
	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	if !ac.isAuthorized(c) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Forbidden"})
	}

	appointments, err := ac.AppointmentService.GetAll()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve appointments"})
	}

	return c.Status(http.StatusOK).JSON(appointments)
}

// Helper method to simulate authorization logic
func (ac *AppointmentController) isAuthorized(c *fiber.Ctx) bool {
	// Implement your authorization logic here
	// Example: Check user roles or permissions
	return true
}
