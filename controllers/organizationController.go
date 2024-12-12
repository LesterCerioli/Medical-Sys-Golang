package controllers

import (
	"medical-sas-api/services/implementations"

	"github.com/gofiber/fiber/v2"
)

type OrganizationController struct {
	Service *implementations.OrganizationService
}

func (controller *OrganizationController) CreateOrganization(c *fiber.Ctx) error {
	var req struct {
		Name    string `json:"name"`
		Address string `json:"address"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	org, err := controller.Service.CreateOrganization(req.Name, req.Address)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(org)
}
