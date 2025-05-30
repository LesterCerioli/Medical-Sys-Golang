package repositories

import (
	"fmt"
	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type historyMedicalRepository struct {
	DB *gorm.DB
}

// NewHistoryMedicalRepository creates a new instance of historyMedicalRepository
func NewHistoryMedicalRepository(db *gorm.DB) contracts.HistoryMedicalRepositoryContract {
	return &historyMedicalRepository{DB: db}
}

// Create creates a new history record
func (r *historyMedicalRepository) Create(historyRecord *entities.HistoryRecord) error {
	return r.DB.Create(historyRecord).Error
}

// GetByMedicalRecordID retrieves history records by their medical record ID
func (r *historyMedicalRepository) GetByMedicalRecordID(medicalRecordID string) ([]entities.HistoryRecord, error) {
	parsedUUID, err := uuid.Parse(medicalRecordID)
	if err != nil {
		return nil, fmt.Errorf("invalid medicalRecordID format: %w", err)
	}
	var records []entities.HistoryRecord
	err = r.DB.Where("medical_record_id = ?", parsedUUID).Find(&records).Error
	return records, err
}

// GetByTimestamp retrieves history records created within a specific timestamp range
func (r *historyMedicalRepository) GetByTimestamp(start time.Time, end time.Time) ([]entities.HistoryRecord, error) {
	var records []entities.HistoryRecord
	err := r.DB.Where("timestamp BETWEEN ? AND ?", start, end).Find(&records).Error
	return records, err
}

// DeleteByMedicalRecordID deletes history records by their medical record ID
func (r *historyMedicalRepository) DeleteByMedicalRecordID(medicalRecordID string) error {
	parsedUUID, err := uuid.Parse(medicalRecordID)
	if err != nil {
		return fmt.Errorf("invalid medicalRecordID format: %w", err)
	}
	return r.DB.Where("medical_record_id = ?", parsedUUID).Delete(&entities.HistoryRecord{}).Error
}
