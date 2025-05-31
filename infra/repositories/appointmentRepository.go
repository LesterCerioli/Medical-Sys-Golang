// appointment_repository.go
package repositories

import (
	"errors"
	"fmt"
	"medical-sas-api/domain/entities"
	repoContracts "medical-sas-api/domain/repositories/contracts" // Add this import
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormAppointmentRepository struct {
	db *gorm.DB
}

func NewAppointmentRepository(db *gorm.DB) *GormAppointmentRepository {
	return &GormAppointmentRepository{db: db}
}

func (r *GormAppointmentRepository) Create(appointment *entities.Appointment) error {
	if err := r.db.Create(appointment).Error; err != nil {
		return fmt.Errorf("failed to create appointment: %w", err)
	}
	return nil
}

func (r *GormAppointmentRepository) Update(id uuid.UUID, appointment *entities.Appointment) error {
	result := r.db.Model(&entities.Appointment{}).Where("id = ?", id).Updates(appointment)
	if result.Error != nil {
		return fmt.Errorf("failed to update appointment %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("appointment not found with ID %s", id)
	}
	return nil
}

func (r *GormAppointmentRepository) Delete(id uuid.UUID) error {
	result := r.db.Where("id = ?", id).Delete(&entities.Appointment{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete appointment %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("appointment not found with ID %s", id)
	}
	return nil
}

func (r *GormAppointmentRepository) ListByOrganization(organizationID uuid.UUID) ([]entities.Appointment, error) {
	var appointments []entities.Appointment
	if err := r.db.Where("organization_id = ?", organizationID).Find(&appointments).Error; err != nil {
		return nil, fmt.Errorf("failed to get appointments for organization %s: %w", organizationID, err)
	}
	return appointments, nil
}

func (r *GormAppointmentRepository) FindByDateTime(start time.Time, end time.Time) ([]entities.Appointment, error) {
	var appointments []entities.Appointment
	if err := r.db.Where("date_time BETWEEN ? AND ?", start, end).Find(&appointments).Error; err != nil {
		return nil, fmt.Errorf("failed to get appointments between %s and %s: %w", start, end, err)
	}
	return appointments, nil
}

// Additional methods
func (r *GormAppointmentRepository) GetByID(id uuid.UUID) (*entities.Appointment, error) {
	var appointment entities.Appointment
	if err := r.db.First(&appointment, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("appointment not found with ID %s", id)
		}
		return nil, fmt.Errorf("failed to get appointment %s: %w", id, err)
	}
	return &appointment, nil
}

var _ repoContracts.AppointmentRepository = &GormAppointmentRepository{}