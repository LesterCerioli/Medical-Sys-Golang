package controllers

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/implementations" // Assuming StripeChargeService is here
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// ChargeController handles API requests related to charges.
type ChargeController struct {
	stripeService *implementations.StripeChargeService
}

// NewChargeController creates a new ChargeController.
func NewChargeController(stripeService *implementations.StripeChargeService) *ChargeController {
	return &ChargeController{stripeService: stripeService}
}

// CreateCharge handles the creation of a new charge.
// POST /api/v1/payments/charges
func (cc *ChargeController) CreateCharge(c *fiber.Ctx) error {
	// Placeholder for request body parsing
	type CreateChargeRequest struct {
		Amount        int64             `json:"amount"`
		Currency      string            `json:"currency"`
		Source        string            `json:"source"` // e.g., tok_visa
		Description   *string           `json:"description"`
		Customer      *string           `json:"customer"`
		ReceiptEmail  *string           `json:"receiptEmail"`
		Metadata      map[string]string `json:"metadata"`
	}
	var req CreateChargeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse request body", "details": err.Error()})
	}

	// Basic validation (example)
	if req.Amount <= 0 || req.Currency == "" || req.Source == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "amount, currency, and source are required"})
	}

	charge, err := cc.stripeService.CreateStripeCharge(
		req.Amount,
		req.Currency,
		req.Description, // Pass description directly as it's *string in service
		req.Source,
		req.Customer,
		req.ReceiptEmail,
		req.Metadata,
	)
	if err != nil {
		// Consider more specific error handling based on Stripe errors
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create charge", "details": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(charge)
}

// GetChargeByID handles retrieving a charge by its ID.
// GET /api/v1/payments/charges/:id
func (cc *ChargeController) GetChargeByID(c *fiber.Ctx) error {
	chargeID := c.Params("id")
	if chargeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "charge ID is required"})
	}

	charge, err := cc.stripeService.RetrieveStripeCharge(chargeID)
	if err != nil {
		// Handle cases like "charge not found" from Stripe (e.g., 404)
		// This might involve inspecting the error type or message from Stripe service
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to retrieve charge", "details": err.Error()})
	}
	if charge == nil { // Should ideally be caught by error handling in service if Stripe returns specific error for not found
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "charge not found"})
	}
	return c.Status(fiber.StatusOK).JSON(charge)
}

// UpdateCharge handles updating an existing charge.
// POST /api/v1/payments/charges/:id (Stripe uses POST for updates)
// Or use PUT /api/v1/payments/charges/:id
func (cc *ChargeController) UpdateCharge(c *fiber.Ctx) error {
	chargeID := c.Params("id")
	if chargeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "charge ID is required"})
	}

	type UpdateChargeRequest struct {
		Description            *string                  `json:"description"`
		Metadata               map[string]string        `json:"metadata"`
		ReceiptEmail           *string                  `json:"receiptEmail"`
		Customer               *string                  `json:"customer"`
		FraudDetailsUserReport *string                  `json:"fraudDetailsUserReport"`
		Shipping               *entities.ShippingDetails `json:"shipping"`
	}
	var req UpdateChargeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse request body", "details": err.Error()})
	}

	// Basic check: ensure at least one field is being updated
	if req.Description == nil && req.Metadata == nil && req.ReceiptEmail == nil && req.Customer == nil && req.FraudDetailsUserReport == nil && req.Shipping == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "no fields provided for update"})
	}

	charge, err := cc.stripeService.UpdateStripeCharge(
		chargeID,
		req.Description,
		req.Metadata,
		req.ReceiptEmail,
		req.Customer,
		req.FraudDetailsUserReport,
		req.Shipping,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update charge", "details": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(charge)
}


// ListCharges handles listing charges with pagination.
// GET /api/v1/payments/charges
func (cc *ChargeController) ListCharges(c *fiber.Ctx) error {
	var limit *int64
	if limitStr := c.Query("limit"); limitStr != "" {
		val, err := strconv.ParseInt(limitStr, 10, 64)
		if err == nil { // Only set if parsing is successful
			limit = &val
		}
	}

	var startingAfter *string
	if saStr := c.Query("starting_after"); saStr != "" {
		startingAfter = &saStr
	}

	var endingBefore *string
	if ebStr := c.Query("ending_before"); ebStr != "" {
		endingBefore = &ebStr
	}

	var customer *string
	if custStr := c.Query("customer"); custStr != "" {
		customer = &custStr
	}

	charges, hasMore, err := cc.stripeService.ListStripeCharges(limit, startingAfter, endingBefore, customer)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list charges", "details": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"object":  "list", // Mimicking Stripe's list object structure
		"data":    charges,
		"hasMore": hasMore,
		// "url": c.OriginalURL(), // Could add original URL if desired
	})
}

// CaptureCharge handles capturing an existing charge.
// POST /api/v1/payments/charges/:id/capture
func (cc *ChargeController) CaptureCharge(c *fiber.Ctx) error {
	chargeID := c.Params("id")
	if chargeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "charge ID is required"})
	}

	type CaptureChargeRequest struct {
		Amount *int64 `json:"amount,omitempty"` // Optional: amount to capture
	}
	var req CaptureChargeRequest
	// It's okay if the body is empty for full capture.
	// Only parse if content type suggests JSON and body is not empty.
	if c.Get("Content-Type") == fiber.MIMEApplicationJSON && len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			// If body is present but malformed
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse request body for capture", "details": err.Error()})
		}
	}


	charge, err := cc.stripeService.CaptureStripeCharge(chargeID, req.Amount)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to capture charge", "details": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(charge)
}

// SearchCharges handles searching for charges.
// GET /api/v1/payments/charges/search
func (cc *ChargeController) SearchCharges(c *fiber.Ctx) error {
	searchQuery := c.Query("query")
	if searchQuery == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "query parameter is required for search"})
	}

	var limit *int64
	if limitStr := c.Query("limit"); limitStr != "" {
		val, err := strconv.ParseInt(limitStr, 10, 64)
		if err == nil { // Only set if parsing is successful
			limit = &val
		}
	}

	var page *string // Stripe uses 'page' as a cursor for search
	if pStr := c.Query("page"); pStr != "" {
		page = &pStr
	}

	charges, hasMore, nextPage, err := cc.stripeService.SearchStripeCharges(searchQuery, limit, page)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to search charges", "details": err.Error()})
	}

	// Mimicking Stripe's search result structure
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"object":   "search_result",
		"data":     charges,
		"hasMore":  hasMore,
		"nextPage": nextPage,
		// "url": c.OriginalURL(), // Could add original URL if desired
	})
}
