package contracts

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionDTO struct {
	ID                 uuid.UUID  `json:"id"`
	SubscriptionNumber string     `json:"subscription_number"`
	OrganizationID     uuid.UUID  `json:"organization_id"`
	Plan               string     `json:"plan"`
	StartDate          time.Time  `json:"start_date"`
	EndDate            *time.Time `json:"end_date,omitempty"`
	Status             string     `json:"status"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type SubscriptionServiceContract interface {
	Create(subscription SubscriptionDTO) (uuid.UUID, error)
	GetBySubscriptionNumber(subscription_number string) (*SubscriptionDTO, error)
	GetByStartDate(start_date time.Time) ([]SubscriptionDTO, error)
	GetByEndDate(end_date time.Time) ([]SubscriptionDTO, error)
	GetByStatus(status string) ([]SubscriptionDTO, error)
	GetByCreatedAt(created_at time.Time) ([]SubscriptionDTO, error)
	GetByUpdatedAt(updated_at time.Time) ([]SubscriptionDTO, error)
}
