package contracts

import (
	"time"

	"github.com/google/uuid"
)

type DoctorDTO struct {
	ID             uuid.UUID `json:"id"`
	FullName       string    `json:"full_name" validate:"required"`
	ContactPhone   string    `json:"contact_phone" validate:"required"`
	CRMRegistry    string    `json:"crm_registry" validate:"required"`
	Specialization string    `json:"specialization" validate:"required"`
	Address        string    `json:"address" validate:"required"`
	Identity       string    `json:"identity" validate:"required"`
	CPF            string    `json:"cpf" validate:"required"`
	DateOfBirth    time.Time `json:"date_of_birth" validate:"required"`
}

type DoctorServiceContract interface {
	Create(doctor DoctorDTO) (uuid.UUID, error)
	GetByFullName(full_name string) ([]DoctorDTO, error)
	GetByCRMRegistry(crm_registry string) ([]DoctorDTO, error)
	GetBySpecialization(specialization string) ([]DoctorDTO, error)
	GetByCPF(cpf string) ([]DoctorDTO, error)
	GetDoctirList() ([]DoctorDTO, error)
}
