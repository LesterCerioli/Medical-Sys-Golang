package entities

// Address is a nested struct for billing and shipping details.
type Address struct {
	City       *string `json:"city"`
	Country    *string `json:"country"`
	Line1      *string `json:"line1"`
	Line2      *string `json:"line2"`
	PostalCode *string `json:"postal_code"`
	State      *string `json:"state"`
}

// BillingDetails is a nested struct within Charge.
type BillingDetails struct {
	Address *Address `json:"address"`
	Email   *string  `json:"email"`
	Name    *string  `json:"name"`
	Phone   *string  `json:"phone"`
}

// Charge represents a Stripe charge object.
// Reference: https://stripe.com/docs/api/charges/object
type Charge struct {
	ID                               string                 `json:"id"` // Stripe charge ID, e.g., "ch_3MmlLrLkdIwHu7ix0snN0B15"
	Object                           string                 `json:"object"` // Should always be "charge"
	Amount                           int64                  `json:"amount"` // Amount in cents
	AmountCaptured                   int64                  `json:"amount_captured"`
	AmountRefunded                   int64                  `json:"amount_refunded"`
	Application                      *string                `json:"application"`
	ApplicationFee                   *string                `json:"application_fee"` // ID of the application fee if any
	ApplicationFeeAmount             *int64                 `json:"application_fee_amount"` // Amount of application fee in cents
	BalanceTransaction               *string                `json:"balance_transaction"` // ID of the balance transaction
	BillingDetails                   BillingDetails         `json:"billing_details"`
	CalculatedStatementDescriptor    *string                `json:"calculated_statement_descriptor"`
	Captured                         bool                   `json:"captured"`
	Created                          int64                  `json:"created"` // Unix timestamp
	Currency                         string                 `json:"currency"` // 3-letter ISO currency code
	Customer                         *string                `json:"customer"` // ID of the customer this charge is for if one exists
	Description                      *string                `json:"description"`
	Dispute                          *string                `json:"dispute"` // ID of the dispute if the charge has been disputed
	FailureCode                      *string                `json:"failure_code"`
	FailureMessage                   *string                `json:"failure_message"`
	FraudDetails                     map[string]string      `json:"fraud_details"` // TODO: Define a struct if specific fields are needed
	Invoice                          *string                `json:"invoice"` // ID of the invoice this charge is for if one exists
	Livemode                         bool                   `json:"livemode"`
	Metadata                         map[string]string      `json:"metadata"`
	OnBehalfOf                       *string                `json:"on_behalf_of"` // ID of the account this charge is for if using Connect
	Outcome                          map[string]interface{} `json:"outcome"` // TODO: Define a struct for Outcome for more specific typing
	Paid                             bool                   `json:"paid"`
	PaymentIntent                    *string                `json:"payment_intent"` // ID of the PaymentIntent associated with this charge
	PaymentMethod                    *string                `json:"payment_method"` // ID of the payment method used in this charge
	PaymentMethodDetails             map[string]interface{} `json:"payment_method_details"` // TODO: Define a struct for PaymentMethodDetails
	ReceiptEmail                     *string                `json:"receipt_email"`
	ReceiptNumber                    *string                `json:"receipt_number"`
	ReceiptURL                       *string                `json:"receipt_url"`
	Refunded                         bool                   `json:"refunded"`
	Refunds                          *RefundList            `json:"refunds"` // A list of refunds that have been applied to this charge.
	Review                           *string                `json:"review"` // ID of the review associated with this charge if one exists
	Shipping                         *ShippingDetails       `json:"shipping"`
	Source                           *Source                `json:"source"` // For card charges, the ID of the card source. For other charges, the ID of the source object.
	SourceTransfer                   *string                `json:"source_transfer"` // ID of the SourceTransfer if this charge is part of a SourceTransfer
	StatementDescriptor              *string                `json:"statement_descriptor"`
	StatementDescriptorSuffix        *string                `json:"statement_descriptor_suffix"`
	Status                           string                 `json:"status"` // e.g., "succeeded", "pending", "failed"
	TransferData                     *TransferData          `json:"transfer_data"` // An object that contains information about the transfer requirements for the charge
	TransferGroup                    *string                `json:"transfer_group"` // A string that identifies this transaction as part of a group
}

// RefundList represents a list of refunds.
type RefundList struct {
	Object  string   `json:"object"` // Should be "list"
	Data    []Refund `json:"data"`
	HasMore bool     `json:"has_more"`
	URL     string   `json:"url"`
}

// Refund represents a Stripe refund object.
// This is a simplified version. Add more fields as needed.
type Refund struct {
	ID                 string            `json:"id"`
	Object             string            `json:"object"` // Should be "refund"
	Amount             int64             `json:"amount"`
	BalanceTransaction *string           `json:"balance_transaction"`
	Charge             *string           `json:"charge"` // ID of the charge that was refunded
	Created            int64             `json:"created"`
	Currency           string            `json:"currency"`
	Metadata           map[string]string `json:"metadata"`
	Reason             *string           `json:"reason"`
	ReceiptNumber      *string           `json:"receipt_number"`
	SourceTransferReversal *string       `json:"source_transfer_reversal"`
	Status             *string           `json:"status"`
	TransferReversal   *string           `json:"transfer_reversal"`
}

// ShippingDetails represents shipping information.
type ShippingDetails struct {
	Address        *Address `json:"address"`
	Carrier        *string  `json:"carrier"`
	Name           *string  `json:"name"`
	Phone          *string  `json:"phone"`
	TrackingNumber *string  `json:"tracking_number"`
}

// Source represents a Stripe source object.
// This is a simplified version. Add more fields as needed.
type Source struct {
	ID     string                 `json:"id"`
	Object string                 `json:"object"`
	Type   string                 `json:"type"`
	// Add other source type specific fields if necessary
	// e.g., Card *CardSource `json:"card,omitempty"`
}

// TransferData contains information about the transfer requirements for the charge.
type TransferData struct {
	Amount      *int64  `json:"amount"` // Amount in cents to transfer to the destination account
	Destination *string `json:"destination"` // ID of the account receiving the transfer
}
