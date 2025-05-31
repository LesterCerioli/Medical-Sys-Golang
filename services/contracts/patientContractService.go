package contracts

import (
	"time"

	"github.com/google/uuid"
)

type PatientDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	CPF            string    `json:"cpf"`
	SSN            string    `json:"ssn"`
	Name           string    `json:"name"`
	DOB            time.Time `json:"dob"`
	Gender         string    `json:"gender"`
	Address        string    `json:"address"`
	Contact        string    `json:"contact"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PatientContractService interface {
	Create(patient PatientDTO) (uuid.UUID, error)
	GetByName(name string) ([]PatientDTO, error)
	GetByCPF(cpf string) ([]PatientDTO, error)
	GetBySSN(ssn string) ([]PatientDTO, error)
	GetByDOB(dob time.Time) ([]PatientDTO, error)
	GetByCreatedAt(createdAt time.Time) ([]PatientDTO, error)
	GetByUpdatedAt(updatedAt time.Time) ([]PatientDTO, error)
	GetPatientsList() ([]PatientDTO, error)
}
