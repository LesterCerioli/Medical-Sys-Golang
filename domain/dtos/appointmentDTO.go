package domain

import (
	"time"

	"github.com/google/uuid"
)

type AppointmentDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	PatientID      uuid.UUID `json:"patient_id"`
	UserID         uuid.UUID `json:"user_id"`
	DateTime       time.Time `json:"date_time"`
	Notes          string    `json:"notes"`
	Status         string    `json:"staus"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
