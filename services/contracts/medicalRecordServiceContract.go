package contracts

import (
	domain "medical-sas-api/domain/dtos"
	"time"

	"github.com/google/uuid"
)

type MedicalRecordRequestDTO struct {
	PatientID uuid.UUID `json:"patient_id" validate:"required"`
	DoctorID  uuid.UUID `json:"doctor_id" validate:"required"`
	Diagnosis string    `json:"diagnosis" validate:"required"`
	Treatment string    `json:"treatment,omitempty"`
	Notes     string    `json:"notes,omitempty"`
}

type MedicalRecordResponseDTO struct {
	ID          uuid.UUID          `json:"id"`
	PatientID   uuid.UUID          `json:"patient_id"`
	PatientName string             `json:"patient_name"`
	DoctorID    uuid.UUID          `json:"doctor_id"`
	Diagnosis   string             `json:"diagnosis"`
	Treatment   string             `json:"treatment,omitempty"`
	Notes       string             `json:"notes,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	History     []HistoryRecordDTO `json:"history,omitempty"`
}

// HistoryRecordDTO represents a record of changes or updates to a medical record.
type HistoryRecordDTO struct {
	Timestamp time.Time `json:"timestamp"`
	ChangedBy uuid.UUID `json:"changed_by"`
	Change    string    `json:"change"`
}

type MedicalRecordServiceContract interface {
	Create(domain.MedicalRecordRequestDTO) (uuid.UUID, error)
	GetByPatientName(patientName string) ([]domain.MedicalRecordResponseDTO, error)
	GetByCreatedAt(createdAt time.Time) ([]domain.MedicalRecordResponseDTO, error)
	GetByUpdatedAt(updatedAt time.Time) ([]domain.MedicalRecordResponseDTO, error)
	GetMedicalRecordList() ([]domain.MedicalRecordResponseDTO, error)
}
