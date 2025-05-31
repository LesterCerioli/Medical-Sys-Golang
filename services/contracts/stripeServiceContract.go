package contracts

// StripeServiceContract defines the interface for interacting with the Stripe service.
type StripeServiceContract interface {
	// CreateCharge sends a request to create a charge.
	// Parameters: amount, currency, source (payment method ID/token), description.
	CreateCharge(amount int64, currency, source, description string) (map[string]interface{}, error)

	// RetrieveCharge fetches an existing charge by its ID.
	RetrieveCharge(chargeID string) (map[string]interface{}, error)

	// UpdateCharge updates an existing charge by its ID with the provided data.
	// updateData map can contain fields like 'description', 'metadata', etc.
	UpdateCharge(chargeID string, updateData map[string]string) (map[string]interface{}, error)

	// ListAllCharges lists all charges, with optional pagination parameters (e.g., limit, starting_after).
	ListAllCharges(params map[string]string) (map[string]interface{}, error)

	// CaptureCharge captures an existing, uncaptured charge by its ID.
	// params map can optionally include 'amount' and 'application_fee_amount'.
	CaptureCharge(chargeID string, params map[string]interface{}) (map[string]interface{}, error)

	// SearchCharges searches for charges matching a given query, with optional pagination.
	// query is a Stripe search query string.
	// paginationParams map can include 'limit', 'page'.
	SearchCharges(query string, paginationParams map[string]string) (map[string]interface{}, error)

	// RefundCharge executes a partial or total refund for a charge.
	// Note: This method was present in the original contract but not implemented in the current StripeService.
	// It's kept here for completeness regarding the original contract, but the controller won't use it yet.
	RefundCharge(chargeID string, amount int64) (map[string]interface{}, error)
}
