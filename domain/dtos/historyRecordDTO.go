package domain

import (
	"time"

	"github.com/google/uuid"
)

// HistoryRecordDTO is used for representing historical data related to a medical record.
type HistoryRecordDTO struct {
	ID              uuid.UUID `json:"id"`
	MedicalRecordID uuid.UUID `json:"medical_record_id"`
	Action          string    `json:"action"`
	Details         string    `json:"details,omitempty"`
	Timestamp       time.Time `json:"timestamp"`
}
