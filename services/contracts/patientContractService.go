package contracts

import (
	"time"

	"github.com/google/uuid"
)

type PatientDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	CPF            string    `json:"cpf"`
	Name           string    `json:"name"`
	DOB            time.Time `json:"dob"`
	Gender         string    `json:"gender"`
	Address        string    `json:"address"`
	Contact        string    `json:"contact"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PatientContractService interface {
}
