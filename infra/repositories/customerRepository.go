package repositories

import (
	domain "medical-sas-api/domain/dtos"

	"gorm.io/gorm"
)

type CustomerRepository struct {
	DB *gorm.DB
}

func NewGormCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{DB: db}
}
func (r *CustomerRepository) Create(customer *domain.CustomerDTO) error {
	return r.DB.Create(customer).Error

}
func (r *CustomerRepository) FindByName(name string) ([]domain.CustomerDTO, error) {
	var customers []domain.CustomerDTO
	err := r.DB.Where("name LIKE ?", "%"+name+"%").Find(&customers).Error
	return customers, err
}
func (r *CustomerRepository) FindByEmail(email string) ([]domain.CustomerDTO, error) {
	var customers []domain.CustomerDTO
	err := r.DB.Where("email = ?", email).Find(&customers).Error
	return customers, err
}
