package repositories

import (
	domain "medical-sas-api/domain/dtos"
	"medical-sas-api/domain/repositories/contracts"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"time"
)

type GormChargeRepository struct {
	db *gorm.DB
}

var _ contracts.ChargeRepositoryContract = (*GormChargeRepository)(nil)

func NewGormChargeRepository(db *gorm.DB) contracts.ChargeRepositoryContract {
	return &GormChargeRepository{db: db}
}

func (r *GormChargeRepository) Create(chargeDTO *domain.ChargeDTO) (domain.ChargeDTO, error) {
	charge := Charge{
		ID:            chargeDTO.ID,
		Amount:        chargeDTO.Amount,
		Currency:      chargeDTO.Currency,
		Description:   chargeDTO.Description,
		PaymentMethod: chargeDTO.PaymentMethod,
		Status:        chargeDTO.Status,
		CreatedAt:     chargeDTO.CreatedAt,
		UpdatedAt:     chargeDTO.UpdatedAt,
	}

	result := r.db.Create(&charge)
	if result.Error != nil {
		return domain.ChargeDTO{}, result.Error
	}

	return domain.ChargeDTO{
		ID:            charge.ID,
		Amount:        charge.Amount,
		Currency:      charge.Currency,
		Description:   charge.Description,
		PaymentMethod: charge.PaymentMethod,
		Status:        charge.Status,
		CreatedAt:     charge.CreatedAt,
		UpdatedAt:     charge.UpdatedAt,
	}, nil
}

func (r *GormChargeRepository) GetByStatus(status string) ([]domain.ChargeDTO, error) {
	var charges []Charge

	result := r.db.Where("status = ?", status).Order("created_at DESC").Find(&charges)
	if result.Error != nil {
		return nil, result.Error
	}

	if len(charges) == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var chargeDTOs []domain.ChargeDTO
	for _, charge := range charges {
		chargeDTOs = append(chargeDTOs, domain.ChargeDTO{
			ID:            charge.ID,
			Amount:        charge.Amount,
			Currency:      charge.Currency,
			Description:   charge.Description,
			PaymentMethod: charge.PaymentMethod,
			Status:        charge.Status,
			CreatedAt:     charge.CreatedAt,
			UpdatedAt:     charge.UpdatedAt,
		})
	}

	return chargeDTOs, nil
}

type Charge struct {
	ID            uuid.UUID `gorm:"primaryKey;type:uuid"`
	Amount        float64
	Currency      string
	Description   *string `gorm:"type:text"`
	PaymentMethod string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
