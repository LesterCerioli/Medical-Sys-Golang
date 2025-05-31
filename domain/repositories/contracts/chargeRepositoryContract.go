package contracts

import (
	"context"
	"medical-sas-api/domain/entities"
)

type ChargeRepositoryContract interface {
	Create(ctx context.Context, charge *entities.Charge) (*entities.Charge, error)
	FindByID(ctx context.Context, id string) (*entities.Charge, error)
	FindByStripeChargeID(ctx context.Context, stripeChargeID string) (*entities.Charge, error)
	Update(ctx context.Context, charge *entities.Charge) (*entities.Charge, error)
	GetByStatus(ctx context.Context, status entities.ChargeStatus) ([]*entities.Charge, error) // Added GetByStatus based on previous file version, adapted to entities.Charge
}
