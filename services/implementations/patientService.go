package implementations

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var _ contracts.PatientContractService = (*PatientService)(nil)

type PatientService struct {
	DB *gorm.DB
}

func NewPatientService(db *gorm.DB) contracts.PatientContractService {
	return &PatientService{DB: db}
}
func (s *PatientService) Create(patient contracts.PatientDTO) (uuid.UUID, error) {
	newPatient := entities.Patient{
		ID:             patient.ID,
		OrganizationID: patient.OrganizationID,
		CPF:            patient.CPF,
		SSN:            patient.SSN,
		Name:           patient.Name,
		DOB:            patient.DOB,
		Gender:         patient.Gender,
		Address:        patient.Address,
		Contact:        patient.Contact,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.DB.Create(&newPatient).Error; err != nil {
		return uuid.Nil, err
	}
	return newPatient.ID, nil
}
func (s *PatientService) GetByName(name string) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("name = ?", name).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}
func (s *PatientService) GetByCPF(cpf string) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("cpf = ?", cpf).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}
func (s *PatientService) GetBySSN(ssn string) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("ssn = ?", ssn).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}
func (s *PatientService) GetByDOB(dob time.Time) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("dob = ?", dob).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}
func (s *PatientService) GetByCreatedAt(createdAt time.Time) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("created_at = ?", createdAt).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}
func (s *PatientService) GetByUpdatedAt(updatedAt time.Time) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("updated_at = ?", updatedAt).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}
func (s *PatientService) GetPatientsList() ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}
func mapPatientsToDTOs(patients []entities.Patient) []contracts.PatientDTO {
	result := make([]contracts.PatientDTO, len(patients))
	for i, p := range patients {
		result[i] = contracts.PatientDTO{
			ID:             p.ID,
			OrganizationID: p.OrganizationID,
			CPF:            p.CPF,
			Name:           p.Name,
			DOB:            p.DOB,
			Gender:         p.Gender,
			Address:        p.Address,
			Contact:        p.Contact,
			CreatedAt:      p.CreatedAt,
			UpdatedAt:      p.UpdatedAt,
		}
	}
	return result
}
