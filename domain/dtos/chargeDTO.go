package domain

import (
	"time"

	"github.com/google/uuid"
)

type ChargeDTO struct {
	ID            uuid.UUID `json:"id"`
	Amount        float64   `json:"amount"`
	Currency      string    `json:"currency"`
	Description   *string   `json:"description,omitempty"`
	PaymentMethod string    `json:"payment_method"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	StripeID      string    `json:"stripe_id"`
}
