package repositories

import (
	"context"
	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormCharge struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	Amount         float64
	Currency       string
	Description    *string
	Organization   string
	OrganizationID uuid.UUID `gorm:"type:uuid"`
	PaymentMethod  string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (GormCharge) TableName() string {
	return "charges"
}

type GormChargeRepository struct {
	db *gorm.DB
}

var _ contracts.ChargeRepositoryContract = (*GormChargeRepository)(nil)

func NewGormChargeRepository(db *gorm.DB) contracts.ChargeRepositoryContract {
	return &GormChargeRepository{db: db}
}
func toGormCharge(entity *entities.Charge) *GormCharge {
	return &GormCharge{
		ID:             entity.ID,
		Amount:         entity.Amount,
		Currency:       entity.Currency,
		Description:    entity.Description,
		Organization:   entity.Organization,
		OrganizationID: entity.OrganizationID,
		PaymentMethod:  entity.PaymentMethod,
		Status:         string(entity.Status),
		CreatedAt:      entity.CreatedAt,
		UpdatedAt:      entity.UpdatedAt,
	}
}
func toEntityCharge(gormCharge *GormCharge) *entities.Charge {
	return &entities.Charge{
		ID:             gormCharge.ID,
		Amount:         gormCharge.Amount,
		Currency:       gormCharge.Currency,
		Description:    gormCharge.Description,
		Organization:   gormCharge.Organization,
		OrganizationID: gormCharge.OrganizationID,
		PaymentMethod:  gormCharge.PaymentMethod,
		Status:         entities.ChargeStatus(gormCharge.Status),
		CreatedAt:      gormCharge.CreatedAt,
		UpdatedAt:      gormCharge.UpdatedAt,
	}
}

func (r *GormChargeRepository) Create(ctx context.Context, chargeEntity *entities.Charge) (*entities.Charge, error) {
	gormCharge := toGormCharge(chargeEntity)

	if gormCharge.CreatedAt.IsZero() {
		gormCharge.CreatedAt = time.Now()
	}
	if gormCharge.UpdatedAt.IsZero() {
		gormCharge.UpdatedAt = time.Now()
	}

	result := r.db.WithContext(ctx).Create(gormCharge)
	if result.Error != nil {
		return nil, result.Error
	}
	return toEntityCharge(gormCharge), nil
}

func (r *GormChargeRepository) FindByID(ctx context.Context, id string) (*entities.Charge, error) {
	var gormCharge GormCharge
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	result := r.db.WithContext(ctx).First(&gormCharge, "id = ?", uuidID)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return toEntityCharge(&gormCharge), nil
}

func (r *GormChargeRepository) FindByStripeChargeID(ctx context.Context, stripeChargeID string) (*entities.Charge, error) {

	return nil, nil
}

func (r *GormChargeRepository) Update(ctx context.Context, chargeEntity *entities.Charge) (*entities.Charge, error) {
	gormCharge := toGormCharge(chargeEntity)
	gormCharge.UpdatedAt = time.Now()

	result := r.db.WithContext(ctx).Save(gormCharge)
	if result.Error != nil {
		return nil, result.Error
	}
	return toEntityCharge(gormCharge), nil
}

func (r *GormChargeRepository) GetByStatus(ctx context.Context, status entities.ChargeStatus) ([]*entities.Charge, error) {
	var gormCharges []GormCharge
	result := r.db.WithContext(ctx).
		Where("status = ?", string(status)).
		Order("created_at DESC").
		Find(&gormCharges)
	if result.Error != nil {
		return nil, result.Error
	}

	chargeEntities := make([]*entities.Charge, len(gormCharges))
	for i, gc := range gormCharges {
		chargeEntities[i] = toEntityCharge(&gc)
	}
	return chargeEntities, nil
}

func (r *GormChargeRepository) FindByCreatedAt(ctx context.Context, from, to time.Time) ([]*entities.Charge, error) {
	var gormCharges []GormCharge
	result := r.db.WithContext(ctx).
		Where("created_at BETWEEN ? AND ?", from, to).
		Order("created_at DESC").
		Find(&gormCharges)
	if result.Error != nil {
		return nil, result.Error
	}

	chargeEntities := make([]*entities.Charge, len(gormCharges))
	for i, gc := range gormCharges {
		chargeEntities[i] = toEntityCharge(&gc)
	}
	return chargeEntities, nil
}

func (r *GormChargeRepository) FindByUpdatedAt(ctx context.Context, from, to time.Time) ([]*entities.Charge, error) {
	var gormCharges []GormCharge
	result := r.db.WithContext(ctx).
		Where("updated_at BETWEEN ? AND ?", from, to).
		Order("updated_at DESC").
		Find(&gormCharges)
	if result.Error != nil {
		return nil, result.Error
	}

	chargeEntities := make([]*entities.Charge, len(gormCharges))
	for i, gc := range gormCharges {
		chargeEntities[i] = toEntityCharge(&gc)
	}
	return chargeEntities, nil
}
