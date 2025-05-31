package entities

import (
	"time"

	"github.com/google/uuid"
)

type LogLevel string

const (
	LogLevelSuccess LogLevel = "success"
	LogLevelFailure LogLevel = "failure"
)

type Log struct {
	ID             uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primary_key" json:"id"`
	ServiceName    string    `json:"service_name"`
	StartDate      time.Time `json:"start_date"`
	StartTimes     int       `json:"start_times_running"`
	DurationMs     int64     `json:"duration_ms"`
	Status         LogLevel  `json:"status"`
	LogDescription string    `json:"log_description"`
	ErrorDetails   string    `json:"error_details,omitempty"`
}
