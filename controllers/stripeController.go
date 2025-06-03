package controllers

import (
	"medical-sas-api/services/contracts"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type CreateChargeRequest struct {
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Source      string `json:"source"`
	Description string `json:"description"`
	CustomerID  string `json:"customer_id,omitempty"`
}

type CaptureChargeRequest struct {
	Amount               *int64 `json:"amount"`
	ApplicationFeeAmount *int64 `json:"application_fee_amount"`
}

type RefundChargeRequest struct {
	Amount *int64 `json:"amount"`
}

type StripeController struct {
	service contracts.StripeChargeServiceContract
}

func NewStripeController(service contracts.StripeChargeServiceContract) *StripeController {
	return &StripeController{
		service: service,
	}
}

func (c *StripeController) CreateCharge(ctx *fiber.Ctx) error {
	var req CreateChargeRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Amount <= 0 {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Amount must be positive",
		})
	}

	result, err := c.service.CreateCharge(ctx.Context(), req.Amount, req.Currency, req.Source, req.Description)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create charge",
			"details": err.Error(),
		})
	}

	return ctx.Status(http.StatusCreated).JSON(result)
}

func (c *StripeController) RetrieveCharge(ctx *fiber.Ctx) error {
	chargeID := ctx.Params("id")
	if chargeID == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Charge ID is required",
		})
	}

	charge, err := c.service.RetrieveCharge(ctx.Context(), chargeID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to retrieve charge",
			"details": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(charge)
}

func (c *StripeController) UpdateCharge(ctx *fiber.Ctx) error {
	chargeID := ctx.Params("id")
	if chargeID == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Charge ID is required",
		})
	}

	var updateData map[string]string
	if err := ctx.BodyParser(&updateData); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid update data",
		})
	}

	result, err := c.service.UpdateCharge(ctx.Context(), chargeID, updateData)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to update charge",
			"details": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(result)
}

func (c *StripeController) CaptureCharge(ctx *fiber.Ctx) error {
	chargeID := ctx.Params("id")
	if chargeID == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Charge ID is required",
		})
	}

	var req CaptureChargeRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid capture data",
		})
	}

	params := make(map[string]interface{})
	if req.Amount != nil {
		params["amount"] = *req.Amount
	}
	if req.ApplicationFeeAmount != nil {
		params["application_fee_amount"] = *req.ApplicationFeeAmount
	}

	result, err := c.service.CaptureCharge(ctx.Context(), chargeID, params)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to capture charge",
			"details": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(result)
}

func (c *StripeController) RefundCharge(ctx *fiber.Ctx) error {
	chargeID := ctx.Params("id")
	if chargeID == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Charge ID is required",
		})
	}

	var req RefundChargeRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid refund data",
		})
	}

	var amount int64
	if req.Amount != nil {
		amount = *req.Amount
	}

	result, err := c.service.RefundCharge(ctx.Context(), chargeID, amount)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to process refund",
			"details": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(result)
}

func (c *StripeController) ListCharges(ctx *fiber.Ctx) error {
	params := make(map[string]string)
	if limit := ctx.Query("limit"); limit != "" {
		params["limit"] = limit
	}
	if startingAfter := ctx.Query("starting_after"); startingAfter != "" {
		params["starting_after"] = startingAfter
	}

	result, err := c.service.ListAllCharges(ctx.Context(), params)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to list charges",
			"details": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(result)
}
