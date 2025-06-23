package contracts

import (
	domain "medical-sas-api/domain/dtos"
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
	StripeID      string
}

type ChargeServiceContract interface {
	CreateCharge(charge *domain.ChargeDTO) (*domain.ChargeDTO, error)
	GetChargesByStatus(status string) ([]domain.ChargeDTO, error)
	ProcessPayment(chargeID uuid.UUID, paymentMethod string) (*domain.ChargeDTO, error)
	CancelCharge(id uuid.UUID) error
}
