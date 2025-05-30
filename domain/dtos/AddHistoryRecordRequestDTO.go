package domain

import "github.com/google/uuid"

// AddHistoryRecordRequestDTO represents the request body for adding a history record.
type AddHistoryRecordRequestDTO struct {
	Action  string `json:"action" validate:"required"`
	Details string `json:"details" validate:"required"`
}
