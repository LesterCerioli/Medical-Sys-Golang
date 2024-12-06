package entities

import (
	"time"

	"github.com/google/uuid"
)

type Organization struct {
	ID            uuid.UUID      `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primary_key"`
	Name          string         `json:"name"`
	Address       string         `json:"address"`
	Subscriptions []Subscription `json:"subscriptions" gorm:"foreignKey:OrganizationID"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}
