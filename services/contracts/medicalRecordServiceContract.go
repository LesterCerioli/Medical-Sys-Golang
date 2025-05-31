package contracts

import (
	domain "medical-sas-api/domain/dtos"
	"time"

	"github.com/google/uuid"
)

type MedicalRecordServiceContract interface {
	Create(domain.MedicalRecordRequestDTO) (uuid.UUID, error)
	GetByPatientName(patientName string) ([]domain.MedicalRecordResponseDTO, error)
	GetByCreatedAt(createdAt time.Time) ([]domain.MedicalRecordResponseDTO, error)
	GetByUpdatedAt(updatedAt time.Time) ([]domain.MedicalRecordResponseDTO, error)
	GetMedicalRecordList() ([]domain.MedicalRecordResponseDTO, error)
	GetMedicalRecordByID(id uuid.UUID) (*domain.MedicalRecordResponseDTO, error)
	AddConsultationToMedicalRecord(recordID uuid.UUID, request domain.AddHistoryRecordRequestDTO) (*domain.HistoryRecordDTO, error)
}
