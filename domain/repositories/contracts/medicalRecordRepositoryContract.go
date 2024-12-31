package contracts

import (
	"medical-sas-api/domain/entities"
	"time"
)

type MedicalRecordRepositoryContract interface {
	Create(medicalRecor *entities.MedicalRecord) error
	GetByCreatedAt(created_at time.Time) ([]entities.MedicalRecord, error)
}
