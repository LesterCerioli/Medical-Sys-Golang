package implementations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	domain "medical-sas-api/domain/dtos"
	"medical-sas-api/services/contracts"

	"time"

	"github.com/google/uuid"
)

type ChargeService struct {
	db            *sql.DB
	timeout       time.Duration
	stripeService contracts.StripeIntegrationContract
}

func NewChargeService(db *sql.DB) *ChargeService {
	return &ChargeService{
		db:      db,
		timeout: 5 * time.Second,
	}
}

// CreateCharge - Cria uma nova cobrança
func (s *ChargeService) CreateCharge(charge *domain.ChargeDTO) (*domain.ChargeDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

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
		return nil, fmt.Errorf("erro ao criar charge: %w", err)
	}

	return &createdCharge, nil
}

// GetChargesByStatus - Busca cobranças por status
func (s *ChargeService) GetChargesByStatus(status string) ([]domain.ChargeDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	query := `
		SELECT 
			id, amount, currency, status,
			payment_method, created_at, updated_at, description
		FROM charges
		WHERE status = $1
		ORDER BY created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, status)
	if err != nil {
		return nil, err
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
		)
		if err != nil {
			return nil, err
		}
		charges = append(charges, charge)
	}

	if len(charges) == 0 {
		return nil, errors.New("no charges found with status: " + status)
	}

	return charges, nil
}

// ProcessPayment - Atualiza status para "paid"
func (s *ChargeService) ProcessPayment(chargeID uuid.UUID, paymentMethod string) (*domain.ChargeDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	checkQuery := `
		SELECT id FROM charges 
		WHERE id = $1 AND status = 'pending'
		FOR UPDATE
	`
	var id uuid.UUID
	err = tx.QueryRowContext(ctx, checkQuery, chargeID).Scan(&id)
	if err != nil {
		return nil, errors.New("charge not found or already processed")
	}

	updateQuery := `
		UPDATE charges
		SET 
			status = 'paid',
			payment_method = $1,
			updated_at = NOW()
		WHERE id = $2
		RETURNING id, amount, currency, status,
			payment_method, created_at, updated_at, description
	`

	row := tx.QueryRowContext(ctx, updateQuery, paymentMethod, chargeID)
	var charge domain.ChargeDTO
	err = row.Scan(
		&charge.ID,
		&charge.Amount,
		&charge.Currency,
		&charge.Status,
		&charge.PaymentMethod,
		&charge.CreatedAt,
		&charge.UpdatedAt,
		&charge.Description,
	)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return &charge, nil
}

// CancelCharge - Cancela uma cobrança pendente
func (s *ChargeService) CancelCharge(id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	query := `
		UPDATE charges
		SET 
			status = 'canceled',
			updated_at = NOW()
		WHERE id = $1 AND status = 'pending'
	`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("no pending charge found with id: " + id.String())
	}

	return nil
}
