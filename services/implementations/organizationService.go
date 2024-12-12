package implementations

import (
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizationService struct {
	DB *gorm.DB
}

func (s *OrganizationService) CreateOrganization(name, address string) (*entities.Organization, error) {
	organization := entities.Organization{
		ID:        uuid.New(),
		Name:      name,
		Address:   address,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.DB.Create(&organization).Error
	return &organization, err
}

// Define other methods for OrganizationService here
