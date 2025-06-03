package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"medical-sas-api/domain/entities"
	serviceContracts "medical-sas-api/services/contracts"
	"medical-sas-api/utils" // For response structures if used in assertions
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stripe/stripe-go/v76"
)

// --- Mock InvoiceService ---
type MockInvoiceService struct {
	mock.Mock
}

func (m *MockInvoiceService) CreateInvoice(params *stripe.InvoiceParams) (*entities.Invoice, error) {
	args := m.Called(params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Invoice), args.Error(1)
}

func (m *MockInvoiceService) CreateInvoicePreview(params *stripe.InvoicePreviewParams) (*stripe.Invoice, error) {
	args := m.Called(params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*stripe.Invoice), args.Error(1)
}

func (m *MockInvoiceService) GetInvoice(invoiceID string) (*entities.Invoice, error) {
	args := m.Called(invoiceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Invoice), args.Error(1)
}

func (m *MockInvoiceService) ListInvoices(params *stripe.InvoiceListParams) ([]*entities.Invoice, *stripe.PagingMeta, error) {
	args := m.Called(params)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	// Allow PagingMeta to be nil from mock if not relevant
	var pagingMeta *stripe.PagingMeta
	if args.Get(1) != nil {
		pagingMeta = args.Get(1).(*stripe.PagingMeta)
	}
	return args.Get(0).([]*entities.Invoice), pagingMeta, args.Error(2)
}

func (m *MockInvoiceService) UpdateInvoice(invoiceID string, params *stripe.InvoiceParams) (*entities.Invoice, error) {
	args := m.Called(invoiceID, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Invoice), args.Error(1)
}

func (m *MockInvoiceService) DeleteInvoice(invoiceID string) error {
	args := m.Called(invoiceID)
	return args.Error(0)
}

func (m *MockInvoiceService) FinalizeInvoice(invoiceID string, params *stripe.InvoiceFinalizeParams) (*entities.Invoice, error) {
	args := m.Called(invoiceID, params)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*entities.Invoice), args.Error(1)
}

func (m *MockInvoiceService) MarkInvoiceUncollectible(invoiceID string, params *stripe.InvoiceMarkUncollectibleParams) (*entities.Invoice, error) {
	args := m.Called(invoiceID, params)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*entities.Invoice), args.Error(1)
}

func (m *MockInvoiceService) PayInvoice(invoiceID string, params *stripe.InvoicePayParams) (*entities.Invoice, error) {
	args := m.Called(invoiceID, params)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*entities.Invoice), args.Error(1)
}

func (m *MockInvoiceService) SearchInvoices(params *stripe.InvoiceSearchParams) ([]*entities.Invoice, *stripe.PagingMeta, error) {
	args := m.Called(params)
	if args.Get(0) == nil { return nil, nil, args.Error(2) }
	var pagingMeta *stripe.PagingMeta
	if args.Get(1) != nil { pagingMeta = args.Get(1).(*stripe.PagingMeta) }
	return args.Get(0).([]*entities.Invoice), pagingMeta, args.Error(2)
}

func (m *MockInvoiceService) SendInvoice(invoiceID string, params *stripe.InvoiceSendParams) (*entities.Invoice, error) {
	args := m.Called(invoiceID, params)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*entities.Invoice), args.Error(1)
}

func (m *MockInvoiceService) VoidInvoice(invoiceID string, params *stripe.InvoiceVoidParams) (*entities.Invoice, error) {
	args := m.Called(invoiceID, params)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*entities.Invoice), args.Error(1)
}


// Helper to create a sample entities.Invoice for service mocks
func newMockEntitiesInvoice(id string, customerID string) *entities.Invoice {
	return &entities.Invoice{
		ID:       id,
		Customer: &customerID, // Assuming Customer is *string
		Object:   "invoice",
		AmountDue: 1000,
		Currency: "usd",
		Created:  time.Now().Unix(),
		Metadata: map[string]string{"test": "true"},
	}
}


func TestInvoiceController_CreateInvoice_Success(t *testing.T) {
	mockService := new(MockInvoiceService)
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Post("/api/v1/invoices", controller.CreateInvoice)

	sampleEntity := newMockEntitiesInvoice("in_123", "cus_123")
	// Using a map for reqBody to simplify; can also use CreateInvoiceRequest struct
	reqBodyMap := map[string]interface{}{"customer": "cus_123", "description": "Test Invoice"}

	// Mock service CreateInvoice to be called with any *stripe.InvoiceParams
	// and to return the sampleEntity
	mockService.On("CreateInvoice", mock.AnythingOfType("*stripe.InvoiceParams")).
		Run(func(args mock.Arguments) {
			params := args.Get(0).(*stripe.InvoiceParams)
			assert.Equal(t, "cus_123", *params.Customer) // Check if params are passed correctly
			assert.Equal(t, "Test Invoice", *params.Description)
		}).
		Return(sampleEntity, nil).Once()

	bodyBytes, _ := json.Marshal(reqBodyMap)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, resp.StatusCode)

	var respInvoice entities.Invoice
	// Assuming utils.SendSuccessResponse sends the entity directly as JSON
	err = json.NewDecoder(resp.Body).Decode(&respInvoice)
	assert.NoError(t, err)
	assert.Equal(t, sampleEntity.ID, respInvoice.ID)
	assert.Equal(t, *sampleEntity.Customer, *respInvoice.Customer)
	assert.Equal(t, sampleEntity.Metadata, respInvoice.Metadata)

	mockService.AssertExpectations(t)
}

func TestInvoiceController_CreateInvoice_InvalidJSON(t *testing.T) {
	mockService := new(MockInvoiceService) // Not called
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Post("/api/v1/invoices", controller.CreateInvoice)

	reqBody := "this is not json"
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	// Check response body for error message (assuming utils.SendErrorResponse format)
	var errorResponse utils.ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Invalid request body")
}

func TestInvoiceController_CreateInvoice_ValidationError(t *testing.T) {
	mockService := new(MockInvoiceService) // Not called
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Post("/api/v1/invoices", controller.CreateInvoice)

	// Missing 'customer' which is required_without_all Subscription FromInvoice
	// For simplicity, let's assume 'customer' is required if others are absent.
	// The CreateInvoiceRequest has `Customer *string validate:"omitempty,required_without_all=Subscription FromInvoice"`
	// Sending an empty body or a body that triggers this validation:
	reqBodyMap := map[string]interface{}{"description": "Test Invoice"} // Missing customer, subscription, from_invoice

	bodyBytes, _ := json.Marshal(reqBodyMap)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var errorResponse utils.ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Validation failed")
}

func TestInvoiceController_CreateInvoice_ServiceError(t *testing.T) {
	mockService := new(MockInvoiceService)
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Post("/api/v1/invoices", controller.CreateInvoice)

	reqBodyMap := map[string]interface{}{"customer": "cus_123"}
	serviceErr := errors.New("failed to create invoice in service")
	mockService.On("CreateInvoice", mock.AnythingOfType("*stripe.InvoiceParams")).Return(nil, serviceErr).Once()

	bodyBytes, _ := json.Marshal(reqBodyMap)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)

	var errorResponse utils.ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.Contains(t, errorResponse.Error, serviceErr.Error())
	mockService.AssertExpectations(t)
}


func TestInvoiceController_GetInvoice_Success(t *testing.T) {
	mockService := new(MockInvoiceService)
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Get("/api/v1/invoices/:id", controller.GetInvoice)

	invoiceID := "in_123"
	sampleEntity := newMockEntitiesInvoice(invoiceID, "cus_123")
	mockService.On("GetInvoice", invoiceID).Return(sampleEntity, nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/"+invoiceID, nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var respInvoice entities.Invoice
	err = json.NewDecoder(resp.Body).Decode(&respInvoice)
	assert.NoError(t, err)
	assert.Equal(t, sampleEntity.ID, respInvoice.ID)
	mockService.AssertExpectations(t)
}

func TestInvoiceController_GetInvoice_NotFound(t *testing.T) {
	mockService := new(MockInvoiceService)
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Get("/api/v1/invoices/:id", controller.GetInvoice)

	invoiceID := "in_456"
	// Service returns error string "invoice not found" which controller checks
	notFoundErr := errors.New("invoice not found")
	mockService.On("GetInvoice", invoiceID).Return(nil, notFoundErr).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/"+invoiceID, nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
	mockService.AssertExpectations(t)
}

func TestInvoiceController_GetInvoice_ServiceError(t *testing.T) {
	mockService := new(MockInvoiceService)
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Get("/api/v1/invoices/:id", controller.GetInvoice)

	invoiceID := "in_789"
	serviceErr := errors.New("some internal service error")
	mockService.On("GetInvoice", invoiceID).Return(nil, serviceErr).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices/"+invoiceID, nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
	mockService.AssertExpectations(t)
}


func TestInvoiceController_ListInvoices_Success_NoParams(t *testing.T) {
	mockService := new(MockInvoiceService)
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Get("/api/v1/invoices", controller.ListInvoices)

	sampleInvoices := []entities.Invoice{*newMockEntitiesInvoice("in_1", "cus_1"), *newMockEntitiesInvoice("in_2", "cus_2")}
	// Convert to []*entities.Invoice for service mock
	var sampleEntities []*entities.Invoice
	for i := range sampleInvoices {
		sampleEntities = append(sampleEntities, &sampleInvoices[i])
	}

	mockPagingMeta := &stripe.PagingMeta{HasMore: false}

	// Expect call with default limit (10) and other params nil
	mockService.On("ListInvoices", mock.MatchedBy(func(params *stripe.InvoiceListParams) bool {
		return params.Limit != nil && *params.Limit == 10 &&
			   params.Customer == nil && params.Subscription == nil && params.Status == nil &&
			   params.StartingAfter == nil && params.EndingBefore == nil
	})).Return(sampleEntities, mockPagingMeta, nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var respData utils.PaginatedResponse // Assuming this struct type from controller
	bodyBytes, _ := io.ReadAll(resp.Body) // Read body first
    err = json.Unmarshal(bodyBytes, &respData)
	assert.NoError(t, err, "Failed to decode paginated response: %s", string(bodyBytes))

	assert.Equal(t, "list", respData.Object)
	assert.Equal(t, mockPagingMeta.HasMore, respData.HasMore)
	assert.Len(t, respData.Data, 2) // Data should be []entities.Invoice

    // Further check on data items if needed by re-marshaling Data and unmarshaling to []entities.Invoice
    dataBytes, _ := json.Marshal(respData.Data)
    var invoicesInData []entities.Invoice
    err = json.Unmarshal(dataBytes, &invoicesInData)
    assert.NoError(t, err)
    assert.Equal(t, sampleInvoices[0].ID, invoicesInData[0].ID)


	mockService.AssertExpectations(t)
}

func TestInvoiceController_ListInvoices_Success_WithParams(t *testing.T) {
	mockService := new(MockInvoiceService)
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Get("/api/v1/invoices", controller.ListInvoices)

	sampleEntities := []*entities.Invoice{newMockEntitiesInvoice("in_3", "cus_abc")}
	mockPagingMeta := &stripe.PagingMeta{HasMore: true}

	expectedLimit := int64(5)
	expectedCustomer := "cus_abc"
	expectedStatus := "paid"
	expectedStartingAfter := "in_last"

	mockService.On("ListInvoices", mock.MatchedBy(func(params *stripe.InvoiceListParams) bool {
		return params.Limit != nil && *params.Limit == expectedLimit &&
			   params.Customer != nil && *params.Customer == expectedCustomer &&
			   params.Status != nil && *params.Status == expectedStatus &&
			   params.StartingAfter != nil && *params.StartingAfter == expectedStartingAfter
	})).Return(sampleEntities, mockPagingMeta, nil).Once()

	url := fmt.Sprintf("/api/v1/invoices?limit=%d&customer=%s&status=%s&starting_after=%s",
						expectedLimit, expectedCustomer, expectedStatus, expectedStartingAfter)
	req := httptest.NewRequest(http.MethodGet, url, nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	// ... assertions on response body similar to NoParams test ...
	mockService.AssertExpectations(t)
}


func TestInvoiceController_ListInvoices_InvalidLimitParam(t *testing.T) {
	mockService := new(MockInvoiceService) // Not called
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Get("/api/v1/invoices", controller.ListInvoices)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices?limit=notanumber", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var errorResponse utils.ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.Contains(t, errorResponse.Error, "Invalid 'limit' parameter")
}

func TestInvoiceController_ListInvoices_ServiceError(t *testing.T) {
	mockService := new(MockInvoiceService)
	controller := NewInvoiceController(mockService)

	app := fiber.New()
	app.Get("/api/v1/invoices", controller.ListInvoices)

	serviceErr := errors.New("service layer error")
	mockService.On("ListInvoices", mock.AnythingOfType("*stripe.InvoiceListParams")).Return(nil, nil, serviceErr).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
	mockService.AssertExpectations(t)
}

// TODO: Add tests for UpdateInvoice and DeleteInvoice handlers
// - UpdateInvoice Success, Validation Error, Not Found, Service Error
// - DeleteInvoice Success, Not Found, Service Error
// Note: Assumed utils.ErrorResponse and utils.PaginatedResponse types for response assertions.
// If SendSuccessResponse for single entities wraps them (e.g. in { "data": ... }),
// then Decode(&respInvoice) in Create/Get tests would need adjustment.
// Current tests assume direct entity marshaling or a simple wrapper that Decode can handle.
// The ListInvoices tests expect a PaginatedResponse structure.
// The controller code for ListInvoices uses `fiber.Map{...}` which is compatible with `utils.PaginatedResponse` if fields match.
// Corrected ListInvoices_Success_NoParams to handle the fiber.Map response correctly.
// Made `sampleInvoices` in ListInvoices_Success_NoParams a slice of values first, then convert to slice of pointers for the mock,
// as `respData.Data` will likely unmarshal to `[]map[string]interface{}` which then needs to be checked carefully or
// by re-marshaling and unmarshaling to the target type.
// For simplicity, I've added a specific check on the length of the data array and the ID of the first item after re-unmarshaling.
// This confirms the data structure and some content.
```
