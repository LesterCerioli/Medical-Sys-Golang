package implementations

import (
	"errors"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userServiceImpl struct {
	DB *gorm.DB
}

// Ensures that userServiceImpl implements UserServiceContract
var _ contracts.UserServiceContract = &userServiceImpl{}

// Constructor for UserService
func NewUserService(db *gorm.DB) contracts.UserServiceContract {
	return &userServiceImpl{
		DB: db,
	}
}

// Create a new user
func (s *userServiceImpl) Create(user contracts.UserDTO) (uuid.UUID, error) {
	if user.Name == "" || user.Email == "" || user.Role == "" {
		return uuid.Nil, errors.New("missing required fields: name, email, or role")
	}

	// Check for duplicate in the database
	existingUser := contracts.UserDTO{}
	if err := s.DB.Where("email = ?", user.Email).First(&existingUser).Error; err == nil {
		return uuid.Nil, errors.New("email already exists")
	}

	// Create a new user
	user.ID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	if err := s.DB.Create(&user).Error; err != nil {
		return uuid.Nil, err
	}
	return user.ID, nil
}

// Retrieve users by email
func (s *userServiceImpl) GetByEmail(email string) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("email = ?", email).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

// Retrieve users by name
func (s *userServiceImpl) GetByName(name string) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("name = ?", name).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

// Retrieve users by role
func (s *userServiceImpl) GetByRole(role string) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("role = ?", role).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

// Retrieve users by creation date
func (s *userServiceImpl) GetByCreatedAt(createdAt time.Time) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("DATE(created_at) = ?", createdAt.Format("2006-01-02")).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

// Retrieve users by update date
func (s *userServiceImpl) GetByUpdatedAt(updatedAt time.Time) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("DATE(updated_at) = ?", updatedAt.Format("2006-01-02")).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}
