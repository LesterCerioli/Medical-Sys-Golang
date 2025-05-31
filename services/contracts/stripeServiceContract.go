package contracts

type StripeIntegrationContract interface {
	// CreateCharge envia uma solicitação para criar uma cobrança
	CreateCharge(amount int64, currency, description, paymentMethod string) (map[string]interface{}, error)

	// RetrieveCharge busca uma cobrança existente por ID
	RetrieveCharge(chargeID string) (map[string]interface{}, error)

	// RefundCharge executa um reembolso parcial ou total de uma cobrança
	RefundCharge(chargeID string, amount int64) (map[string]interface{}, error)
}
