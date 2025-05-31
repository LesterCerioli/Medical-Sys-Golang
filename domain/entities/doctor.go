package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Doctor struct {
	gorm.Model
	ID                uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID    uuid.UUID `json:"organization_id"`
	FullName          string    `json:"full_name" validate:"required"`
	ContactPhone      string    `json:"contact_phone" validate:"required"`
	CRMRegistry       string    `json:"crm_registry" validate:"required"`
	Specialization    string    `json:"specialization" validate:"required"`
	Address           string    `json:"address" validate:"required"`
	Identity          string    `json:"identity" validate:"required"`
	CPF               string    `json:"cpf" validate:"required"`
	DateOfBirth       time.Time `json:"date_of_birth" validate:"required"`
	InternalID        string    `json:"internal_id" gorm:"primaryKey;autoIncrement:false"`
	NPI               string    `json:"npi,omitempty" validate:"required_if=Country US,npi"`
	DEARegistration   string    `json:"dea_registration,omitempty" validate:"required_if=Country US,dea"`
	DEAIssueDate      time.Time `json:"dea_issue_date,omitempty" validate:"required_if=Country US"`
	DEAExpirationDate time.Time `json:"dea_expiration_date,omitempty" validate:"required_if=Country US,gtfield=DEAIssueDate"`
	SSN               string    `json:"ssn,omitempty" validate:"required_if=Country US,ssn"`
	EIN               string    `json:"ein,omitempty" validate:"required_if=Country US,ein"`
}
