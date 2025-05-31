package contracts

import (
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
)

// PatientRepository define os métodos necessários para manipulação de pacientes
type PatientRepository interface {
	Create(patient *entities.Patient) error

	Update(patient *entities.Patient) error

	Delete(patientID uuid.UUID) error

	GetByCPF(cpf string) (*entities.Patient, error)

	GetBySSN(ssn string) (*entities.Patient, error)

	GetByName(name string) ([]entities.Patient, error)

	GetByDOB(dob time.Time) ([]entities.Patient, error)

	GetAll(organizationID uuid.UUID) ([]entities.Patient, error)

	GetByDateRange(organizationID uuid.UUID, startDate, endDate time.Time) ([]entities.Patient, error)
}
