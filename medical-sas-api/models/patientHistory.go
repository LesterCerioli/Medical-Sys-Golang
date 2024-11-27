package models

import (
	"time"

	"github.com/google/uuid"
)

type PatientHistory struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primary_key"`
	PatientID   uuid.UUID `json:"patient_id"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
}
