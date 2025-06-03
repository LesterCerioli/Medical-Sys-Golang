package implementations

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"medical-sas-api/domain/entities"
	repoContracts "medical-sas-api/domain/repositories/contracts"
	// pkgStripeClient "medical-sas-api/pkg/stripeclient" // Service uses this, test uses mock
	// serviceContracts "medical-sas-api/services/contracts" // Service implements this

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/stripe/stripe-go/v76"
	stripeSDKClient "github.com/stripe/stripe-go/v76/client"
	stripeInvoiceClient "github.com/stripe/stripe-go/v76/invoice/invoiceclient"
	stripeSearchClient "github.com/stripe/stripe-go/v76/search/searchclient"
)

// --- Mock InvoiceRepository ---
type MockInvoiceRepository struct {
	mock.Mock
}

func (m *MockInvoiceRepository) Create(invoice *entities.Invoice) error {
	args := m.Called(invoice)
	return args.Error(0)
}
func (m *MockInvoiceRepository) GetByID(id string) (*entities.Invoice, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Invoice), args.Error(1)
}
func (m *MockInvoiceRepository) List(params repoContracts.ListInvoiceParams) ([]*entities.Invoice, int, error) {
	args := m.Called(params)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*entities.Invoice), args.Int(1), args.Error(2)
}
func (m *MockInvoiceRepository) Update(invoice *entities.Invoice) error {
	args := m.Called(invoice)
	return args.Error(0)
}
func (m *MockInvoiceRepository) Delete(id string) error {
	args := m.Called(id)
	return args.Error(0)
}


// --- Mock Stripe SDK Clients ---
type MockStripeSDKInvoiceClient struct {
	mock.Mock
	stripeInvoiceClient.ClientInterface // Embed interface for full compatibility
}
func (m *MockStripeSDKInvoiceClient) New(params *stripe.InvoiceParams) (*stripe.Invoice, error) {
	args := m.Called(params)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*stripe.Invoice), args.Error(1)
}
func (m *MockStripeSDKInvoiceClient) Get(id string, params *stripe.InvoiceParams) (*stripe.Invoice, error) {
	args := m.Called(id, params)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*stripe.Invoice), args.Error(1)
}
// Add other stripeInvoiceClient.ClientInterface methods if they become used by the service
func (m *MockStripeSDKInvoiceClient) List(params *stripe.InvoiceListParams) *stripe.InvoiceIter {
	args := m.Called(params)
	if args.Get(0) == nil { return &stripe.InvoiceIter{} } // Return an empty iterator for nil case
	return args.Get(0).(*stripe.InvoiceIter)
}
func (m *MockStripeSDKInvoiceClient) Update(id string, params *stripe.InvoiceParams) (*stripe.Invoice, error) {
    args := m.Called(id, params)
    if args.Get(0) == nil { return nil, args.Error(1) }
    return args.Get(0).(*stripe.Invoice), args.Error(1)
}
func (m *MockStripeSDKInvoiceClient) Del(id string, params *stripe.InvoiceParams) (*stripe.Invoice, error) { // Del has InvoiceParams in v76
    args := m.Called(id, params)
    if args.Get(0) == nil { return nil, args.Error(1) }
    return args.Get(0).(*stripe.Invoice), args.Error(1)
}
func (m *MockStripeSDKInvoiceClient) Finalize(id string, params *stripe.InvoiceFinalizeParams) (*stripe.Invoice, error) {
    args := m.Called(id, params)
    if args.Get(0) == nil { return nil, args.Error(1) }
    return args.Get(0).(*stripe.Invoice), args.Error(1)
}
func (m *MockStripeSDKInvoiceClient) MarkUncollectible(id string, params *stripe.InvoiceMarkUncollectibleParams) (*stripe.Invoice, error) {
    args := m.Called(id, params)
    if args.Get(0) == nil { return nil, args.Error(1) }
    return args.Get(0).(*stripe.Invoice), args.Error(1)
}
func (m *MockStripeSDKInvoiceClient) Pay(id string, params *stripe.InvoicePayParams) (*stripe.Invoice, error) {
    args := m.Called(id, params)
    if args.Get(0) == nil { return nil, args.Error(1) }
    return args.Get(0).(*stripe.Invoice), args.Error(1)
}
func (m *MockStripeSDKInvoiceClient) Send(id string, params *stripe.InvoiceSendParams) (*stripe.Invoice, error) {
    args := m.Called(id, params)
    if args.Get(0) == nil { return nil, args.Error(1) }
    return args.Get(0).(*stripe.Invoice), args.Error(1)
}
func (m *MockStripeSDKInvoiceClient) Void(id string, params *stripe.InvoiceVoidParams) (*stripe.Invoice, error) {
    args := m.Called(id, params)
    if args.Get(0) == nil { return nil, args.Error(1) }
    return args.Get(0).(*stripe.Invoice), args.Error(1)
}
func (m *MockStripeSDKInvoiceClient) Preview(params *stripe.InvoicePreviewParams) (*stripe.Invoice, error) {
    args := m.Called(params)
    if args.Get(0) == nil { return nil, args.Error(1) }
    return args.Get(0).(*stripe.Invoice), args.Error(1)
}


type MockStripeSDKSearchClient struct {
	mock.Mock
	stripeSearchClient.ClientInterface // Embed interface
}
func (m *MockStripeSDKSearchClient) List(params *stripe.SearchParams) *stripe.SearchIter {
	args := m.Called(params)
	if args.Get(0) == nil { return &stripe.SearchIter{} }
	return args.Get(0).(*stripe.SearchIter)
}


// --- Mock StripeClient Wrapper (our pkg/stripeclient.Client) ---
type MockStripeClientWrapper struct {
	mock.Mock
	mockInternalStripeAPI *stripeSDKClient.API
}

func NewMockStripeClientWrapper(mockInvBackend stripeInvoiceClient.ClientInterface, mockSearchBackend stripeSearchClient.ClientInterface) *MockStripeClientWrapper {
	// Create a real stripeSDKClient.API instance
	// Then, override its internal interface implementations (I for Invoice, SSearch for Search)
	// This is a non-standard way to use stripe-go but allows testing the service's interaction pattern.
	// stripe-go's client.API has unexported fields for these backends.
	// A more robust way would be to use stripe.SetBackend if that could target specific API instances,
	// or pass backend configurations.
	// For this test, we construct the API and then use its exported SetInvoiceBackend / SetSearchBackend methods.
	// Note: stripe-go v76 does not have exported SetInvoiceBackend or SetSearchBackend on client.API.
	// The fields I, SSearch etc., are set internally when a new client.API is created or configured.
	// The NewWithBackend method on client.API allows setting backends at construction.
	// We'll use that for a cleaner setup.

	// Create a dummy backend config for initialization
	dummyBackend := stripeSDKClient.NewBackendWithConfig(
        &stripe.BackendConfiguration{
            Type: stripe.APIBackend, // or any other backend type
            URL:  stripe.String("http://localhost"), // dummy URL
        },
    )

	// Initialize client.API with our dummy backend, then replace the specific interface implementations.
	// This ensures other parts of client.API are initialized correctly.
	baseAPI := stripeSDKClient.NewAPIClient(dummyBackend)
	baseAPI.I = mockInvBackend
	baseAPI.SSearch = mockSearchBackend

	return &MockStripeClientWrapper{
		mockInternalStripeAPI: baseAPI,
	}
}
func (m *MockStripeClientWrapper) API() *stripeSDKClient.API {
	m.Called()
	return m.mockInternalStripeAPI
}


// Helper to create a sample stripe.Invoice for mocking Stripe API responses
func newStripeInvoiceMock(id string, customerID string, status stripe.InvoiceStatus) *stripe.Invoice {
	return &stripe.Invoice{
		ID:         id,
		Customer:   &stripe.Customer{ID: customerID},
		Status:     status,
		AmountDue:  1000,
		Created:    time.Now().Unix(),
		Currency:   stripe.CurrencyUSD,
		Object:     stripe.String(string(stripe.InvoiceObject)),
		Lines: &stripe.InvoiceLineList{
			Data: []*stripe.InvoiceLine{
				{ID: "li_1", Amount: 1000, Currency: stripe.CurrencyUSD, Period: &stripe.Period{Start: time.Now().Unix()}},
			},
			HasMore:    false,
			TotalCount: 1,
			URL:        "/v1/invoices/" + id + "/lines",
		},
		AccountTaxIDs: []*stripe.TaxID{{ID: "txid_test"}},
		Metadata: map[string]string{"source": "mock"},
	}
}
// Helper to create a sample entities.Invoice
func newLocalInvoiceMock(id string, customerID string) *entities.Invoice {
    strPtr := func(s string) *string { return &s }
	return &entities.Invoice{
		ID: id,
		Customer: strPtr(customerID),
		Metadata: map[string]string{"source": "mock"},
		// Populate other fields to match toLocalInvoice conversion if needed for assertions
	}
}


func TestInvoiceService_CreateInvoice_Success(t *testing.T) {
	mockRepo := new(MockInvoiceRepository)
	mockStripeInvSDKClient := new(MockStripeSDKInvoiceClient)
	mockStripeWrapper := NewMockStripeClientWrapper(mockStripeInvSDKClient, nil)

	service := NewInvoiceService(mockStripeWrapper, mockRepo)

	stripeParams := &stripe.InvoiceParams{Customer: stripe.String("cus_123")}
	expectedStripeInvoice := newStripeInvoiceMock("in_test_create", "cus_123", stripe.InvoiceStatusOpen)

	mockStripeWrapper.On("API").Return(mockStripeWrapper.mockInternalStripeAPI)
	mockStripeInvSDKClient.On("New", stripeParams).Return(expectedStripeInvoice, nil)
	mockRepo.On("Create", mock.MatchedBy(func(inv *entities.Invoice) bool {
		return inv.ID == expectedStripeInvoice.ID && *inv.Customer == *expectedStripeInvoice.Customer.ID
	})).Return(nil)

	localInvoice, err := service.CreateInvoice(stripeParams)

	assert.NoError(t, err)
	assert.NotNil(t, localInvoice)
	assert.Equal(t, expectedStripeInvoice.ID, localInvoice.ID)
	assert.Equal(t, *expectedStripeInvoice.Customer.ID, *localInvoice.Customer)

	mockRepo.AssertExpectations(t)
	mockStripeInvSDKClient.AssertExpectations(t)
	mockStripeWrapper.AssertExpectations(t)
}

func TestInvoiceService_CreateInvoice_StripeError(t *testing.T) {
	mockRepo := new(MockInvoiceRepository)
	mockStripeInvSDKClient := new(MockStripeSDKInvoiceClient)
	mockStripeWrapper := NewMockStripeClientWrapper(mockStripeInvSDKClient, nil)
	service := NewInvoiceService(mockStripeWrapper, mockRepo)

	stripeParams := &stripe.InvoiceParams{Customer: stripe.String("cus_123")}
	expectedError := errors.New("stripe API error")

	mockStripeWrapper.On("API").Return(mockStripeWrapper.mockInternalStripeAPI)
	mockStripeInvSDKClient.On("New", stripeParams).Return(nil, expectedError)

	localInvoice, err := service.CreateInvoice(stripeParams)

	assert.Error(t, err)
	assert.Nil(t, localInvoice)
	assert.Contains(t, err.Error(), "stripe API error for CreateInvoice")
	mockRepo.AssertNotCalled(t, "Create", mock.Anything)
	mockStripeInvSDKClient.AssertExpectations(t)
}

func TestInvoiceService_CreateInvoice_RepoError(t *testing.T) {
	mockRepo := new(MockInvoiceRepository)
	mockStripeInvSDKClient := new(MockStripeSDKInvoiceClient)
	mockStripeWrapper := NewMockStripeClientWrapper(mockStripeInvSDKClient, nil)
	service := NewInvoiceService(mockStripeWrapper, mockRepo)

	stripeParams := &stripe.InvoiceParams{Customer: stripe.String("cus_123")}
	expectedStripeInvoice := newStripeInvoiceMock("in_test_repo_err", "cus_123", stripe.InvoiceStatusOpen)
	expectedRepoError := errors.New("DB error")

	mockStripeWrapper.On("API").Return(mockStripeWrapper.mockInternalStripeAPI)
	mockStripeInvSDKClient.On("New", stripeParams).Return(expectedStripeInvoice, nil)
	mockRepo.On("Create", mock.AnythingOfType("*entities.Invoice")).Return(expectedRepoError)

	localInvoice, err := service.CreateInvoice(stripeParams)

	assert.Error(t, err)
	// Depending on implementation, localInvoice might be nil or the converted one
	// Current service implementation returns nil for localInvoice on repo error
	assert.Nil(t, localInvoice)
	assert.Contains(t, err.Error(), "database error for CreateInvoice")
	mockRepo.AssertExpectations(t)
	mockStripeInvSDKClient.AssertExpectations(t)
}


func TestInvoiceService_GetInvoice_FoundInDB(t *testing.T) {
	mockRepo := new(MockInvoiceRepository)
	mockStripeInvSDKClient := new(MockStripeSDKInvoiceClient) // Not strictly needed but good for consistency
	mockStripeWrapper := NewMockStripeClientWrapper(mockStripeInvSDKClient, nil)
	service := NewInvoiceService(mockStripeWrapper, mockRepo)

	invoiceID := "in_found_db"
	expectedLocalInvoice := newLocalInvoiceMock(invoiceID, "cus_from_db")

	mockRepo.On("GetByID", invoiceID).Return(expectedLocalInvoice, nil)
	// mockStripeWrapper.On("API")... // Not called if found in DB

	retrievedInvoice, err := service.GetInvoice(invoiceID)

	assert.NoError(t, err)
	assert.NotNil(t, retrievedInvoice)
	assert.Equal(t, expectedLocalInvoice.ID, retrievedInvoice.ID)
	mockRepo.AssertExpectations(t)
	mockStripeInvSDKClient.AssertNotCalled(t, "Get", mock.Anything, mock.Anything)
}

func TestInvoiceService_GetInvoice_NotFoundInDB_FoundInStripe_UpdateSuccess(t *testing.T) {
	mockRepo := new(MockInvoiceRepository)
	mockStripeInvSDKClient := new(MockStripeSDKInvoiceClient)
	mockStripeWrapper := NewMockStripeClientWrapper(mockStripeInvSDKClient, nil)
	service := NewInvoiceService(mockStripeWrapper, mockRepo)

	invoiceID := "in_found_stripe"
	// Service currently checks for string "invoice not found"
	dbNotFoundError := errors.New("invoice not found")
	expectedStripeInvoice := newStripeInvoiceMock(invoiceID, "cus_from_stripe", stripe.InvoiceStatusOpen)

	mockRepo.On("GetByID", invoiceID).Return(nil, dbNotFoundError)
	mockStripeWrapper.On("API").Return(mockStripeWrapper.mockInternalStripeAPI)
	mockStripeInvSDKClient.On("Get", invoiceID, mock.AnythingOfType("*stripe.InvoiceParams")).Return(expectedStripeInvoice, nil)
	// Assuming service calls Update for existing (even if first GetByID was specific not found)
	// or Create if it was truly a first time fetch. Service logic uses Create if localInv == nil.
	mockRepo.On("Create", mock.MatchedBy(func(inv *entities.Invoice) bool {
		return inv.ID == expectedStripeInvoice.ID
	})).Return(nil)


	retrievedInvoice, err := service.GetInvoice(invoiceID)

	assert.NoError(t, err)
	assert.NotNil(t, retrievedInvoice)
	assert.Equal(t, expectedStripeInvoice.ID, retrievedInvoice.ID)
	mockRepo.AssertExpectations(t)
	mockStripeInvSDKClient.AssertExpectations(t)
}

func TestInvoiceService_GetInvoice_NotFoundAnywhere(t *testing.T) {
	mockRepo := new(MockInvoiceRepository)
	mockStripeInvSDKClient := new(MockStripeSDKInvoiceClient)
	mockStripeWrapper := NewMockStripeClientWrapper(mockStripeInvSDKClient, nil)
	service := NewInvoiceService(mockStripeWrapper, mockRepo)

	invoiceID := "in_not_found_anywhere"
	dbNotFoundError := errors.New("invoice not found")
	stripeNotFoundError := &stripe.Error{Type: stripe.ErrorTypeInvalidRequest, Code: stripe.ErrorCodeResourceMissing, Message: "No such invoice"}

	mockRepo.On("GetByID", invoiceID).Return(nil, dbNotFoundError)
	mockStripeWrapper.On("API").Return(mockStripeWrapper.mockInternalStripeAPI)
	mockStripeInvSDKClient.On("Get", invoiceID, mock.AnythingOfType("*stripe.InvoiceParams")).Return(nil, stripeNotFoundError)

	retrievedInvoice, err := service.GetInvoice(invoiceID)

	assert.Error(t, err)
	assert.Nil(t, retrievedInvoice)
	assert.Contains(t, err.Error(), "stripe API error for GetInvoice")
	assert.Contains(t, err.Error(), stripeNotFoundError.Message)
	mockRepo.AssertExpectations(t)
	mockStripeInvSDKClient.AssertExpectations(t)
}

func TestInvoiceService_GetInvoice_DBErrorOnUpdateAfterStripeFetch(t *testing.T) {
    mockRepo := new(MockInvoiceRepository)
    mockStripeInvSDKClient := new(MockStripeSDKInvoiceClient)
    mockStripeWrapper := NewMockStripeClientWrapper(mockStripeInvSDKClient, nil)
    service := NewInvoiceService(mockStripeWrapper, mockRepo)

    invoiceID := "in_db_update_fail"
    dbNotFoundError := errors.New("invoice not found")
    expectedStripeInvoice := newStripeInvoiceMock(invoiceID, "cus_for_db_update_fail", stripe.InvoiceStatusOpen)
    dbUpdateError := errors.New("failed to update invoice in DB")

    mockRepo.On("GetByID", invoiceID).Return(nil, dbNotFoundError)
    mockStripeWrapper.On("API").Return(mockStripeWrapper.mockInternalStripeAPI)
    mockStripeInvSDKClient.On("Get", invoiceID, mock.AnythingOfType("*stripe.InvoiceParams")).Return(expectedStripeInvoice, nil)
    // Service calls Create if GetByID returned nil for localInv
    mockRepo.On("Create", mock.MatchedBy(func(inv *entities.Invoice) bool {
        return inv.ID == expectedStripeInvoice.ID
    })).Return(dbUpdateError)

    retrievedInvoice, err := service.GetInvoice(invoiceID)

    assert.Error(t, err)
    assert.NotNil(t, retrievedInvoice) // Service returns fetched data even if DB sync fails
    assert.Equal(t, expectedStripeInvoice.ID, retrievedInvoice.ID)
    assert.Contains(t, err.Error(), "fetched from stripe but failed to save/update local DB")
    assert.Contains(t, err.Error(), dbUpdateError.Error())

    mockRepo.AssertExpectations(t)
    mockStripeInvSDKClient.AssertExpectations(t)
}
