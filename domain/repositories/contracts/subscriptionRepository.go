package contracts

import (
	"context"
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *entities.Subscription) error
	Update(ctx context.Context, subscription *entities.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByOrganizationID(ctx context.Context, organizationID uuid.UUID) ([]*entities.Subscription, error)
	FindActiveSubscriptions(ctx context.Context) ([]*entities.Subscription, error)
	FindExpiredSubscriptions(ctx context.Context, date time.Time) ([]*entities.Subscription, error)
}
