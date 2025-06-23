package controllers

import (
	domain "medical-sas-api/domain/dtos"
	"medical-sas-api/services/contracts"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ChargeController struct {
	ChargeService contracts.ChargeServiceContract
}

func NewChargeController(chargeService contracts.ChargeServiceContract) *ChargeController {
	return &ChargeController{ChargeService: chargeService}
}

// CreateCharge handles the creation of a new charge
// @Summary Create Charge
// @Description Create a new charge in the system
// @Tags Charges
// @Accept json
// @Produce json
// @Param charge body domain.ChargeDTO true "Charge Data"
// @Success 201 {object} domain.ChargeDTO
// @Failure 400 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /charges [post]
func (ch *ChargeController) CreateCharge(c *fiber.Ctx) error {
	var charge domain.ChargeDTO
	if err := c.BodyParser(&charge); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if charge.Amount <= 0 || charge.Currency == "" || charge.PaymentMethod == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Amount, Currency and PaymentMethod are required fields",
		})
	}

	createdCharge, err := ch.ChargeService.CreateCharge(&charge)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create charge: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(createdCharge)
}

// GetChargesByStatus - Get charges by status
// @Summary Get charges by status
// @Description Retrieve charges filtered by status
// @Tags Charges
// @Accept json
// @Produce json
// @Param status path string true "Charge status"
// @Success 200 {array} domain.ChargeDTO
// @Failure 400 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /charges/status/{status} [get]
func (ch *ChargeController) GetChargesByStatus(c *fiber.Ctx) error {
	status := c.Params("status")
	if status == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Status parameter is required",
		})
	}

	charges, err := ch.ChargeService.GetChargesByStatus(status)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve charges: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(charges)
}

// ProcessPayment - Process a payment
// @Summary Process a payment for a charge
// @Description Process payment for a specific charge
// @Tags Charges
// @Accept json
// @Produce json
// @Param id path string true "Charge ID"
// @Param request body struct{PaymentMethod string} true "Payment method"
// @Success 200 {object} domain.ChargeDTO
// @Failure 400 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /charges/{id}/process [post]
func (ch *ChargeController) ProcessPayment(c *fiber.Ctx) error {
	chargeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid charge ID",
		})
	}

	var request struct {
		PaymentMethod string `json:"paymentMethod"`
	}
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	updatedCharge, err := ch.ChargeService.ProcessPayment(chargeID, request.PaymentMethod)
	if err != nil {
		if err.Error() == "no charge found with id" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Charge not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to process payment: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(updatedCharge)
}

// CancelCharge - Cancel a charge
// @Summary Cancel a charge
// @Description Cancel a specific charge
// @Tags Charges
// @Accept json
// @Produce json
// @Param id path string true "Charge ID"
// @Success 204
// @Failure 400 {object} fiber.Map
// @Failure 404 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /charges/{id}/cancel [post]
func (ch *ChargeController) CancelCharge(c *fiber.Ctx) error {
	chargeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid charge ID",
		})
	}

	err = ch.ChargeService.CancelCharge(chargeID)
	if err != nil {
		if err.Error() == "no charge found with id" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Charge not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to cancel charge: " + err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
