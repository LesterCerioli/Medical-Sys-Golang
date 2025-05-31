package implementations

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"medical-sas-api/domain/entities"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type StripeChargeService struct {
	APIKey     string
	LogService *LogServiceImpl
}

func NewStripeChargeService(logService *LogServiceImpl) *StripeChargeService {
	apiKey := os.Getenv("STRIPE_API_KEY")
	if apiKey == "" {
		logService.CreateLog(entities.Log{
			ServiceName:  "StripeChargeService",
			Status:       "error",
			ErrorDetails: "STRIPE_API_KEY não configurada",
		})
		panic("STRIPE_API_KEY não configurada")
	}
	return &StripeChargeService{
		APIKey:     apiKey,
		LogService: logService,
	}
}

func (s *StripeChargeService) CreateStripeCharge(amount int64, currency, description string, paymentMethodID string) (map[string]interface{}, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName: "StripeChargeService",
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
