package models

import (
	"time"

	"github.com/google/uuid"
)

type Patient struct {
	ID             uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primary_key"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Name           string    `json:"name"`
	DOB            time.Time `json:"dob"`
	Gender         string    `json:"gender"`
	Address        string    `json:"address"`
	Contact        string    `json:"contact"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
