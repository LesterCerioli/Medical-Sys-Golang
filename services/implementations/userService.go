package implementations

import (
	"errors"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
)

type userServiceImpl struct {
	users []contracts.UserDTO
}

var _ contracts.UserServiceContract = &userServiceImpl{}

func NewUserService() contracts.UserServiceContract {
	return &userServiceImpl{
		users: []contracts.UserDTO{},
	}
}

func (s *userServiceImpl) Create(user contracts.UserDTO) (uuid.UUID, error) {
	if user.Name == "" || user.Email == "" || user.Role == "" {
		return uuid.Nil, errors.New("missing required fields: name, email, or role")
	}
	for _, existingUser := range s.users {
		if existingUser.Email == user.Email {
			return uuid.Nil, errors.New("email already exists")
		}
	}

	user.ID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	s.users = append(s.users, user)

	return user.ID, nil
}

func (s *userServiceImpl) GetByEmail(email string) ([]contracts.UserDTO, error) {
	var result []contracts.UserDTO
	for _, user := range s.users {
		if user.Email == email {
			result = append(result, user)
		}
	}
	return result, nil
}

func (s *userServiceImpl) GetByName(name string) ([]contracts.UserDTO, error) {
	var result []contracts.UserDTO
	for _, user := range s.users {
		if user.Name == name {
			result = append(result, user)
		}
	}
	return result, nil
}

func (s *userServiceImpl) GetByRole(role string) ([]contracts.UserDTO, error) {
	var result []contracts.UserDTO
	for _, user := range s.users {
		if user.Role == role {
			result = append(result, user)
		}
	}
	return result, nil
}

func (s *userServiceImpl) GetByCreatedAt(createdAt time.Time) ([]contracts.UserDTO, error) {
	var result []contracts.UserDTO
	for _, user := range s.users {
		if user.CreatedAt.Format("2006-01-02") == createdAt.Format("2006-01-02") {
			result = append(result, user)
		}
	}
	return result, nil
}

func (s *userServiceImpl) GetByUpdatedAt(updatedAt time.Time) ([]contracts.UserDTO, error) {
	var result []contracts.UserDTO
	for _, user := range s.users {
		if user.UpdatedAt.Format("2006-01-02") == updatedAt.Format("2006-01-02") {
			result = append(result, user)
		}
	}
	return result, nil
}
