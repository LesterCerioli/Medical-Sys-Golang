package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Subscription struct {
	gorm.Model
	ID             uuid.UUID    `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primary_key"`
	OrganizationID uuid.UUID    `json:"organization_id" gorm:"type:uuid;not null"` // Relacionamento com Organization
	Organization   Organization `json:"organization" gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Plan           string       `json:"plan" gorm:"not null"`       // Nome ou tipo do plano de assinatura
	StartDate      time.Time    `json:"start_date" gorm:"not null"` // Data de início da assinatura
	EndDate        *time.Time   `json:"end_date"`                   // Data de término (opcional, caso seja uma assinatura recorrente)
	Status         string       `json:"status" gorm:"not null"`     // Ex.: "active", "expired", "cancelled"
	CreatedAt      time.Time    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time    `json:"updated_at" gorm:"autoUpdateTime"`
}
