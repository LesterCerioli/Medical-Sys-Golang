package repositories

import (
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
)

// PatientRepository define os métodos necessários para manipulação de pacientes
type PatientRepository interface {
	// Create adiciona um novo paciente ao banco de dados
	Create(patient *entities.Patient) error

	// Update atualiza os dados de um paciente existente
	Update(patient *entities.Patient) error

	// Delete remove um paciente com base no ID
	Delete(patientID uuid.UUID) error

	// GetByCPF busca um paciente com base no CPF
	GetByCPF(cpf string) (*entities.Patient, error)

	// GetByName busca pacientes com base no nome
	GetByName(name string) ([]entities.Patient, error)

	// GetByDOB busca pacientes com base na data de nascimento
	GetByDOB(dob time.Time) ([]entities.Patient, error)

	// GetAll retorna todos os pacientes de uma organização
	GetAll(organizationID uuid.UUID) ([]entities.Patient, error)

	// GetByDateRange retorna pacientes criados em um intervalo de datas
	GetByDateRange(organizationID uuid.UUID, startDate, endDate time.Time) ([]entities.Patient, error)
}
