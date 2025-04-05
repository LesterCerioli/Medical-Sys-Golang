package controllers

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type LogController struct {
	LogService contracts.LogServiceContract
}

func NewLogController(logService contracts.LogServiceContract) *LogController {
	return &LogController{LogService: logService}
}

// CreateLog handles the creation of a new log entry
// @Summary Create Log
// @Description Create a new log entry in the system
// @Tags Logs
// @Accept json
// @Produce json
// @Param log body entities.Log true "Log Data"
// @Success 201 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs [post]
func (lc *LogController) CreateLog(c *fiber.Ctx) error {
	var log entities.Log

	// Parse request body into Log entity
	if err := c.BodyParser(&log); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	// Authentication check
	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Authorization check
	if !lc.isAuthorized(c) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{
			"error": "Forbidden",
		})
	}

	// Call the service to create a log
	if err := lc.LogService.CreateLog(log); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create log",
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "Log created successfully",
	})
}

// GetLogsByServiceName retrieves logs by service name
// @Summary Get Logs by Service Name
// @Description Retrieve logs filtered by service name
// @Tags Logs
// @Accept json
// @Produce json
// @Param serviceName path string true "Service Name"
// @Success 200 {array} entities.Log
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs/service/{serviceName} [get]
func (lc *LogController) GetLogsByServiceName(c *fiber.Ctx) error {
	serviceName := c.Params("serviceName")

	// Authentication check
	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Authorization check
	if !lc.isAuthorized(c) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{
			"error": "Forbidden",
		})
	}

	logs, err := lc.LogService.GetLogsByServiceName(serviceName)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve logs",
		})
	}

	return c.Status(http.StatusOK).JSON(logs)
}

// GetLogsByStatus retrieves logs by status level
// @Summary Get Logs by Status
// @Description Retrieve logs filtered by status level
// @Tags Logs
// @Accept json
// @Produce json
// @Param status path string true "Log Status Level"
// @Success 200 {array} entities.Log
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs/status/{status} [get]
func (lc *LogController) GetLogsByStatus(c *fiber.Ctx) error {
	status := entities.LogLevel(c.Params("status"))

	// Authentication check
	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Authorization check
	if !lc.isAuthorized(c) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{
			"error": "Forbidden",
		})
	}

	logs, err := lc.LogService.GetLogsByStatus(status)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve logs",
		})
	}

	return c.Status(http.StatusOK).JSON(logs)
}

// DeleteLogByID deletes a log entry by its ID
// @Summary Delete Log by ID
// @Description Delete a log entry by its ID
// @Tags Logs
// @Accept json
// @Produce json
// @Param id path string true "Log ID"
// @Success 200 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs/{id} [delete]
func (lc *LogController) DeleteLogByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid log ID",
		})
	}

	// Authentication check
	if c.Get("Authorization") == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Authorization check
	if !lc.isAuthorized(c) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{
			"error": "Forbidden",
		})
	}

	if err := lc.LogService.DeleteLogByID(id); err != nil {
		if err.Error() == "no log found with id "+id.String() {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "Log not found",
			})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete log",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Log deleted successfully",
	})
}

// Helper method for authorization logic
func (lc *LogController) isAuthorized(c *fiber.Ctx) bool {
	// Implement your authorization logic here
	// Example: Check user roles or permissions
	return true
}
