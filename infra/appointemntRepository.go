package repositories

import (
	"time"

	"medical-sas-api/domain/entities"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AppointmentRepository define os métodos que o repositório deve implementar.
type AppointmentRepository interface {
	Create(appointment *entities.Appointment) error
	Update(id uuid.UUID, appointment *entities.Appointment) error
	Delete(id uuid.UUID) error
	GetByID(id uuid.UUID) (*entities.Appointment, error)
	ListByOrganization(organizationID uuid.UUID) ([]entities.Appointment, error)
	FindByDateRange(start time.Time, end time.Time) ([]entities.Appointment, error)
}

type appointmentRepositoryImpl struct {
	db *gorm.DB
}

func NewAppointmentRepository(db *gorm.DB) AppointmentRepository {
	return &appointmentRepositoryImpl{db: db}
}

func (r *appointmentRepositoryImpl) Create(appointment *entities.Appointment) error {
	return r.db.Create(appointment).Error
}

func (r *appointmentRepositoryImpl) Update(id uuid.UUID, appointment *entities.Appointment) error {
	return r.db.Model(&entities.Appointment{}).Where("id = ?", id).Updates(appointment).Error
}

func (r *appointmentRepositoryImpl) Delete(id uuid.UUID) error {
	return r.db.Delete(&entities.Appointment{}, "id = ?", id).Error
}

func (r *appointmentRepositoryImpl) GetByID(id uuid.UUID) (*entities.Appointment, error) {
	var appointment entities.Appointment
	err := r.db.First(&appointment, "id = ?", id).Error
	return &appointment, err
}

func (r *appointmentRepositoryImpl) ListByOrganization(organizationID uuid.UUID) ([]entities.Appointment, error) {
	var appointments []entities.Appointment
	err := r.db.Where("organization_id = ?", organizationID).Find(&appointments).Error
	return appointments, err
}

func (r *appointmentRepositoryImpl) FindByDateRange(start time.Time, end time.Time) ([]entities.Appointment, error) {
	var appointments []entities.Appointment
	err := r.db.Where("date_time BETWEEN ? AND ?", start, end).Find(&appointments).Error
	return appointments, err
}
