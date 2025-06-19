package repositories

import (
	domain "medical-sas-api/domain/dtos"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type HistoryMedicalRepository struct {
	DB *gorm.DB
}

func NewHistoryMedicalRepository(db *gorm.DB) *HistoryMedicalRepository {
	return &HistoryMedicalRepository{DB: db}
}
func (r *HistoryMedicalRepository) Create9(historyRecord *domain.HistoryRecordDTO) error {
	return r.DB.Create(historyRecord).Error

}
func (r *HistoryMedicalRepository) GetByMedicalRecordID(medicalRecordID string) ([]domain.HistoryRecordDTO, error) {
	var records []domain.HistoryRecordDTO
	err := r.DB.Where("medical_record_id = ?", medicalRecordID).Find(&records).Error
	return records, err
}

func (r *HistoryMedicalRepository) GetByTimestamp(start time.Time, end time.Time) ([]domain.HistoryRecordDTO, error) {
	var records []domain.HistoryRecordDTO
	err := r.DB.Where("timestamp BETWEEN ? AND ?", start, end).Find(&records).Error
	return records, err
}

func (r *HistoryMedicalRepository) GetHistoryMedicalList(historymedical *domain.HistoryRecordDTO) ([]domain.HistoryRecordDTO, error) {
	var records []domain.HistoryRecordDTO
	query := r.DB.Model(&domain.HistoryRecordDTO{})

	if historymedical.MedicalRecordID != uuid.Nil {
		query = query.Where("medical_record_id = ?", historymedical.MedicalRecordID)
	}
	if !historymedical.Timestamp.IsZero() {
		query = query.Where("timestamp = ?", historymedical.Timestamp)
	}
	if historymedical.Action != "" {
		query = query.Where("action = ?", historymedical.Action)
	}
	if historymedical.Details != "" {
		query = query.Where("details = ?", historymedical.Details)
	}

	err := query.Find(&records).Error
	return records, err
}
