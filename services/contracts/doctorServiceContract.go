package contracts

import (
	"context"
	"time"
)

type DoctorServiceContract interface {
	GetDoctorByFullName(ctx context.Context, fullName string) ([]struct {
		FullName       string
		CRMRegistry    string
		Specialization string
		Identity       string
		CPF            string
		DateOfBirth    time.Time
	}, error)

	GetDoctorsBySpecialization(ctx context.Context, specialization string) ([]struct {
		FullName       string
		CRMRegistry    string
		Specialization string
		Identity       string
		CPF            string
		DateOfBirth    time.Time
	}, error)
}
