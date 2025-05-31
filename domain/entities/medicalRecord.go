package entities

import (
	"time"

	"github.com/google/uuid"
)

type MedicalRecord struct {
	ID             uuid.UUID       `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	PatientID      uuid.UUID       `gorm:"type:uuid;not null" json:"patient_id"` // Foreign key to Patient
	OrganizationID uuid.UUID       `json:"organization_id"`
	PatientName    string          `gorm:"-" json:"patient_name"`
	DoctorID       uuid.UUID       `gorm:"type:uuid;not null" json:"doctor_id"` // Foreign key to Doctor
	Diagnosis      string          `gorm:"type:text;not null" json:"diagnosis"` // Diagnosis details
	Treatment      string          `gorm:"type:text" json:"treatment"`          // Treatment details
	Notes          string          `gorm:"type:text" json:"notes"`              // Additional notes
	CreatedAt      time.Time       `gorm:"type:timestamp;default:current_timestamp" json:"created_at"`
	UpdatedAt      time.Time       `gorm:"type:timestamp;default:current_timestamp" json:"updated_at"`
	HistoryRecord  []HistoryRecord `gorm:"foreignKey:MedicalRecordID;constraint:OnDelete:CASCADE" json:"historyrecord"`
}
