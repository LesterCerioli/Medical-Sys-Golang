package contracts

import (
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(user *entities.User) error
	Update(user *entities.User) error
	Delete(userID uuid.UUID) error
	GetByID(userID uuid.UUID) (*entities.User, error)
	GetByEmail(email string) (*entities.User, error)
	GetAll(organizationID uuid.UUID) ([]entities.User, error)
	GetByRole(organizationID uuid.UUID, role string) ([]entities.User, error)
	GetByDateRange(organizationID uuid.UUID, startDate, endDate time.Time) ([]entities.User, error)
	GetByCreatedAt(createdAt time.Time) ([]entities.User, error)
	GetByUpdatedAt(updatedAt time.Time) ([]entities.User, error)
}
