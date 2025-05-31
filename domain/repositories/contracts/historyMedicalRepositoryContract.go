package contracts

import (
	"medical-sas-api/domain/entities"

	"time"
)

// HistoryMedicalRepositoryContract defines the repository interface for managing medical record histories.
type HistoryMedicalRepositoryContract interface {
	// Create inserts a new history record for a medical record.
	Create(historyRecord *entities.HistoryRecord) error

	// GetByMedicalRecordID retrieves all history records for a given medical record ID.
	GetByMedicalRecordID(medicalRecordID string) ([]entities.HistoryRecord, error)

	// GetByTimestamp retrieves history records created within a specific timestamp range.
	GetByTimestamp(start time.Time, end time.Time) ([]entities.HistoryRecord, error)

	// DeleteByMedicalRecordID deletes all history records for a specific medical record ID.
	DeleteByMedicalRecordID(medicalRecordID string) error
}
