package repositories

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type medicalRecordRepository struct {
	DB *gorm.DB
}

// NewMedicalRecordRepository creates a new instance of medicalRecordRepository
func NewMedicalRecordRepository(db *gorm.DB) contracts.MedicalRecordRepositoryContract {
	return &medicalRecordRepository{DB: db}
}

// Create creates a new medical record
func (r *medicalRecordRepository) Create(medicalRecord *entities.MedicalRecord) error {
	return r.DB.Create(medicalRecord).Error
}

// GetByCreatedAt retrieves medical records by their creation timestamp
func (r *medicalRecordRepository) GetByCreatedAt(createdAt time.Time) ([]entities.MedicalRecord, error) {
	var records []entities.MedicalRecord
	err := r.DB.Where("created_at = ?", createdAt).Find(&records).Error
	return records, err
}

// GetByID retrieves a medical record by its ID
func (r *medicalRecordRepository) GetByID(id uuid.UUID) (*entities.MedicalRecord, error) {
	var record entities.MedicalRecord
	err := r.DB.First(&record, "id = ?", id).Error
	if err != nil {
		return nil, err // Handles ErrRecordNotFound as well
	}
	return &record, nil
}

// Update updates an existing medical record
func (r *medicalRecordRepository) Update(medicalRecord *entities.MedicalRecord) error {
	return r.DB.Save(medicalRecord).Error
}
