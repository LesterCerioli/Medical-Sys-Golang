package implementations

import (
	"context"
	"errors"
	"medical-sas-api/services/contracts"
	"time"

	"gorm.io/gorm"
)

type DoctorService struct {
	DB *gorm.DB
}

func NewDoctorService(repo contracts.DoctorRepositoryContract) *DoctorService {
	return &DoctorService{repo: repo}
}

func (s *DoctorService) GetDoctorByFullName(ctx context.Context, fullName string) ([]contracts.DoctorDTO, error) {
	if fullName == "" {
		return nil, errors.New("full name cannot be empty")
	}

	doctors, err := s.repo.GetByFullName(ctx, fullName)
	if err != nil {
		return nil, err
	}

	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			FullName:       doctor.FullName,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}

	return result, nil
}

func (s *DoctorService) GetDoctorsBySpecialization(ctx context.Context, specialization string) ([]contracts.DoctorDTO, error) {
	if specialization == "" {
		return nil, errors.New("specialization cannot be empty")
	}

	doctors, err := s.repo.GetBySpecialization(ctx, specialization)
	if err != nil {
		return nil, err
	}

	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			FullName:       doctor.FullName,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}

	return result, nil
}

func (s *DoctorService) GetDoctorByCPF(ctx context.Context, cpf string) ([]contracts.DoctorDTO, error) {
	if cpf == "" {
		return nil, errors.New("CPF cannot be empty")
	}

	doctors, err := s.repo.GetByCPF(ctx, cpf)
	if err != nil {
		return nil, err
	}

	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			FullName:       doctor.FullName,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}

	return result, nil
}

func (s *DoctorService) GetDoctorByDOB(ctx context.Context, dob time.Time) ([]contracts.DoctorDTO, error) {
	if dob.IsZero() {
		return nil, errors.New("date of birth cannot be empty")
	}

	doctors, err := s.repo.GetByDOB(ctx, dob)
	if err != nil {
		return nil, err
	}

	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			FullName:       doctor.FullName,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}

	return result, nil
}

func (s *DoctorService) GetDoctorsList(ctx context.Context) ([]contracts.DoctorDTO, error) {
	doctors, err := s.repo.GetDoctorsList(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]contracts.DoctorDTO, len(doctors))
	for i, doctor := range doctors {
		result[i] = contracts.DoctorDTO{
			FullName:       doctor.FullName,
			CRMRegistry:    doctor.CRMRegistry,
			Specialization: doctor.Specialization,
			Identity:       doctor.Identity,
			CPF:            doctor.CPF,
			DateOfBirth:    doctor.DateOfBirth,
		}
	}

	return result, nil
}
