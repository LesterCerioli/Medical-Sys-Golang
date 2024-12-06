package repositories

import (
	"time"

	"medical-sas-api/domain/entities"

	"github.com/google/uuid"
)

type AppointmentRepository interface {
	Create(appointment *entities.Appointment) error

	Update(id uuid.UUID, appointment *entities.Appointment) error

	Delete(id uuid.UUID) error

	ListByOrganization(organizationID uuid.UUID) ([]entities.Appointment, error)

	FindByDateRange(start time.Time, end time.Time) ([]entities.Appointment, error)
}
