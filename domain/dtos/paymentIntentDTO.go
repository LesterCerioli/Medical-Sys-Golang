package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type PaymentIntentDTO struct {
	ID                                uuid.UUID      `json:"id"`
	AmountCapturable                  int64          `json:"amount_capturable"`
	AmountReceived                    int64          `json:"amount_received"`
	CanceledAt                        *time.Time     `json:"canceled_at"`
	CaptureMethod                     string         `json:"capture_method"`
	ConfirmationMethod                string         `json:"confirmation_method"`
	Currency                          string         `json:"currency"`
	CustomerID                        *string        `json:"customer_id"`
	Description                       *string        `json:"description"`
	InvoiceID                         *string        `json:"invoice_id"`
	LastPaymentError                  datatypes.JSON `json:"last_payment_error"`
	LatestCharge                      *string        `json:"latest_charge"`
	Livemode                          bool           `json:"livemode"`
	Metadata                          datatypes.JSON `json:"metadata"`
	NextAction                        datatypes.JSON `json:"next_action"`
	OnBehalfOf                        *string        `json:"on_behalf_of"`
	PaymentMethodID                   *string        `json:"payment_method_id"`
	PaymentMethodConfigurationDetails datatypes.JSON `json:"payment_method_configuration_details"`
	PaymentMethodOptions              datatypes.JSON `json:"payment_method_options"`
	PaymentMethodTypes                datatypes.JSON `json:"payment_method_types"`
	Processing                        datatypes.JSON `json:"processing"`
	ReceiptEmail                      *string        `json:"receipt_email"`
	Review                            *string        `json:"review"`
	SetupFutureUsage                  *string        `json:"setup_future_usage"`
	Shipping                          datatypes.JSON `json:"shipping"`
	Source                            *string        `json:"source"`
	StatementDescriptor               *string        `json:"statement_descriptor"`
	StatementDescriptorSuffix         *string        `json:"statement_descriptor_suffix"`
	Status                            string         `json:"status"`
	TransferData                      datatypes.JSON `json:"transfer_data"`
	TransferGroup                     *string        `json:"transfer_group"`
}
