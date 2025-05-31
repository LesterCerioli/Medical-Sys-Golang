package implementations

import (
	"errors"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var _ contracts.UserServiceContract = (*UserService)(nil)

type UserService struct {
	DB *gorm.DB
}

func NewUserService(db *gorm.DB) contracts.UserServiceContract {
	return &UserService{DB: db}
}
func (s *UserService) Create(user contracts.UserDTO) (uuid.UUID, error) {
	if user.Name == "" || user.Email == "" || user.Role == "" {
		return uuid.Nil, errors.New("missing required fields: name, email, or role")
	}

	existingUser := contracts.UserDTO{}
	if err := s.DB.Where("email = ?", user.Email).First(&existingUser).Error; err == nil {
		return uuid.Nil, errors.New("email already exists")
	}

	user.ID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	if err := s.DB.Create(&user).Error; err != nil {
		return uuid.Nil, err
	}
	return user.ID, nil
}
func (s *UserService) GetByEmail(email string) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("email = ?", email).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}
func (s *UserService) GetByName(name string) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("name = ?", name).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}
func (s *UserService) GetByRole(role string) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("role = ?", role).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}
func (s *UserService) GetByCreatedAt(createdAt time.Time) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("DATE(created_at) = ?", createdAt.Format("2006-01-02")).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}
func (s *UserService) GetByUpdatedAt(updatedAt time.Time) ([]contracts.UserDTO, error) {
	var users []contracts.UserDTO
	err := s.DB.Where("DATE(updated_at) = ?", updatedAt.Format("2006-01-02")).Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}
