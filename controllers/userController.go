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
// @Success 201 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /users [post]
// POST /users - Criação de usuário
func (controller *UserController) CreateUser(c *fiber.Ctx) error {
	var req contracts.UserDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	if req.OrganizationID == uuid.Nil || req.Name == "" || req.Email == "" || req.Role == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing required fields"})
	}

	userID, err := controller.UserService.Create(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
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
// @Success 200 {array} contracts.UserDTO
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /users/email/{email} [get]
// GET /users/email/:email - Buscar usuário por email
func (controller *UserController) GetByEmail(c *fiber.Ctx) error {
	email := c.Params("email")

	users, err := controller.UserService.GetByEmail(email)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if len(users) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "No users found with the provided email"})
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
// @Success 200 {array} contracts.UserDTO
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /users/name/{name} [get]
// GET /users/name/:name - Buscar usuário por nome
func (controller *UserController) GetByName(c *fiber.Ctx) error {
	name := c.Params("name")

	users, err := controller.UserService.GetByName(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if len(users) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "No users found with the provided name"})
	}

	return c.Status(fiber.StatusOK).JSON(users)
}

// GetUserByRole retrieves users by role
// @Summary Get User by Role
// @Description Retrieve users by their role
// @Tags Users
// @Accept json
// @Produce json
// @Param name path string true "User Role"
// @Success 200 {array} contracts.UserDTO
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /users/role/{role} [get]
// GET /users/role/:role - Buscar usuário por nome
func (controller *UserController) GetByRole(c *fiber.Ctx) error {
	role := c.Params("role")
	users, err := controller.UserService.GetByRole(role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if len(users) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "No users found with the provided name"})
	}

	return c.Status(fiber.StatusOK).JSON(users)
}

// GetUsersByDates retrieves users by created_at and updated_at
// @Summary Get Users by CreatedAt and UpdatedAt
// @Description Retrieve users by creation and update dates
// @Tags Users
// @Accept json
// @Produce json
// @Param created_at query string true "Created At (YYYY-MM-DD)"
// @Param updated_at query string true "Updated At (YYYY-MM-DD)"
// @Success 200 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Failure 403 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /users/dates [get]
// GET /users/dates?created_at=YYYY-MM-DD&updated_at=YYYY-MM-DD - Buscar usuários por data de criação e atualização
func (controller *UserController) GetByCreatedAtAndUpdatedAt(c *fiber.Ctx) error {
	createdAtStr := c.Query("created_at")
	updatedAtStr := c.Query("updated_at")

	createdAt, err1 := time.Parse("2006-01-02", createdAtStr)
	updatedAt, err2 := time.Parse("2006-01-02", updatedAtStr)

	if err1 != nil || err2 != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid date format. Use YYYY-MM-DD"})
	}

	usersCreated, err := controller.UserService.GetByCreatedAt(createdAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error fetching users by created_at"})
	}

	usersUpdated, err := controller.UserService.GetByUpdatedAt(updatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error fetching users by updated_at"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"created_at": usersCreated,
		"updated_at": usersUpdated,
	})
}
