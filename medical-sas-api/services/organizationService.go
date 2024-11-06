package services

import (
	"medical-sas-api/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizationService struct {
	DB *gorm.DB
}

func (s *OrganizationService) CreateOrganization(name, address string) (*models.Organization, error) {
	org := models.Organization{
		ID:        uuid.New(),
		Name:      name,
		Address:   address,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.DB.Create(&org).Error
	return &org, err
}

func (s *OrganizationService) GetOrganizationByID(id uuid.UUID) (*models.Organization, error) {
	var org models.Organization
	err := s.DB.First(&org, "id = ?", id).Error
	return &org, err
}
