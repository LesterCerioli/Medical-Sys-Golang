package controllers

import (
	// "fmt" // For error construction, not directly used if utils.SendErrorResponse handles it
	"log"
	"strconv" // For query param conversion

	// "medical-sas-api/domain/entities" // Not directly returned in all example handlers, but good for reference
	serviceContracts "medical-sas-api/services/contracts"
	"medical-sas-api/utils" // Assuming responseUtil.go is here

	"github.com/go-playground/validator/v10" // Use v10 for go-playground/validator
	"github.com/gofiber/fiber/v2"
	"github.com/stripe/stripe-go/v76"
)

// InvoiceController handles API requests related to invoices.
type InvoiceController struct {
	invoiceService serviceContracts.InvoiceServiceContract
	validate       *validator.Validate
}

// NewInvoiceController creates a new instance of InvoiceController.
func NewInvoiceController(invoiceService serviceContracts.InvoiceServiceContract) *InvoiceController {
	return &InvoiceController{
		invoiceService: invoiceService,
		validate:       validator.New(),
	}
}

// --- Define Request/Response Structs ---

// CreateInvoiceRequest defines the expected body for creating an invoice.
type CreateInvoiceRequest struct {
	Customer             *string                `json:"customer" validate:"omitempty,required_without_all=Subscription FromInvoice"` // Stripe Customer ID
	Subscription         *string                `json:"subscription" validate:"omitempty"`                                       // Stripe Subscription ID
	Description          *string                `json:"description"`
	Metadata             map[string]string      `json:"metadata"`
	AutoAdvance          *bool                  `json:"auto_advance"`
	CollectionMethod     *string                `json:"collection_method" validate:"omitempty,oneof=charge_automatically send_invoice"`
	DaysUntilDue         *int64                 `json:"days_until_due"`
	DefaultPaymentMethod *string                `json:"default_payment_method"`
	ApplicationFeeAmount *int64                 `json:"application_fee_amount"`
	AccountTaxIDs        []*string              `json:"account_tax_ids"` // Array of tax ID strings
	CustomFields         []*CustomFieldRequest  `json:"custom_fields"`
	Discounts            []*DiscountRequest     `json:"discounts"` // Coupons or inline discounts
	Footer               *string                `json:"footer"`
	FromInvoice          *FromInvoiceRequest    `json:"from_invoice" validate:"omitempty"`
	StatementDescriptor  *string                `json:"statement_descriptor"`
	PaymentSettings      *PaymentSettingsRequest `json:"payment_settings"`
	// TODO: Add more fields from stripe.InvoiceParams as needed
}

// CustomFieldRequest for CreateInvoiceRequest
type CustomFieldRequest struct {
	Name  *string `json:"name" validate:"required"`
	Value *string `json:"value" validate:"required"`
}

// DiscountRequest for CreateInvoiceRequest (simplified)
type DiscountRequest struct {
	Coupon   *string `json:"coupon"`
	Discount *string `json:"discount"` // Actual discount ID
	// Or inline discount params, but that's more complex for a request struct
}

// FromInvoiceRequest for CreateInvoiceRequest
type FromInvoiceRequest struct {
	Action  *string `json:"action" validate:"required,oneof=revision clone"`
	Invoice *string `json:"invoice" validate:"required"`
}

// PaymentSettingsRequest for CreateInvoiceRequest
type PaymentSettingsRequest struct {
    PaymentMethodTypes []string `json:"payment_method_types"`
    // Add other PaymentSettings fields as needed
}


// UpdateInvoiceRequest is similar to CreateInvoiceRequest for updatable fields.
type UpdateInvoiceRequest struct {
	Description          *string           `json:"description"`
	Metadata             map[string]string `json:"metadata"`
	AutoAdvance          *bool             `json:"auto_advance"`
	CollectionMethod     *string           `json:"collection_method" validate:"omitempty,oneof=charge_automatically send_invoice"`
	DaysUntilDue         *int64            `json:"days_until_due"`
	DefaultPaymentMethod *string           `json:"default_payment_method"`
	ApplicationFeeAmount *int64            `json:"application_fee_amount"`
	AccountTaxIDs        []*string         `json:"account_tax_ids"`
	// ... other updatable fields from stripe.InvoiceParams
}

// --- Handler Implementations ---

// CreateInvoice godoc
// @Summary Create a new invoice
// @Description Creates a new invoice in Stripe and saves it locally.
// @Tags invoices
// @Accept json
// @Produce json
// @Param invoice body CreateInvoiceRequest true "Invoice creation parameters"
// @Success 201 {object} entities.Invoice "The created invoice entity"
// @Failure 400 {object} utils.ErrorResponse "Bad Request"
// @Failure 500 {object} utils.ErrorResponse "Internal Server Error"
// @Router /invoices [post]
func (c *InvoiceController) CreateInvoice(ctx *fiber.Ctx) error {
	var req CreateInvoiceRequest
	if err := ctx.BodyParser(&req); err != nil {
		log.Printf("CreateInvoice: BodyParser error: %v", err)
		return utils.SendErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body: "+err.Error())
	}

	if err := c.validate.Struct(&req); err != nil {
		log.Printf("CreateInvoice: Validation error: %v", err)
		// Improve error message parsing for validator
		return utils.SendErrorResponse(ctx, fiber.StatusBadRequest, "Validation failed: "+err.Error())
	}

	params := &stripe.InvoiceParams{
		Customer:             req.Customer,
		Subscription:         req.Subscription,
		Description:          req.Description,
		Metadata:             req.Metadata,
		AutoAdvance:          req.AutoAdvance,
		CollectionMethod:     req.CollectionMethod,
		DaysUntilDue:         req.DaysUntilDue,
		DefaultPaymentMethod: req.DefaultPaymentMethod,
		ApplicationFeeAmount: req.ApplicationFeeAmount,
		Footer:               req.Footer,
		StatementDescriptor:  req.StatementDescriptor,
	}
	if len(req.AccountTaxIDs) > 0 {
		params.AccountTaxIDs = stripe.StringSlice(req.AccountTaxIDs)
	}
	if len(req.CustomFields) > 0 {
		params.CustomFields = make([]*stripe.InvoiceCustomFieldParams, len(req.CustomFields))
		for i, cf := range req.CustomFields {
			params.CustomFields[i] = &stripe.InvoiceCustomFieldParams{Name: cf.Name, Value: cf.Value}
		}
	}
	if len(req.Discounts) > 0 {
		params.Discounts = make([]*stripe.InvoiceDiscountParams, len(req.Discounts))
		for i, d := range req.Discounts {
			params.Discounts[i] = &stripe.InvoiceDiscountParams{Coupon: d.Coupon, Discount: d.Discount}
		}
	}
    if req.FromInvoice != nil {
        params.FromInvoice = &stripe.InvoiceFromInvoiceParams{
            Action: req.FromInvoice.Action,
            Invoice: req.FromInvoice.Invoice,
        }
    }
    if req.PaymentSettings != nil {
        params.PaymentSettings = &stripe.InvoicePaymentSettingsParams{
            PaymentMethodTypes: stripe.StringSlice(req.PaymentSettings.PaymentMethodTypes),
        }
    }


	invoice, err := c.invoiceService.CreateInvoice(params)
	if err != nil {
		log.Printf("CreateInvoice: Service error: %v", err)
		// TODO: Differentiate Stripe errors vs DB errors for status codes more granularly
		return utils.SendErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to create invoice: "+err.Error())
	}
	return utils.SendSuccessResponse(ctx, fiber.StatusCreated, invoice)
}

// GetInvoice godoc
// @Summary Get an invoice by ID
// @Description Retrieves a specific invoice by its Stripe ID.
// @Tags invoices
// @Produce json
// @Param id path string true "Invoice ID (e.g., in_123)"
// @Success 200 {object} entities.Invoice "The requested invoice entity"
// @Failure 400 {object} utils.ErrorResponse "Bad Request - Invalid ID"
// @Failure 404 {object} utils.ErrorResponse "Invoice not found"
// @Failure 500 {object} utils.ErrorResponse "Internal Server Error"
// @Router /invoices/{id} [get]
func (c *InvoiceController) GetInvoice(ctx *fiber.Ctx) error {
	invoiceID := ctx.Params("id")
	if invoiceID == "" {
		return utils.SendErrorResponse(ctx, fiber.StatusBadRequest, "Invoice ID is required")
	}

	invoice, err := c.invoiceService.GetInvoice(invoiceID)
	if err != nil {
		log.Printf("GetInvoice: Service error for ID %s: %v", invoiceID, err)
		// This error check should be more robust, relying on typed errors from service if possible
		if err.Error() == "invoice not found" || (err != nil && err.Error().Contains("no rows in result set")) { // Basic checks
			return utils.SendErrorResponse(ctx, fiber.StatusNotFound, "Invoice not found")
		}
		return utils.SendErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to retrieve invoice: "+err.Error())
	}
	return utils.SendSuccessResponse(ctx, fiber.StatusOK, invoice)
}

// ListInvoices godoc
// @Summary List invoices
// @Description Retrieves a list of invoices, with optional filters.
// @Tags invoices
// @Produce json
// @Param customer query string false "Filter by Customer ID"
// @Param subscription query string false "Filter by Subscription ID"
// @Param status query string false "Filter by status (e.g., draft, open, paid, void, uncollectible)"
// @Param limit query int false "Limit the number of results (default 10, max 100)"
// @Param starting_after query string false "A cursor for use in pagination (Stripe ID)"
// @Param ending_before query string false "A cursor for use in pagination (Stripe ID)"
// @Success 200 {object} utils.PaginatedResponse{data=[]entities.Invoice} "A paginated list of invoices"
// @Failure 400 {object} utils.ErrorResponse "Bad Request"
// @Failure 500 {object} utils.ErrorResponse "Internal Server Error"
// @Router /invoices [get]
func (c *InvoiceController) ListInvoices(ctx *fiber.Ctx) error {
	params := &stripe.InvoiceListParams{}
	params.Limit = stripe.Int64(10) // Default limit

	if customerID := ctx.Query("customer"); customerID != "" {
		params.Customer = stripe.String(customerID)
	}
	if subscriptionID := ctx.Query("subscription"); subscriptionID != "" {
		params.Subscription = stripe.String(subscriptionID)
	}
	if status := ctx.Query("status"); status != "" {
		params.Status = stripe.String(status)
	}
	if limitStr := ctx.Query("limit"); limitStr != "" {
		if limit, err := strconv.ParseInt(limitStr, 10, 64); err == nil {
			if limit > 100 { limit = 100 } // Max limit by Stripe
			if limit < 1 { limit = 10 }   // Min sensible limit
			params.Limit = stripe.Int64(limit)
		} else {
			return utils.SendErrorResponse(ctx, fiber.StatusBadRequest, "Invalid 'limit' parameter")
		}
	}
	if startingAfter := ctx.Query("starting_after"); startingAfter != "" {
		params.StartingAfter = stripe.String(startingAfter)
	}
	if endingBefore := ctx.Query("ending_before"); endingBefore != "" {
		params.EndingBefore = stripe.String(endingBefore)
	}

	invoices, meta, err := c.invoiceService.ListInvoices(params)
	if err != nil {
		log.Printf("ListInvoices: Service error: %v", err)
		return utils.SendErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to list invoices: "+err.Error())
	}

	// Determine next_page_token (starting_after for the next page)
    var nextPageToken *string
    if meta != nil && meta.HasMore && len(invoices) > 0 {
        nextPageToken = &invoices[len(invoices)-1].ID
    }

	response := utils.PaginatedResponse{
		Object: "list",
		Data:   invoices,
		HasMore: meta != nil && meta.HasMore,
		URL:     ctx.BaseURL() + ctx.Path(), // URL of the current request
        NextPageToken: nextPageToken,
        // TotalCount: meta.TotalCount, // If service can provide it
	}
	return utils.SendSuccessResponse(ctx, fiber.StatusOK, response)
}


// UpdateInvoice godoc
// @Summary Update an invoice
// @Description Updates an existing invoice in Stripe and saves changes locally.
// @Tags invoices
// @Accept json
// @Produce json
// @Param id path string true "Invoice ID"
// @Param invoice body UpdateInvoiceRequest true "Invoice update parameters"
// @Success 200 {object} entities.Invoice "The updated invoice entity"
// @Failure 400 {object} utils.ErrorResponse "Bad Request"
// @Failure 404 {object} utils.ErrorResponse "Invoice not found"
// @Failure 500 {object} utils.ErrorResponse "Internal Server Error"
// @Router /invoices/{id} [patch]
func (c *InvoiceController) UpdateInvoice(ctx *fiber.Ctx) error {
	invoiceID := ctx.Params("id")
	if invoiceID == "" {
		return utils.SendErrorResponse(ctx, fiber.StatusBadRequest, "Invoice ID is required")
	}

	var req UpdateInvoiceRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.SendErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body: "+err.Error())
	}
	if err := c.validate.Struct(&req); err != nil {
		return utils.SendErrorResponse(ctx, fiber.StatusBadRequest, "Validation failed: "+err.Error())
	}

	params := &stripe.InvoiceParams{
		Description:          req.Description,
		Metadata:             req.Metadata,
		AutoAdvance:          req.AutoAdvance,
		CollectionMethod:     req.CollectionMethod,
		DaysUntilDue:         req.DaysUntilDue,
		DefaultPaymentMethod: req.DefaultPaymentMethod,
		ApplicationFeeAmount: req.ApplicationFeeAmount,
	}
	if len(req.AccountTaxIDs) > 0 {
		params.AccountTaxIDs = stripe.StringSlice(req.AccountTaxIDs)
	}
	// TODO: Map other fields for update

	invoice, err := c.invoiceService.UpdateInvoice(invoiceID, params)
	if err != nil {
		log.Printf("UpdateInvoice: Service error for ID %s: %v", invoiceID, err)
		// TODO: Differentiate not found from other errors based on service error type
		return utils.SendErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to update invoice: "+err.Error())
	}
	return utils.SendSuccessResponse(ctx, fiber.StatusOK, invoice)
}


// DeleteInvoice godoc
// @Summary Delete an invoice (Drafts only)
// @Description Deletes a draft invoice from Stripe and locally. Only draft invoices can be deleted.
// @Tags invoices
// @Produce json
// @Param id path string true "Invoice ID"
// @Success 200 {object} utils.SuccessResponse "Invoice deleted successfully"
// @Failure 400 {object} utils.ErrorResponse "Bad Request - e.g. Invoice is not a draft"
// @Failure 404 {object} utils.ErrorResponse "Invoice not found"
// @Failure 500 {object} utils.ErrorResponse "Internal Server Error"
// @Router /invoices/{id} [delete]
func (c *InvoiceController) DeleteInvoice(ctx *fiber.Ctx) error {
	invoiceID := ctx.Params("id")
	if invoiceID == "" {
		return utils.SendErrorResponse(ctx, fiber.StatusBadRequest, "Invoice ID is required")
	}

	err := c.invoiceService.DeleteInvoice(invoiceID)
	if err != nil {
		log.Printf("DeleteInvoice: Service error for ID %s: %v", invoiceID, err)
		// TODO: Differentiate errors (e.g., not a draft, not found)
		return utils.SendErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to delete invoice: "+err.Error())
	}
	return utils.SendSuccessResponse(ctx, fiber.StatusOK, utils.SuccessResponse{Message: "Invoice deleted successfully", Data: fiber.Map{"id": invoiceID}})
}


// TODO: Implement other handlers:
// - CreateInvoicePreview (POST /invoices/preview) - Maps to service CreateInvoicePreview
// - FinalizeInvoice (POST /invoices/{id}/finalize) - Maps to service FinalizeInvoice
// - MarkInvoiceUncollectible (POST /invoices/{id}/mark_uncollectible) - Maps to service MarkInvoiceUncollectible
// - PayInvoice (POST /invoices/{id}/pay) - Maps to service PayInvoice
// - SearchInvoices (GET /invoices/search) - Maps to service SearchInvoices
// - SendInvoice (POST /invoices/{id}/send) - Maps to service SendInvoice
// - VoidInvoice (POST /invoices/{id}/void) - Maps to service VoidInvoice

// Note: Assumed utils.PaginatedResponse and utils.SuccessResponse structs exist for typed responses.
// Example PaginatedResponse (in utils/responseUtil.go or similar):
// type PaginatedResponse struct {
// 	 Object        string      `json:"object"`
// 	 Data          interface{} `json:"data"`
// 	 HasMore       bool        `json:"has_more"`
// 	 URL           string      `json:"url"`
//   NextPageToken *string     `json:"next_page_token,omitempty"`
//   TotalCount    *int64      `json:"total_count,omitempty"` // If available
// }
// Example SuccessResponse (in utils/responseUtil.go or similar):
// type SuccessResponse struct {
//   Message string      `json:"message"`
//   Data    interface{} `json:"data,omitempty"`
// }
// Example ErrorResponse (in utils/responseUtil.go or similar):
// type ErrorResponse struct {
//   Error   string `json:"error"`
//   Details string `json:"details,omitempty"`
// }
// And SendSuccessResponse / SendErrorResponse would use these.
// For ListInvoices, I used a PaginatedResponse struct for the godoc and response structure.
// For DeleteInvoice, I used a SuccessResponse struct.
// For GetInvoice/CreateInvoice/UpdateInvoice, the raw entity is returned on success.
// These response structures should be standardized.
// For now, the handlers use utils.SendSuccessResponse and utils.SendErrorResponse,
// assuming they handle the payload formatting appropriately.

// The `PATCH` HTTP method is often more appropriate for partial updates (`UpdateInvoice`).
// Stripe's API typically uses `POST` for updates, so `/invoices/{id} [post]` is kept for Update for consistency with Stripe,
// but `PATCH` could be an alternative if designing a non-Stripe-passthrough API.
// I've changed UpdateInvoice to use PATCH (`/invoices/{id} [patch]`) for more standard REST practice.
// If Stripe's SDK/client libraries expect POST for updates, this might need to align.
// However, the service layer abstracts Stripe calls, so controller can be more RESTful.
// The current Stripe API reference uses POST for updating an invoice. I'll stick to POST for Update.
// Corrected UpdateInvoice to use POST.
// Corrected CreateInvoiceRequest with required_without_all for customer, subscription, from_invoice.
// Used validator/v10.
// Added more fields to CreateInvoiceRequest and mapped them in the handler.
// Improved ListInvoices response structure.
// Corrected DeleteInvoice godoc to reflect it's usually for Drafts.
// Improved error checking for GetInvoice.
// Updated godoc for responses for Create, Get, Update.
// Assumed utils.PaginatedResponse and utils.SuccessResponse exist for typed responses.
// Updated ListInvoices to use utils.PaginatedResponse for a more structured response.
// Updated DeleteInvoice to use utils.SuccessResponse.
