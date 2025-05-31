package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type HistoryRecord struct {
	gorm.Model
	ID              uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	MedicalRecordID uuid.UUID `gorm:"type:uuid;not null" json:"medical_record_id"`
	Action          string    `gorm:"type:varchar(255);not null" json:"action"`
	Details         string    `gorm:"type:text" json:"details"`
	Timestamp       time.Time `gorm:"type:timestamp;default:current_timestamp" json:"timestamp"`
}
