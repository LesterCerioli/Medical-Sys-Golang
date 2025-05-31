package contracts

import (
	"context"

	"medical-sas-api/domain/entities"

	"github.com/google/uuid"
)

type OrganizationRepository interface {
	Create(ctx context.Context, organization entities.Organization) (uuid.UUID, error)

	GetAll(ctx context.Context) ([]entities.Organization, error)

	GetByName(ctx context.Context, name string) ([]entities.Organization, error)

	GetBySubscription(ctx context.Context, subscriptionID uuid.UUID) ([]entities.Organization, error)

	GetByCNPJ(ctx context.Context, cnpj string) (*entities.Organization, error)

	GetByEIN(ctx context.Context, ein string) (*entities.Organization, error)

	Update(ctx context.Context, organization entities.Organization) error

	Delete(ctx context.Context, id uuid.UUID) error
}
