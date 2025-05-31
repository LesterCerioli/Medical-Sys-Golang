package domain

import (
	"time"

	"github.com/google/uuid"
)

type OrganizationDTO struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	CNPJ      string    `json:"cnpj"`
	EIN       string    `json:"ein"` // Novo campo CNPJ
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
