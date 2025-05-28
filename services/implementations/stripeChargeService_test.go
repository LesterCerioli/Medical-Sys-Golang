package implementations

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
	// "github.com/stripe/stripe-go/v7x" // Actual import would be here
	// For mocking, we'll define simplified versions of Stripe objects
)

// --- Simplified/Mocked Stripe Objects and Params (as we don't import actual Stripe SDK) ---

// SimulatedStripeCharge represents a greatly simplified Stripe Charge object for testing.
type SimulatedStripeCharge struct {
	ID                 string            `json:"id"`
	Amount             int64             `json:"amount"`
	Currency           string            `json:"currency"`
	Status             string            `json:"status"` // e.g., "succeeded", "pending", "failed"
	PaymentIntentID    string            `json:"payment_intent"`
	Description        string            `json:"description"`
	Captured           bool              `json:"captured"`
	Refunded           bool              `json:"refunded"`
	AmountRefunded     int64             `json:"amount_refunded"`
	FailureCode        string            `json:"failure_code,omitempty"`
	FailureMessage     string            `json:"failure_message,omitempty"`
	LatestError        *SimulatedStripeError `json:"latest_error,omitempty"`
	Metadata           map[string]string `json:"metadata"`
	CreatedAt          time.Time
}

// SimulatedStripePaymentIntent represents a simplified Stripe PaymentIntent.
type SimulatedStripePaymentIntent struct {
	ID                 string            `json:"id"`
	Amount             int64             `json:"amount"`
	Currency           string            `json:"currency"`
	Status             string            `json:"status"` // e.g., "requires_payment_method", "requires_confirmation", "succeeded", "canceled"
	ClientSecret       string            `json:"client_secret"`
	LatestChargeID     string            `json:"latest_charge,omitempty"`
	Metadata           map[string]string `json:"metadata"`
	CancellationReason string            `json:"cancellation_reason,omitempty"`
}

// SimulatedStripeError represents a simplified Stripe API error.
type SimulatedStripeError struct {
	ChargeID string `json:"charge,omitempty"`
	Code     string `json:"code,omitempty"` // e.g., "card_declined", "expired_card"
	DeclineCode string `json:"decline_code,omitempty"`
	Message  string `json:"message,omitempty"`
	Param    string `json:"param,omitempty"`
	Type     string `json:"type,omitempty"` // e.g., "card_error", "api_error"
}

func (e *SimulatedStripeError) Error() string {
	return fmt.Sprintf("Stripe Error (%s): %s - %s", e.Type, e.Code, e.Message)
}

// SimulatedStripeWebhookEvent represents a simplified Stripe Webhook event.
type SimulatedStripeWebhookEvent struct {
	ID            string          `json:"id"`
	Type          string          `json:"type"` // e.g., "charge.succeeded", "payment_intent.succeeded"
	Data          json.RawMessage `json:"data"` // Raw JSON data for the object
	Request       *StripeWebhookRequest `json:"request,omitempty"` // For ID and idempotency key
}
type StripeWebhookRequest struct {
	ID             string `json:"id"`
	IdempotencyKey string `json:"idempotency_key"`
}


// StripeChargeParams represents parameters for creating a charge or payment intent.
type StripeChargeParams struct {
	Amount        int64             // Amount in cents
	Currency      string            // e.g., "usd", "eur"
	PaymentMethodID string          // e.g., "pm_card_visa"
	CustomerID    string            // Optional Stripe Customer ID
	Description   string
	CaptureMethod string            // "automatic" or "manual"
	Confirm       bool              // For PaymentIntents, whether to confirm immediately
	Metadata      map[string]string
	ReturnURL     string            // For PaymentIntents with redirection
}

// StripeRefundParams represents parameters for refunding a charge.
type StripeRefundParams struct {
	ChargeID        string
	PaymentIntentID string // Either ChargeID or PaymentIntentID might be used
	Amount          int64  // Amount in cents; if 0, full refund
	Reason          string // e.g., "requested_by_customer"
	Metadata        map[string]string
}

// MockStripeChargeService simulates interactions with the Stripe API.
type MockStripeChargeService struct {
	// Store simulated Stripe objects
	Charges         map[string]*SimulatedStripeCharge
	PaymentIntents  map[string]*SimulatedStripePaymentIntent
	// Control flags for testing
	ShouldError        bool                  // Generic error flag
	SimulatedAPIError  *SimulatedStripeError // Specific Stripe error to return
	NextChargeID       int
	NextPIID           int
	NextEventID        int
	WebhookSecrets     []string // To simulate signature verification
}

// StripeServiceError is a custom error type for the service layer.
type StripeServiceError struct {
	Message       string
	OriginalError error // Can be a *SimulatedStripeError or other error
	StatusCode    int   // HTTP-like status code (e.g., 400, 402, 500)
}

func (e *StripeServiceError) Error() string {
	if e.OriginalError != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.OriginalError)
	}
	return e.Message
}
func (e *StripeServiceError) Unwrap() error { return e.OriginalError }


// --- Mock Service Methods ---

func NewMockStripeChargeService(webhookSecrets ...string) *MockStripeChargeService {
	return &MockStripeChargeService{
		Charges:        make(map[string]*SimulatedStripeCharge),
		PaymentIntents: make(map[string]*SimulatedStripePaymentIntent),
		NextChargeID:   1,
		NextPIID:       1,
		NextEventID:    1,
		WebhookSecrets: webhookSecrets,
	}
}

func (m *MockStripeChargeService) generateChargeID() string {
	id := fmt.Sprintf("ch_%d", m.NextChargeID)
	m.NextChargeID++
	return id
}
func (m *MockStripeChargeService) generatePIID() string {
	id := fmt.Sprintf("pi_%d", m.NextPIID)
	m.NextPIID++
	return id
}
func (m *MockStripeChargeService) generateEventID() string {
	id := fmt.Sprintf("evt_%d", m.NextEventID)
	m.NextEventID++
	return id
}


// CreateCharge (simulates creating a PaymentIntent primarily)
func (m *MockStripeChargeService) CreateCharge(params StripeChargeParams) (*SimulatedStripePaymentIntent, error) {
	if m.ShouldError {
		return nil, &StripeServiceError{Message: "Generic service error", StatusCode: 500}
	}
	if m.SimulatedAPIError != nil {
		return nil, &StripeServiceError{Message: "Stripe API error", OriginalError: m.SimulatedAPIError, StatusCode: 402} // 402 Payment Required for card errors
	}
	if params.Amount <= 0 {
		return nil, &StripeServiceError{Message: "Amount must be positive", StatusCode: 400}
	}
	if params.PaymentMethodID == "pm_card_error" { // Simulate a specific card error
		return nil, &StripeServiceError{
			Message: "Stripe API error: Your card was declined.",
			OriginalError: &SimulatedStripeError{Code: "card_declined", Type: "card_error", Message: "Your card was declined."},
			StatusCode: 402,
		}
	}


	piID := m.generatePIID()
	status := "requires_confirmation"
	if params.Confirm && params.CaptureMethod == "automatic" { // Highly simplified logic
		status = "succeeded" // Assume instant success for test purposes
	} else if params.Confirm {
        status = "requires_capture" // if capture is manual
    }


	pi := &SimulatedStripePaymentIntent{
		ID:           piID,
		Amount:       params.Amount,
		Currency:     params.Currency,
		Status:       status,
		ClientSecret: fmt.Sprintf("pi_%s_secret_%s", piID, time.Now().Format("059999")),
		Metadata:     params.Metadata,
	}

	if status == "succeeded" { // If PI succeeded, create a corresponding charge object
		chID := m.generateChargeID()
		pi.LatestChargeID = chID
		charge := &SimulatedStripeCharge{
			ID:              chID,
			Amount:          params.Amount,
			Currency:        params.Currency,
			Status:          "succeeded",
			PaymentIntentID: piID,
			Description:     params.Description,
			Captured:        params.CaptureMethod == "automatic",
			Metadata:        params.Metadata,
			CreatedAt:       time.Now(),
		}
		m.Charges[chID] = charge
	}
	m.PaymentIntents[piID] = pi
	return pi, nil
}

// ProcessPaymentIntent (simulates confirming or capturing a PaymentIntent)
func (m *MockStripeChargeService) ProcessPaymentIntent(piID string, capture bool) (*SimulatedStripePaymentIntent, error) {
	if m.ShouldError { return nil, &StripeServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.SimulatedAPIError != nil { return nil, &StripeServiceError{Message: "Stripe API error", OriginalError: m.SimulatedAPIError, StatusCode: 500} }

	pi, exists := m.PaymentIntents[piID]
	if !exists {
		return nil, &StripeServiceError{Message: "PaymentIntent not found", StatusCode: 404}
	}

	if pi.Status == "succeeded" || pi.Status == "canceled" {
		return nil, &StripeServiceError{Message: fmt.Sprintf("PaymentIntent already in status %s", pi.Status), StatusCode: 400}
	}
    if pi.Status == "requires_payment_method" { // Cannot process if no payment method
        return nil, &StripeServiceError{
			Message: "PaymentIntent requires a payment method",
			OriginalError: &SimulatedStripeError{Code: "payment_intent_requires_payment_method", Type: "invalid_request_error"},
			StatusCode: 400,
		}
    }

	// Simplified: Assume processing leads to success or requires capture
	if capture {
		pi.Status = "succeeded"
		// Create or update associated charge
		chID := pi.LatestChargeID
		if chID == "" { chID = m.generateChargeID(); pi.LatestChargeID = chID }
		charge, chExists := m.Charges[chID]
		if !chExists {
			charge = &SimulatedStripeCharge{ID: chID, PaymentIntentID: piID, Amount: pi.Amount, Currency: pi.Currency, Metadata: pi.Metadata}
		}
		charge.Status = "succeeded"
		charge.Captured = true
		charge.CreatedAt = time.Now()
		m.Charges[chID] = charge

	} else if pi.Status == "requires_confirmation" { // If just confirming but not capturing yet
        pi.Status = "requires_capture"
    } else {
        // Default to succeeded if no other specific logic
        pi.Status = "succeeded"
    }
	
	m.PaymentIntents[piID] = pi
	return pi, nil
}

// RefundCharge
func (m *MockStripeChargeService) RefundCharge(params StripeRefundParams) (*SimulatedStripeCharge, error) {
	if m.ShouldError { return nil, &StripeServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.SimulatedAPIError != nil { return nil, &StripeServiceError{Message: "Stripe API error", OriginalError: m.SimulatedAPIError, StatusCode: 500} }

	var charge *SimulatedStripeCharge
	var found bool

	if params.ChargeID != "" {
		charge, found = m.Charges[params.ChargeID]
	} else if params.PaymentIntentID != "" {
		// Find charge by PI ID
		for _, ch := range m.Charges {
			if ch.PaymentIntentID == params.PaymentIntentID {
				charge = ch
				found = true
				break
			}
		}
	} else {
		return nil, &StripeServiceError{Message: "ChargeID or PaymentIntentID required for refund", StatusCode: 400}
	}

	if !found || charge == nil {
		return nil, &StripeServiceError{Message: "Charge not found for refund", StatusCode: 404}
	}
	if charge.Status != "succeeded" {
		return nil, &StripeServiceError{Message: "Charge not in 'succeeded' state, cannot refund", StatusCode: 400}
	}
	if charge.Refunded { // Already fully refunded
		return nil, &StripeServiceError{Message: "Charge already fully refunded", StatusCode: 400}
	}
	
	refundAmount := params.Amount
	if refundAmount == 0 { // Full refund
		refundAmount = charge.Amount - charge.AmountRefunded
	}
	if refundAmount > (charge.Amount - charge.AmountRefunded) {
		return nil, &StripeServiceError{Message: "Refund amount exceeds available balance", StatusCode: 400}
	}
	if charge.Metadata["not_refundable"] == "true" { // Custom metadata check
		return nil, &StripeServiceError{Message: "Charge is marked as not refundable", StatusCode: 400}
	}


	charge.AmountRefunded += refundAmount
	if charge.AmountRefunded >= charge.Amount {
		charge.Refunded = true
		charge.Status = "refunded" // Or "partially_refunded" logic could be added
	} else {
        charge.Status = "partially_refunded" // Assuming we add this status
    }
	// In a real Stripe integration, a Refund object would be created.
	m.Charges[charge.ID] = charge
	return charge, nil
}

// GetChargeDetails
func (m *MockStripeChargeService) GetChargeDetails(chargeID string) (*SimulatedStripeCharge, error) {
	if m.ShouldError { 
        return nil, &StripeServiceError{Message: "Generic service error", StatusCode: 500} 
    }
	if m.SimulatedAPIError != nil {
        // Check if the simulated error is a "not found" type, typically an invalid_request_error for "No such charge"
		if m.SimulatedAPIError.Type == "invalid_request_error" && strings.Contains(m.SimulatedAPIError.Message, "No such charge") {
			return nil, &StripeServiceError{Message: "Stripe API error: No such charge", OriginalError: m.SimulatedAPIError, StatusCode: 404}
		}
        // For other simulated API errors, return a generic error (or more specific based on error type if needed)
		return nil, &StripeServiceError{Message: "Stripe API error", OriginalError: m.SimulatedAPIError, StatusCode: 500} 
	}

	charge, exists := m.Charges[chargeID]
	if !exists {
		return nil, &StripeServiceError{Message: "Charge not found", StatusCode: 404}
	}
	return charge, nil
}

// HandleWebhookEvent (Simplified: just parses and checks type)
func (m *MockStripeChargeService) HandleWebhookEvent(payload []byte, signatureHeader string) (*SimulatedStripeWebhookEvent, error) {
	if m.ShouldError { return nil, &StripeServiceError{Message: "Generic service error processing webhook", StatusCode: 500} }
	// Simulate signature verification (very basic)
	isValidSignature := false
	for _, secret := range m.WebhookSecrets {
		// In real Stripe, this involves crypto. Here, just check if header matches a known "secret_signature"
		if signatureHeader == "valid_signature_for_"+secret {
			isValidSignature = true
			break
		}
	}
	if !isValidSignature && len(m.WebhookSecrets) > 0 { // Only fail if secrets are configured
		return nil, &StripeServiceError{Message: "Webhook signature verification failed", StatusCode: 400}
	}


	var event SimulatedStripeWebhookEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, &StripeServiceError{Message: "Failed to parse webhook payload", OriginalError: err, StatusCode: 400}
	}
    event.ID = m.generateEventID() // Assign an ID after parsing

	// Business logic based on event.Type would go here.
	// For testing, we'll mostly focus on the service's reaction to the event type and data.
	switch event.Type {
	case "charge.succeeded":
		var chargeData SimulatedStripeCharge
		if err := json.Unmarshal(event.Data, &chargeData); err == nil {
			// Update internal mock store if necessary
			m.Charges[chargeData.ID] = &chargeData
		} else {
            return &event, &StripeServiceError{Message: "Failed to parse charge.succeeded data", OriginalError: err, StatusCode: 400}
        }
	case "charge.failed":
		var chargeData SimulatedStripeCharge
		if err := json.Unmarshal(event.Data, &chargeData); err == nil {
			m.Charges[chargeData.ID] = &chargeData // Store/update the failed charge
		} else {
             return &event, &StripeServiceError{Message: "Failed to parse charge.failed data", OriginalError: err, StatusCode: 400}
        }
	case "payment_intent.succeeded":
		var piData SimulatedStripePaymentIntent
		if err := json.Unmarshal(event.Data, &piData); err == nil {
			m.PaymentIntents[piData.ID] = &piData
		} else {
             return &event, &StripeServiceError{Message: "Failed to parse payment_intent.succeeded data", OriginalError: err, StatusCode: 400}
        }
	// Add more event types as needed
	default:
		// Log unhandled event type, but don't necessarily error for the test unless it's an "unknown" type error test
	}

	return &event, nil
}


// --- Positive Test Scenarios ---

func TestStripeCreateCharge_Success(t *testing.T) {
	service := NewMockStripeChargeService()
	params := StripeChargeParams{
		Amount:        1000, // $10.00
		Currency:      "usd",
		PaymentMethodID: "pm_card_visa",
		Description:   "Test charge success",
		CaptureMethod: "automatic",
		Confirm:       true,
		Metadata:      map[string]string{"order_id": "ord_123"},
	}

	pi, err := service.CreateCharge(params)
	if err != nil {
		t.Fatalf("Expected no error creating charge, got %v", err)
	}
	if pi == nil {
		t.Fatal("Expected payment intent, got nil")
	}
	if pi.Status != "succeeded" { // Due to Confirm=true and CaptureMethod=automatic
		t.Errorf("Expected PI status 'succeeded', got '%s'", pi.Status)
	}
	if pi.Amount != params.Amount {
		t.Errorf("Expected PI amount %d, got %d", params.Amount, pi.Amount)
	}
	if pi.LatestChargeID == "" {
		t.Error("Expected LatestChargeID to be populated for succeeded PI")
	}
	charge, chExists := service.Charges[pi.LatestChargeID]
	if !chExists {
		t.Fatalf("Associated charge %s not found in mock store", pi.LatestChargeID)
	}
	if charge.Status != "succeeded" {
		t.Errorf("Expected associated charge status 'succeeded', got '%s'", charge.Status)
	}
	if charge.Metadata["order_id"] != "ord_123" {
		t.Errorf("Expected charge metadata order_id 'ord_123', got '%s'", charge.Metadata["order_id"])
	}
}

func TestProcessPaymentIntent_Success(t *testing.T) {
	service := NewMockStripeChargeService()
	// First, create a PI that requires confirmation/capture
	initialParams := StripeChargeParams{Amount: 2000, Currency: "usd", PaymentMethodID: "pm_card_mastercard", CaptureMethod: "manual", Confirm: true}
	createdPI, _ := service.CreateCharge(initialParams)
	if createdPI.Status != "requires_capture" { // Should be requires_capture due to manual capture
		t.Fatalf("Initial PI status should be 'requires_capture', got '%s'", createdPI.Status)
	}


	processedPI, err := service.ProcessPaymentIntent(createdPI.ID, true) // true for capture
	if err != nil {
		t.Fatalf("Expected no error processing payment intent, got %v", err)
	}
	if processedPI == nil {
		t.Fatal("Expected processed payment intent, got nil")
	}
	if processedPI.Status != "succeeded" {
		t.Errorf("Expected PI status 'succeeded' after processing, got '%s'", processedPI.Status)
	}
	if processedPI.LatestChargeID == "" {
		t.Error("Expected LatestChargeID to be populated after PI succeeded")
	}
	charge, chExists := service.Charges[processedPI.LatestChargeID]
	if !chExists || !charge.Captured {
		t.Errorf("Associated charge not found or not marked as captured. Charge: %+v", charge)
	}
}

func TestRefundCharge_Success_Full(t *testing.T) {
	service := NewMockStripeChargeService()
	// Create a succeeded charge
	chargeParams := StripeChargeParams{Amount: 1500, Currency: "eur", PaymentMethodID: "pm_card_amex", CaptureMethod: "automatic", Confirm: true}
	pi, _ := service.CreateCharge(chargeParams)
	originalCharge := service.Charges[pi.LatestChargeID]

	refundParams := StripeRefundParams{ChargeID: originalCharge.ID, Amount: 0} // 0 for full refund
	refundedCharge, err := service.RefundCharge(refundParams)

	if err != nil {
		t.Fatalf("Expected no error refunding charge, got %v", err)
	}
	if refundedCharge == nil {
		t.Fatal("Expected refunded charge object, got nil")
	}
	if !refundedCharge.Refunded {
		t.Error("Expected charge to be marked as Refunded=true")
	}
	if refundedCharge.AmountRefunded != originalCharge.Amount {
		t.Errorf("Expected AmountRefunded %d, got %d", originalCharge.Amount, refundedCharge.AmountRefunded)
	}
    if refundedCharge.Status != "refunded" {
        t.Errorf("Expected charge status 'refunded', got '%s'", refundedCharge.Status)
    }
}

func TestGetChargeDetails_Success(t *testing.T) {
	service := NewMockStripeChargeService()
	params := StripeChargeParams{Amount: 500, Currency: "gbp", PaymentMethodID: "pm_card_discover", Confirm: true, CaptureMethod: "automatic"}
	pi, _ := service.CreateCharge(params)
	createdChargeID := pi.LatestChargeID

	details, err := service.GetChargeDetails(createdChargeID)
	if err != nil {
		t.Fatalf("Expected no error getting charge details, got %v", err)
	}
	if details == nil {
		t.Fatal("Expected charge details, got nil")
	}
	if details.ID != createdChargeID {
		t.Errorf("Expected charge ID %s, got %s", createdChargeID, details.ID)
	}
	if details.Amount != params.Amount {
		t.Errorf("Expected amount %d, got %d", params.Amount, details.Amount)
	}
}

func TestHandleWebhookEvent_ChargeSucceeded(t *testing.T) {
	secret := "whsec_testsecret123"
	service := NewMockStripeChargeService(secret)
	chargeID := "ch_webhook_succeeded"
	piID := "pi_webhook_succeeded"

	chargeData := SimulatedStripeCharge{
		ID: chargeID, Amount: 3000, Currency: "usd", Status: "succeeded", PaymentIntentID: piID, Captured: true,
	}
	chargeJSON, _ := json.Marshal(chargeData)
	eventData := map[string]json.RawMessage{"object": chargeJSON} // Simplified, Stripe's "data":{"object":...}
	eventDataJSON, _ := json.Marshal(eventData["object"]) // just the object for `event.Data`

	payload := []byte(fmt.Sprintf(`{
		"id": "evt_temp_webhook", 
		"type": "charge.succeeded", 
		"data": %s
	}`, string(eventDataJSON)))
	signature := "valid_signature_for_" + secret

	event, err := service.HandleWebhookEvent(payload, signature)
	if err != nil {
		t.Fatalf("Expected no error handling webhook, got %v", err)
	}
	if event == nil {
		t.Fatal("Expected webhook event object, got nil")
	}
	if event.Type != "charge.succeeded" {
		t.Errorf("Expected event type 'charge.succeeded', got '%s'", event.Type)
	}
	// Check if the service's internal state was updated (optional, based on mock's design)
	if _, exists := service.Charges[chargeID]; !exists {
		t.Errorf("Charge %s from webhook not found in service's mock store", chargeID)
	}
    if service.Charges[chargeID].Status != "succeeded" {
        t.Errorf("Charge %s status in store is not 'succeeded', got '%s'", chargeID, service.Charges[chargeID].Status)
    }
}


// --- Negative Test Scenarios ---

func TestCreateCharge_StripeAPICardError(t *testing.T) {
	service := NewMockStripeChargeService()
	// Simulate a card declined error from Stripe
	service.SimulatedAPIError = &SimulatedStripeError{
		Code:    "card_declined",
		Message: "Your card was declined.",
		Type:    "card_error",
		DeclineCode: "generic_decline",
	}
	params := StripeChargeParams{Amount: 1000, Currency: "usd", PaymentMethodID: "pm_card_visa_declined"}

	_, err := service.CreateCharge(params)
	if err == nil {
		t.Fatal("Expected error due to Stripe API card error, got nil")
	}
	stripeErr, ok := err.(*StripeServiceError)
	if !ok {
		t.Fatalf("Expected StripeServiceError, got %T", err)
	}
	if stripeErr.StatusCode != 402 { // Payment Required
		t.Errorf("Expected status code 402, got %d", stripeErr.StatusCode)
	}
	originalStripeErr, ok := stripeErr.OriginalError.(*SimulatedStripeError)
	if !ok {
		t.Fatalf("Expected OriginalError to be *SimulatedStripeError, got %T", stripeErr.OriginalError)
	}
	if originalStripeErr.Code != "card_declined" {
		t.Errorf("Expected Stripe error code 'card_declined', got '%s'", originalStripeErr.Code)
	}
}

func TestProcessPaymentIntent_AlreadyProcessed(t *testing.T) {
	service := NewMockStripeChargeService()
	// Create an already succeeded PI
	initialParams := StripeChargeParams{Amount: 2500, Currency: "eur", PaymentMethodID: "pm_card_visa", Confirm: true, CaptureMethod: "automatic"}
	createdPI, _ := service.CreateCharge(initialParams) // This will be 'succeeded'

	_, err := service.ProcessPaymentIntent(createdPI.ID, true) // Attempt to process again
	if err == nil {
		t.Fatal("Expected error processing an already succeeded payment intent, got nil")
	}
	stripeErr, ok := err.(*StripeServiceError)
	if !ok || stripeErr.StatusCode != 400 {
		t.Fatalf("Expected StripeServiceError with status 400, got %v", err)
	}
	if !strings.Contains(stripeErr.Message, "already in status succeeded") {
		t.Errorf("Expected error message about PI already succeeded, got '%s'", stripeErr.Message)
	}
}

func TestRefundCharge_NotRefundableOrExceedsAmount(t *testing.T) {
	service := NewMockStripeChargeService()
	// Scenario 1: Charge marked as not refundable via metadata
	paramsNonRefundable := StripeChargeParams{Amount: 500, Currency: "usd", Confirm: true, CaptureMethod:"automatic", Metadata: map[string]string{"not_refundable": "true"}}
	piNonRefundable, _ := service.CreateCharge(paramsNonRefundable)
	chargeNonRefundable := service.Charges[piNonRefundable.LatestChargeID]

	_, err := service.RefundCharge(StripeRefundParams{ChargeID: chargeNonRefundable.ID, Amount: 500})
	if err == nil {
		t.Fatal("Expected error refunding non-refundable charge, got nil")
	}
	if !strings.Contains(err.Error(), "not refundable") {
		t.Errorf("Expected 'not refundable' error, got: %v", err)
	}

	// Scenario 2: Refund amount exceeds available
	paramsRefundable := StripeChargeParams{Amount: 1000, Currency: "usd", Confirm: true, CaptureMethod:"automatic"}
	piRefundable, _ := service.CreateCharge(paramsRefundable)
	chargeRefundable := service.Charges[piRefundable.LatestChargeID]

	_, err = service.RefundCharge(StripeRefundParams{ChargeID: chargeRefundable.ID, Amount: 1001}) // Try to refund 1 cent more
	if err == nil {
		t.Fatal("Expected error refunding amount exceeding available, got nil")
	}
	if !strings.Contains(err.Error(), "exceeds available balance") {
		t.Errorf("Expected 'exceeds available balance' error, got: %v", err)
	}
}

func TestHandleWebhookEvent_ChargeFailedOrSignatureError(t *testing.T) {
	secret := "whsec_testsecret_fail"
	service := NewMockStripeChargeService(secret) // Service configured with a secret

	// Scenario 1: charge.failed event
	chargeIDFailed := "ch_webhook_failed"
	failedChargeData := SimulatedStripeCharge{
		ID: chargeIDFailed, Amount: 1200, Currency: "cad", Status: "failed",
		FailureCode: "card_declined", FailureMessage: "Card was declined by issuer.",
	}
	failedChargeJSON, _ := json.Marshal(failedChargeData)
	failedEventData := map[string]json.RawMessage{"object": failedChargeJSON}
	failedEventDataJSON, _ := json.Marshal(failedEventData["object"])
	failedPayload := []byte(fmt.Sprintf(`{"type": "charge.failed", "data": %s}`, string(failedEventDataJSON)))
	
	_, err := service.HandleWebhookEvent(failedPayload, "valid_signature_for_"+secret) // Valid signature
	if err != nil { // The HandleWebhookEvent itself might not error, but the internal state should reflect failure
		t.Fatalf("Error handling charge.failed webhook: %v", err)
	}
	if storedCharge, exists := service.Charges[chargeIDFailed]; !exists || storedCharge.Status != "failed" {
		t.Errorf("Charge from charge.failed webhook not stored correctly or status not 'failed'. Stored: %+v", storedCharge)
	}

	// Scenario 2: Invalid signature
	payloadGood := []byte(`{"type": "payment_intent.succeeded", "data": {"object": {"id":"pi_good_payload"}}}`)
	_, err = service.HandleWebhookEvent(payloadGood, "invalid_signature_for_"+secret)
	if err == nil {
		t.Fatal("Expected error due to invalid webhook signature, got nil")
	}
	stripeErr, ok := err.(*StripeServiceError)
	if !ok || stripeErr.StatusCode != 400 || !strings.Contains(stripeErr.Message, "signature verification failed") {
		t.Fatalf("Expected StripeServiceError (400) for signature failure, got %v", err)
	}
}

func TestGetChargeDetails_StripeAPINotFoundError(t *testing.T) {
	service := NewMockStripeChargeService()
	// Simulate a "No such charge" error from Stripe
	service.SimulatedAPIError = &SimulatedStripeError{
		Type:    "invalid_request_error",
		Message: "No such charge: 'ch_nonexistent'",
		Param:   "id",
	}

	_, err := service.GetChargeDetails("ch_nonexistent")
	if err == nil {
		t.Fatal("Expected error getting non-existent charge, got nil")
	}
	stripeErr, ok := err.(*StripeServiceError)
	if !ok {
		t.Fatalf("Expected StripeServiceError, got %T", err)
	}
	if stripeErr.StatusCode != 404 { // Should be mapped to 404 by service
		t.Errorf("Expected status code 404 for 'No such charge', got %d. Error: %s", stripeErr.StatusCode, stripeErr.Message)
	}
    originalStripeErr, ok := stripeErr.OriginalError.(*SimulatedStripeError)
	if !ok || !strings.Contains(originalStripeErr.Message, "No such charge") {
		t.Errorf("Expected original Stripe error message about 'No such charge', got: %v", originalStripeErr)
	}
}
