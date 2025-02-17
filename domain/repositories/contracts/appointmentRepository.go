package contracts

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

	FindByPatientName(patientName string) ([]entities.Appointment, error)

	FindByDateTime(dateTime time.Time, end time.Time) ([]entities.Appointment, error)
}
