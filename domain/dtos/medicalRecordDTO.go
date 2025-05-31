package domain

import (
	"time"

	"github.com/google/uuid"
)

// MedicalRecordRequestDTO is used for creating or updating a medical record.
type MedicalRecordRequestDTO struct {
	PatientID uuid.UUID `json:"patient_id" validate:"required"`
	DoctorID  uuid.UUID `json:"doctor_id" validate:"required"`
	Diagnosis string    `json:"diagnosis" validate:"required"`
	Treatment string    `json:"treatment,omitempty"`
	Notes     string    `json:"notes,omitempty"`
}

// MedicalRecordResponseDTO is used for sending a medical record to the client.
type MedicalRecordResponseDTO struct {
	ID          uuid.UUID          `json:"id"`
	PatientID   uuid.UUID          `json:"patient_id"`
	PatientName string             `json:"patient_name"` // Include the patient's name
	DoctorID    uuid.UUID          `json:"doctor_id"`
	Diagnosis   string             `json:"diagnosis"`
	Treatment   string             `json:"treatment,omitempty"`
	Notes       string             `json:"notes,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	History     []HistoryRecordDTO `json:"history,omitempty"` // Embed history for complete view
}
