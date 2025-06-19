package repositories

import (
	domain "medical-sas-api/domain/dtos"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MedicalRecordRepository struct {
	DB *gorm.DB
}

func NewMedicalRecordRepository(db *gorm.DB) *MedicalRecordRepository {
	return &MedicalRecordRepository{DB: db}
}

func (r *MedicalRecordRepository) Create(medicalRecord *domain.MedicalRecordRequestDTO) (*domain.MedicalRecordResponseDTO, error) {

	dbRecord := struct {
		domain.MedicalRecordRequestDTO
		ID uuid.UUID `gorm:"primaryKey"`
	}{
		MedicalRecordRequestDTO: *medicalRecord,
		ID:                      uuid.New(), // Generate new UUID
	}

	err := r.DB.Create(&dbRecord).Error
	if err != nil {
		return nil, err
	}

	var response domain.MedicalRecordResponseDTO
	err = r.DB.Table("medical_records"). // Use your actual table name
						Where("id = ?", dbRecord.ID).
						First(&response).Error

	return &response, err
}
func (r *MedicalRecordRepository) GetByID(id uuid.UUID) (*domain.MedicalRecordResponseDTO, error) {
	var record domain.MedicalRecordResponseDTO
	err := r.DB.Where("id = ?", id).First(&record).Error
	return &record, err
}

func (r *MedicalRecordRepository) GetByPatientID(patientID uuid.UUID) ([]domain.MedicalRecordResponseDTO, error) {
	var records []domain.MedicalRecordResponseDTO
	err := r.DB.Where("patient_id = ?", patientID).Find(&records).Error
	return records, err
}

func (r *MedicalRecordRepository) GetByDoctorID(doctorID uuid.UUID) ([]domain.MedicalRecordResponseDTO, error) {
	var records []domain.MedicalRecordResponseDTO
	err := r.DB.Where("doctor_id = ?", doctorID).Find(&records).Error
	return records, err
}

func (r *MedicalRecordRepository) GetByDateRange(startDate, endDate time.Time) ([]domain.MedicalRecordResponseDTO, error) {
	var records []domain.MedicalRecordResponseDTO
	err := r.DB.Where("created_at BETWEEN ? AND ?", startDate, endDate).Find(&records).Error
	return records, err
}

func (r *MedicalRecordRepository) GetByPatientName(patientName string) ([]domain.MedicalRecordResponseDTO, error) {
	var records []domain.MedicalRecordResponseDTO
	err := r.DB.Where("patient_name LIKE ?", "%"+patientName+"%").Find(&records).Error
	return records, err
}

func (r *MedicalRecordRepository) Update(id uuid.UUID, record *domain.MedicalRecordRequestDTO) (*domain.MedicalRecordResponseDTO, error) {
	var response domain.MedicalRecordResponseDTO

	err := r.DB.Model(&domain.MedicalRecordRequestDTO{}).
		Where("id = ?", id).
		Updates(record).Error
	if err != nil {
		return nil, err
	}

	err = r.DB.Where("id = ?", id).First(&response).Error
	return &response, err
}

func (r *MedicalRecordRepository) Delete(id uuid.UUID) error {
	return r.DB.Where("id = ?", id).Delete(&domain.MedicalRecordResponseDTO{}).Error
}

func (r *MedicalRecordRepository) GetWithHistory(patientID uuid.UUID) ([]domain.MedicalRecordResponseDTO, error) {
	var records []domain.MedicalRecordResponseDTO

	err := r.DB.Where("patient_id = ?", patientID).Find(&records).Error
	if err != nil {
		return nil, err
	}

	for i := range records {
		var history []domain.HistoryRecordDTO
		err = r.DB.Where("medical_record_id = ?", records[i].ID).Find(&history).Error
		if err != nil {
			return nil, err
		}
		records[i].History = history
	}

	return records, nil
}
