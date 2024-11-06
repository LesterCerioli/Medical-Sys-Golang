package services

import (
	"medical-sas-api/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PatientService struct {
	DB *gorm.DB
}

func (s *PatientService) CreatePatient(organizationID uuid.UUID, name, gender, address, contact string, dob time.Time) (*models.Patient, error) {
	patient := models.Patient{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		Name:           name,
		DOB:            dob,
		Gender:         gender,
		Address:        address,
		Contact:        contact,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	err := s.DB.Create(&patient).Error
	return &patient, err
}

func (s *PatientService) GetPatientByID(id uuid.UUID) (*models.Patient, error) {
	var patient models.Patient
	err := s.DB.First(&patient, "id = ?", id).Error
	return &patient, err
}
