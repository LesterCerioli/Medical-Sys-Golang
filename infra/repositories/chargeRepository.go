package repositories

import (
	"context"
	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts"
	"time"

	"gorm.io/gorm"
)

// GormCharge model for database interactions, corresponds to entities.Charge
type GormCharge struct {
	ID                    string    `gorm:"primaryKey"`
	Amount                int64     // Amount in cents
	Currency              string
	Description           string
	SourceID              string    // Stripe source ID (card, etc.)
	StripeChargeID        string    `gorm:"uniqueIndex"` // Stripe's own charge ID
	Status                string    // e.g., "succeeded", "pending", "failed"
	Paid                  bool
	Captured              bool
	Refunded              bool
	AmountRefunded        int64
	StripeCustomerID      *string
	StripePaymentIntentID *string
	FailureCode           *string
	FailureMessage        *string
	ReceiptURL            *string
	CreatedAt             time.Time `gorm:"autoCreateTime"`
	UpdatedAt             time.Time `gorm:"autoUpdateTime"`
}

// TableName specifies the table name for GormCharge model
func (GormCharge) TableName() string {
	return "charges" // Or your specific table name e.g., "stripe_charges"
}

type GormChargeRepository struct {
	db *gorm.DB
}

// Ensure GormChargeRepository implements ChargeRepositoryContract
var _ contracts.ChargeRepositoryContract = (*GormChargeRepository)(nil)

func NewGormChargeRepository(db *gorm.DB) contracts.ChargeRepositoryContract {
	// Auto-migrate the schema
	// It's good practice to handle migration errors
	// err := db.AutoMigrate(&GormCharge{})
	// if err != nil {
	// 	 // Handle error, e.g., log it or panic
	// }
	return &GormChargeRepository{db: db}
}

// toGormCharge converts an entities.Charge to a GormCharge model
func toGormCharge(entity *entities.Charge) *GormCharge {
	return &GormCharge{
		ID:                    entity.ID,
		Amount:                entity.Amount,
		Currency:              entity.Currency,
		Description:           entity.Description,
		SourceID:              entity.SourceID,
		StripeChargeID:        entity.StripeChargeID,
		Status:                entity.Status,
		Paid:                  entity.Paid,
		Captured:              entity.Captured,
		Refunded:              entity.Refunded,
		AmountRefunded:        entity.AmountRefunded,
		StripeCustomerID:      entity.StripeCustomerID,
		StripePaymentIntentID: entity.StripePaymentIntentID,
		FailureCode:           entity.FailureCode,
		FailureMessage:        entity.FailureMessage,
		ReceiptURL:            entity.ReceiptURL,
		CreatedAt:             entity.CreatedAt,
		UpdatedAt:             entity.UpdatedAt,
	}
}

// toEntityCharge converts a GormCharge model to an entities.Charge
func toEntityCharge(gormCharge *GormCharge) *entities.Charge {
	return &entities.Charge{
		ID:                    gormCharge.ID,
		Amount:                gormCharge.Amount,
		Currency:              gormCharge.Currency,
		Description:           gormCharge.Description,
		SourceID:              gormCharge.SourceID,
		StripeChargeID:        gormCharge.StripeChargeID,
		Status:                gormCharge.Status,
		Paid:                  gormCharge.Paid,
		Captured:              gormCharge.Captured,
		Refunded:              gormCharge.Refunded,
		AmountRefunded:        gormCharge.AmountRefunded,
		StripeCustomerID:      gormCharge.StripeCustomerID,
		StripePaymentIntentID: gormCharge.StripePaymentIntentID,
		FailureCode:           gormCharge.FailureCode,
		FailureMessage:        gormCharge.FailureMessage,
		ReceiptURL:            gormCharge.ReceiptURL,
		CreatedAt:             gormCharge.CreatedAt,
		UpdatedAt:             gormCharge.UpdatedAt,
	}
}

func (r *GormChargeRepository) Create(ctx context.Context, chargeEntity *entities.Charge) (*entities.Charge, error) {
	gormCharge := toGormCharge(chargeEntity)
	// Ensure CreatedAt and UpdatedAt are set if not using gorm autoCreateTime/autoUpdateTime for these from entity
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
	result := r.db.WithContext(ctx).First(&gormCharge, "id = ?", id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // Or return a specific "not found" error
		}
		return nil, result.Error
	}
	return toEntityCharge(&gormCharge), nil
}

func (r *GormChargeRepository) FindByStripeChargeID(ctx context.Context, stripeChargeID string) (*entities.Charge, error) {
	var gormCharge GormCharge
	result := r.db.WithContext(ctx).First(&gormCharge, "stripe_charge_id = ?", stripeChargeID)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // Or return a specific "not found" error
		}
		return nil, result.Error
	}
	return toEntityCharge(&gormCharge), nil
}

func (r *GormChargeRepository) Update(ctx context.Context, chargeEntity *entities.Charge) (*entities.Charge, error) {
	gormCharge := toGormCharge(chargeEntity)
	// Ensure UpdatedAt is set
	gormCharge.UpdatedAt = time.Now()

	result := r.db.WithContext(ctx).Save(gormCharge)
	if result.Error != nil {
		return nil, result.Error
	}
	return toEntityCharge(gormCharge), nil
}

func (r *GormChargeRepository) GetByStatus(ctx context.Context, status entities.ChargeStatus) ([]*entities.Charge, error) {
	var gormCharges []GormCharge
	result := r.db.WithContext(ctx).Where("status = ?", string(status)).Order("created_at DESC").Find(&gormCharges)
	if result.Error != nil {
		return nil, result.Error
	}

	if len(gormCharges) == 0 {
		return []*entities.Charge{}, nil // Return empty slice if no records found
	}

	var chargeEntities []*entities.Charge
	for _, gc := range gormCharges {
		chargeEntities = append(chargeEntities, toEntityCharge(&gc))
	}
	return chargeEntities, nil
}
