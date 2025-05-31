package contracts

import (
	"time"

	"github.com/google/uuid"
)

type AppointmentDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id" validate:"required"`
	PatientID      uuid.UUID `json:"patient_id" validate:"required"`
	UserID         uuid.UUID `json:"user_id" validate:"required"`
	DateTime       time.Time `json:"date_time" validate:"required"`
	Notes          string    `json:"notes,omitempty"`
	Status         string    `json:"status,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
type AppointmentServiceContract interface {
	Create(appointment AppointmentDTO) (uuid.UUID, error)
	Update(appointment AppointmentDTO) error
	FindByDateTime(dateTime time.Time) ([]AppointmentDTO, error)
	GetAll() ([]AppointmentDTO, error)
}
