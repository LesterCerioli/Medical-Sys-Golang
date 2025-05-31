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

func (s *StripeChargeService) CreateStripeCharge(amount int64, currency, description string, sourceParam string, customer *string, receiptEmail *string, metadata map[string]string) (*entities.Charge, error) {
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
	data.Set("source", sourceParam) // Changed from paymentMethodID to sourceParam

	if customer != nil {
		data.Set("customer", *customer)
	}
	if receiptEmail != nil {
		data.Set("receipt_email", *receiptEmail)
	}
	if metadata != nil {
		for k, v := range metadata {
			data.Set(fmt.Sprintf("metadata[%s]", k), v)
		}
	}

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

	var charge entities.Charge // Changed from map[string]interface{} to entities.Charge
	if err := json.Unmarshal(body, &charge); err != nil { // Unmarshal into charge
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	// Updated LogDescription to include charge.ID
	logEntry.LogDescription = fmt.Sprintf("Cobrança criada com ID: %s - Valor: %d %s", charge.ID, amount, currency)
	s.LogService.CreateLog(logEntry)

	return &charge, nil // Return &charge
}

func (s *StripeChargeService) UpdateStripeCharge(
	chargeID string,
	description *string,
	metadata map[string]string,
	receiptEmail *string,
	customer *string,
	fraudDetailsUserReport *string, // Simplified to just user_report for this example
	shipping *entities.ShippingDetails,
) (*entities.Charge, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName: "StripeChargeService.UpdateStripeCharge", // More specific service name
		StartDate:   startTime,
		Status:      "pending",
		StartTimes:  1,
		InputPayload: map[string]interface{}{ // Log input parameters
			"chargeID":               chargeID,
			"description":            description,
			"metadata":               metadata,
			"receiptEmail":           receiptEmail,
			"customer":               customer,
			"fraudDetailsUserReport": fraudDetailsUserReport,
			"shipping":               shipping,
		},
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		// Log internally, but proceed with the operation for now
		fmt.Printf("Error creating initial log for UpdateStripeCharge: %v\n", err)
	}

	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s", chargeID)
	data := url.Values{}

	if description != nil {
		data.Set("description", *description)
	}
	if receiptEmail != nil {
		data.Set("receipt_email", *receiptEmail)
	}
	if customer != nil {
		data.Set("customer", *customer)
	}
	if fraudDetailsUserReport != nil {
		data.Set("fraud_details[user_report]", *fraudDetailsUserReport)
	}

	if metadata != nil {
		for k, v := range metadata {
			data.Set(fmt.Sprintf("metadata[%s]", k), v)
		}
	}

	if shipping != nil {
		if shipping.Name != nil {
			data.Set("shipping[name]", *shipping.Name)
		}
		if shipping.Phone != nil {
			data.Set("shipping[phone]", *shipping.Phone)
		}
		// Note: Stripe API docs mention carrier and tracking_number for shipping,
		// but these are usually set during creation or by Stripe, not typically updated directly on charge.
		// For this example, focusing on address parts.
		if shipping.Address != nil {
			if shipping.Address.Line1 != nil {
				data.Set("shipping[address][line1]", *shipping.Address.Line1)
			}
			if shipping.Address.Line2 != nil {
				data.Set("shipping[address][line2]", *shipping.Address.Line2)
			}
			if shipping.Address.City != nil {
				data.Set("shipping[address][city]", *shipping.Address.City)
			}
			if shipping.Address.State != nil {
				data.Set("shipping[address][state]", *shipping.Address.State)
			}
			if shipping.Address.PostalCode != nil {
				data.Set("shipping[address][postal_code]", *shipping.Address.PostalCode)
			}
			if shipping.Address.Country != nil {
				data.Set("shipping[address][country]", *shipping.Address.Country)
			}
		}
	}

	// Only proceed if there's actually data to update
	if len(data) == 0 {
		// No fields to update, perhaps return the charge as is or an error
		// For now, let's assume we should inform the caller.
		// However, Stripe might return an error if no params are sent.
		// To be safe, we can fetch the charge if no params given, or return error.
		// Let's return an error for now to indicate no update was attempted.
		err := fmt.Errorf("nenhum parâmetro fornecido para atualização")
		logEntry.Status = "error"
		logEntry.ErrorDetails = err.Error()
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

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

	var charge entities.Charge
	if err := json.Unmarshal(body, &charge); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Cobrança atualizada com ID: %s", charge.ID)
	s.LogService.CreateLog(logEntry)

	return &charge, nil
}

// stripeSearchChargeResponse is a local struct to parse the search results from Stripe API for charges.
type stripeSearchChargeResponse struct {
	Object     string             `json:"object"`      // Should be "search_result"
	Data       []entities.Charge  `json:"data"`
	HasMore    bool               `json:"has_more"`
	NextPage   *string            `json:"next_page"`   // Cursor for the next page
	URL        string             `json:"url"`
	TotalCount *int               `json:"total_count"` // Optional: total count of matching objects
}

func (s *StripeChargeService) SearchStripeCharges(
	searchQuery string,
	limit *int64,
	page *string, // Stripe's cursor for search results
) ([]entities.Charge, bool, *string, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName: "StripeChargeService.SearchStripeCharges",
		StartDate:   startTime,
		Status:      "pending",
		StartTimes:  1,
		InputPayload: map[string]interface{}{
			"searchQuery": searchQuery,
			"limit":       limit,
			"page":        page,
		},
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		fmt.Printf("Error creating initial log for SearchStripeCharges: %v\n", err)
	}

	baseEndpoint := "https://api.stripe.com/v1/charges/search"
	queryParams := url.Values{}
	queryParams.Set("query", searchQuery) // Mandatory query parameter

	if limit != nil {
		queryParams.Set("limit", fmt.Sprintf("%d", *limit))
	}
	if page != nil {
		queryParams.Set("page", *page)
	}

	fullURL := fmt.Sprintf("%s?%s", baseEndpoint, queryParams.Encode())

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, nil, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var searchResponse stripeSearchChargeResponse
	if err := json.Unmarshal(body, &searchResponse); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	nextPageLog := "nil"
	if searchResponse.NextPage != nil {
		nextPageLog = *searchResponse.NextPage
	}
	logEntry.LogDescription = fmt.Sprintf("Encontradas %d cobranças para a query '%s'. HasMore: %t, NextPage: %s", len(searchResponse.Data), searchQuery, searchResponse.HasMore, nextPageLog)
	s.LogService.CreateLog(logEntry)

	return searchResponse.Data, searchResponse.HasMore, searchResponse.NextPage, nil
}

func (s *StripeChargeService) CaptureStripeCharge(chargeID string, amountToCapture *int64) (*entities.Charge, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName: "StripeChargeService.CaptureStripeCharge",
		StartDate:   startTime,
		Status:      "pending",
		StartTimes:  1,
		InputPayload: map[string]interface{}{
			"chargeID":        chargeID,
			"amountToCapture": amountToCapture,
		},
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		fmt.Printf("Error creating initial log for CaptureStripeCharge: %v\n", err)
	}

	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s/capture", chargeID)
	data := url.Values{}

	if amountToCapture != nil {
		data.Set("amount", fmt.Sprintf("%d", *amountToCapture))
	}

	// If data is empty, Stripe captures the full amount by default.
	// So, we can proceed even if amountToCapture is nil.
	reqBody := strings.NewReader(data.Encode())
	if len(data) == 0 { // If no specific amount, send empty body for full capture.
		reqBody = nil
	}


	req, err := http.NewRequest("POST", endpoint, reqBody)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	if len(data) > 0 { // Set Content-Type only if there is a body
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

	var charge entities.Charge
	if err := json.Unmarshal(body, &charge); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Cobrança capturada com ID: %s. Valor capturado: %d", charge.ID, charge.AmountCaptured)
	s.LogService.CreateLog(logEntry)

	return &charge, nil
}

// stripeChargeListResponse is a local struct to parse the list response from Stripe API for charges.
type stripeChargeListResponse struct {
	Object  string             `json:"object"` // Should be "list"
	Data    []entities.Charge  `json:"data"`
	HasMore bool               `json:"has_more"`
	URL     string             `json:"url"`
	// Other potential fields like 'next_page', 'total_count' can be added if needed.
}

func (s *StripeChargeService) ListStripeCharges(
	limit *int64,
	startingAfter *string,
	endingBefore *string,
	customer *string,
) ([]entities.Charge, bool, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName: "StripeChargeService.ListStripeCharges",
		StartDate:   startTime,
		Status:      "pending",
		StartTimes:  1,
		InputPayload: map[string]interface{}{
			"limit":          limit,
			"startingAfter":  startingAfter,
			"endingBefore":   endingBefore,
			"customer":       customer,
		},
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		fmt.Printf("Error creating initial log for ListStripeCharges: %v\n", err)
	}

	baseEndpoint := "https://api.stripe.com/v1/charges"
	queryParams := url.Values{}

	if limit != nil {
		queryParams.Set("limit", fmt.Sprintf("%d", *limit))
	}
	if startingAfter != nil {
		queryParams.Set("starting_after", *startingAfter)
	}
	if endingBefore != nil {
		queryParams.Set("ending_before", *endingBefore)
	}
	if customer != nil {
		queryParams.Set("customer", *customer)
	}

	fullURL := baseEndpoint
	if len(queryParams) > 0 {
		fullURL = fmt.Sprintf("%s?%s", baseEndpoint, queryParams.Encode())
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, err
	}

	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro HTTP: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na leitura: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, err
	}

	if resp.StatusCode >= 400 {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro %d: %s", resp.StatusCode, string(body))
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var listResponse stripeChargeListResponse
	if err := json.Unmarshal(body, &listResponse); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, false, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Listadas %d cobranças. HasMore: %t", len(listResponse.Data), listResponse.HasMore)
	s.LogService.CreateLog(logEntry)

	return listResponse.Data, listResponse.HasMore, nil
}

func (s *StripeChargeService) RetrieveStripeCharge(chargeID string) (*entities.Charge, error) {
	startTime := time.Now()
	logEntry := entities.Log{
		ServiceName: "StripeChargeService.RetrieveStripeCharge",
		StartDate:   startTime,
		Status:      "pending",
		StartTimes:  1,
		InputPayload: map[string]interface{}{
			"chargeID": chargeID,
		},
	}

	if err := s.LogService.CreateLog(logEntry); err != nil {
		fmt.Printf("Error creating initial log for RetrieveStripeCharge: %v\n", err)
	}

	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s", chargeID)

	req, err := http.NewRequest("GET", endpoint, nil) // Using GET, no body
	if err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro na requisição: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	// Content-Type is typically not needed for GET requests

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

	var charge entities.Charge
	if err := json.Unmarshal(body, &charge); err != nil {
		logEntry.Status = "error"
		logEntry.ErrorDetails = fmt.Sprintf("Erro no JSON: %v", err)
		logEntry.DurationMs = time.Since(startTime).Milliseconds()
		s.LogService.CreateLog(logEntry)
		return nil, err
	}

	logEntry.Status = "success"
	logEntry.DurationMs = time.Since(startTime).Milliseconds()
	logEntry.LogDescription = fmt.Sprintf("Cobrança recuperada com ID: %s", charge.ID)
	s.LogService.CreateLog(logEntry)

	return &charge, nil
}
