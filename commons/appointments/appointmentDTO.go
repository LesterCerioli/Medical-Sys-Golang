package appointments

import (
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
)

type AppointmentDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	PatientID      uuid.UUID `json:"patient_id"`
	UserID         uuid.UUID `json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Notes          string    `json:"notes"`
}

func (dto *AppointmentDTO) ToEntity(id uuid.UUID) entities.Appointment {
	return entities.Appointment{
		ID:             id,
		OrganizationID: dto.OrganizationID,
		PatientID:      dto.PatientID,
		UserID:         dto.UserID,
		CreatedAt:      dto.CreatedAt,
		UpdatedAt:      dto.UpdatedAt,
		Notes:          dto.Notes,
	}
}
