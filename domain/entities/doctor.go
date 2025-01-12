package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Doctor struct {
	gorm.Model
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID uuid.UUID `json:"organization_id"`
	FullName       string    `json:"full_name" validate:"required"`
	ContactPhone   string    `json:"contact_phone" validate:"required"`
	CRMRegistry    string    `json:"crm_registry" validate:"required"`
	Specialization string    `json:"specialization" validate:"required"`
	Address        string    `json:"address" validate:"required"`
	Identity       string    `json:"identity" validate:"required"`
	CPF            string    `json:"cpf" validate:"required"`
	DateOfBirth    time.Time `json:"date_of_birth" validate:"required"`
	InternalID     string    `json:"internal_id" gorm:"primaryKey;autoIncrement:false"`
}
