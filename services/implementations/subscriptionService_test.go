package implementations

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
	// Assume this service might interact with something like Stripe,
	// so we'll mock objects similar to what a Stripe client might return.
	// No actual "stripe-go" import for the mock.
)

// --- Mocked/Simulated External Platform Objects ---

type SimulatedPlan struct {
	ID       string `json:"id"` // e.g., "plan_basic_monthly"
	Nickname string `json:"nickname"`
	Amount   int64  `json:"amount"`   // In cents
	Currency string `json:"currency"` // "usd", "eur"
	Interval string `json:"interval"` // "month", "year"
}

type SimulatedSubscriptionItem struct {
	ID    string        `json:"id"`
	Plan  SimulatedPlan `json:"plan"`
	Quantity int64         `json:"quantity"`
}

type SimulatedSubscription struct {
	ID                   string                    `json:"id"` // e.g., "sub_123"
	CustomerID           string                    `json:"customer_id"`
	Status               string                    `json:"status"` // "active", "past_due", "canceled", "unpaid"
	Items                []SimulatedSubscriptionItem `json:"items"`
	CurrentPeriodStart   time.Time                 `json:"current_period_start"`
	CurrentPeriodEnd     time.Time                 `json:"current_period_end"`
	CancelAtPeriodEnd    bool                      `json:"cancel_at_period_end"`
	CanceledAt           *time.Time                `json:"canceled_at,omitempty"`
	EndedAt              *time.Time                `json:"ended_at,omitempty"`
	DefaultPaymentMethodID string                  `json:"default_payment_method_id,omitempty"`
	LatestInvoiceID      string                    `json:"latest_invoice_id,omitempty"`
	Metadata             map[string]string         `json:"metadata"`
}

type SimulatedCustomer struct { // Simplified representation of a customer on the platform
	ID          string `json:"id"` // e.g., "cus_123"
	Email       string `json:"email"`
	Description string `json:"description"` // Often the UserID from our system
	DefaultPaymentMethodID string `json:"default_payment_method_id,omitempty"`
}

type SimulatedPaymentError struct { // Represents an error from the payment/subscription platform
	Code    string `json:"code,omitempty"`    // e.g., "payment_method_declined"
	Message string `json:"message,omitempty"`
	Type    string `json:"type,omitempty"`    // e.g., "card_error"
}

func (e *SimulatedPaymentError) Error() string {
	return fmt.Sprintf("External Platform Error (%s): %s - %s", e.Type, e.Code, e.Message)
}

// SubscriptionParams represents parameters for creating or updating a subscription.
type SubscriptionParams struct {
	UserID            string            // Our system's User ID
	PlanID            string            // External platform's Plan ID
	PaymentMethodID   string            // External platform's PaymentMethod ID
	Quantity          int64
	TrialPeriodDays   int
	Metadata          map[string]string
	PromotionCodeID   string // Optional promo code
}

// MockSubscriptionService simulates interactions with an external subscription platform.
type MockSubscriptionService struct {
	Subscriptions      map[string]*SimulatedSubscription
	Customers          map[string]*SimulatedCustomer // UserID -> Customer
	Plans              map[string]*SimulatedPlan     // PlanID -> Plan
	PaymentMethods     map[string]bool             // PaymentMethodID -> true (exists)

	ShouldError         bool                   // Generic error flag
	SimulatedPlatformError *SimulatedPaymentError // Specific platform error to return
	NextSubID           int
	NextCustID          int
	WebhookSecrets      []string
}

// SubscriptionServiceError is a custom error type for the service layer.
type SubscriptionServiceError struct {
	Message       string
	OriginalError error
	StatusCode    int // HTTP-like status code
}

func (e *SubscriptionServiceError) Error() string {
	if e.OriginalError != nil { return fmt.Sprintf("%s: %v", e.Message, e.OriginalError) }
	return e.Message
}
func (e *SubscriptionServiceError) Unwrap() error { return e.OriginalError }


// --- Mock Service Methods ---

func NewMockSubscriptionService(webhookSecrets ...string) *MockSubscriptionService {
	return &MockSubscriptionService{
		Subscriptions:  make(map[string]*SimulatedSubscription),
		Customers:      make(map[string]*SimulatedCustomer),
		Plans:          make(map[string]*SimulatedPlan),
		PaymentMethods: make(map[string]bool),
		NextSubID:      1,
		NextCustID:     1,
		WebhookSecrets: webhookSecrets,
	}
}

func (m *MockSubscriptionService) generateSubID() string { id := fmt.Sprintf("sub_%d", m.NextSubID); m.NextSubID++; return id }
func (m *MockSubscriptionService) generateCustID() string { id := fmt.Sprintf("cus_%d", m.NextCustID); m.NextCustID++; return id }

// Helper to add mock plans and payment methods for testing
func (m *MockSubscriptionService) AddMockPlan(plan SimulatedPlan) { m.Plans[plan.ID] = &plan }
func (m *MockSubscriptionService) AddMockPaymentMethod(pmID string) { m.PaymentMethods[pmID] = true }
func (m *MockSubscriptionService) AddMockCustomer(userID, email, externalCustomerID, defaultPMID string) {
	 if externalCustomerID == "" { externalCustomerID = m.generateCustID() }
	 m.Customers[userID] = &SimulatedCustomer{ID: externalCustomerID, Email: email, Description: userID, DefaultPaymentMethodID: defaultPMID}
}


func (m *MockSubscriptionService) CreateSubscription(params SubscriptionParams) (*SimulatedSubscription, error) {
	if m.ShouldError { return nil, &SubscriptionServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.SimulatedPlatformError != nil { return nil, &SubscriptionServiceError{Message: "Platform error", OriginalError: m.SimulatedPlatformError, StatusCode: 402} }

	plan, planExists := m.Plans[params.PlanID]
	if !planExists { return nil, &SubscriptionServiceError{Message: fmt.Sprintf("Plan %s not found", params.PlanID), StatusCode: 400} }
	
	customer, custExists := m.Customers[params.UserID]
	if !custExists { // Optionally create customer if not exists, or error
		return nil, &SubscriptionServiceError{Message: fmt.Sprintf("User/Customer %s not found", params.UserID), StatusCode: 404}
	}
	if params.PaymentMethodID != "" && !m.PaymentMethods[params.PaymentMethodID] {
		return nil, &SubscriptionServiceError{Message: fmt.Sprintf("Payment method %s not found", params.PaymentMethodID), StatusCode: 400}
	}
	if params.PaymentMethodID == "pm_card_error_create_sub" { // Specific test case for payment error during creation
		return nil, &SubscriptionServiceError{
			Message: "Failed to attach payment method to subscription",
			OriginalError: &SimulatedPaymentError{Code: "payment_method_unexpected_state", Type: "card_error", Message: "Payment method is in an unexpected state."},
			StatusCode: 402,
		}
	}


	subID := m.generateSubID()
	now := time.Now()
	periodEnd := now.AddDate(0, 1, 0) // Default 1 month for simplicity
	if plan.Interval == "year" { periodEnd = now.AddDate(1,0,0) }
	if params.TrialPeriodDays > 0 { periodEnd = now.AddDate(0,0,params.TrialPeriodDays)}

	subscriptionItem := SimulatedSubscriptionItem{ID: "si_" + subID, Plan: *plan, Quantity: params.Quantity}
	if params.Quantity <= 0 { subscriptionItem.Quantity = 1 }


	sub := &SimulatedSubscription{
		ID:                 subID,
		CustomerID:         customer.ID,
		Status:             "active", // Assume immediate activation or after trial
		Items:              []SimulatedSubscriptionItem{subscriptionItem},
		CurrentPeriodStart: now,
		CurrentPeriodEnd:   periodEnd,
		DefaultPaymentMethodID: params.PaymentMethodID,
		Metadata:           params.Metadata,
	}
	if params.TrialPeriodDays > 0 { sub.Status = "trialing" }

	m.Subscriptions[subID] = sub
	return sub, nil
}

func (m *MockSubscriptionService) CancelSubscription(subID, userID string, cancelAtPeriodEnd bool) (*SimulatedSubscription, error) {
	if m.ShouldError { return nil, &SubscriptionServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.SimulatedPlatformError != nil { return nil, &SubscriptionServiceError{Message: "Platform error", OriginalError: m.SimulatedPlatformError, StatusCode: 500} }

	sub, exists := m.Subscriptions[subID]
	if !exists { return nil, &SubscriptionServiceError{Message: "Subscription not found", StatusCode: 404} }

	// Basic ownership check (optional, based on how UserID is linked to CustomerID/Subscription)
	customer, custExists := m.Customers[userID]
	if !custExists || sub.CustomerID != customer.ID {
		return nil, &SubscriptionServiceError{Message: "User not authorized to cancel this subscription", StatusCode: 403}
	}

	if sub.Status == "canceled" || (sub.CancelAtPeriodEnd && cancelAtPeriodEnd) {
		return nil, &SubscriptionServiceError{Message: "Subscription already set to cancel or is cancelled", StatusCode: 400}
	}

	if cancelAtPeriodEnd {
		sub.CancelAtPeriodEnd = true
	} else {
		now := time.Now()
		sub.Status = "canceled"
		sub.CanceledAt = &now
		sub.EndedAt = &now // Immediate end
	}
	if sub.Metadata == nil {
		sub.Metadata = make(map[string]string)
	}
	sub.Metadata["cancellation_reason"] = "user_request" // Example metadata
	m.Subscriptions[subID] = sub
	return sub, nil
}

func (m *MockSubscriptionService) UpdateSubscription(subID string, params SubscriptionParams) (*SimulatedSubscription, error) {
	if m.ShouldError { return nil, &SubscriptionServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.SimulatedPlatformError != nil { return nil, &SubscriptionServiceError{Message: "Platform error", OriginalError: m.SimulatedPlatformError, StatusCode: 500} }

	sub, exists := m.Subscriptions[subID]
	if !exists || sub.Status == "canceled" {
		return nil, &SubscriptionServiceError{Message: "Subscription not found or canceled", StatusCode: 404}
	}
	
	// Simulate plan change
	if params.PlanID != "" && params.PlanID != sub.Items[0].Plan.ID {
		newPlan, planExists := m.Plans[params.PlanID]
		if !planExists { return nil, &SubscriptionServiceError{Message: fmt.Sprintf("New plan %s not found", params.PlanID), StatusCode: 400} }
		sub.Items[0].Plan = *newPlan
	}
	if params.Quantity > 0 {
		sub.Items[0].Quantity = params.Quantity
	}
	if params.PaymentMethodID != "" {
		if !m.PaymentMethods[params.PaymentMethodID] {
			return nil, &SubscriptionServiceError{Message: fmt.Sprintf("New payment method %s not found", params.PaymentMethodID), StatusCode: 400}
		}
		if params.PaymentMethodID == "pm_card_update_fail" { // Specific test case for payment method update failure
			return nil, &SubscriptionServiceError{Message: "Failed to update payment method on subscription", OriginalError: &SimulatedPaymentError{Code:"invalid_payment_method", Type:"card_error"}, StatusCode: 402}
		}
		sub.DefaultPaymentMethodID = params.PaymentMethodID
	}
	if params.Metadata != nil {
		if sub.Metadata == nil { sub.Metadata = make(map[string]string) }
		for k,v := range params.Metadata { sub.Metadata[k] = v }
	}

	sub.Status = "active" // Assume update makes it active if it was, e.g., past_due
	m.Subscriptions[subID] = sub
	return sub, nil
}

func (m *MockSubscriptionService) GetSubscription(subID, userID string) (*SimulatedSubscription, error) {
	if m.ShouldError { return nil, &SubscriptionServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.SimulatedPlatformError != nil { return nil, &SubscriptionServiceError{Message: "Platform error", OriginalError: m.SimulatedPlatformError, StatusCode: 500} }

	sub, exists := m.Subscriptions[subID]
	if !exists { return nil, &SubscriptionServiceError{Message: "Subscription not found", StatusCode: 404} }

	customer, custExists := m.Customers[userID]
	if !custExists || sub.CustomerID != customer.ID {
		return nil, &SubscriptionServiceError{Message: "User not authorized to view this subscription", StatusCode: 403}
	}
	return sub, nil
}

// HandleWebhookRenewal simulates processing a webhook for renewal.
// Payload would typically be an Invoice object or Subscription object from Stripe.
func (m *MockSubscriptionService) HandleWebhookRenewal(payload []byte, signatureHeader string) (*SimulatedSubscription, error) {
	// Simplified signature check
	isValidSignature := false
	for _, secret := range m.WebhookSecrets { if signatureHeader == "valid_sig_for_"+secret { isValidSignature = true; break } }
	if !isValidSignature && len(m.WebhookSecrets) > 0 { return nil, &SubscriptionServiceError{Message: "Webhook signature failed", StatusCode: 400}}

	// Assume payload is a Subscription object for simplicity in this mock
	var subEventData SimulatedSubscription 
	if err := json.Unmarshal(payload, &subEventData); err != nil {
		return nil, &SubscriptionServiceError{Message: "Failed to parse webhook payload for renewal", OriginalError: err, StatusCode: 400}
	}

	sub, exists := m.Subscriptions[subEventData.ID]
	if !exists { return nil, &SubscriptionServiceError{Message: "Subscription from webhook not found in system", StatusCode: 404} }

	if subEventData.Status == "active" && sub.Status != "canceled" { // Successful renewal
		sub.Status = "active"
		sub.CurrentPeriodStart = subEventData.CurrentPeriodStart // Update period from webhook
		sub.CurrentPeriodEnd = subEventData.CurrentPeriodEnd
		sub.LatestInvoiceID = subEventData.LatestInvoiceID // Assume webhook provides this
		m.Subscriptions[sub.ID] = sub
		return sub, nil
	} else if subEventData.Status == "past_due" || subEventData.Status == "unpaid" { // Failed renewal
		sub.Status = subEventData.Status
		m.Subscriptions[sub.ID] = sub
		// The service might return the sub and a specific error or just the sub with updated status
		return sub, &SubscriptionServiceError{
			Message: fmt.Sprintf("Subscription renewal failed, status: %s", sub.Status),
			OriginalError: &SimulatedPaymentError{Code: "payment_failed", Message: "Card declined or insufficient funds"},
			StatusCode: 200, // Webhook processed, but indicates payment failure
		}
	}
	return sub, nil // Or error if unexpected status
}


// --- Positive Test Scenarios ---

func TestCreateSubscription_Success(t *testing.T) {
	service := NewMockSubscriptionService()
	userID := "user_new_sub"
	planID := "plan_basic"
	pmID := "pm_valid_card"
	service.AddMockPlan(SimulatedPlan{ID: planID, Nickname: "Basic", Amount: 1000, Currency: "usd", Interval: "month"})
	service.AddMockCustomer(userID, "new@example.com", "cus_new_sub_user", pmID)
	service.AddMockPaymentMethod(pmID)

	params := SubscriptionParams{UserID: userID, PlanID: planID, PaymentMethodID: pmID, Quantity: 1}
	sub, err := service.CreateSubscription(params)

	if err != nil { t.Fatalf("Expected no error, got %v", err) }
	if sub == nil { t.Fatal("Expected subscription, got nil") }
	if sub.Status != "active" { t.Errorf("Expected status 'active', got '%s'", sub.Status) }
	if len(sub.Items) != 1 || sub.Items[0].Plan.ID != planID {
		t.Errorf("Subscription items not set correctly. Items: %+v", sub.Items)
	}
}

func TestCancelSubscription_Success_Immediate(t *testing.T) {
	service := NewMockSubscriptionService()
	userID := "user_cancel_sub"
	subID := "sub_to_cancel"
	customerID := "cus_for_cancel"
	service.AddMockCustomer(userID, "cancel@example.com", customerID, "")
	service.Subscriptions[subID] = &SimulatedSubscription{
		ID: subID, CustomerID: customerID, Status: "active", Items: []SimulatedSubscriptionItem{{Plan: SimulatedPlan{ID: "plan_any"}}},
	}

	canceledSub, err := service.CancelSubscription(subID, userID, false) // false for immediate cancel

	if err != nil { t.Fatalf("Expected no error, got %v", err) }
	if canceledSub.Status != "canceled" { t.Errorf("Expected status 'canceled', got '%s'", canceledSub.Status) }
	if canceledSub.CanceledAt == nil || canceledSub.EndedAt == nil {
		t.Error("Expected CanceledAt and EndedAt to be set for immediate cancellation")
	}
}

func TestUpdateSubscription_Success_ChangePlanAndQuantity(t *testing.T) {
	service := NewMockSubscriptionService()
	userID := "user_update_sub"
	subID := "sub_to_update"
	customerID := "cus_for_update"
	oldPlanID := "plan_old"
	newPlanID := "plan_new"
	service.AddMockCustomer(userID, "update@example.com", customerID, "")
	service.AddMockPlan(SimulatedPlan{ID: oldPlanID, Nickname:"Old", Amount:500, Currency:"usd", Interval:"month"})
	service.AddMockPlan(SimulatedPlan{ID: newPlanID, Nickname:"New", Amount:1500, Currency:"usd", Interval:"month"})
	service.Subscriptions[subID] = &SimulatedSubscription{
		ID: subID, CustomerID: customerID, Status: "active",
		Items: []SimulatedSubscriptionItem{{ID:"si_old", Plan: *service.Plans[oldPlanID], Quantity: 1}},
	}

	params := SubscriptionParams{PlanID: newPlanID, Quantity: 2, UserID: userID} // UserID for context if needed by mock
	updatedSub, err := service.UpdateSubscription(subID, params)

	if err != nil { t.Fatalf("Expected no error, got %v", err) }
	if len(updatedSub.Items) != 1 {t.Fatalf("Expected 1 item, got %d", len(updatedSub.Items))}
	if updatedSub.Items[0].Plan.ID != newPlanID { t.Errorf("Expected plan '%s', got '%s'", newPlanID, updatedSub.Items[0].Plan.ID) }
	if updatedSub.Items[0].Quantity != 2 { t.Errorf("Expected quantity 2, got %d", updatedSub.Items[0].Quantity) }
}

func TestGetSubscription_Success(t *testing.T) {
	service := NewMockSubscriptionService()
	userID := "user_get_sub"
	subID := "sub_for_get"
	customerID := "cus_for_get_sub"
	service.AddMockCustomer(userID, "get@example.com", customerID, "")
	service.Subscriptions[subID] = &SimulatedSubscription{
		ID: subID, CustomerID: customerID, Status: "active",
		Items: []SimulatedSubscriptionItem{{Plan: SimulatedPlan{ID: "plan_details"}}},
	}

	sub, err := service.GetSubscription(subID, userID)
	if err != nil { t.Fatalf("Expected no error, got %v", err) }
	if sub == nil { t.Fatal("Expected subscription, got nil") }
	if sub.ID != subID { t.Errorf("Expected sub ID '%s', got '%s'", subID, sub.ID) }
}

func TestHandleWebhookRenewal_Success(t *testing.T) {
	secret := "whsec_renewal_test"
	service := NewMockSubscriptionService(secret)
	subID := "sub_renew_webhook"
	customerID := "cus_renew_webhook"
	userID := "user_renew_webhook" // Not directly used in this webhook logic but good for context
	service.AddMockCustomer(userID, "renew_webhook@example.com", customerID, "")
	
	originalSub := &SimulatedSubscription{
		ID: subID, CustomerID: customerID, Status: "active",
		CurrentPeriodStart: time.Now().AddDate(0, -1, 0), // Started last month
		CurrentPeriodEnd:   time.Now().AddDate(0, 0, -1), // Ended yesterday
		Items: []SimulatedSubscriptionItem{{Plan: SimulatedPlan{ID: "plan_renew"}}},
	}
	service.Subscriptions[subID] = originalSub

	// Simulate webhook payload indicating successful renewal
	newPeriodStart := time.Now()
	newPeriodEnd := newPeriodStart.AddDate(0,1,0)
	webhookPayloadData := SimulatedSubscription{
		ID: subID, Status: "active", CustomerID: customerID,
		CurrentPeriodStart: newPeriodStart, CurrentPeriodEnd: newPeriodEnd, LatestInvoiceID: "in_new_invoice",
	}
	payloadBytes, _ := json.Marshal(webhookPayloadData)

	updatedSub, err := service.HandleWebhookRenewal(payloadBytes, "valid_sig_for_"+secret)
	if err != nil { t.Fatalf("Expected no error from webhook handler, got %v", err) }
	if updatedSub.Status != "active" { t.Errorf("Expected status 'active', got '%s'", updatedSub.Status) }
	if !updatedSub.CurrentPeriodStart.Equal(newPeriodStart) {
		t.Errorf("Expected CurrentPeriodStart to be updated to %v, got %v", newPeriodStart, updatedSub.CurrentPeriodStart)
	}
	if updatedSub.LatestInvoiceID != "in_new_invoice" {
		t.Errorf("Expected LatestInvoiceID to be 'in_new_invoice', got '%s'", updatedSub.LatestInvoiceID)
	}
}


// --- Negative Test Scenarios ---

func TestCreateSubscription_NonExistentUserOrPlan(t *testing.T) {
	service := NewMockSubscriptionService()
	userID := "user_exists_for_sub_neg"
	planID := "plan_exists_for_sub_neg"
	pmID := "pm_valid_for_sub_neg"
	service.AddMockPlan(SimulatedPlan{ID: planID})
	service.AddMockCustomer(userID, "user@example.com", "cus_user_exists", pmID)
	service.AddMockPaymentMethod(pmID)


	// Non-existent user
	_, err := service.CreateSubscription(SubscriptionParams{UserID: "user_ghost", PlanID: planID, PaymentMethodID: pmID})
	if err == nil { t.Fatal("Expected error for non-existent user, got nil") }
	if !strings.Contains(err.Error(), "User/Customer user_ghost not found") { t.Errorf("Unexpected error message for non-existent user: %v", err) }

	// Non-existent plan
	_, err = service.CreateSubscription(SubscriptionParams{UserID: userID, PlanID: "plan_ghost", PaymentMethodID: pmID})
	if err == nil { t.Fatal("Expected error for non-existent plan, got nil") }
	if !strings.Contains(err.Error(), "Plan plan_ghost not found") { t.Errorf("Unexpected error message for non-existent plan: %v", err) }
}

func TestCancelSubscription_AlreadyCanceledOrNotFound(t *testing.T) {
	service := NewMockSubscriptionService()
	userID := "user_cancel_neg"
	subIDActive := "sub_active_for_cancel_neg"
	subIDCanceled := "sub_canceled_for_cancel_neg"
	customerID := "cus_cancel_neg"
	service.AddMockCustomer(userID, "cancel_neg@example.com", customerID, "")
	service.Subscriptions[subIDActive] = &SimulatedSubscription{ID: subIDActive, CustomerID: customerID, Status: "active"}
	canceledTime := time.Now().Add(-time.Hour)
	service.Subscriptions[subIDCanceled] = &SimulatedSubscription{ID: subIDCanceled, CustomerID: customerID, Status: "canceled", CanceledAt: &canceledTime}


	// Subscription not found
	_, err := service.CancelSubscription("sub_ghost_for_cancel_neg", userID, false)
	if err == nil { t.Fatal("Expected error for non-existent subscription, got nil") }
	if !strings.Contains(err.Error(), "Subscription not found") { t.Errorf("Unexpected error message for non-existent sub: %v", err) }

	// Already canceled
	_, err = service.CancelSubscription(subIDCanceled, userID, false)
	if err == nil { t.Fatal("Expected error for already canceled subscription, got nil") }
	if !strings.Contains(err.Error(), "already set to cancel or is cancelled") { t.Errorf("Unexpected error message for already canceled sub: %v", err) }
}

func TestUpdateSubscription_InvalidPlanOrPayment(t *testing.T) {
	service := NewMockSubscriptionService()
	userID := "user_update_neg"
	subID := "sub_update_neg"
	customerID := "cus_update_neg"
	currentPlanID := "plan_current_for_update_neg"
	service.AddMockCustomer(userID, "update_neg@example.com", customerID, "")
	service.AddMockPlan(SimulatedPlan{ID: currentPlanID})
	service.AddMockPaymentMethod("pm_valid_for_update_neg") // A valid PM
	service.Subscriptions[subID] = &SimulatedSubscription{
		ID: subID, CustomerID: customerID, Status: "active",
		Items: []SimulatedSubscriptionItem{{Plan: *service.Plans[currentPlanID]}},
	}

	// Invalid new plan
	_, err := service.UpdateSubscription(subID, SubscriptionParams{PlanID: "plan_invalid_for_update_neg"})
	if err == nil { t.Fatal("Expected error for invalid new plan, got nil") }
	if !strings.Contains(err.Error(), "New plan plan_invalid_for_update_neg not found") { t.Errorf("Unexpected error for invalid plan: %v", err) }

	// Invalid new payment method (not found in mock store)
	_, err = service.UpdateSubscription(subID, SubscriptionParams{PaymentMethodID: "pm_invalid_for_update_neg"})
	if err == nil { t.Fatal("Expected error for invalid new payment method, got nil") }
	if !strings.Contains(err.Error(), "New payment method pm_invalid_for_update_neg not found") { t.Errorf("Unexpected error for invalid PM: %v", err) }
	
	// Simulate a payment method that exists but fails upon update (e.g. card error during verification by Stripe)
	service.AddMockPaymentMethod("pm_card_update_fail")
	_, err = service.UpdateSubscription(subID, SubscriptionParams{PaymentMethodID: "pm_card_update_fail"})
	if err == nil { t.Fatal("Expected error for payment method update failure, got nil") }
	if !strings.Contains(err.Error(), "Failed to update payment method") { t.Errorf("Unexpected error for PM update failure: %v", err) }

}

func TestHandleWebhookRenewal_FailedPayment(t *testing.T) {
	secret := "whsec_payment_fail"
	service := NewMockSubscriptionService(secret)
	subID := "sub_payment_fail_webhook"
	customerID := "cus_payment_fail"
	userID := "user_payment_fail"
	service.AddMockCustomer(userID, "payment_fail@example.com", customerID, "")
	service.Subscriptions[subID] = &SimulatedSubscription{
		ID: subID, CustomerID: customerID, Status: "active",
		CurrentPeriodStart: time.Now().AddDate(0, -1, 0),
		CurrentPeriodEnd:   time.Now().AddDate(0, 0, -1),
	}

	// Simulate webhook payload indicating failed payment / past_due status
	failedPeriodStart := time.Now().AddDate(0,0,-1) // Assumes period start remains the same on failure for this cycle
	failedPeriodEnd := time.Now().AddDate(0,1,-1) // Original end date
	webhookPayloadData := SimulatedSubscription{
		ID: subID, Status: "past_due", CustomerID: customerID,
		CurrentPeriodStart: failedPeriodStart, CurrentPeriodEnd: failedPeriodEnd,
	}
	payloadBytes, _ := json.Marshal(webhookPayloadData)

	updatedSub, err := service.HandleWebhookRenewal(payloadBytes, "valid_sig_for_"+secret)
	
	// The HandleWebhookRenewal might return the updated sub (with 'past_due' status) AND an error indicating failure
	if err == nil {
		t.Fatal("Expected an error indicating payment failure from webhook handler, got nil")
	}
	svcErr, ok := err.(*SubscriptionServiceError)
	if !ok { t.Fatalf("Expected SubscriptionServiceError, got %T", err) }
	if !strings.Contains(svcErr.Message, "Subscription renewal failed") {
		t.Errorf("Expected error message about renewal failure, got: %s", svcErr.Message)
	}
	if updatedSub == nil { t.Fatal("Expected updated subscription object even on payment failure, got nil") }
	if updatedSub.Status != "past_due" {
		t.Errorf("Expected subscription status to be 'past_due', got '%s'", updatedSub.Status)
	}
}

func TestGetSubscription_NotFoundOrUnauthorized(t *testing.T) {
	service := NewMockSubscriptionService()
	userIDValid := "user_get_neg_valid"
	customerIDValid := "cus_get_neg_valid"
	subIDValid := "sub_get_neg_valid"
	service.AddMockCustomer(userIDValid, "get_neg_valid@example.com", customerIDValid, "")
	service.Subscriptions[subIDValid] = &SimulatedSubscription{ID: subIDValid, CustomerID: customerIDValid, Status: "active"}

	userIDUnauthorized := "user_get_neg_unauth"
	service.AddMockCustomer(userIDUnauthorized, "get_neg_unauth@example.com", "cus_get_neg_unauth", "")

	// Not found
	_, err := service.GetSubscription("sub_ghost_get_neg", userIDValid)
	if err == nil { t.Fatal("Expected error for non-existent subscription, got nil") }
	if !strings.Contains(err.Error(), "Subscription not found") { t.Errorf("Unexpected error for non-existent sub: %v", err) }

	// Unauthorized (user trying to access someone else's sub)
	_, err = service.GetSubscription(subIDValid, userIDUnauthorized)
	if err == nil { t.Fatal("Expected error for unauthorized access, got nil") }
	if !strings.Contains(err.Error(), "User not authorized to view this subscription") { t.Errorf("Unexpected error for unauthorized access: %v", err) }
}
