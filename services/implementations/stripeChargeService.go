package implementations

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http" // Correctly imported to use url.Values
	"os"
	"strings"
)

type StripeChargeService struct {
	APIKey string
}

// NewStripeChargeService initializes a new StripeChargeService
func NewStripeChargeService() *StripeChargeService {
	apiKey := os.Getenv("STRIPE_API_KEY")
	if apiKey == "" {
		panic("API Key do Stripe não configurada")
	}
	return &StripeChargeService{
		APIKey: apiKey,
	}
}

// CreateCharge makes a POST request to Stripe's API to create a charge
func (s *StripeChargeService) CreateCharge(amount int64, currency, description string, cardDetails map[string]string) (map[string]interface{}, error) {
	url := "https://api.stripe.com/v1/charges"

	// Prepare the body of the request using url.Values
	data := url.Values{}
	data.Set("amount", fmt.Sprintf("%d", amount)) // Amount in cents
	data.Set("currency", currency)                // ISO currency code
	data.Set("description", description)          // Description of the charge
	data.Set("source", "")                        // Source will be filled below

	// Add card details directly to the source field
	cardData := url.Values{}
	cardData.Set("object", "card")
	cardData.Set("number", cardDetails["number"])
	cardData.Set("exp_month", cardDetails["exp_month"])
	cardData.Set("exp_year", cardDetails["exp_year"])
	cardData.Set("cvc", cardDetails["cvc"])

	data.Set("source", cardData.Encode())

	// Create a new POST request
	req, err := http.NewRequest("POST", url, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição HTTP: %w", err)
	}

	// Add necessary headers
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Make the HTTP request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao enviar requisição para Stripe: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler resposta: %w", err)
	}

	// Handle HTTP error responses
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("erro da API Stripe: %s", string(respBody))
	}

	// Parse the response into a map
	var result map[string]interface{}
	err = json.Unmarshal(respBody, &result)
	if err != nil {
		return nil, fmt.Errorf("erro ao desserializar resposta: %w", err)
	}

	return result, nil
}
