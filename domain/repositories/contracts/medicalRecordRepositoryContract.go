package contracts

import (
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
)

type MedicalRecordRepositoryContract interface {
	Create(medicalRecor *entities.MedicalRecord) error
	GetByCreatedAt(created_at time.Time) ([]entities.MedicalRecord, error)
	GetByID(id uuid.UUID) (*entities.MedicalRecord, error)
	Update(medicalRecord *entities.MedicalRecord) error
}
