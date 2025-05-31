package implementations

import (
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DoctorService struct {
	DB *gorm.DB
}

func NewDoctorService(db *gorm.DB) *DoctorService {
	return &DoctorService{DB: db}
}

func (s *DoctorService) Create(doctor contracts.DoctorDTO) (uuid.UUID, error) {
	newDoctor := entities.Doctor{
		ID:             doctor.ID,
		FullName:       doctor.FullName,
		ContactPhone:   doctor.ContactPhone,
		CRMRegistry:    doctor.CRMRegistry,
		Specialization: doctor.Specialization,
		Address:        doctor.Address,
		Identity:       doctor.Identity,
		CPF:            doctor.CPF,
		DateOfBirth:    doctor.DateOfBirth,
	}

	err := s.DB.Create(&newDoctor).Error
	if err != nil {
		return uuid.Nil, err
	}
	return newDoctor.ID, nil
}
func (s *DoctorService) GetByFullName(full_name string) ([]contracts.DoctorDTO, error) {
	var doctors []entities.Doctor
	err := s.DB.Where("full_name = ?", full_name).Find(&doctors).Error
	if err != nil {
		return nil, err
	}
	result := make([]contracts.DoctorDTO, len(doctors))
	for i, a := range doctors {
		result[i] = contracts.DoctorDTO{
			ID:             a.ID,
			FullName:       a.FullName,
			ContactPhone:   a.ContactPhone,
			CRMRegistry:    a.CRMRegistry,
			Specialization: a.Specialization,
			Address:        a.Address,
			Identity:       a.Identity,
			CPF:            a.CPF,
			DateOfBirth:    a.DateOfBirth,
		}
	}
	return result, nil
}
func (s *DoctorService) GetByCRMRegistry(crm_registry string) ([]contracts.DoctorDTO, error) {
	var doctors []entities.Doctor
	err := s.DB.Where("crm_registry = ?", crm_registry).Find(&doctors).Error
	if err != nil {
		return nil, err
	}
	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			ID:             doctor.ID,
			FullName:       doctor.FullName,
			ContactPhone:   doctor.ContactPhone,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Address:        doctor.Address,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}
	return result, nil
}

func (s *DoctorService) GetBySpecialization(specialization string) ([]contracts.DoctorDTO, error) {
	var doctors []entities.Doctor
	err := s.DB.Where("specialization = ?", specialization).Find(&doctors).Error
	if err != nil {
		return nil, err
	}
	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			ID:             doctor.ID,
			FullName:       doctor.FullName,
			ContactPhone:   doctor.ContactPhone,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Address:        doctor.Address,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}
	return result, nil
}

func (s *DoctorService) GetByCPF(cpf string) ([]contracts.DoctorDTO, error) {
	var doctors []entities.Doctor
	err := s.DB.Where("cpf = ?", cpf).Find(&doctors).Error
	if err != nil {
		return nil, err
	}
	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			ID:             doctor.ID,
			FullName:       doctor.FullName,
			ContactPhone:   doctor.ContactPhone,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Address:        doctor.Address,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}
	return result, nil
}

func (s *DoctorService) GetDoctirList() ([]contracts.DoctorDTO, error) {
	var doctors []entities.Doctor
	err := s.DB.Find(&doctors).Error
	if err != nil {
		return nil, err
	}
	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			ID:             doctor.ID,
			FullName:       doctor.FullName,
			ContactPhone:   doctor.ContactPhone,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Address:        doctor.Address,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}
	return result, nil
}
