package implementations

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"medical-sas-api/domain/entities"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type StripeChargeService struct {
	apiKey        string
	chargeService *ChargeService
	httpClient    *http.Client
	logger        *log.Logger
}

func NewStripeChargeService(chargeService *ChargeService) *StripeChargeService {
	apiKey := os.Getenv("STRIPE_API_KEY")
	if apiKey == "" {
		log.Panic("STRIPE_API_KEY não configurada")
	}
	return &StripeChargeService{
		apiKey:        apiKey,
		chargeService: chargeService,
		httpClient:    &http.Client{Timeout: 30 * time.Second},
		logger:        log.New(os.Stdout, "STRIPE_SERVICE: ", log.LstdFlags|log.Lshortfile),
	}
}
func (s *StripeChargeService) CaptureCharge(ctx context.Context, chargeID string, params map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Printf("Capturando charge - ID: %s", chargeID)

	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s/capture", chargeID)
	data := url.Values{}
	for k, v := range params {
		data.Set(k, fmt.Sprintf("%v", v))
	}

	stripeData, err := s.makeStripeRequest(ctx, "POST", endpoint, data)
	if err != nil {
		s.logger.Printf("Falha ao capturar charge no Stripe: %v", err)
		return nil, err
	}

	// First get the charge from database
	charge, err := s.chargeService.GetChargeByStripeID(ctx, chargeID)
	if err != nil {
		s.logger.Printf("Charge capturada no Stripe mas falhou ao buscar no PostgreSQL - StripeID: %s, Erro: %v", chargeID, err)
		return stripeData, fmt.Errorf("charge capturada no Stripe mas falhou ao buscar no PostgreSQL: %w", err)
	}

	// Update the charge status
	charge.Status = mapStripeStatus(stripeData["status"].(string))
	if _, err := s.chargeService.UpdateCharge(ctx, charge); err != nil {
		s.logger.Printf("Charge capturada no Stripe mas falhou ao atualizar no PostgreSQL - StripeID: %s, Erro: %v", chargeID, err)
		return stripeData, fmt.Errorf("charge capturada no Stripe mas falhou ao atualizar no PostgreSQL: %w", err)
	}

	s.logger.Printf("Charge capturada com sucesso - ID: %s", chargeID)
	return stripeData, nil
}
func (s *StripeChargeService) SearchCharges(ctx context.Context, query string, paginationParams map[string]string) (map[string]interface{}, error) {
	s.logger.Printf("Buscando charges - Query: %s", query)

	endpoint := "https://api.stripe.com/v1/charges/search"
	data := url.Values{}
	data.Set("query", query)
	for k, v := range paginationParams {
		data.Set(k, v)
	}

	return s.makeStripeRequest(ctx, "GET", endpoint, data)
}
func (s *StripeChargeService) CreateCharge(ctx context.Context, amount int64, currency, source, description string) (map[string]interface{}, error) {
	s.logger.Printf("Iniciando criação de charge - Amount: %d, Currency: %s, Source: %s", amount, currency, source)

	stripeData, err := s.stripeCreateCharge(ctx, amount, currency, source, description)
	if err != nil {
		s.logger.Printf("Falha ao criar charge no Stripe: %v", err)
		return nil, err
	}
	s.logger.Printf("Charge criada no Stripe - ID: %s, Status: %s", stripeData["id"], stripeData["status"])

	charge := &entities.Charge{
		ID:             uuid.New(),
		Amount:         float64(stripeData["amount"].(int64)),
		Currency:       stripeData["currency"].(string),
		Description:    &description,
		PaymentMethod:  source,
		Status:         mapStripeStatus(stripeData["status"].(string)),
		StripeChargeID: stripeData["id"].(string),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if _, err := s.chargeService.CreateCharge(ctx, charge); err != nil {
		s.logger.Printf("Charge criada no Stripe mas falhou no PostgreSQL - StripeID: %s, Erro: %v", stripeData["id"], err)
		return stripeData, fmt.Errorf("cobrança criada no Stripe mas falhou no PostgreSQL: %w", err)
	}

	s.logger.Printf("Charge persistida com sucesso - ID: %s", charge.ID)
	return stripeData, nil
}

func (s *StripeChargeService) RetrieveCharge(ctx context.Context, chargeID string) (map[string]interface{}, error) {
	s.logger.Printf("Buscando charge - ID: %s", chargeID)

	// 1. Buscar no PostgreSQL primeiro
	charge, err := s.chargeService.GetChargeByStripeID(ctx, chargeID)
	if err != nil {
		s.logger.Printf("Falha ao buscar charge local - ID: %s, Erro: %v", chargeID, err)
		return nil, fmt.Errorf("falha ao buscar cobrança local: %w", err)
	}
	s.logger.Printf("Charge encontrada localmente - ID: %s, Status: %s", charge.ID, charge.Status)

	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s", chargeID)
	stripeData, err := s.makeStripeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		s.logger.Printf("Falha ao buscar charge no Stripe - ID: %s, Erro: %v", chargeID, err)
		return nil, err
	}

	s.logger.Printf("Charge recuperada do Stripe - ID: %s, Status: %s", stripeData["id"], stripeData["status"])
	return stripeData, nil
}

func (s *StripeChargeService) RefundCharge(ctx context.Context, chargeID string, amount int64) (map[string]interface{}, error) {
	s.logger.Printf("Iniciando reembolso - ChargeID: %s, Amount: %d", chargeID, amount)

	// 1. Buscar cobrança no PostgreSQL
	charge, err := s.chargeService.GetChargeByStripeID(ctx, chargeID)
	if err != nil {
		s.logger.Printf("Falha ao buscar charge para reembolso - ID: %s, Erro: %v", chargeID, err)
		return nil, fmt.Errorf("falha ao buscar cobrança: %w", err)
	}
	s.logger.Printf("Charge encontrada para reembolso - ID: %s, Status: %s", charge.ID, charge.Status)

	// 2. Processar reembolso no Stripe
	refundData, err := s.stripeCreateRefund(ctx, chargeID, amount)
	if err != nil {
		s.logger.Printf("Falha ao processar reembolso no Stripe - ChargeID: %s, Erro: %v", chargeID, err)
		return nil, err
	}
	s.logger.Printf("Reembolso processado no Stripe - RefundID: %s, Status: %s", refundData["id"], refundData["status"])

	// 3. Atualizar status no PostgreSQL
	_, err = s.chargeService.RefundCharge(ctx, charge.ID, float64(amount)/100)
	if err != nil {
		s.logger.Printf("Reembolso no Stripe OK mas falhou no PostgreSQL - ChargeID: %s, Erro: %v", charge.ID, err)
		return refundData, fmt.Errorf("reembolso processado no Stripe mas falhou no PostgreSQL: %w", err)
	}

	s.logger.Printf("Reembolso concluído com sucesso - ChargeID: %s", charge.ID)
	return refundData, nil
}

func (s *StripeChargeService) stripeCreateCharge(ctx context.Context, amount int64, currency, source, description string) (map[string]interface{}, error) {
	endpoint := "https://api.stripe.com/v1/charges"
	data := url.Values{}
	data.Set("amount", strconv.FormatInt(amount, 10))
	data.Set("currency", strings.ToLower(currency))
	data.Set("source", source)
	data.Set("description", description)

	s.logger.Printf("Criando charge no Stripe - Endpoint: %s", endpoint)
	return s.makeStripeRequest(ctx, "POST", endpoint, data)
}

func (s *StripeChargeService) stripeCreateRefund(ctx context.Context, chargeID string, amount int64) (map[string]interface{}, error) {
	endpoint := "https://api.stripe.com/v1/refunds"
	data := url.Values{}
	data.Set("charge", chargeID)
	if amount > 0 {
		data.Set("amount", strconv.FormatInt(amount, 10))
	}

	s.logger.Printf("Criando reembolso no Stripe - ChargeID: %s", chargeID)
	return s.makeStripeRequest(ctx, "POST", endpoint, data)
}

func (s *StripeChargeService) makeStripeRequest(ctx context.Context, method, endpoint string, data url.Values) (map[string]interface{}, error) {
	var reqBody io.Reader
	if data != nil {
		reqBody = strings.NewReader(data.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
	if err != nil {
		s.logger.Printf("Erro ao criar requisição para o Stripe - Endpoint: %s, Método: %s, Erro: %v", endpoint, method, err)
		return nil, fmt.Errorf("erro ao criar requisição: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	if data != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	s.logger.Printf("Enviando requisição para o Stripe - Endpoint: %s, Método: %s", endpoint, method)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		s.logger.Printf("Erro na requisição HTTP para o Stripe - Endpoint: %s, Erro: %v", endpoint, err)
		return nil, fmt.Errorf("erro na requisição HTTP: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		s.logger.Printf("Erro ao ler resposta do Stripe - Endpoint: %s, Erro: %v", endpoint, err)
		return nil, fmt.Errorf("erro ao ler resposta: %w", err)
	}

	if resp.StatusCode >= 400 {
		s.logger.Printf("Erro do Stripe - Status: %d, Resposta: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("erro do Stripe (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		s.logger.Printf("Erro ao decodificar JSON do Stripe - Resposta: %s, Erro: %v", string(body), err)
		return nil, fmt.Errorf("erro ao decodificar JSON: %w", err)
	}

	s.logger.Printf("Resposta do Stripe recebida com sucesso - Status: %d", resp.StatusCode)
	return result, nil
}

func (s *StripeChargeService) UpdateCharge(ctx context.Context, chargeID string, updateData map[string]string) (map[string]interface{}, error) {
	s.logger.Printf("Atualizando charge - ID: %s", chargeID)
	endpoint := fmt.Sprintf("https://api.stripe.com/v1/charges/%s", chargeID)
	data := url.Values{}
	for k, v := range updateData {
		data.Set(k, v)
	}
	return s.makeStripeRequest(ctx, "POST", endpoint, data)
}

func (s *StripeChargeService) ListAllCharges(ctx context.Context, params map[string]string) (map[string]interface{}, error) {
	s.logger.Printf("Listando todas as charges - Parâmetros: %v", params)
	endpoint := "https://api.stripe.com/v1/charges"
	data := url.Values{}
	for k, v := range params {
		data.Set(k, v)
	}
	return s.makeStripeRequest(ctx, "GET", endpoint, data)
}

func mapStripeStatus(stripeStatus string) entities.ChargeStatus {
	switch stripeStatus {
	case "succeeded":
		return entities.Succeeded
	case "pending":
		return entities.Pending
	case "failed":
		return entities.Failed
	case "refunded":
		return entities.Refunded
	default:
		return entities.Unknown
	}
}
