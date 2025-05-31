package implementations

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var _ contracts.AppointmentServiceContract = (*AppointmentService)(nil)

type AppointmentService struct {
	DB *gorm.DB
}

func NewAppointmentService(db *gorm.DB) contracts.AppointmentServiceContract {
	return &AppointmentService{DB: db}
}

func (s *AppointmentService) Create(appointment contracts.AppointmentDTO) (uuid.UUID, error) {
	newAppointment := entities.Appointment{
		ID:             uuid.New(),
		OrganizationID: appointment.OrganizationID,
		PatientID:      appointment.PatientID,
		UserID:         appointment.UserID,
		DateTime:       appointment.DateTime,
		Status:         appointment.Status,
		Notes:          appointment.Notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	err := s.DB.Create(&newAppointment).Error
	if err != nil {
		return uuid.Nil, err
	}
	return newAppointment.ID, nil
}

func (s *AppointmentService) Update(appointment contracts.AppointmentDTO) error {
	existingAppointment := entities.Appointment{}
	err := s.DB.Where("id = ?", appointment.ID).First(&existingAppointment).Error
	if err != nil {
		return err
	}

	existingAppointment.OrganizationID = appointment.OrganizationID
	existingAppointment.PatientID = appointment.PatientID
	existingAppointment.UserID = appointment.UserID
	existingAppointment.DateTime = appointment.DateTime
	existingAppointment.Notes = appointment.Notes
	existingAppointment.Status = appointment.Status
	existingAppointment.UpdatedAt = time.Now()

	return s.DB.Save(&existingAppointment).Error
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
			Status:         a.Status,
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
			Status:         a.Status,
			Notes:          a.Notes,
			CreatedAt:      a.CreatedAt,
			UpdatedAt:      a.UpdatedAt,
		}
	}
	return result, nil
}
