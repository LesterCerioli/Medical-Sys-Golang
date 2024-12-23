package implementations

import (
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
)

type patientServiceImpl struct {
	patients []contracts.PatientDTO
}

func NewPatientService() contracts.PatientContractService {
	return &patientServiceImpl{
		patients: []contracts.PatientDTO{},
	}
}

func (ps *patientServiceImpl) Create(patient contracts.PatientDTO) (uuid.UUID, error) {
	patient.ID = uuid.New()
	patient.CreatedAt = time.Now()
	patient.UpdatedAt = time.Now()

	ps.patients = append(ps.patients, patient)

	return patient.ID, nil
}
func (ps *patientServiceImpl) GetPatientByCPF(cpf string) ([]contracts.PatientDTO, error) {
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
func (ps *patientServiceImpl) GetByName(name string) ([]contracts.PatientDTO, error) {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.Name == name {
			result = append(result, patient)
		}
	}
	return result, nil
}
func (ps *patientServiceImpl) GetByDOB(dob time.Time) ([]contracts.PatientDTO, error) {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.DOB.Equal(dob) {
			result = append(result, patient)
		}
	}
	return result, nil
}
func (ps *patientServiceImpl) GetByCreatedAt(createdAt time.Time) ([]contracts.PatientDTO, error) {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.CreatedAt.Equal(createdAt) {
			result = append(result, patient)
		}
	}
	return result, nil
}
func (ps *patientServiceImpl) GetByUpdatedAt(updatedAt time.Time) []contracts.PatientDTO {
	var result []contracts.PatientDTO
	for _, patient := range ps.patients {
		if patient.UpdatedAt.Equal(updatedAt) {
			result = append(result, patient)
		}
	}
	return result
}
func (ps *patientServiceImpl) GetPatientsList() ([]contracts.PatientDTO, error) {
	return ps.patients, nil
}
