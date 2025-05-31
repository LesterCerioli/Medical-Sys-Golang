package contracts

import domain "medical-sas-api/domain/dtos"

type ChargeRepositoryContract interface {
	Create(ChargeDTO *domain.ChargeDTO) (domain.ChargeDTO, error)
	GetByStatus(Status string) ([]domain.ChargeDTO, error)
}
