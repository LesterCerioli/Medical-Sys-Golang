package implementations

import (
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PatientServiceImpl struct {
	patients []contracts.PatientDTO
	DB       *gorm.DB
}

func NewPatientService(db *gorm.DB) *PatientServiceImpl {
	return &PatientServiceImpl{DB: db}
}

func (ps *PatientServiceImpl) Create(patient contracts.PatientDTO) (uuid.UUID, error) {
	patient.ID = uuid.New()
	patient.CreatedAt = time.Now()
	patient.UpdatedAt = time.Now()

	ps.patients = append(ps.patients, patient)

	return patient.ID, nil
}
func (ps *PatientServiceImpl) GetPatientByCPF(cpf string) ([]contracts.PatientDTO, error) {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.CPF == cpf {
			result = append(result, patient)
		}
	}
	if len(result) == 0 {
		return nil, nil
	}
	return result, nil
}
func (ps *PatientServiceImpl) GetByName(name string) ([]contracts.PatientDTO, error) {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.Name == name {
			result = append(result, patient)
		}
	}
	return result, nil
}
func (ps *PatientServiceImpl) GetByDOB(dob time.Time) ([]contracts.PatientDTO, error) {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.DOB.Equal(dob) {
			result = append(result, patient)
		}
	}
	return result, nil
}
func (ps *PatientServiceImpl) GetByCreatedAt(createdAt time.Time) ([]contracts.PatientDTO, error) {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.CreatedAt.Equal(createdAt) {
			result = append(result, patient)
		}
	}
	return result, nil
}
func (ps *PatientServiceImpl) GetByUpdatedAt(updatedAt time.Time) []contracts.PatientDTO {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.UpdatedAt.Equal(updatedAt) {
			result = append(result, patient)
		}
	}
	return result
}
func (ps *PatientServiceImpl) GetPatientsList() ([]contracts.PatientDTO, error) {
	return ps.patients, nil
}
