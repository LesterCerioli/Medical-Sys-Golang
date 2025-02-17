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

	var patient entities.Patient
	err := s.DB.Raw("SELECT id, name FROM patients WHERE name = ? LIMIT 1", appointment.Name).Scan(&patient).Error
	if err != nil || patient.ID == uuid.Nil {
		patient = entities.Patient{
			ID:   uuid.New(),
			Name: appointment.Name,
		}
		err = s.DB.Create(&patient).Error
		if err != nil {
			return uuid.Nil, err
		}
	}

	var doctor entities.Doctor
	err = s.DB.Raw("SELECT id, full_name FROM doctors WHERE full_name = ? LIMIT 1", appointment.DoctorName).Scan(&doctor).Error
	if err != nil || doctor.ID == uuid.Nil {
		return uuid.Nil, err
	}

	newAppointment := entities.Appointment{
		ID:             uuid.New(),
		OrganizationID: appointment.OrganizationID,
		PatientID:      patient.ID,
		UserID:         doctor.ID,
		DateTime:       appointment.DateTime,
		Status:         appointment.Status,
		Notes:          appointment.Notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	err = s.DB.Create(&newAppointment).Error
	if err != nil {
		return uuid.Nil, err
	}
	return newAppointment.ID, nil
}
func (s *AppointmentService) FindByName(name string) ([]contracts.AppointmentDTO, error) {
	var appointments []contracts.AppointmentDTO
	err := s.DB.Raw(`
		SELECT a.id, a.organization_id, p.name as name, d.full_name as doctor_name, a.date_time, a.status, a.notes, a.created_at, a.updated_at 
		FROM appointments a 
		JOIN patients p ON p.id = a.patient_id 
		JOIN doctors d ON d.id = a.user_id 
		WHERE p.name = ?`, name).Scan(&appointments).Error
	if err != nil {
		return nil, err
	}
	return appointments, nil
}
func (s *AppointmentService) FindByDoctorName(doctorName string) ([]contracts.AppointmentDTO, error) {
	var appointments []contracts.AppointmentDTO
	err := s.DB.Raw(`
		SELECT a.id, a.organization_id, p.name as name, d.full_name as doctor_name, a.date_time, a.status, a.notes, a.created_at, a.updated_at 
		FROM appointments a 
		JOIN patients p ON p.id = a.patient_id 
		JOIN doctors d ON d.id = a.user_id 
		WHERE d.full_name = ?`, doctorName).Scan(&appointments).Error
	if err != nil {
		return nil, err
	}
	return appointments, nil
}
func (s *AppointmentService) Update(appointment contracts.AppointmentDTO) error {
	return nil
}
func (s *AppointmentService) GetAll() ([]contracts.AppointmentDTO, error) {
	var appointments []contracts.AppointmentDTO
	err := s.DB.Raw(`
		SELECT a.id, a.organization_id, p.name as name, d.full_name as doctor_name, a.date_time, a.status, a.notes, a.created_at, a.updated_at 
		FROM appointments a 
		JOIN patients p ON p.id = a.patient_id 
		JOIN doctors d ON d.id = a.user_id`).Scan(&appointments).Error
	if err != nil {
		return nil, err
	}
	return appointments, nil
}
