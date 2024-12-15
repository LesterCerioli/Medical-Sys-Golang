package implementations

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AppointmentService struct {
	DB *gorm.DB
}

func (s *AppointmentService) CreateAppointment(organizationID, patientID, userID uuid.UUID, dateTime time.Time, notes string) (*entities.Appointment, error) {
	appointment := entities.Appointment{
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
func (s *AppointmentService) FindByDateTime(dateTime time.Time) ([]contracts.AppointmentDTO, error) {
	var appointments []entities.Appointment
	err := s.DB.Where("date_time = ?", dateTime).Find(&appointments).Error
	if err != nil {
		return nil, err
	}
	result := make([]contracts.AppointmentDTO, len(appointments))
	for i, a := range appointments {
		result[i] = contracts.AppointmentDTO{
			ID:             a.ID,
			OrganizationID: a.OrganizationID,
			PatientID:      a.PatientID,
			UserID:         a.UserID,
			DateTime:       a.DateTime,
			Notes:          a.Notes,
			CreatedAt:      a.CreatedAt,
			UpdatedAt:      a.UpdatedAt,
		}
	}
	return result, nil
}
func (s *AppointmentService) GetAll() ([]contracts.AppointmentDTO, error) {
	var appointments []entities.Appointment
	err := s.DB.Find(&appointments).Error
	if err != nil {
		return nil, err
	}
	result := make([]contracts.AppointmentDTO, len(appointments))
	for i, a := range appointments {
		result[i] = contracts.AppointmentDTO{
			ID:             a.ID,
			OrganizationID: a.OrganizationID,
			PatientID:      a.PatientID,
			UserID:         a.UserID,
			DateTime:       a.DateTime,
			Notes:          a.Notes,
			CreatedAt:      a.CreatedAt,
			UpdatedAt:      a.UpdatedAt,
		}
	}
	return result, nil
}
