package controllers

import (
	"medical-sas-api/services/contracts"

	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserController struct {
	UserService contracts.UserServiceContract
}

func NewUserController(service contracts.UserServiceContract) *UserController {
	return &UserController{
		UserService: service,
	}
}

// CreateUser handles the creation of a new user
// @Summary Create User
// @Description Create a new user in the system
// @Tags Users
// @Accept json
// @Produce json
// @Param user body contracts.UserDTO true "User Data"
// @Success 201 {object} fiber.Map "User created successfully"
// @Failure 400 {object} ErrorResponse "Invalid request payload or missing fields"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 500 {object} ErrorResponse "Failed to create user"
// @Security BearerAuth
// @Router /users [post]
func (controller *UserController) CreateUser(c *fiber.Ctx) error {
	var req contracts.UserDTO
	var req contracts.UserDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid request payload"})
	}

	if req.OrganizationID == uuid.Nil || req.Name == "" || req.Email == "" || req.Role == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Missing required fields"})
	}

	userID, err := controller.UserService.Create(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to create user", Details: err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": userID, "message": "User created successfully"})
}

// GetUserByEmail retrieves users by email
// @Summary Get User by Email
// @Description Retrieve users by their email
// @Tags Users
// @Accept json
// @Produce json
// @Param email path string true "User Email"
// @Success 200 {array} contracts.UserDTO "Users retrieved successfully"
// @Failure 400 {object} ErrorResponse "Email parameter is required"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 404 {object} ErrorResponse "No users found with the provided email"
// @Failure 500 {object} ErrorResponse "Failed to retrieve users by email"
// @Security BearerAuth
// @Router /users/email/{email} [get]
func (controller *UserController) GetByEmail(c *fiber.Ctx) error {
	email := c.Params("email")
	if email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Email parameter is required"})
	}

	users, err := controller.UserService.GetByEmail(email)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to retrieve users by email", Details: err.Error()})
	}

	if len(users) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{Error: "No users found with the provided email"})
	}

	return c.Status(fiber.StatusOK).JSON(users)
}

// GetUserByName retrieves users by name
// @Summary Get User by Name
// @Description Retrieve users by their name
// @Tags Users
// @Accept json
// @Produce json
// @Param name path string true "User Name"
// @Success 200 {array} contracts.UserDTO "Users retrieved successfully"
// @Failure 400 {object} ErrorResponse "Name parameter is required"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 404 {object} ErrorResponse "No users found with the provided name"
// @Failure 500 {object} ErrorResponse "Failed to retrieve users by name"
// @Security BearerAuth
// @Router /users/name/{name} [get]
func (controller *UserController) GetByName(c *fiber.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Name parameter is required"})
	}

	users, err := controller.UserService.GetByName(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to retrieve users by name", Details: err.Error()})
	}

	if len(users) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{Error: "No users found with the provided name"})
	}

	return c.Status(fiber.StatusOK).JSON(users)
}

// GetUsersByDates retrieves users by created_at and updated_at
// @Summary Get Users by CreatedAt and UpdatedAt
// @Description Retrieve users by creation and update dates
// @Tags Users
// @Accept json
// @Produce json
// @Param created_at query string true "Created At (YYYY-MM-DD)" Format(date)
// @Param updated_at query string true "Updated At (YYYY-MM-DD)" Format(date)
// @Success 200 {object} fiber.Map "Users retrieved successfully by dates"
// @Failure 400 {object} ErrorResponse "Invalid date format. Use YYYY-MM-DD"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 403 {object} ErrorResponse "Forbidden - User does not have access"
// @Failure 500 {object} ErrorResponse "Error fetching users by dates"
// @Security BearerAuth
// @Router /users/dates [get]
func (controller *UserController) GetByCreatedAtAndUpdatedAt(c *fiber.Ctx) error {
	createdAtStr := c.Query("created_at")
	updatedAtStr := c.Query("updated_at")

	if createdAtStr == "" || updatedAtStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "created_at and updated_at query parameters are required"})
	}

	createdAt, err1 := time.Parse("2006-01-02", createdAtStr)
	updatedAt, err2 := time.Parse("2006-01-02", updatedAtStr)

	if err1 != nil || err2 != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid date format. Use YYYY-MM-DD"})
	}

	usersCreated, err := controller.UserService.GetByCreatedAt(createdAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "Error fetching users by created_at", Details: err.Error()})
	}

	usersUpdated, err := controller.UserService.GetByUpdatedAt(updatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "Error fetching users by updated_at", Details: err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"created_at": usersCreated,
		"updated_at": usersUpdated,
	})
}
