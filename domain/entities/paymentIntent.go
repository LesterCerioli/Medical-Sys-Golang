package entities

import (
	"time"

	"github.com/google/uuid"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type PaymentIntent struct {
	gorm.Model
	ID                                uuid.UUID      `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	OrganizationID                    uuid.UUID      `json:"organization_id" gorm:"type:uuid"`
	AmountCapturable                  int64          `json:"amount_capturable"`
	AmountDetails                     int64          `json:"amount_received"`
	CanceledAt                        *time.Time     `json:"canceled_at" gorm:"type:timestamp;null"`
	CaptureMethod                     string         `json:"capture_method" gorm:"type:varchar(50)"`
	ConfirmationMethod                string         `json:"confirmation_method" gorm:"type:varchar(50)"`
	Currency                          string         `json:"currency" gorm:"type:varchar(3)"`
	CustomerID                        *string        `json:"customer_id" gorm:"type:varchar(255);null"`
	Description                       *string        `json:"description" gorm:"type:text;null"`
	InvoiceID                         *string        `json:"invoice_id" gorm:"type:varchar(255);null"`
	LastPaymentError                  datatypes.JSON `json:"last_payment_error" gorm:"type:jsonb;null"`
	LatestCharge                      *string        `json:"latest_charge" gorm:"type:varchar(255);null"`
	Livemode                          bool           `json:"livemode" gorm:"default:false"`
	Metadata                          datatypes.JSON `json:"metadata" gorm:"type:jsonb"`
	NextAction                        datatypes.JSON `json:"next_action" gorm:"type:jsonb;null"`
	OnBehalfOf                        *string        `json:"on_behalf_of" gorm:"type:varchar(255);null"`
	PaymentMethodID                   *string        `json:"payment_method_id" gorm:"type:varchar(255);null"`
	PaymentMethodConfigurationDetails datatypes.JSON `json:"payment_method_configuration_details" gorm:"type:jsonb"`
	PaymentMethodOptions              datatypes.JSON `json:"payment_method_options" gorm:"type:jsonb"`
	PaymentMethodTypes                datatypes.JSON `json:"payment_method_types" gorm:"type:jsonb"`
	Processing                        datatypes.JSON `json:"processing" gorm:"type:jsonb;null"`
	ReceiptEmail                      *string        `json:"receipt_email" gorm:"type:varchar(255);null"`
	Review                            *string        `json:"review" gorm:"type:varchar(255);null"`
	SetupFutureUsage                  *string        `json:"setup_future_usage" gorm:"type:varchar(50);null"`
	Shipping                          datatypes.JSON `json:"shipping" gorm:"type:jsonb;null"`
	Source                            *string        `json:"source" gorm:"type:varchar(255);null"`
	StatementDescriptor               *string        `json:"statement_descriptor" gorm:"type:varchar(255);null"`
	StatementDescriptorSuffix         *string        `json:"statement_descriptor_suffix" gorm:"type:varchar(255);null"`
	Status                            string         `json:"status" gorm:"type:varchar(50)"`
	TransferData                      datatypes.JSON `json:"transfer_data" gorm:"type:jsonb;null"`
	TransferGroup                     *string        `json:"transfer_group" gorm:"type:varchar(255);null"`
	InternalAmount                    float64        `json:"internal_amount" gorm:"type:decimal(12,2)"`
}
