package controllers

import (
	"medical-sas-api/services/contracts"

	"github.com/gofiber/fiber/v2"
)

type OrganizationController struct {
	Service contracts.OrganizationServiceContract
}

func NewOrganizationController(service contracts.OrganizationServiceContract) *OrganizationController {
	return &OrganizationController{
		Service: service,
	}
}

// CreateOrganization handles the creation of a new organization
// @Summary Create Organization
// @Description Create a new organization in the system
// @Tags Organizations
// @Accept json
// @Produce json
// @Param organization body contracts.OrganizationDTO true "Organization Data"
// @Success 201 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /organizations [post]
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

// GetByCNPJ retrieves an organization by its CNPJ
// @Summary Get Organization by CNPJ
// @Description Retrieve an organization by its CNPJ
// @Tags Organizations
// @Accept json
// @Produce json
// @Param cnpj path string true "CNPJ"
// @Success 200 {array} contracts.OrganizationDTO
// @Failure 400 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /organizations/cnpj/{cnpj} [get]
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
			"error": "Failed to retrieve organization by CNPJ",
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

// GetByEIN retrieves an organization by its EIN
// @Summary Get Organization by EIN
// @Description Retrieve an organization by its EIN
// @Tags Organizations
// @Accept json
// @Produce json
// @Param cnpj path string true "EIN"
// @Success 200 {array} contracts.OrganizationDTO
// @Failure 400 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /organizations/ein/{ein} [get]
func (controller *OrganizationController) GetByEIN(c *fiber.Ctx) error {
	ein := c.Params("ein")

	if ein == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "EIN parameter is required",
		})
	}

	orgs, err := controller.Service.GetByEIN(ein)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve organization by EIN",
		})
	}

	if len(orgs) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No organization found with the provided EIN",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Organizations retrieved successfully",
		"data":    orgs,
	})
}

// GetByName retrieves organizations by name
// @Summary Get Organization by Name
// @Description Retrieve organizations by their name
// @Tags Organizations
// @Accept json
// @Produce json
// @Param name path string true "Organization Name"
// @Success 200 {array} contracts.OrganizationDTO
// @Failure 400 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /organizations/name/{name} [get]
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
			"error": "Failed to retrieve organization by name",
		})
	}

	if len(orgs) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No organization found with the provided name",
		})
	}

	return c.Status(fiber.StatusOK).JSON(orgs)
}
