package controllers

import (
	"medical-sas-api/services"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserController struct {
	Service *services.UserService
}

func (controller *UserController) CreateUser(c *fiber.Ctx) error {
	var req struct {
		OrganizationID uuid.UUID `json:"organization_id"`
		Name           string    `json:"name"`
		Email          string    `json:"email"`
		Password       string    `json:"password"`
		Role           string    `json:"role"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	user, err := controller.Service.CreateUser(req.OrganizationID, req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(user)
}
