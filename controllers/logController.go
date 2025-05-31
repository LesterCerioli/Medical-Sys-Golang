package controllers

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"
	"net/http"
	"strconv"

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

	if err := c.BodyParser(&log); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	// Authentication & Authorization
	if !lc.isAuthenticated(c) {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	if err := lc.LogService.CreateLog(log); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create log: " + err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "Log created successfully",
		"data":    log,
	})
}

// GetLogsByService retrieves logs by service name
// @Summary Get Logs by Service
// @Description Retrieve logs filtered by service name
// @Tags Logs
// @Accept json
// @Produce json
// @Param serviceName path string true "Service Name"
// @Success 200 {array} entities.Log
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs/service/{serviceName} [get]
func (lc *LogController) GetLogsByService(c *fiber.Ctx) error {
	serviceName := c.Params("serviceName")
	if serviceName == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Service name is required",
		})
	}

	if !lc.isAuthenticated(c) {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	logs, err := lc.LogService.GetLogsByService(serviceName)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve logs: " + err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(logs)
}

// GetLogsByStatus retrieves logs by status
// @Summary Get Logs by Status
// @Description Retrieve logs filtered by status
// @Tags Logs
// @Accept json
// @Produce json
// @Param status path string true "Status"
// @Success 200 {array} entities.Log
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs/status/{status} [get]
func (lc *LogController) GetLogsByStatus(c *fiber.Ctx) error {
	status := c.Params("status")
	if status == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Status is required",
		})
	}

	if !lc.isAuthenticated(c) {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	logs, err := lc.LogService.GetLogsByStatus(status)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve logs: " + err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(logs)
}

// GetLogByID retrieves a specific log by ID
// @Summary Get Log by ID
// @Description Retrieve a specific log by its ID
// @Tags Logs
// @Accept json
// @Produce json
// @Param id path uint true "Log ID"
// @Success 200 {object} entities.Log
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs/{id} [get]
func (lc *LogController) GetLogByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid log ID",
		})
	}

	if !lc.isAuthenticated(c) {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	log, err := lc.LogService.GetLogByID(uint(id))
	if err != nil {
		if err.Error() == "record not found" {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "Log not found",
			})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve log: " + err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(log)
}

// DeleteLogByID deletes a log by ID
// @Summary Delete Log by ID
// @Description Delete a specific log by its ID
// @Tags Logs
// @Accept json
// @Produce json
// @Param id path uint true "Log ID"
// @Success 200 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs/{id} [delete]
func (lc *LogController) DeleteLogByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid log ID",
		})
	}

	if !lc.isAuthenticated(c) {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	err = lc.LogService.DeleteLogByID(uint(id))
	if err != nil {
		if err.Error() == "log not found with ID" {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "Log not found",
			})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete log: " + err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Log deleted successfully",
	})
}

// UpdateLog updates an existing log
// @Summary Update Log
// @Description Update an existing log entry
// @Tags Logs
// @Accept json
// @Produce json
// @Param id path uint true "Log ID"
// @Param log body entities.Log true "Log Data"
// @Success 200 {object} entities.Log
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /logs/{id} [put]
func (lc *LogController) UpdateLog(c *fiber.Ctx) error {
	// Parse o UUID do parâmetro da rota
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "ID inválido - deve ser um UUID válido",
		})
	}

	var log entities.Log
	if err := c.BodyParser(&log); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Corpo da requisição inválido",
		})
	}

	// Verificação de autenticação
	if !lc.isAuthenticated(c) {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Não autorizado",
		})
	}

	// Atribui o UUID parseado
	log.ID = id

	if err := lc.LogService.UpdateLog(&log); err != nil {
		if err.Error() == "record not found" {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "Log não encontrado",
			})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Falha ao atualizar o log: " + err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(log)
}

// isAuthenticated checks if the request is properly authenticated
func (lc *LogController) isAuthenticated(c *fiber.Ctx) bool {
	// Implement your actual authentication logic here
	// This is just a placeholder
	return c.Get("Authorization") != ""
}
