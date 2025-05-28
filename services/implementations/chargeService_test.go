package implementations

import (
	"fmt"
	"testing"
	"time"
	// "errors" // Can be used if needed for simpler errors
)

// --- Mock Data Structures ---

// ChargeStatus represents the status of a charge.
type ChargeStatus string

const (
	StatusPending    ChargeStatus = "pending"
	StatusSucceeded  ChargeStatus = "succeeded"
	StatusFailed     ChargeStatus = "failed"
	StatusRefunded   ChargeStatus = "refunded"
	StatusPartiallyRefunded ChargeStatus = "partially_refunded"
)

// Charge represents a simplified charge model for testing.
type Charge struct {
	ID            string
	UserID        string
	ItemID        string // e.g., ProductID or ServiceID
	Amount        float64
	Currency      string
	Status        ChargeStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
	TransactionID string // ID from payment processor
	IsRefundable  bool
}

// PaymentDetails represents simplified payment information.
type PaymentDetails struct {
	Token        string // e.g., a payment method token from Stripe, Braintree, etc.
	PaymentType  string // "card", "bank_transfer", etc.
	AmountToPay  float64
}

// MockChargeService is a mock implementation of ChargeService.
type MockChargeService struct {
	Charges            map[string]Charge // Stores charges: chargeID -> Charge
	ShouldError        bool              // Generic error flag
	ForceNotFoundError bool              // Flag to simulate "not found" errors
	ForceNotRefundable bool            // Flag to simulate non-refundable charge
	NextID             int               // Simple ID generator
}

// Custom error type for more specific error messages.
type ChargeError struct {
	Message    string
	StatusCode int // e.g., 400 for bad request, 402 for payment required, 404 for not found
}

func (e *ChargeError) Error() string {
	return e.Message
}

// --- Mock Service Methods ---

func NewMockChargeService() *MockChargeService {
	return &MockChargeService{
		Charges: make(map[string]Charge),
		NextID:  1,
	}
}

func (m *MockChargeService) generateID() string {
	id := fmt.Sprintf("ch_%d", m.NextID)
	m.NextID++
	return id
}

func (m *MockChargeService) CreateCharge(userID, itemID string, amount float64, currency string) (*Charge, error) {
	if m.ShouldError {
		return nil, &ChargeError{Message: "Service unavailable during charge creation", StatusCode: 500}
	}
	if amount <= 0 {
		return nil, &ChargeError{Message: "Charge amount must be positive", StatusCode: 400}
	}
	// Simulate check for non-existent user or item (basic example)
	if userID == "non_existent_user" {
		return nil, &ChargeError{Message: fmt.Sprintf("User %s not found", userID), StatusCode: 404}
	}
	if itemID == "non_existent_item" {
		return nil, &ChargeError{Message: fmt.Sprintf("Item %s not found", itemID), StatusCode: 404}
	}

	newCharge := Charge{
		ID:           m.generateID(),
		UserID:       userID,
		ItemID:       itemID,
		Amount:       amount,
		Currency:     currency,
		Status:       StatusPending, // Initial status
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		IsRefundable: true, // Default to refundable for tests
	}
	m.Charges[newCharge.ID] = newCharge
	return &newCharge, nil
}

func (m *MockChargeService) GetCharge(chargeID string) (*Charge, error) {
	if m.ShouldError {
		return nil, &ChargeError{Message: "Service unavailable retrieving charge", StatusCode: 500}
	}
	if m.ForceNotFoundError {
		return nil, &ChargeError{Message: fmt.Sprintf("Charge %s not found", chargeID), StatusCode: 404}
	}

	charge, exists := m.Charges[chargeID]
	if !exists {
		return nil, &ChargeError{Message: fmt.Sprintf("Charge %s not found", chargeID), StatusCode: 404}
	}
	return &charge, nil
}

func (m *MockChargeService) RefundCharge(chargeID string, amountToRefund float64) (*Charge, error) {
	if m.ShouldError {
		return nil, &ChargeError{Message: "Service unavailable during refund", StatusCode: 500}
	}

	charge, exists := m.Charges[chargeID]
	if !exists {
		return nil, &ChargeError{Message: fmt.Sprintf("Charge %s not found for refund", chargeID), StatusCode: 404}
	}

	if m.ForceNotRefundable || !charge.IsRefundable || charge.Status == StatusRefunded {
		return nil, &ChargeError{Message: "Charge is not refundable", StatusCode: 400}
	}
	if amountToRefund <= 0 {
		return nil, &ChargeError{Message: "Refund amount must be positive", StatusCode: 400}
	}
	if amountToRefund > charge.Amount && charge.Status != StatusPartiallyRefunded { // Simplified logic
		return nil, &ChargeError{Message: "Refund amount exceeds chargeable amount", StatusCode: 400}
	}
	
	// Simplified refund logic
	charge.Status = StatusRefunded 
	if amountToRefund < charge.Amount {
		charge.Status = StatusPartiallyRefunded // Or more complex logic for partial refunds
	}
	charge.UpdatedAt = time.Now()
	m.Charges[chargeID] = charge
	return &charge, nil
}

func (m *MockChargeService) ListCharges(userID string, statusFilter ChargeStatus) ([]*Charge, error) {
	if m.ShouldError {
		return nil, &ChargeError{Message: "Service unavailable listing charges", StatusCode: 500}
	}

	var results []*Charge
	for id, chg := range m.Charges {
		if (userID == "" || chg.UserID == userID) && (statusFilter == "" || chg.Status == statusFilter) {
			// Important: append a pointer to a copy, not the map iterator variable directly
			tempCharge := m.Charges[id] 
			results = append(results, &tempCharge)
		}
	}
	return results, nil
}

func (m *MockChargeService) ProcessPayment(chargeID string, details PaymentDetails) (*Charge, error) {
	if m.ShouldError {
		return nil, &ChargeError{Message: "Payment processing service unavailable", StatusCode: 500}
	}

	charge, exists := m.Charges[chargeID]
	if !exists {
		return nil, &ChargeError{Message: fmt.Sprintf("Charge %s not found for payment", chargeID), StatusCode: 404}
	}

	if details.Token == "invalid_token" || details.Token == "" {
		charge.Status = StatusFailed
		charge.UpdatedAt = time.Now()
		m.Charges[chargeID] = charge
		return &charge, &ChargeError{Message: "Invalid payment method details", StatusCode: 402} // 402 Payment Required
	}
	
	// Simulate successful payment
	charge.Status = StatusSucceeded
	charge.TransactionID = "txn_" + chargeID + "_" + time.Now().Format("150405")
	charge.UpdatedAt = time.Now()
	m.Charges[chargeID] = charge
	return &charge, nil
}


// --- Positive Test Scenarios ---

func TestCreateCharge_Success(t *testing.T) {
	service := NewMockChargeService()
	userID := "user123"
	itemID := "item456"
	amount := 100.00
	currency := "USD"

	charge, err := service.CreateCharge(userID, itemID, amount, currency)

	if err != nil {
		t.Fatalf("Expected no error during charge creation, got %v", err)
	}
	if charge == nil {
		t.Fatal("Expected charge object, got nil")
	}
	if charge.UserID != userID || charge.ItemID != itemID || charge.Amount != amount || charge.Currency != currency {
		t.Errorf("Charge details mismatch. Got %+v", charge)
	}
	if charge.Status != StatusPending {
		t.Errorf("Expected initial status to be %s, got %s", StatusPending, charge.Status)
	}
	if _, exists := service.Charges[charge.ID]; !exists {
		t.Error("Charge was not added to the mock service's charge map")
	}
}

func TestGetCharge_Success(t *testing.T) {
	service := NewMockChargeService()
	// Pre-create a charge
	createdCharge, _ := service.CreateCharge("user1", "item1", 50.0, "USD")

	retrievedCharge, err := service.GetCharge(createdCharge.ID)
	if err != nil {
		t.Fatalf("Expected no error retrieving charge, got %v", err)
	}
	if retrievedCharge == nil {
		t.Fatal("Expected retrieved charge object, got nil")
	}
	if retrievedCharge.ID != createdCharge.ID {
		t.Errorf("Retrieved charge ID %s does not match created ID %s", retrievedCharge.ID, createdCharge.ID)
	}
}

func TestRefundCharge_Success(t *testing.T) {
	service := NewMockChargeService()
	// Pre-create and mark as paid (or at least refundable)
	chargeToRefund, _ := service.CreateCharge("user2", "item2", 75.0, "EUR")
	chargeToRefund.Status = StatusSucceeded // Assume it was paid
	chargeToRefund.IsRefundable = true
	service.Charges[chargeToRefund.ID] = *chargeToRefund


	refundedCharge, err := service.RefundCharge(chargeToRefund.ID, chargeToRefund.Amount)
	if err != nil {
		t.Fatalf("Expected no error during refund, got %v", err)
	}
	if refundedCharge == nil {
		t.Fatal("Expected refunded charge object, got nil")
	}
	if refundedCharge.Status != StatusRefunded {
		t.Errorf("Expected charge status to be %s, got %s", StatusRefunded, refundedCharge.Status)
	}
}

func TestListCharges_Success(t *testing.T) {
	service := NewMockChargeService()
	userID1 := "userList1"
	userID2 := "userList2"

	// Create some charges
	service.CreateCharge(userID1, "itemA", 10.0, "USD")
	chg2, _ := service.CreateCharge(userID1, "itemB", 20.0, "USD")
	chg2.Status = StatusSucceeded // Change status for filtering
	service.Charges[chg2.ID] = *chg2
	service.CreateCharge(userID2, "itemC", 30.0, "USD")

	// List for userID1
	chargesUser1, err := service.ListCharges(userID1, "")
	if err != nil {
		t.Fatalf("Error listing charges for user1: %v", err)
	}
	if len(chargesUser1) != 2 {
		t.Errorf("Expected 2 charges for user1, got %d", len(chargesUser1))
	}

	// List for userID1 with status Succeeded
	succeededChargesUser1, err := service.ListCharges(userID1, StatusSucceeded)
	if err != nil {
		t.Fatalf("Error listing succeeded charges for user1: %v", err)
	}
	if len(succeededChargesUser1) != 1 {
		t.Errorf("Expected 1 succeeded charge for user1, got %d. Charges: %+v", len(succeededChargesUser1), succeededChargesUser1)
	}
	if succeededChargesUser1[0].ID != chg2.ID {
		t.Errorf("Expected charge %s, got %s", chg2.ID, succeededChargesUser1[0].ID)
	}
}

func TestProcessPayment_Success(t *testing.T) {
	service := NewMockChargeService()
	// Create a charge first
	charge, _ := service.CreateCharge("userPay", "itemPay", 150.0, "GBP")

	paymentDetails := PaymentDetails{
		Token:       "valid_payment_token",
		PaymentType: "card",
		AmountToPay: charge.Amount,
	}

	processedCharge, err := service.ProcessPayment(charge.ID, paymentDetails)
	if err != nil {
		t.Fatalf("Expected no error during payment processing, got %v", err)
	}
	if processedCharge == nil {
		t.Fatal("Expected processed charge object, got nil")
	}
	if processedCharge.Status != StatusSucceeded {
		t.Errorf("Expected charge status to be %s, got %s", StatusSucceeded, processedCharge.Status)
	}
	if processedCharge.TransactionID == "" {
		t.Error("Expected TransactionID to be populated after successful payment")
	}
}

// --- Negative Test Scenarios ---

func TestCreateCharge_InvalidAmount(t *testing.T) {
	service := NewMockChargeService()
	_, err := service.CreateCharge("userInvalid", "itemInvalid", -10.0, "USD")

	if err == nil {
		t.Fatal("Expected error for invalid (negative) amount, got nil")
	}
	chargeErr, ok := err.(*ChargeError)
	if !ok {
		t.Fatalf("Expected ChargeError, got %T", err)
	}
	if chargeErr.StatusCode != 400 {
		t.Errorf("Expected status code 400, got %d. Error: %s", chargeErr.StatusCode, chargeErr.Message)
	}
}

func TestGetCharge_NotFound(t *testing.T) {
	service := NewMockChargeService()
	service.ForceNotFoundError = true // Ensure this path is tested if map is empty

	_, err := service.GetCharge("ch_nonexistent")
	if err == nil {
		t.Fatal("Expected error when getting non-existent charge, got nil")
	}
	chargeErr, ok := err.(*ChargeError)
	if !ok {
		t.Fatalf("Expected ChargeError, got %T", err)
	}
	if chargeErr.StatusCode != 404 {
		t.Errorf("Expected status code 404, got %d. Error: %s", chargeErr.StatusCode, chargeErr.Message)
	}
}

func TestRefundCharge_NotRefundable(t *testing.T) {
	service := NewMockChargeService()
	// Create a charge and mark it as not refundable
	charge, _ := service.CreateCharge("userRefundFail", "itemNoRefund", 50.0, "USD")
	charge.IsRefundable = false
	service.Charges[charge.ID] = *charge
	
	_, err := service.RefundCharge(charge.ID, 50.0)
	if err == nil {
		t.Fatal("Expected error when refunding a non-refundable charge, got nil")
	}
	chargeErr, ok := err.(*ChargeError)
	if !ok {
		t.Fatalf("Expected ChargeError, got %T", err)
	}
	if chargeErr.StatusCode != 400 || chargeErr.Message != "Charge is not refundable" {
		t.Errorf("Expected status 400 and 'Charge is not refundable', got status %d, msg: '%s'", chargeErr.StatusCode, chargeErr.Message)
	}

	// Test refunding an already refunded charge
	service.Charges[charge.ID] = *charge // Reset for next test
	charge.IsRefundable = true
	charge.Status = StatusRefunded
	service.Charges[charge.ID] = *charge

	service.ForceNotRefundable = true // Also directly test this flag in the mock
	_, err = service.RefundCharge(charge.ID, 10.0)
	if err == nil {
		t.Fatal("Expected error when refunding an already refunded charge, got nil")
	}
	chargeErr, ok = err.(*ChargeError)
	if !ok {
		t.Fatalf("Expected ChargeError, got %T", err)
	}
	if chargeErr.StatusCode != 400 || chargeErr.Message != "Charge is not refundable" {
		t.Errorf("Expected status 400 and 'Charge is not refundable' for already refunded, got status %d, msg: '%s'", chargeErr.StatusCode, chargeErr.Message)
	}
}

func TestProcessPayment_InvalidPaymentDetails(t *testing.T) {
	service := NewMockChargeService()
	charge, _ := service.CreateCharge("userPayFail", "itemPayFail", 25.0, "EUR")

	paymentDetails := PaymentDetails{
		Token:       "invalid_token", // Simulate invalid payment token
		PaymentType: "card",
		AmountToPay: charge.Amount,
	}

	processedCharge, err := service.ProcessPayment(charge.ID, paymentDetails)
	if err == nil {
		t.Fatal("Expected error for invalid payment details, got nil")
	}
	chargeErr, ok := err.(*ChargeError)
	if !ok {
		t.Fatalf("Expected ChargeError, got %T", err)
	}
	if chargeErr.StatusCode != 402 { // 402 Payment Required or similar client error for payment failure
		t.Errorf("Expected status code 402, got %d. Error: %s", chargeErr.StatusCode, chargeErr.Message)
	}
	if processedCharge == nil {
		t.Fatal("Expected processed charge object (even on failure) to check status, got nil")
	}
	if processedCharge.Status != StatusFailed {
		t.Errorf("Expected charge status to be %s after failed payment, got %s", StatusFailed, processedCharge.Status)
	}
}

func TestCreateCharge_NonExistentEntity(t *testing.T) {
	service := NewMockChargeService()

	// Test with non-existent user
	_, err := service.CreateCharge("non_existent_user", "itemReal", 10.0, "USD")
	if err == nil {
		t.Fatal("Expected error for non-existent user, got nil")
	}
	chargeErr, ok := err.(*ChargeError)
	if !ok || chargeErr.StatusCode != 404 {
		t.Fatalf("Expected ChargeError with status 404 for non-existent user, got %v", err)
	}

	// Test with non-existent item
	_, err = service.CreateCharge("userReal", "non_existent_item", 10.0, "USD")
	if err == nil {
		t.Fatal("Expected error for non-existent item, got nil")
	}
	chargeErr, ok = err.(*ChargeError)
	if !ok || chargeErr.StatusCode != 404 {
		t.Fatalf("Expected ChargeError with status 404 for non-existent item, got %v", err)
	}
}
