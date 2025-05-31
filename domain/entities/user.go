package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID             uuid.UUID    `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primary_key"`
	OrganizationID uuid.UUID    `json:"organization_id"`
	Organization   Organization `gorm:"foreignKey:OrganizationID"`
	Name           string       `json:"name"`
	Email          string       `json:"email"`
	Password       string       `json:"password"`
	Role           string       `json:"role"` // e.g., Admin, Doctor, Nurse
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}
