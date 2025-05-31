package implementations

import (
	"context"
	"database/sql"

	"fmt"
	"time"

	domain "medical-sas-api/domain/dtos"

	"github.com/google/uuid"
)

type ChargeService struct {
	db      *sql.DB
	timeout time.Duration
}

func NewChargeService(db *sql.DB) *ChargeService {
	return &ChargeService{
		db:      db,
		timeout: 5 * time.Second,
	}
}

func (s *ChargeService) CreateChargeRecord(charge *domain.ChargeDTO) (*domain.ChargeDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	charge.ID = uuid.New()
	charge.CreatedAt = time.Now()
	charge.UpdatedAt = time.Now()

	query := `
        INSERT INTO charges (
            id, amount, currency, status,
            payment_method, created_at, updated_at,
            description, stripe_id
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id, amount, currency, status,
            payment_method, created_at, updated_at, description, stripe_id
    `

	row := s.db.QueryRowContext(ctx, query,
		charge.ID,
		charge.Amount,
		charge.Currency,
		charge.Status,
		charge.PaymentMethod,
		charge.CreatedAt,
		charge.UpdatedAt,
		charge.Description,
		charge.StripeID,
	)

	var createdCharge domain.ChargeDTO
	err := row.Scan(
		&createdCharge.ID,
		&createdCharge.Amount,
		&createdCharge.Currency,
		&createdCharge.Status,
		&createdCharge.PaymentMethod,
		&createdCharge.CreatedAt,
		&createdCharge.UpdatedAt,
		&createdCharge.Description,
		&createdCharge.StripeID,
	)

	if err != nil {
		return nil, fmt.Errorf("request creation error: %v", err)
	}

	return &createdCharge, nil
}
