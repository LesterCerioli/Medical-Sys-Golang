package contracts

import (
	domain "medical-sas-api/domain/dtos"
	"github.com/google/uuid"
)

type ChargeServiceContract interface {
	CreateCharge(charge *domain.ChargeDTO) (*domain.ChargeDTO, error)
	GetChargesByStatus(status string) ([]domain.ChargeDTO, error)
	ProcessPayment(chargeID uuid.UUID, paymentMethod string) (*domain.ChargeDTO, error)
	CancelCharge(id uuid.UUID) error

}