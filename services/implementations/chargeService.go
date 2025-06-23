package implementations

import (
	"context"

	"fmt"
	"time"

	domain "medical-sas-api/domain/dtos"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChargeService struct {
	DB      *gorm.DB
	timeout time.Duration // Add timeout field
}

// NewChargeService creates a new ChargeService with a default timeout
func NewChargeService(db *gorm.DB) *ChargeService {
	return &ChargeService{
		DB:      db,
		timeout: 5 * time.Second, // Set a default timeout
	}
}

func (s *ChargeService) CreateCharge(charge *domain.ChargeDTO) (*domain.ChargeDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	charge.ID = uuid.New()
	charge.CreatedAt = time.Now()
	charge.UpdatedAt = time.Now()

	// Get the underlying *sql.DB from gorm.DB
	sqlDB, err := s.DB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %v", err)
	}

	query := `
        INSERT INTO charges (
            id, amount, currency, status,
            payment_method, created_at, updated_at,
            description, stripe_id
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id, amount, currency, status,
            payment_method, created_at, updated_at, description, stripe_id
    `

	row := sqlDB.QueryRowContext(ctx, query,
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
	err = row.Scan(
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
func (s *ChargeService) GetChargesByStatus(status string) ([]domain.ChargeDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	sqlDB, err := s.DB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %v", err)
	}

	query := `
        SELECT id, amount, currency, status, payment_method, 
               created_at, updated_at, description, stripe_id
        FROM charges
        WHERE status = $1
    `

	rows, err := sqlDB.QueryContext(ctx, query, status)
	if err != nil {
		return nil, fmt.Errorf("failed to query charges: %v", err)
	}
	defer rows.Close()

	var charges []domain.ChargeDTO
	for rows.Next() {
		var charge domain.ChargeDTO
		err := rows.Scan(
			&charge.ID,
			&charge.Amount,
			&charge.Currency,
			&charge.Status,
			&charge.PaymentMethod,
			&charge.CreatedAt,
			&charge.UpdatedAt,
			&charge.Description,
			&charge.StripeID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan charge: %v", err)
		}
		charges = append(charges, charge)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %v", err)
	}

	return charges, nil
}
func (s *ChargeService) ProcessPayment(chargeID uuid.UUID, paymentMethod string) (*domain.ChargeDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	sqlDB, err := s.DB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %v", err)
	}

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	updateQuery := `
        UPDATE charges
        SET status = 'processed',
            payment_method = $1,
            updated_at = $2
        WHERE id = $3
        RETURNING id, amount, currency, status,
            payment_method, created_at, updated_at, description, stripe_id
    `

	row := tx.QueryRowContext(ctx, updateQuery,
		paymentMethod,
		time.Now(),
		chargeID,
	)

	var updatedCharge domain.ChargeDTO
	err = row.Scan(
		&updatedCharge.ID,
		&updatedCharge.Amount,
		&updatedCharge.Currency,
		&updatedCharge.Status,
		&updatedCharge.PaymentMethod,
		&updatedCharge.CreatedAt,
		&updatedCharge.UpdatedAt,
		&updatedCharge.Description,
		&updatedCharge.StripeID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to process payment: %v", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return &updatedCharge, nil
}
func (s *ChargeService) CancelCharge(id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	sqlDB, err := s.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %v", err)
	}

	query := `
        UPDATE charges
        SET status = 'cancelled',
            updated_at = $1
        WHERE id = $2
    `

	result, err := sqlDB.ExecContext(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to cancel charge: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no charge found with id: %s", id)
	}

	return nil
}
