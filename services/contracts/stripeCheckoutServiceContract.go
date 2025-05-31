package contracts

import (
	"context"
)

type StripeCheckoutServiceContract interface {
	CreateSubscriptionCheckoutSession(
		ctx context.Context,
		customerID string,
		priceID string,
		successURL string,
		cancelURL string,
	) (string, error) // Retorna a URL da sessão ou erro

	// Validate Strupe evebts webhooks
	HandleWebhookEvent(ctx context.Context, payload []byte, signature string) error
}
