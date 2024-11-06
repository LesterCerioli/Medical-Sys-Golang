package services

import (
	"medical-sas-api/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AppointmentService struct {
	DB *gorm.DB
}

func (s *AppointmentService) CreateAppointment(organizationID, patientID, userID uuid.UUID, dateTime time.Time, notes string) (*models.Appointment, error) {
	appointment := models.Appointment{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		PatientID:      patientID,
		UserID:         userID,
		DateTime:       dateTime,
		Notes:          notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	err := s.DB.Create(&appointment).Error
	return &appointment, err
}

func (s *AppointmentService) GetAppointmentByID(id uuid.UUID) (*models.Appointment, error) {
	var appointment models.Appointment
	err := s.DB.First(&appointment, "id = ?", id).Error
	return &appointment, err
}
