package domain

import (
	"time"

	"github.com/google/uuid"
)

// AppointmentDTO representa um agendamento no sistema
// @swagger:model
type AppointmentDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id" validate:"required"`
	Name           string    `json:"name" validate:"required"` // Nome do paciente
	DoctorName     string    `json:"doctor_name" validate:"required"`
	DateTime       time.Time `json:"date_time" validate:"required"`
	Notes          string    `json:"notes,omitempty"`
	Status         string    `json:"status,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
