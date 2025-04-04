package implementations

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type StripeChargeService struct {
	APIKey string
}

func NewStripeChargeService() *StripeChargeService {
	apiKey := os.Getenv("STRIPE_API_KEY")
	if apiKey == "" {
		panic("STRIPE_API_KEY não configurada")
	}
	return &StripeChargeService{APIKey: apiKey}
}

func (s *StripeChargeService) CreateStripeCharge(amount int64, currency, description string, paymentMethodID string) (map[string]interface{}, error) {
	endpoint := "https://api.stripe.com/v1/charges"

	data := url.Values{}
	data.Set("amount", fmt.Sprintf("%d", amount))
	data.Set("currency", currency)
	data.Set("description", description)
	data.Set("source", paymentMethodID) // ID do método de pagamento

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao chamar API Stripe: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler resposta: %v", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("erro do Stripe: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("erro ao decodificar JSON: %v", err)
	}

	return result, nil
}
