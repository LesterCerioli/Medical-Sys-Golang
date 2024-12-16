package controllers

import (
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"

	"github.com/gofiber/fiber/v2"
)

type OrganizationController struct {
	Service implementations.OrganizationServiceImpl
}

func (controller *OrganizationController) CreateOrganization(c *fiber.Ctx) error {
	var req contracts.OrganizationDTO

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Name == "" || req.Address == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name and Address are required fields",
		})
	}

	id, err := controller.Service.Create(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Organization created successfully",
		"id":      id,
	})
}
func (controller *OrganizationController) GetByCNPJ(c *fiber.Ctx) error {

	cnpj := c.Params("cnpj")

	if cnpj == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "CNPJ parameter is required",
		})
	}

	orgs, err := controller.Service.GetByCNPJ(cnpj)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to retrieve organization by CNPJ",
			"details": err.Error(),
		})
	}

	if len(orgs) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No organization found with the provided CNPJ",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Organizations retrieved successfully",
		"data":    orgs,
	})
}
func (controller *OrganizationController) GetByName(c *fiber.Ctx) error {
	name := c.Params("name")

	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Name parameter is required",
		})
	}

	orgs, err := controller.Service.GetByName(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if len(orgs) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No organization found with the provided name",
		})
	}

	return c.Status(fiber.StatusOK).JSON(orgs)
}
