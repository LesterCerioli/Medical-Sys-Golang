package services

import (
	"medical-sas-api/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserService struct {
	DB *gorm.DB
}

func (s *UserService) CreateUser(organizationID uuid.UUID, name, email, password, role string) (*models.User, error) {
	user := models.User{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		Name:           name,
		Email:          email,
		Password:       password,
		Role:           role,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	err := s.DB.Create(&user).Error
	return &user, err
}

func (s *UserService) GetUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	err := s.DB.First(&user, "id = ?", id).Error
	return &user, err
}
