package controllers

import (
	"medical-sas-api/services/contracts"
	"net/http"
	"strconv"
	// "strings" // May be needed for error checking, e.g. Stripe's "No such charge"

	"github.com/gofiber/fiber/v2"
)

// --- DTOs for Request Binding ---

// CreateChargeRequest defines the structure for the create charge request body.
type CreateChargeRequest struct {
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Source      string `json:"source"` // Represents payment method ID, token, etc.
	Description string `json:"description"`
}

// UpdateChargeRequest - Using map[string]string directly in handler for now.

// CaptureChargeRequest defines optional parameters for capturing a charge.
type CaptureChargeRequest struct {
	Amount               *int64 `json:"amount"` // Pointer to distinguish between 0 and not provided
	ApplicationFeeAmount *int64 `json:"application_fee_amount"` // Pointer for same reason
}


// --- Controller Definition ---

// StripeController handles HTTP requests related to Stripe operations.
type StripeController struct {
	stripeService contracts.StripeServiceContract // Use the interface
}

// NewStripeController creates a new instance of StripeController.
func NewStripeController(stripeService contracts.StripeServiceContract) *StripeController {
	return &StripeController{
		stripeService: stripeService,
	}
}

// --- Handler Implementations ---

// CreateCharge handles the creation of a new Stripe charge.
// POST /charges
func (sc *StripeController) CreateCharge(c *fiber.Ctx) error {
	var req CreateChargeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body: " + err.Error()})
	}

	// Basic validation (currency might have specific Stripe requirements, source can't be empty)
	if req.Amount <= 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid amount"})
	}
	if req.Currency == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Currency is required"})
	}
	if req.Source == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Source (payment method) is required"})
	}

	charge, err := sc.stripeService.CreateCharge(c.Context(), req.Amount, req.Currency, req.Source, req.Description)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create charge: " + err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(charge)
}

// RetrieveCharge handles retrieving a specific Stripe charge by its ID.
// GET /charges/:id
func (sc *StripeController) RetrieveCharge(c *fiber.Ctx) error {
	chargeID := c.Params("id")
	if chargeID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Charge ID is required"})
	}

	charge, err := sc.stripeService.RetrieveCharge(c.Context(), chargeID)
	if err != nil {
		// Consider more specific error handling based on Stripe errors
		// e.g., if strings.Contains(err.Error(), "No such charge") { return c.Status(http.StatusNotFound).JSON(...) }
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve charge: " + err.Error()})
	}

	return c.Status(http.StatusOK).JSON(charge)
}

// UpdateCharge handles updating an existing Stripe charge.
// POST /charges/:id
func (sc *StripeController) UpdateCharge(c *fiber.Ctx) error {
	chargeID := c.Params("id")
	if chargeID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Charge ID is required"})
	}

	var updateData map[string]string
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body: " + err.Error()})
	}

	if len(updateData) == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Update data cannot be empty"})
	}

	charge, err := sc.stripeService.UpdateCharge(c.Context(), chargeID, updateData)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update charge: " + err.Error()})
	}

	return c.Status(http.StatusOK).JSON(charge)
}

// ListAllCharges handles listing all Stripe charges, with optional pagination.
// GET /charges
func (sc *StripeController) ListAllCharges(c *fiber.Ctx) error {
	params := make(map[string]string)

	if limitStr := c.Query("limit"); limitStr != "" {
		_, err := strconv.Atoi(limitStr)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid limit parameter: must be an integer"})
		}
		params["limit"] = limitStr
	}
	if startingAfter := c.Query("starting_after"); startingAfter != "" {
		params["starting_after"] = startingAfter
	}
	if endingBefore := c.Query("ending_before"); endingBefore != "" {
		params["ending_before"] = endingBefore
	}

	charges, err := sc.stripeService.ListAllCharges(c.Context(), params)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to list charges: " + err.Error()})
	}

	return c.Status(http.StatusOK).JSON(charges)
}

// CaptureCharge handles capturing an existing, uncaptured Stripe charge.
// POST /charges/:id/capture
func (sc *StripeController) CaptureCharge(c *fiber.Ctx) error {
	chargeID := c.Params("id")
	if chargeID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Charge ID is required"})
	}

	var req CaptureChargeRequest
	// For Fiber, BodyParser might return an error on empty body if no Content-Type.
	// If an empty body is permissible (e.g. capture full amount without options),
	// we might need to check Content-Length or allow specific errors.
	// For now, assume if a body is sent, it must be valid JSON.
	if len(c.Body()) > 0 { // Check if there's actually a body to parse
		if err := c.BodyParser(&req); err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body: " + err.Error()})
		}
	}

	captureParams := make(map[string]interface{})
	if req.Amount != nil {
		if *req.Amount <= 0 {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Capture amount must be positive"})
		}
		captureParams["amount"] = *req.Amount
	}
	if req.ApplicationFeeAmount != nil {
		if *req.ApplicationFeeAmount < 0 {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Application fee amount cannot be negative"})
		}
		captureParams["application_fee_amount"] = *req.ApplicationFeeAmount
	}

	charge, err := sc.stripeService.CaptureCharge(c.Context(), chargeID, captureParams)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to capture charge: " + err.Error()})
	}

	return c.Status(http.StatusOK).JSON(charge)
}

// SearchCharges handles searching for Stripe charges based on a query.
// GET /charges/search
func (sc *StripeController) SearchCharges(c *fiber.Ctx) error {
	searchQuery := c.Query("query")
	if searchQuery == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Search query is required"})
	}

	paginationParams := make(map[string]string)
	if limitStr := c.Query("limit"); limitStr != "" {
		_, err := strconv.Atoi(limitStr)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid limit parameter: must be an integer"})
		}
		paginationParams["limit"] = limitStr
	}
	if page := c.Query("page"); page != "" {
		paginationParams["page"] = page
	}

	results, err := sc.stripeService.SearchCharges(c.Context(), searchQuery, paginationParams)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to search charges: " + err.Error()})
	}

	return c.Status(http.StatusOK).JSON(results)
}
