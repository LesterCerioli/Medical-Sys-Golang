package models

import (
	"time"

	"github.com/google/uuid"
)

type ErrorResponsePatientHistory struct {
	Error string `json:"error"`
}

type PatientHistory struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primary_key"`
	PatientID   uuid.UUID `json:"patient_id"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
}
