package implementations

import (
	"context"
	"encoding/json"
	"errors"
	"medical-sas-api/domain/entities"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockChargeService struct {
	mock.Mock
}

func (m *MockChargeService) CreateCharge(ctx context.Context, charge *entities.Charge) (*entities.Charge, error) {
	args := m.Called(ctx, charge)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Charge), args.Error(1)
}

func (m *MockChargeService) GetChargeByStripeID(ctx context.Context, stripeID string) (*entities.Charge, error) {
	args := m.Called(ctx, stripeID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Charge), args.Error(1)
}

func (m *MockChargeService) UpdateCharge(ctx context.Context, charge *entities.Charge) (*entities.Charge, error) {
	args := m.Called(ctx, charge)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Charge), args.Error(1)
}

func (m *MockChargeService) RefundCharge(ctx context.Context, chargeID uuid.UUID, amount float64) (*entities.Charge, error) {
	args := m.Called(ctx, chargeID, amount)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Charge), args.Error(1)
}

func TestStripeChargeService(t *testing.T) {
	// Setup
	os.Setenv("STRIPE_API_KEY", "test_key")
	defer os.Unsetenv("STRIPE_API_KEY")

	mockChargeService := new(MockChargeService)
	service := NewStripeChargeService(mockChargeService)

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/charges":
			if r.Method == "POST" {

				response := map[string]interface{}{
					"id":       "ch_123",
					"amount":   1000,
					"status":   "succeeded",
					"currency": "usd",
				}
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
				return
			}

			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"id":       "ch_123",
						"amount":   1000,
						"status":   "succeeded",
						"currency": "usd",
					},
				},
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		case "/v1/charges/ch_123":

			response := map[string]interface{}{
				"id":       "ch_123",
				"amount":   1000,
				"status":   "succeeded",
				"currency": "usd",
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		case "/v1/charges/ch_123/capture":

			response := map[string]interface{}{
				"id":       "ch_123",
				"amount":   1000,
				"status":   "succeeded",
				"currency": "usd",
				"captured": true,
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		case "/v1/refunds":

			response := map[string]interface{}{
				"id":     "re_123",
				"amount": 1000,
				"status": "succeeded",
				"charge": "ch_123",
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		case "/v1/charges/search":
			// Search charges response
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"id":       "ch_123",
						"amount":   1000,
						"status":   "succeeded",
						"currency": "usd",
					},
				},
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer testServer.Close()

	service.httpClient = testServer.Client()
	service.apiKey = "test_key"

	ctx := context.Background()

	t.Run("CreateCharge - Success", func(t *testing.T) {

		expectedCharge := &entities.Charge{
			ID:             uuid.New(),
			Amount:         1000,
			Currency:       "usd",
			Status:         entities.Succeeded,
			StripeChargeID: "ch_123",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
		mockChargeService.On("CreateCharge", ctx, mock.AnythingOfType("*entities.Charge")).Return(expectedCharge, nil)

		result, err := service.CreateCharge(ctx, 1000, "usd", "src_123", "test charge")

		assert.NoError(t, err)
		assert.Equal(t, "ch_123", result["id"])
		assert.Equal(t, "succeeded", result["status"])
		mockChargeService.AssertExpectations(t)
	})

	t.Run("CreateCharge - Database Error", func(t *testing.T) {

		mockChargeService.On("CreateCharge", ctx, mock.AnythingOfType("*entities.Charge")).Return((*entities.Charge)(nil), errors.New("database error"))

		result, err := service.CreateCharge(ctx, 1000, "usd", "src_123", "test charge")

		// Assert
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cobrança criada no Stripe mas falhou no PostgreSQL")
		assert.NotNil(t, result)
		mockChargeService.AssertExpectations(t)
	})

	t.Run("RetrieveCharge - Success", func(t *testing.T) {

		expectedCharge := &entities.Charge{
			ID:             uuid.New(),
			Amount:         1000,
			Currency:       "usd",
			Status:         entities.Succeeded,
			StripeChargeID: "ch_123",
		}
		mockChargeService.On("GetChargeByStripeID", ctx, "ch_123").Return(expectedCharge, nil)

		result, err := service.RetrieveCharge(ctx, "ch_123")

		assert.NoError(t, err)
		assert.Equal(t, "ch_123", result["id"])
		assert.Equal(t, "succeeded", result["status"])
		mockChargeService.AssertExpectations(t)
	})

	t.Run("RetrieveCharge - Database Error", func(t *testing.T) {

		mockChargeService.On("GetChargeByStripeID", ctx, "ch_123").Return((*entities.Charge)(nil), errors.New("database error"))

		result, err := service.RetrieveCharge(ctx, "ch_123")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "falha ao buscar cobrança local")
		assert.Nil(t, result)
		mockChargeService.AssertExpectations(t)
	})

	t.Run("CaptureCharge - Success", func(t *testing.T) {

		expectedCharge := &entities.Charge{
			ID:             uuid.New(),
			Amount:         1000,
			Currency:       "usd",
			Status:         entities.Pending,
			StripeChargeID: "ch_123",
		}
		updatedCharge := *expectedCharge
		updatedCharge.Status = entities.Succeeded

		mockChargeService.On("GetChargeByStripeID", ctx, "ch_123").Return(expectedCharge, nil)
		mockChargeService.On("UpdateCharge", ctx, &updatedCharge).Return(&updatedCharge, nil)

		result, err := service.CaptureCharge(ctx, "ch_123", map[string]interface{}{})

		// Assert
		assert.NoError(t, err)
		assert.Equal(t, "ch_123", result["id"])
		assert.Equal(t, "succeeded", result["status"])
		mockChargeService.AssertExpectations(t)
	})

	t.Run("RefundCharge - Success", func(t *testing.T) {

		expectedCharge := &entities.Charge{
			ID:             uuid.New(),
			Amount:         1000,
			Currency:       "usd",
			Status:         entities.Succeeded,
			StripeChargeID: "ch_123",
		}
		refundedCharge := *expectedCharge
		refundedCharge.Status = entities.Refunded

		mockChargeService.On("GetChargeByStripeID", ctx, "ch_123").Return(expectedCharge, nil)
		mockChargeService.On("RefundCharge", ctx, expectedCharge.ID, 10.0).Return(&refundedCharge, nil)

		result, err := service.RefundCharge(ctx, "ch_123", 1000)

		assert.NoError(t, err)
		assert.Equal(t, "re_123", result["id"])
		assert.Equal(t, "succeeded", result["status"])
		mockChargeService.AssertExpectations(t)
	})

	t.Run("SearchCharges - Success", func(t *testing.T) {

		result, err := service.SearchCharges(ctx, "status:'succeeded'", map[string]string{"limit": "10"})

		assert.NoError(t, err)
		assert.NotNil(t, result["data"])
		data := result["data"].([]interface{})
		assert.Greater(t, len(data), 0)
	})

	t.Run("ListAllCharges - Success", func(t *testing.T) {

		result, err := service.ListAllCharges(ctx, map[string]string{"limit": "10"})

		assert.NoError(t, err)
		assert.NotNil(t, result["data"])
		data := result["data"].([]interface{})
		assert.Greater(t, len(data), 0)
	})

	t.Run("UpdateCharge - Success", func(t *testing.T) {

		result, err := service.UpdateCharge(ctx, "ch_123", map[string]string{"description": "updated"})

		assert.NoError(t, err)
		assert.Equal(t, "ch_123", result["id"])
		assert.Equal(t, "succeeded", result["status"])
	})

	t.Run("makeStripeRequest - Error Cases", func(t *testing.T) {

		_, err := service.makeStripeRequest(ctx, "GET", "invalid-url", nil)
		assert.Error(t, err)

		errorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]interface{}{
					"message": "Invalid request",
				},
			})
		}))
		defer errorServer.Close()

		service.httpClient = errorServer.Client()
		_, err = service.makeStripeRequest(ctx, "GET", errorServer.URL, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "erro do Stripe (HTTP 400)")
	})

	t.Run("mapStripeStatus", func(t *testing.T) {
		tests := []struct {
			input    string
			expected entities.ChargeStatus
		}{
			{"succeeded", entities.Succeeded},
			{"pending", entities.Pending},
			{"failed", entities.Failed},
			{"refunded", entities.Refunded},
			{"unknown", entities.Unknown},
		}

		for _, tt := range tests {
			t.Run(tt.input, func(t *testing.T) {
				assert.Equal(t, tt.expected, mapStripeStatus(tt.input))
			})
		}
	})
}
