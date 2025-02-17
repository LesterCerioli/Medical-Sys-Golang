package repositories

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts" // ✅ Importação correta do contrato

	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) contracts.UserRepository {
	return &GormUserRepository{db: db}
}

func (r *GormUserRepository) Create(user *entities.User) error {
	return r.db.Create(user).Error
}

func (r *GormUserRepository) Update(user *entities.User) error {
	return r.db.Save(user).Error
}

func (r *GormUserRepository) Delete(userID uuid.UUID) error {
	return r.db.Delete(&entities.User{}, "id = ?", userID).Error
}

func (r *GormUserRepository) GetByID(userID uuid.UUID) (*entities.User, error) {
	var user entities.User
	err := r.db.First(&user, "id = ?", userID).Error
	return &user, err
}

func (r *GormUserRepository) GetByEmail(email string) (*entities.User, error) {
	var user entities.User
	err := r.db.First(&user, "email = ?", email).Error
	return &user, err
}

func (r *GormUserRepository) GetAll(organizationID uuid.UUID) ([]entities.User, error) {
	var users []entities.User
	err := r.db.Where("organization_id = ?", organizationID).Find(&users).Error
	return users, err
}

func (r *GormUserRepository) GetByRole(organizationID uuid.UUID, role string) ([]entities.User, error) {
	var users []entities.User
	err := r.db.Where("organization_id = ? AND role = ?", organizationID, role).Find(&users).Error
	return users, err
}

func (r *GormUserRepository) GetByDateRange(organizationID uuid.UUID, startDate, endDate time.Time) ([]entities.User, error) {
	var users []entities.User
	err := r.db.Where("organization_id = ? AND created_at BETWEEN ? AND ?", organizationID, startDate, endDate).Find(&users).Error
	return users, err
}

func (r *GormUserRepository) GetByCreatedAt(createdAt time.Time) ([]entities.User, error) {
	var users []entities.User
	err := r.db.Where("created_at = ?", createdAt).Find(&users).Error
	return users, err
}

func (r *GormUserRepository) GetByUpdatedAt(updatedAt time.Time) ([]entities.User, error) {
	var users []entities.User
	err := r.db.Where("updated_at = ?", updatedAt).Find(&users).Error
	return users, err
}
