package implementations

import (
	"context"
	"fmt"
	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts"
	"time"

	"github.com/google/uuid"
)

type ChargeService struct {
	chargeRepo contracts.ChargeRepositoryContract
	timeout    time.Duration
}

func NewChargeService(chargeRepo contracts.ChargeRepositoryContract) *ChargeService {
	return &ChargeService{
		chargeRepo: chargeRepo,
		timeout:    5 * time.Second,
	}
}

func (s *ChargeService) CreateCharge(ctx context.Context, charge *entities.Charge) (*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if charge.CreatedAt.IsZero() {
		charge.CreatedAt = time.Now()
	}
	if charge.UpdatedAt.IsZero() {
		charge.UpdatedAt = time.Now()
	}

	if charge.Status == "" {
		charge.Status = entities.Pending
	}

	createdCharge, err := s.chargeRepo.Create(ctx, charge)
	if err != nil {
		return nil, fmt.Errorf("failed to create charge: %w", err)
	}

	return createdCharge, nil
}

func (s *ChargeService) GetChargeByID(ctx context.Context, id string) (*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charge, err := s.chargeRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get charge by ID: %w", err)
	}

	return charge, nil
}

func (s *ChargeService) GetChargeByStripeID(ctx context.Context, stripeChargeID string) (*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charge, err := s.chargeRepo.FindByStripeChargeID(ctx, stripeChargeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get charge by Stripe ID: %w", err)
	}

	return charge, nil
}

func (s *ChargeService) UpdateCharge(ctx context.Context, charge *entities.Charge) (*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	updatedCharge, err := s.chargeRepo.Update(ctx, charge)
	if err != nil {
		return nil, fmt.Errorf("failed to update charge: %w", err)
	}

	return updatedCharge, nil
}

func (s *ChargeService) GetChargesByStatus(ctx context.Context, status entities.ChargeStatus) ([]*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charges, err := s.chargeRepo.GetByStatus(ctx, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get charges by status: %w", err)
	}

	return charges, nil
}

func (s *ChargeService) GetChargesCreatedBetween(ctx context.Context, from, to time.Time) ([]*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charges, err := s.chargeRepo.FindByCreatedAt(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get charges created between dates: %w", err)
	}

	return charges, nil
}

func (s *ChargeService) GetChargesUpdatedBetween(ctx context.Context, from, to time.Time) ([]*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charges, err := s.chargeRepo.FindByUpdatedAt(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get charges updated between dates: %w", err)
	}

	return charges, nil
}

func (s *ChargeService) ProcessPayment(ctx context.Context, chargeID uuid.UUID, paymentMethod string) (*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charge, err := s.chargeRepo.FindByID(ctx, chargeID.String())
	if err != nil {
		return nil, fmt.Errorf("failed to find charge: %w", err)
	}
	if charge == nil {
		return nil, fmt.Errorf("charge not found")
	}

	charge.PaymentMethod = paymentMethod
	charge.Status = entities.Succeeded
	charge.UpdatedAt = time.Now()

	updatedCharge, err := s.chargeRepo.Update(ctx, charge)
	if err != nil {
		return nil, fmt.Errorf("failed to process payment: %w", err)
	}

	return updatedCharge, nil
}

func (s *ChargeService) CancelCharge(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charge, err := s.chargeRepo.FindByID(ctx, id.String())
	if err != nil {
		return fmt.Errorf("failed to find charge: %w", err)
	}
	if charge == nil {
		return fmt.Errorf("charge not found")
	}

	if charge.Status != entities.Pending {
		return fmt.Errorf("only pending charges can be canceled")
	}

	charge.Status = entities.Failed
	charge.UpdatedAt = time.Now()

	_, err = s.chargeRepo.Update(ctx, charge)
	if err != nil {
		return fmt.Errorf("failed to cancel charge: %w", err)
	}

	return nil
}

func (s *ChargeService) MarkChargeAsPaid(ctx context.Context, id uuid.UUID) (*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charge, err := s.chargeRepo.FindByID(ctx, id.String())
	if err != nil {
		return nil, fmt.Errorf("failed to find charge: %w", err)
	}
	if charge == nil {
		return nil, fmt.Errorf("charge not found")
	}

	charge.Status = entities.Succeeded
	charge.UpdatedAt = time.Now()

	updatedCharge, err := s.chargeRepo.Update(ctx, charge)
	if err != nil {
		return nil, fmt.Errorf("failed to mark charge as paid: %w", err)
	}

	return updatedCharge, nil
}

func (s *ChargeService) RefundCharge(ctx context.Context, id uuid.UUID, amount float64) (*entities.Charge, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	charge, err := s.chargeRepo.FindByID(ctx, id.String())
	if err != nil {
		return nil, fmt.Errorf("failed to find charge: %w", err)
	}
	if charge == nil {
		return nil, fmt.Errorf("charge not found")
	}

	if charge.Status != entities.Succeeded {
		return nil, fmt.Errorf("only succeeded charges can be refunded")
	}

	if amount > charge.Amount {
		return nil, fmt.Errorf("refund amount cannot exceed charge amount")
	}

	charge.Status = entities.Failed // or you might have a Refunded status
	charge.UpdatedAt = time.Now()

	updatedCharge, err := s.chargeRepo.Update(ctx, charge)
	if err != nil {
		return nil, fmt.Errorf("failed to process refund: %w", err)
	}

	return updatedCharge, nil
}
