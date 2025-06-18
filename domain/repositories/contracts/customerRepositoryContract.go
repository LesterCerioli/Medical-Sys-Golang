package contracts

import domain "medical-sas-api/domain/dtos"

type CustomerRepositoryContract interface {
	Create(customer *domain.CustomerDTO) error
	FindByName(name string) ([]domain.CustomerDTO, error)
	FindByEmail(email string) ([]domain.CustomerDTO, error)
}
