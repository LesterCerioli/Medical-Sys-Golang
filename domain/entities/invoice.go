package entities

type Invoice struct {
	ID                           string            `json:"id"`
	Object                       string            `json:"object"`
	AccountCountry               *string           `json:"account_country"`
	AccountName                  *string           `json:"account_name"`
	AccountTaxIDs                []*string         `json:"account_tax_ids"` // Assuming array of strings for now
	AmountDue                    int64             `json:"amount_due"`
	AmountPaid                   int64             `json:"amount_paid"`
	AmountRemaining              int64             `json:"amount_remaining"`
	AmountShipping               int64             `json:"amount_shipping"`
	Application                  *string           `json:"application"` // Could be an object
	ApplicationFeeAmount         *int64            `json:"application_fee_amount"`
	AttemptCount                 int64             `json:"attempt_count"`
	Attempted                    bool              `json:"attempted"`
	AutoAdvance                  *bool             `json:"auto_advance"`
	AutomaticTax                 AutomaticTax      `json:"automatic_tax"`
	BillingReason                *string           `json:"billing_reason"`
	Charge                       *string           `json:"charge"` // Could be an object
	CollectionMethod             *string           `json:"collection_method"`
	Created                      int64             `json:"created"` // Timestamp, consider time.Time
	Currency                     string            `json:"currency"`
	CustomFields                 []*CustomField    `json:"custom_fields"`
	Customer                     *string           `json:"customer"` // Could be an object
	CustomerAddress              *Address          `json:"customer_address"`
	CustomerEmail                *string           `json:"customer_email"`
	CustomerName                 *string           `json:"customer_name"`
	CustomerPhone                *string           `json:"customer_phone"`
	CustomerShipping             *ShippingDetails  `json:"customer_shipping"`
	CustomerTaxExempt            *string           `json:"customer_tax_exempt"`
	CustomerTaxIDs               []*CustomerTaxID  `json:"customer_tax_ids"`
	DefaultPaymentMethod         *string           `json:"default_payment_method"` // Could be an object
	DefaultSource                *string           `json:"default_source"`         // Could be an object
	DefaultTaxRates              []*TaxRate        `json:"default_tax_rates"`
	DefaultTaxRatesIDs           []string          `json:"default_tax_rates_ids"`
	StartingBalance              *int64            `json:"starting_balance"` // Using pointer to handle null values
	Description                  *string           `json:"description"`
	Discount                     *Discount         `json:"discount"`
	Discounts                    []*string         `json:"discounts"`    // Array of discount IDs or objects
	DueDate                      *int64            `json:"due_date"`     // Timestamp, consider time.Time
	EffectiveAt                  *int64            `json:"effective_at"` // Timestamp, consider time.Time
	EndingBalance                *int64            `json:"ending_balance"`
	Footer                       *string           `json:"footer"`
	FromInvoice                  *FromInvoice      `json:"from_invoice"`
	HostedInvoiceURL             *string           `json:"hosted_invoice_url"`
	InvoicePdf                   *string           `json:"invoice_pdf"`
	Issuer                       *InvoiceIssuer    `json:"issuer"`
	LastFinalizationError        *Error            `json:"last_finalization_error"`
	LatestRevision               *string           `json:"latest_revision"` // Could be an object
	Lines                        InvoiceLinesList  `json:"lines"`
	Livemode                     bool              `json:"livemode"`
	Metadata                     map[string]string `json:"metadata"`
	NextPaymentAttempt           *int64            `json:"next_payment_attempt"` // Timestamp, consider time.Time
	Number                       *string           `json:"number"`
	OnBehalfOf                   *string           `json:"on_behalf_of"` // Could be an object
	Paid                         bool              `json:"paid"`
	PaidOutOfBand                bool              `json:"paid_out_of_band"`
	PaymentIntent                *string           `json:"payment_intent"` // Could be an object
	PaymentSettings              PaymentSettings   `json:"payment_settings"`
	PeriodEnd                    int64             `json:"period_end"`   // Timestamp, consider time.Time
	PeriodStart                  int64             `json:"period_start"` // Timestamp, consider time.Time
	PostPaymentCreditNotesAmount int64             `json:"post_payment_credit_notes_amount"`
	PrePaymentCreditNotesAmount  int64             `json:"pre_payment_credit_notes_amount"`
	Quote                        *string           `json:"quote"` // Could be an object
	ReceiptNumber                *string           `json:"receipt_number"`
	Rendering                    *Rendering        `json:"rendering"`
	RenderingOptions             *RenderingOptions `json:"rendering_options"` // Deprecated
	ShippingCost                 *ShippingCost     `json:"shipping_cost"`
	ShippingDetails              *ShippingDetails  `json:"shipping_details"`
	StartDate                    *int64            `json:"start_date"` // Timestamp, consider time.Time
	StatementDescriptor          *string           `json:"statement_descriptor"`
	Status                       *string           `json:"status"`
	StatusTransitions            StatusTransitions `json:"status_transitions"`
	Subscription                 *string           `json:"subscription"` // Could be an object
	Subtotal                     int64             `json:"subtotal"`
	SubtotalExcludingTax         *int64            `json:"subtotal_excluding_tax"`
	Tax                          *int64            `json:"tax"`
	TestClock                    *string           `json:"test_clock"` // Could be an object
	Total                        int64             `json:"total"`
	TotalDiscountAmounts         []*DiscountAmount `json:"total_discount_amounts"`
	TotalExcludingTax            *int64            `json:"total_excluding_tax"`
	TotalTaxAmounts              []*TaxAmount      `json:"total_tax_amounts"`
	TransferData                 *TransferData     `json:"transfer_data"`
	WebhooksDeliveredAt          *int64            `json:"webhooks_delivered_at"` // Timestamp, consider time.Time
}
type AutomaticTax struct {
	Enabled   bool    `json:"enabled"`
	Liability *string `json:"liability"`
	Status    *string `json:"status"`
}
type CustomField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
type Address struct {
	City       *string `json:"city"`
	Country    *string `json:"country"`
	Line1      *string `json:"line1"`
	Line2      *string `json:"line2"`
	PostalCode *string `json:"postal_code"`
	State      *string `json:"state"`
}
type CustomerTaxID struct {
	Type  string  `json:"type"`
	Value *string `json:"value"`
}
type TaxRate struct {
	ID           string            `json:"id"`
	Object       string            `json:"object"`
	Active       bool              `json:"active"`
	Country      *string           `json:"country"`
	Created      int64             `json:"created"`
	Description  *string           `json:"description"`
	DisplayName  *string           `json:"display_name"`
	Inclusive    bool              `json:"inclusive"`
	Jurisdiction *string           `json:"jurisdiction"`
	Livemode     bool              `json:"livemode"`
	Metadata     map[string]string `json:"metadata"`
	Percentage   float64           `json:"percentage"`
	State        *string           `json:"state"`
	TaxType      *string           `json:"tax_type"`
}
type Discount struct {
	ID       string  `json:"id"`
	Object   string  `json:"object"`
	Coupon   *Coupon `json:"coupon"`
	Customer *string `json:"customer"`
	End      *int64  `json:"end"`
	Start    int64   `json:"start"`
}
type Coupon struct {
	ID               string            `json:"id"`
	Object           string            `json:"object"`
	AmountOff        *int64            `json:"amount_off"`
	Created          int64             `json:"created"`
	Currency         *string           `json:"currency"`
	Duration         string            `json:"duration"` // "forever", "once", "repeating"
	DurationInMonths *int64            `json:"duration_in_months"`
	Livemode         bool              `json:"livemode"`
	MaxRedemptions   *int64            `json:"max_redemptions"`
	Metadata         map[string]string `json:"metadata"`
	Name             *string           `json:"name"`
	PercentOff       *float64          `json:"percent_off"`
	RedeemBy         *int64            `json:"redeem_by"`
	TimesRedeemed    int64             `json:"times_redeemed"`
	Valid            bool              `json:"valid"`
}
type FromInvoice struct {
	Action  string  `json:"action"`
	Invoice *string `json:"invoice"` // ID of the source invoice
}
type InvoiceIssuer struct {
	Type string `json:"type"` // "self" or "customer"

}
type Error struct {
	Charge        *string             `json:"charge"`
	Code          *string             `json:"code"`
	DeclineCode   *string             `json:"decline_code"`
	DocURL        *string             `json:"doc_url"`
	Message       *string             `json:"message"`
	Param         *string             `json:"param"`
	PaymentIntent *PaymentIntentError `json:"payment_intent"` // Simplified, actual object is more complex
	PaymentMethod *PaymentMethodError `json:"payment_method"` // Simplified
	SetupIntent   *SetupIntentError   `json:"setup_intent"`   // Simplified
	Source        *SourceError        `json:"source"`         // Simplified
	Type          string              `json:"type"`
}
type PaymentIntentError struct {
	ID string `json:"id"`
}
type PaymentMethodError struct {
	ID string `json:"id"`
}
type SetupIntentError struct {
	ID string `json:"id"`
	// Add other relevant fields
}
type SourceError struct {
	ID string `json:"id"`
}
type InvoiceLinesList struct {
	Object     string            `json:"object"`
	Data       []InvoiceLineItem `json:"data"`
	HasMore    bool              `json:"has_more"`
	TotalCount *int64            `json:"total_count"`
	URL        string            `json:"url"`
}
type InvoiceLineItem struct {
	ID                     string            `json:"id"`
	Object                 string            `json:"object"` // "line_item"
	Amount                 int64             `json:"amount"`
	AmountExcludingTax     *int64            `json:"amount_excluding_tax"`
	Currency               string            `json:"currency"`
	Description            *string           `json:"description"`
	DiscountAmounts        []*DiscountAmount `json:"discount_amounts"`
	Discountable           bool              `json:"discountable"`
	Discounts              []*string         `json:"discounts"`    // Array of discount IDs or objects
	InvoiceItem            *string           `json:"invoice_item"` // ID of the invoiceitem associated with this line item
	Livemode               bool              `json:"livemode"`
	Metadata               map[string]string `json:"metadata"`
	Period                 Period            `json:"period"`
	Plan                   *Plan             `json:"plan"`
	Price                  *Price            `json:"price"`
	Proration              bool              `json:"proration"`
	ProrationDetails       *ProrationDetails `json:"proration_details"`
	Quantity               *int64            `json:"quantity"` // Can be null for some types
	Subscription           *string           `json:"subscription"`
	SubscriptionItem       *string           `json:"subscription_item"`
	TaxAmounts             []*TaxAmount      `json:"tax_amounts"`
	TaxRates               []*TaxRate        `json:"tax_rates"`
	Type                   string            `json:"type"`                      // "invoiceitem" or "subscription"
	UnitAmountExcludingTax *string           `json:"unit_amount_excluding_tax"` // Decimal string
}
type Period struct {
	End   int64 `json:"end"`
	Start int64 `json:"start"`
}
type Plan struct {
	ID       string  `json:"id"`
	Object   string  `json:"object"`
	Active   bool    `json:"active"`
	Amount   *int64  `json:"amount"`
	Currency *string `json:"currency"`
	Interval *string `json:"interval"`
	Nickname *string `json:"nickname"`
}

type Price struct {
	ID                string             `json:"id"`
	Object            string             `json:"object"`
	Active            bool               `json:"active"`
	BillingScheme     *string            `json:"billing_scheme"`
	Created           int64              `json:"created"`
	Currency          string             `json:"currency"`
	Livemode          bool               `json:"livemode"`
	LookupKey         *string            `json:"lookup_key"`
	Metadata          map[string]string  `json:"metadata"`
	Nickname          *string            `json:"nickname"`
	Product           *string            `json:"product"` // ID of the product
	Recurring         *Recurring         `json:"recurring"`
	TaxBehavior       *string            `json:"tax_behavior"`
	TiersMode         *string            `json:"tiers_mode"`
	TransformQuantity *TransformQuantity `json:"transform_quantity"`
	Type              string             `json:"type"`
	UnitAmount        *int64             `json:"unit_amount"`
	UnitAmountDecimal *string            `json:"unit_amount_decimal"`
}
type Recurring struct {
	AggregateUsage  *string `json:"aggregate_usage"`
	Interval        string  `json:"interval"`
	IntervalCount   int64   `json:"interval_count"`
	TrialPeriodDays *int64  `json:"trial_period_days"`
	UsageType       string  `json:"usage_type"`
}
type TransformQuantity struct {
	DivideBy int64  `json:"divide_by"`
	Round    string `json:"round"`
}
type ProrationDetails struct {
	CreditedItems *ProrationCreditedItems `json:"credited_items"`
}
type ProrationCreditedItems struct {
	Invoice          string   `json:"invoice"`            // The ID of the invoice that credited the items.
	InvoiceLineItems []string `json:"invoice_line_items"` // The invoice line items that were credited.
}
type PaymentSettings struct {
	DefaultMandate            *string               `json:"default_mandate"`
	PaymentMethodOptions      *PaymentMethodOptions `json:"payment_method_options"`
	PaymentMethodTypes        []*string             `json:"payment_method_types"` // Array of strings
	StatementDescriptor       *string               `json:"statement_descriptor"`
	StatementDescriptorSuffix *string               `json:"statement_descriptor_suffix"`
}
type PaymentMethodOptions struct {
	Bancontact      *PaymentMethodOptionItem     `json:"bancontact"`
	Card            *PaymentMethodOptionItemCard `json:"card"`
	CustomerBalance *PaymentMethodOptionItem     `json:"customer_balance"`
	Konbini         *PaymentMethodOptionItem     `json:"konbini"`
	UsBankAccount   *PaymentMethodOptionItem     `json:"us_bank_account"`
	// Add other payment method types as needed
}
type PaymentMethodOptionItem struct {
	PreferredLanguage *string `json:"preferred_language"`
}
type PaymentMethodOptionItemCard struct {
	Installments                   *Installments   `json:"installments"`
	MandateOptions                 *MandateOptions `json:"mandate_options"`
	Network                        *string         `json:"network"`
	RequestThreeDSecure            *string         `json:"request_three_d_secure"`
	StatementDescriptorSuffixKana  *string         `json:"statement_descriptor_suffix_kana"`
	StatementDescriptorSuffixKanji *string         `json:"statement_descriptor_suffix_kanji"`
}
type Installments struct {
	AvailablePlans []*InstallmentPlan `json:"available_plans"`
	Enabled        bool               `json:"enabled"`
	Plan           *InstallmentPlan   `json:"plan"`
}
type InstallmentPlan struct {
	Count    int64  `json:"count"`
	Interval string `json:"interval"`
	Type     string `json:"type"`
}
type MandateOptions struct {
	Amount         *int64   `json:"amount"`
	AmountType     *string  `json:"amount_type"`
	Description    *string  `json:"description"`
	EndDate        *int64   `json:"end_date"`
	Interval       *string  `json:"interval"`
	IntervalCount  *int64   `json:"interval_count"`
	Reference      *string  `json:"reference"`
	StartDate      *int64   `json:"start_date"`
	SupportedTypes []string `json:"supported_types"`
}

type StatusTransitions struct {
	FinalizedAt           *int64 `json:"finalized_at"`
	MarkedUncollectibleAt *int64 `json:"marked_uncollectible_at"`
	PaidAt                *int64 `json:"paid_at"`
	VoidedAt              *int64 `json:"voided_at"`
}
type RenderingOptions struct {
	AmountTaxDisplay *string `json:"amount_tax_display"`
}
type Rendering struct {
	AmountTaxDisplay *string     `json:"amount_tax_display"`
	Pdf              *PdfOptions `json:"pdf"`
}
type PdfOptions struct {
	PageSize *string `json:"page_size"`
}
type ShippingCost struct {
	Amount             int64           `json:"amount"`
	AmountExcludingTax *int64          `json:"amount_excluding_tax"`
	AmountIncludingTax *int64          `json:"amount_including_tax"`
	Currency           string          `json:"currency"`
	ShippingRate       *string         `json:"shipping_rate"`
	TaxBreakdown       []*TaxBreakdown `json:"tax_breakdown"`
	Taxes              []*TaxAmount    `json:"taxes"`
}
type TaxBreakdown struct {
	Amount           int64    `json:"amount"`
	Rate             *TaxRate `json:"rate"`
	TaxabilityReason *string  `json:"taxability_reason"`
	TaxableAmount    int64    `json:"taxable_amount"`
}
type ShippingDetails struct {
	Address        *Address `json:"address"`
	Name           *string  `json:"name"`
	Phone          *string  `json:"phone"`
	TrackingNumber *string  `json:"tracking_number"`
}
type DiscountAmount struct {
	Amount   int64   `json:"amount"`
	Discount *string `json:"discount"`
}
type TaxAmount struct {
	Amount    int64   `json:"amount"`
	Inclusive bool    `json:"inclusive"`
	TaxRate   *string `json:"tax_rate"`
}
type TransferData struct {
	Amount      *int64  `json:"amount"`
	Destination *string `json:"destination"`
}
type Liability struct {
	Account *string `json:"account"`
	Type    string  `json:"type"`
}
