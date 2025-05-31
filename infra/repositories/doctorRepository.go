package repositories

import (
	"context"
	"errors"
	"medical-sas-api/domain/entities"
	"time"

	"gorm.io/gorm"
)

type DoctorRepository struct {
	DB *gorm.DB
}

func NewDoctorRepository(db *gorm.DB) *DoctorRepository {
	return &DoctorRepository{DB: db}
}
func (r *DoctorRepository) Create(doctor *entities.Doctor) error {
	return r.DB.Create(doctor).Error

}

func (r *DoctorRepository) GetByFullName(ctx context.Context, fullName string) ([]*entities.Doctor, error) {
	if fullName == "" {
		return nil, errors.New("full name cannot be empty")
	}

	var doctors []*entities.Doctor
	result := r.DB.WithContext(ctx).Where("full_name = ?", fullName).Find(&doctors)
	if result.Error != nil {
		return nil, result.Error
	}

	return doctors, nil
}
func (r *DoctorRepository) GetByCRMRegistry(ctx context.Context, crmRegistry string) ([]*entities.Doctor, error) {
	if crmRegistry == "" {
		return nil, errors.New("CRM registry cannot be empty")
	}

	var doctors []*entities.Doctor
	result := r.DB.WithContext(ctx).Where("crm_registry = ?", crmRegistry).Find(&doctors)
	if result.Error != nil {
		return nil, result.Error
	}

	return doctors, nil
}

func (r *DoctorRepository) GetBySpecialization(ctx context.Context, specialization string) ([]*entities.Doctor, error) {
	if specialization == "" {
		return nil, errors.New("specialization cannot be empty")
	}

	var doctors []*entities.Doctor
	result := r.DB.WithContext(ctx).Where("specialization = ?", specialization).Find(&doctors)
	if result.Error != nil {
		return nil, result.Error
	}

	return doctors, nil
}

func (r *DoctorRepository) GetByCPF(ctx context.Context, cpf string) ([]*entities.Doctor, error) {
	if cpf == "" {
		return nil, errors.New("CPF cannot be empty")
	}

	var doctors []*entities.Doctor
	result := r.DB.WithContext(ctx).Where("cpf = ?", cpf).Find(&doctors)
	if result.Error != nil {
		return nil, result.Error
	}

	return doctors, nil
}

func (r *DoctorRepository) GetByDOB(ctx context.Context, dob time.Time) ([]*entities.Doctor, error) {
	if dob.IsZero() {
		return nil, errors.New("date of birth cannot be empty")
	}

	var doctors []*entities.Doctor
	result := r.DB.WithContext(ctx).Where("date_of_birth = ?", dob).Find(&doctors)
	if result.Error != nil {
		return nil, result.Error
	}

	return doctors, nil
}

func (r *DoctorRepository) GetDoctorsList(ctx context.Context) ([]*entities.Doctor, error) {
	var doctors []*entities.Doctor
	result := r.DB.WithContext(ctx).Find(&doctors)
	if result.Error != nil {
		return nil, result.Error
	}

	return doctors, nil
}
