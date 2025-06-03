package contracts

import (
	"context"
	"medical-sas-api/domain/entities"
	"time"
)

type ChargeRepositoryContract interface {
	Create(ctx context.Context, charge *entities.Charge) (*entities.Charge, error)
	FindByID(ctx context.Context, id string) (*entities.Charge, error)
	FindByStripeChargeID(ctx context.Context, stripeChargeID string) (*entities.Charge, error)
	Update(ctx context.Context, charge *entities.Charge) (*entities.Charge, error)
	GetByStatus(ctx context.Context, status entities.ChargeStatus) ([]*entities.Charge, error)
	FindByCreatedAt(ctx context.Context, from, to time.Time) ([]*entities.Charge, error)
	FindByUpdatedAt(ctx context.Context, from, to time.Time) ([]*entities.Charge, error)
}
