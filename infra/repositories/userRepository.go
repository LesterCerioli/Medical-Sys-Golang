package repositories

import (
	"errors"
	"fmt"
	"medical-sas-api/domain/entities"
	repoContracts "medical-sas-api/domain/repositories/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)
type GormUserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *GormUserRepository {
	return &GormUserRepository{db: db}
}
func (r *GormUserRepository) Create(user *entities.User) error {
	if err := r.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}
func (r *GormUserRepository) Update(user *entities.User) error {
	if err := r.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user %s: %w", user.ID, err)
	}
	return nil
}
func (r *GormUserRepository) Delete(userID uuid.UUID) error {
	result := r.db.Delete(&entities.User{}, "id = ?", userID)
	if result.Error != nil {
		return fmt.Errorf("failed to delete user %s: %w", userID, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("user not found with ID %s", userID)
	}
	return nil
}
func (r *GormUserRepository) GetByID(userID uuid.UUID) (*entities.User, error) {
	var user entities.User
	if err := r.db.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found with ID %s", userID)
		}
		return nil, fmt.Errorf("failed to get user %s: %w", userID, err)
	}
	return &user, nil
}
func (r *GormUserRepository) GetByEmail(email string) (*entities.User, error) {
	var user entities.User
	if err := r.db.First(&user, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found with email %s", email)
		}
		return nil, fmt.Errorf("failed to get user by email %s: %w", email, err)
	}
	return &user, nil
}
func (r *GormUserRepository) GetAll(organizationID uuid.UUID) ([]entities.User, error) {
	var users []entities.User
	if err := r.db.Where("organization_id = ?", organizationID).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get users for organization %s: %w", organizationID, err)
	}
	return users, nil
}
func (r *GormUserRepository) GetByRole(organizationID uuid.UUID, role string) ([]entities.User, error) {
	var users []entities.User
	if err := r.db.Where("organization_id = ? AND role = ?", organizationID, role).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get %s users for organization %s: %w", role, organizationID, err)
	}
	return users, nil
}
func (r *GormUserRepository) GetByDateRange(organizationID uuid.UUID, startDate, endDate time.Time) ([]entities.User, error) {
	var users []entities.User
	if err := r.db.Where("organization_id = ? AND created_at BETWEEN ? AND ?", 
		organizationID, startDate, endDate).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get users by date range: %w", err)
	}
	return users, nil
}
func (r *GormUserRepository) GetByCreatedAt(createdAt time.Time) ([]entities.User, error) {
	var users []entities.User
	if err := r.db.Where("created_at = ?", createdAt).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get users by creation time: %w", err)
	}
	return users, nil
}
func (r *GormUserRepository) GetByUpdatedAt(updatedAt time.Time) ([]entities.User, error) {
	var users []entities.User
	if err := r.db.Where("updated_at = ?", updatedAt).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get users by update time: %w", err)
	}
	return users, nil
}
var _ repoContracts.UserRepository = &GormUserRepository{}