package contracts

import (
	"context"
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
)

type ChargeServiceContract interface {
	CreateCharge(ctx context.Context, charge *entities.Charge) (*entities.Charge, error)
	GetChargeByID(ctx context.Context, id string) (*entities.Charge, error)
	GetChargeByStripeID(ctx context.Context, stripeChargeID string) (*entities.Charge, error)
	UpdateCharge(ctx context.Context, charge *entities.Charge) (*entities.Charge, error)

	GetChargesByStatus(ctx context.Context, status entities.ChargeStatus) ([]*entities.Charge, error)
	GetChargesCreatedBetween(ctx context.Context, from, to time.Time) ([]*entities.Charge, error)
	GetChargesUpdatedBetween(ctx context.Context, from, to time.Time) ([]*entities.Charge, error)

	ProcessPayment(ctx context.Context, chargeID uuid.UUID, paymentMethod string) (*entities.Charge, error)
	CancelCharge(ctx context.Context, id uuid.UUID) error
	MarkChargeAsPaid(ctx context.Context, id uuid.UUID) (*entities.Charge, error)
	RefundCharge(ctx context.Context, id uuid.UUID, amount float64) (*entities.Charge, error)
}
