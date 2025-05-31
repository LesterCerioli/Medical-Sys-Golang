package implementations

import (
	"encoding/json"
	"fmt"
	"io" // Added io for io.Reader
	"io/ioutil"
	"medical-sas-api/domain/entities"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type OldStripeChargeService struct {
	APIKey     string
	LogService *LogServiceImpl
}

func NewOldStripeChargeService(logService *LogServiceImpl) *OldStripeChargeService {
	apiKey := os.Getenv("STRIPE_API_KEY")
	if apiKey == "" {
		logService.CreateLog(entities.Log{
			ServiceName:  "StripeChargeService",
			Status:       "error",
			ErrorDetails: "STRIPE_API_KEY não configurada",
		})
		panic("STRIPE_API_KEY não configurada")
	}
	return &OldStripeChargeService{
		APIKey:     apiKey,
		LogService: logService,
	}
}

// StripeService is a new service for interacting with the Stripe API.
type StripeService struct {
	apiKey     string
	LogService *LogServiceImpl
}

// NewStripeService creates a new instance of StripeService.
func NewStripeService(logService *LogServiceImpl) *StripeService {
	return &StripeService{
		apiKey:     "sk_test_Ho24N7La5CVDtbmpjc377lJI",
		LogService: logService,
	}
}

func (s *StripeService) CreateCharge(amount int64, currency, source, description string) (map[string]interface{}, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName: "StripeService",
		StartDate:   startTime,
		Status:      "pending",
		StartTimes:  1,
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		return nil, fmt.Errorf("erro ao registrar log inicial: %v", err)
	}

	endpoint := "https://api.stripe.com/v1/charges"
	data := url.Values{}
	data.Set("amount", fmt.Sprintf("%d", amount))
	data.Set("currency", currency)
	data.Set("description", description)
	data.Set("source", source)

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Cobrança criada - Valor: %d %s", amount, currency)
	s.LogService.CreateLog(logEntry)

	return result, nil
}

func (s *StripeService) RetrieveCharge(chargeID string) (map[string]interface{}, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName:  "StripeService",
		FunctionName: "RetrieveCharge",
		StartDate:    startTime,
		Status:       "pending",
		StartTimes:   1,
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		return nil, fmt.Errorf("erro ao registrar log inicial: %v", err)
	}

	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s", chargeID)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Cobrança recuperada - ID: %s", chargeID)
	s.LogService.CreateLog(logEntry)

	return result, nil
}

func (s *StripeService) UpdateCharge(chargeID string, updateData map[string]string) (map[string]interface{}, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName:  "StripeService",
		FunctionName: "UpdateCharge",
		StartDate:    startTime,
		Status:       "pending",
		StartTimes:   1,
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		return nil, fmt.Errorf("erro ao registrar log inicial: %v", err)
	}

	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s", chargeID)
	data := url.Values{}
	for key, value := range updateData {
		data.Set(key, value)
	}

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Cobrança atualizada - ID: %s", chargeID)
	s.LogService.CreateLog(logEntry)

	return result, nil
}

func (s *StripeService) ListAllCharges(params map[string]string) (map[string]interface{}, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName:  "StripeService",
		FunctionName: "ListAllCharges",
		StartDate:    startTime,
		Status:       "pending",
		StartTimes:   1,
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		return nil, fmt.Errorf("erro ao registrar log inicial: %v", err)
	}

	baseURL := "https://api.stripe.com/v1/charges"
	queryParams := url.Values{}
	if params != nil {
		for key, value := range params {
			if value != "" { // Ensure parameter has a value
				queryParams.Set(key, value)
			}
		}
	}

	endpoint := baseURL
	if len(queryParams) > 0 {
		endpoint = fmt.Sprintf("%s?%s", baseURL, queryParams.Encode())
	}

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = "Listagem de cobranças recuperada"
	if params != nil {
		logEntry.LogDescription += fmt.Sprintf(" com parâmetros: %v", params)
	}
	s.LogService.CreateLog(logEntry)

	return result, nil
}

func (s *StripeService) CaptureCharge(chargeID string, params map[string]interface{}) (map[string]interface{}, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName:  "StripeService",
		FunctionName: "CaptureCharge",
		StartDate:    startTime,
		Status:       "pending",
		StartTimes:   1,
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		return nil, fmt.Errorf("erro ao registrar log inicial: %v", err)
	}

	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s/capture", chargeID)

	var reqBody io.Reader
	data := url.Values{}

	if params != nil {
		if val, ok := params["amount"]; ok {
			if amount, ok := val.(int64); ok {
				data.Set("amount", fmt.Sprintf("%d", amount))
			}
		}
		if val, ok := params["application_fee_amount"]; ok {
			if appFee, ok := val.(int64); ok {
				data.Set("application_fee_amount", fmt.Sprintf("%d", appFee))
			}
		}
	}

	if len(data) > 0 {
		reqBody = strings.NewReader(data.Encode())
	}

	req, err := http.NewRequest("POST", endpoint, reqBody)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	if len(data) > 0 {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Cobrança capturada - ID: %s", chargeID)
	if len(data) > 0 {
		logEntry.LogDescription += fmt.Sprintf(" com parâmetros: %v", data)
	}
	s.LogService.CreateLog(logEntry)

	return result, nil
}

func (s *StripeService) SearchCharges(query string, paginationParams map[string]string) (map[string]interface{}, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName:  "StripeService",
		FunctionName: "SearchCharges",
		StartDate:    startTime,
		Status:       "pending",
		StartTimes:   1,
		Params:       fmt.Sprintf("Query: %s, Pagination: %v", query, paginationParams),
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		return nil, fmt.Errorf("erro ao registrar log inicial: %v", err)
	}

	baseURL := "https://api.stripe.com/v1/charges/search"
	requestParams := url.Values{}
	requestParams.Set("query", query) // Query is mandatory and URL-encoded by net/url automatically

	if paginationParams != nil {
		for key, value := range paginationParams {
			if value != "" {
				requestParams.Set(key, value)
			}
		}
	}

	endpoint := fmt.Sprintf("%s?%s", baseURL, requestParams.Encode())

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Pesquisa de cobranças realizada para query: '%s'", query)
	if paginationParams != nil && len(paginationParams) > 0 {
		logEntry.LogDescription += fmt.Sprintf(" com paginação: %v", paginationParams)
	}
	s.LogService.CreateLog(logEntry)

	return result, nil
}

func (s *OldStripeChargeService) CreateStripeCharge(amount int64, currency, description string, paymentMethodID string) (map[string]interface{}, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName: "OldStripeChargeService",
		StartDate:   startTime,
		Status:      "pending",
		StartTimes:  1,
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		return nil, fmt.Errorf("erro ao registrar log inicial: %v", err)
	}

	endpoint := "https://api.stripe.com/v1/charges"
	data := url.Values{}
	data.Set("amount", fmt.Sprintf("%d", amount))
	data.Set("currency", currency)
	data.Set("description", description)
	data.Set("source", paymentMethodID)

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Cobrança criada - Valor: %d %s", amount, currency)
	s.LogService.CreateLog(logEntry)

	return result, nil
}
