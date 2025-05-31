package contracts

import (
	"medical-sas-api/domain/entities"
)

type DoctorRepositoryContract interface {
	Create(doctor *entities.Doctor) error
	GetByFullName(full_name string) ([]entities.Doctor, error)
	GetByCRMRegistry(crm_regoster string) ([]entities.Doctor, error)
	GetBySpecialization(specialization string) ([]entities.Doctor, error)
	GetByCPF(cpf string) ([]entities.Doctor, error)
	GetDoctorsList(doctor *entities.Doctor) ([]*entities.Doctor, error)
}
