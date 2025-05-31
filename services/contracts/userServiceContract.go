package contracts

import (
	"time"

	"github.com/google/uuid"
)

type UserDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	Role           string    `json:"role"` // e.g., Admin, Doctor, Nurse
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type UserServiceContract interface {
	Create(user UserDTO) (uuid.UUID, error)
	GetByEmail(email string) ([]UserDTO, error)
	GetByName(name string) ([]UserDTO, error)
	GetByRole(role string) ([]UserDTO, error)
	GetByCreatedAt(created_at time.Time) ([]UserDTO, error)
	GetByUpdatedAt(updated_at time.Time) ([]UserDTO, error)
}
