package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChargeStatus string

const (
	Pending   ChargeStatus = "PENDING"
	Succeeded ChargeStatus = "SUCCEEDED"
	Failed    ChargeStatus = "FAILED"
	Refunded  ChargeStatus = "REFUNDED"
	Unknown   ChargeStatus = "UNKNOWN"
)

type Charge struct {
	gorm.Model
	ID             uuid.UUID    `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Amount         float64      `json:"amount"`
	Currency       string       `json:"currency"`
	Organization   string       `json:"organization"`
	OrganizationID uuid.UUID    `json:"organization_id" gorm:"type:uuid"`
	Description    *string      `json:"description,omitempty"`
	Customer       *Customer    `json:"customer"`
	PaymentMethod  string       `json:"payment_method"`
	Status         ChargeStatus `json:"status"`
	StripeChargeID string       `json:"stripe_charge_id"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

func (c *Charge) MarkAsSucceeded() {
	c.Status = Succeeded
	c.UpdatedAt = time.Now()
}

func (c *Charge) MarkAsFailed() {
	c.Status = Failed
	c.UpdatedAt = time.Now()
}
func MapStripeStatus(stripeStatus string) ChargeStatus {
	switch stripeStatus {
	case "succeeded":
		return Succeeded
	case "pending":
		return Pending
	case "failed":
		return Failed
	case "refunded":
		return Refunded
	default:
		return Unknown
	}
}
