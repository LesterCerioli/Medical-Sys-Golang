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
func NewMedicalRecordRepository(db *gorm.DB) contracts.MedicalRecordRepositoryContract {
	return &medicalRecordRepository{DB: db}
}
func (r *medicalRecordRepository) Create(medicalRecord *entities.MedicalRecord) error {
	return r.DB.Create(medicalRecord).Error
}
func (r *medicalRecordRepository) GetByCreatedAt(createdAt time.Time) ([]entities.MedicalRecord, error) {
	var records []entities.MedicalRecord
	err := r.DB.Where("created_at = ?", createdAt).Find(&records).Error
	return records, err
}
func (r *medicalRecordRepository) GetByID(id uuid.UUID) (*entities.MedicalRecord, error) {
	var record entities.MedicalRecord
	err := r.DB.First(&record, "id = ?", id).Error
	if err != nil {
		return nil, err // Handles ErrRecordNotFound as well
	}
	return &record, nil
}
func (r *medicalRecordRepository) Update(medicalRecord *entities.MedicalRecord) error {
	return r.DB.Save(medicalRecord).Error
}
