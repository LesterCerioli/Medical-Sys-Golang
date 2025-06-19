package contracts

import (
	domain "medical-sas-api/domain/dtos"

	"time"
)

type HistoryMedicalRepositoryContract interface {
	Create(historyRecord *domain.HistoryRecordDTO) error

	GetByMedicalRecordID(medicalRecordID string) ([]domain.HistoryRecordDTO, error)

	GetByTimestamp(start time.Time, end time.Time) ([]domain.HistoryRecordDTO, error)

	GetHistoryMedicalList(historymedical *domain.HistoryRecordDTO) ([]domain.HistoryRecordDTO, error)
}
