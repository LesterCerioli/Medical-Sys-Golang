package contracts

import (
	"time"

	"github.com/google/uuid"
)

// DTO atualizado para alinhar com a implementação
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

// Interface do serviço de agendamentos
type AppointmentServiceContract interface {
	Create(appointment AppointmentDTO) (uuid.UUID, error)
	Update(appointment AppointmentDTO) error
	FindByName(name string) ([]AppointmentDTO, error)             // Buscar por nome do paciente
	FindByDoctorName(doctorName string) ([]AppointmentDTO, error) // Buscar por nome do médico
	GetAll() ([]AppointmentDTO, error)
}
