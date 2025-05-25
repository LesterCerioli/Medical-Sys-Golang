package controllers

import (
	"medical-sas-api/services/contracts"

	"github.com/gofiber/fiber/v2"
)

// OrganizationController é o controlador para organizações
type OrganizationController struct {
	Service contracts.OrganizationServiceContract
}

// NewOrganizationController cria uma nova instância do OrganizationController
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
// @Success 201 {object} fiber.Map "Organization created successfully"
// @Failure 400 {object} ErrorResponse "Invalid request body or missing fields"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 500 {object} ErrorResponse "Failed to create organization"
// @Security BearerAuth
// @Router /organizations [post]
func (controller *OrganizationController) CreateOrganization(c *fiber.Ctx) error {
	var req contracts.OrganizationDTO

	var req contracts.OrganizationDTO

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid request body"})
	}

	if req.Name == "" || req.Address == "" { // Basic validation example
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Name and Address are required fields"})
	}

	id, err := controller.Service.Create(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to create organization", Details: err.Error()})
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
// @Success 200 {object} fiber.Map "Organizations retrieved successfully"
// @Failure 400 {object} ErrorResponse "CNPJ parameter is required"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 404 {object} ErrorResponse "No organization found with the provided CNPJ"
// @Failure 500 {object} ErrorResponse "Failed to retrieve organization by CNPJ"
// @Security BearerAuth
// @Router /organizations/cnpj/{cnpj} [get]
func (controller *OrganizationController) GetByCNPJ(c *fiber.Ctx) error {
	cnpj := c.Params("cnpj")

	cnpj := c.Params("cnpj")

	if cnpj == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "CNPJ parameter is required"})
	}

	orgs, err := controller.Service.GetByCNPJ(cnpj)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to retrieve organization by CNPJ", Details: err.Error()})
	}

	if len(orgs) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{Error: "No organization found with the provided CNPJ"})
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
// @Success 200 {object} fiber.Map "Organizations retrieved successfully"
// @Failure 400 {object} ErrorResponse "Name parameter is required"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 404 {object} ErrorResponse "No organization found with the provided name"
// @Failure 500 {object} ErrorResponse "Failed to retrieve organization by name"
// @Security BearerAuth
// @Router /organizations/name/{name} [get]
func (controller *OrganizationController) GetByName(c *fiber.Ctx) error {
	name := c.Params("name")

	name := c.Params("name")

	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Name parameter is required"})
	}

	orgs, err := controller.Service.GetByName(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "Failed to retrieve organization by name", Details: err.Error()})
	}

	if len(orgs) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{Error: "No organization found with the provided name"})
	}
	// For consistency, wrap data in a map for GetByName as well, or change GetByCNPJ to return array directly.
	// Current GetByCNPJ returns map:{"message": ..., "data": orgs}, GetByName returns orgs directly.
	// I will make GetByName consistent with GetByCNPJ.
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Organizations retrieved successfully",
		"data":    orgs,
	})
}
