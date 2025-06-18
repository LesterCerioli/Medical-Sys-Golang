package contracts

import (
	domain "medical-sas-api/domain/dtos"
	"time"

	"github.com/google/uuid"
)

type MedicalRecordRepositoryContract interface {
	Create(medicalRecord *domain.MedicalRecordRequestDTO) (*domain.MedicalRecordResponseDTO, error)
	GetByID(id uuid.UUID) (*domain.MedicalRecordResponseDTO, error)
	GetByPatientID(patientID uuid.UUID) ([]domain.MedicalRecordResponseDTO, error)
	GetByDoctorID(doctorID uuid.UUID) ([]domain.MedicalRecordResponseDTO, error)
	GetByDateRange(startDate, endDate time.Time) ([]domain.MedicalRecordResponseDTO, error)
	GetByPatientName(patientName string) ([]domain.MedicalRecordResponseDTO, error)
	Update(id uuid.UUID, record *domain.MedicalRecordRequestDTO) (*domain.MedicalRecordResponseDTO, error)
	Delete(id uuid.UUID) error
	GetWithHistory(patientID uuid.UUID) ([]domain.MedicalRecordResponseDTO, error)
}
