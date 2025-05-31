package domain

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
