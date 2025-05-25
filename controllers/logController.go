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
// @Success 201 {object} fiber.Map "Log created successfully"
// @Failure 400 {object} ErrorResponse "Invalid request payload"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 500 {object} ErrorResponse "Failed to create log"
// @Security BearerAuth
// @Router /logs [post]
func (lc *LogController) CreateLog(c *fiber.Ctx) error {
	var log entities.Log

	if err := c.BodyParser(&log); err != nil {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid request payload"})
	}

	// NOTE: Authentication is handled by JWT middleware.
	// The isAuthenticated check might be for more granular authorization.
	if !lc.isAuthenticated(c) { // Placeholder for actual authorization logic
		return c.Status(http.StatusForbidden).JSON(ErrorResponse{Error: "Forbidden - User does not have access to perform this action"})
	}

	if err := lc.LogService.CreateLog(log); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to create log", Details: err.Error()})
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
// @Success 200 {array} entities.Log "Logs retrieved successfully"
// @Failure 400 {object} ErrorResponse "Service name is required"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 500 {object} ErrorResponse "Failed to retrieve logs"
// @Security BearerAuth
// @Router /logs/service/{serviceName} [get]
func (lc *LogController) GetLogsByService(c *fiber.Ctx) error {
	serviceName := c.Params("serviceName")
	if serviceName == "" {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "Service name is required"})
	}

	if !lc.isAuthenticated(c) { // Placeholder for actual authorization logic
		return c.Status(http.StatusForbidden).JSON(ErrorResponse{Error: "Forbidden - User does not have access to view these logs"})
	}

	logs, err := lc.LogService.GetLogsByService(serviceName)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to retrieve logs", Details: err.Error()})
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
// @Success 200 {array} entities.Log "Logs retrieved successfully"
// @Failure 400 {object} ErrorResponse "Status is required"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 500 {object} ErrorResponse "Failed to retrieve logs"
// @Security BearerAuth
// @Router /logs/status/{status} [get]
func (lc *LogController) GetLogsByStatus(c *fiber.Ctx) error {
	status := c.Params("status")
	if status == "" {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "Status is required"})
	}

	if !lc.isAuthenticated(c) { // Placeholder for actual authorization logic
		return c.Status(http.StatusForbidden).JSON(ErrorResponse{Error: "Forbidden - User does not have access to view these logs"})
	}

	logs, err := lc.LogService.GetLogsByStatus(status)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to retrieve logs", Details: err.Error()})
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
// @Success 200 {object} entities.Log "Log retrieved successfully"
// @Failure 400 {object} ErrorResponse "Invalid log ID"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 404 {object} ErrorResponse "Log not found"
// @Failure 500 {object} ErrorResponse "Failed to retrieve log"
// @Security BearerAuth
// @Router /logs/{id} [get]
func (lc *LogController) GetLogByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid log ID"})
	}

	if !lc.isAuthenticated(c) { // Placeholder for actual authorization logic
		return c.Status(http.StatusForbidden).JSON(ErrorResponse{Error: "Forbidden - User does not have access to view this log"})
	}

	log, err := lc.LogService.GetLogByID(uint(id))
	if err != nil {
		if err.Error() == "record not found" { // Consider using custom error types for better checking
			return c.Status(http.StatusNotFound).JSON(ErrorResponse{Error: "Log not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to retrieve log", Details: err.Error()})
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
// @Success 200 {object} fiber.Map "Log deleted successfully"
// @Failure 400 {object} ErrorResponse "Invalid log ID"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 404 {object} ErrorResponse "Log not found"
// @Failure 500 {object} ErrorResponse "Failed to delete log"
// @Security BearerAuth
// @Router /logs/{id} [delete]
func (lc *LogController) DeleteLogByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid log ID"})
	}

	if !lc.isAuthenticated(c) { // Placeholder for actual authorization logic
		return c.Status(http.StatusForbidden).JSON(ErrorResponse{Error: "Forbidden - User does not have access to delete this log"})
	}

	err = lc.LogService.DeleteLogByID(uint(id))
	if err != nil {
		if err.Error() == "log not found with ID" { // Consider using custom error types
			return c.Status(http.StatusNotFound).JSON(ErrorResponse{Error: "Log not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to delete log", Details: err.Error()})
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
// @Param id path string true "Log ID (UUID)" Format(uuid)
// @Param log body entities.Log true "Log Data"
// @Success 200 {object} entities.Log "Log updated successfully"
// @Failure 400 {object} ErrorResponse "Invalid log ID or request body"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 404 {object} ErrorResponse "Log not found"
// @Failure 500 {object} ErrorResponse "Failed to update log"
// @Security BearerAuth
// @Router /logs/{id} [put]
func (lc *LogController) UpdateLog(c *fiber.Ctx) error {
	// Parse o UUID do parâmetro da rota
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "ID inválido - deve ser um UUID válido", Details: err.Error()})
	}

	var log entities.Log
	if err := c.BodyParser(&log); err != nil {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{Error: "Corpo da requisição inválido", Details: err.Error()})
	}

	// Verificação de autenticação/autorização (placeholder)
	if !lc.isAuthenticated(c) { // Placeholder for actual authorization logic
		return c.Status(http.StatusForbidden).JSON(ErrorResponse{Error: "Forbidden - User does not have access to update this log"})
	}

	// Atribui o UUID parseado
	log.ID = id // Ensure the ID from the path is used

	if err := lc.LogService.UpdateLog(&log); err != nil {
		if err.Error() == "record not found" { // Consider using custom error types
			return c.Status(http.StatusNotFound).JSON(ErrorResponse{Error: "Log não encontrado"})
		}
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{Error: "Falha ao atualizar o log", Details: err.Error()})
	}

	return c.Status(http.StatusOK).JSON(log)
}

// isAuthenticated checks if the request is properly authenticated
func (lc *LogController) isAuthenticated(c *fiber.Ctx) bool {
	// Implement your actual authentication logic here
	// This is just a placeholder
	return c.Get("Authorization") != ""
}
