package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts"

	"github.com/lib/pq"
)

type invoiceRepository struct {
	db *sql.DB
}

func NewInvoiceRepository(db *sql.DB) contracts.InvoiceRepositoryContract {
	return &invoiceRepository{db: db}
}

func (r *invoiceRepository) Create(invoice *entities.Invoice) error {
	accountTaxIDs := pq.Array(invoice.AccountTaxIDs)
	defaultTaxRatesIDs := pq.Array(invoice.DefaultTaxRatesIDs)
	paymentMethodTypes := pq.Array(invoice.PaymentSettings.PaymentMethodTypes)

	// Handle nullable StartingBalance
	var startingBalance sql.NullInt64
	if invoice.StartingBalance != nil {
		startingBalance = sql.NullInt64{Int64: *invoice.StartingBalance, Valid: true}
	}

	customerAddressJSON, _ := json.Marshal(invoice.CustomerAddress)
	customerShippingJSON, _ := json.Marshal(invoice.CustomerShipping)
	customerTaxIDsJSON, _ := json.Marshal(invoice.CustomerTaxIDs)
	discountsJSON, _ := json.Marshal(invoice.Discounts)
	metadataJSON, _ := json.Marshal(invoice.Metadata)
	paymentMethodOptionsJSON, _ := json.Marshal(invoice.PaymentSettings.PaymentMethodOptions)
	shippingCostJSON, _ := json.Marshal(invoice.ShippingCost)
	shippingDetailsJSON, _ := json.Marshal(invoice.ShippingDetails)
	totalDiscountAmountsJSON, _ := json.Marshal(invoice.TotalDiscountAmounts)
	totalTaxAmountsJSON, _ := json.Marshal(invoice.TotalTaxAmounts)
	customFieldsJSON, _ := json.Marshal(invoice.CustomFields)
	automaticTaxLiabilityJSON, _ := json.Marshal(invoice.AutomaticTax.Liability)

	var fromInvoiceID sql.NullString
	if invoice.FromInvoice != nil && invoice.FromInvoice.Invoice != nil {
		fromInvoiceID = sql.NullString{String: *invoice.FromInvoice.Invoice, Valid: true}
	}

	_, err := r.db.Exec(`
		INSERT INTO invoices (
			id, object, account_country, account_name, account_tax_ids, amount_due, amount_paid, 
			amount_remaining, amount_shipping, application, attempt_count, attempted, auto_advance, 
			billing_reason, collection_method, created, currency, custom_fields, customer_id, 
			customer_address, customer_email, customer_name, customer_phone, customer_shipping, 
			customer_tax_exempt, customer_tax_ids, default_payment_method_id, default_source_id, 
			default_tax_rates_ids, description, discounts, due_date, ending_balance, footer, 
			from_invoice_id, hosted_invoice_url, invoice_pdf, last_finalization_error, 
			latest_revision_id, livemode, metadata, next_payment_attempt, number, on_behalf_of_id,
			payment_settings_payment_method_options, payment_settings_payment_method_types, 
			period_end, period_start, post_payment_credit_notes_amount, pre_payment_credit_notes_amount, 
			receipt_number, shipping_cost, shipping_details, starting_balance, statement_descriptor, 
			status, status_transitions_finalized_at, status_transitions_marked_uncollectible_at, 
			status_transitions_paid_at, status_transitions_voided_at, subscription_id, subtotal, 
			subtotal_excluding_tax, test_clock_id, total, total_discount_amounts, total_excluding_tax, 
			total_tax_amounts, webhooks_delivered_at, automatic_tax_enabled, automatic_tax_liability,
			automatic_tax_status, issuer_type
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19,
			$20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36,
			$37, $38, $39, $40, $41, $42, $43, $44, $45, $46, $47, $48, $49, $50, $51, $52, $53,
			$54, $55, $56, $57, $58, $59, $60, $61, $62, $63, $64, $65, $66, $67, $68, $69, $70,
			$71, $72, $73
		)`,
		invoice.ID, invoice.Object, invoice.AccountCountry, invoice.AccountName, accountTaxIDs,
		invoice.AmountDue, invoice.AmountPaid, invoice.AmountRemaining, invoice.AmountShipping,
		invoice.Application, invoice.AttemptCount, invoice.Attempted, invoice.AutoAdvance,
		invoice.BillingReason, invoice.CollectionMethod, invoice.Created, invoice.Currency,
		customFieldsJSON, invoice.Customer, customerAddressJSON, invoice.CustomerEmail,
		invoice.CustomerName, invoice.CustomerPhone, customerShippingJSON, invoice.CustomerTaxExempt,
		customerTaxIDsJSON, invoice.DefaultPaymentMethod, invoice.DefaultSource, defaultTaxRatesIDs,
		invoice.Description, discountsJSON, invoice.DueDate, invoice.EndingBalance, invoice.Footer,
		fromInvoiceID, invoice.HostedInvoiceURL, invoice.InvoicePdf, invoice.LastFinalizationError,
		invoice.LatestRevision, invoice.Livemode, metadataJSON, invoice.NextPaymentAttempt,
		invoice.Number, invoice.OnBehalfOf, paymentMethodOptionsJSON, paymentMethodTypes,
		invoice.PeriodEnd, invoice.PeriodStart, invoice.PostPaymentCreditNotesAmount,
		invoice.PrePaymentCreditNotesAmount, invoice.ReceiptNumber, shippingCostJSON,
		shippingDetailsJSON, startingBalance, invoice.StatementDescriptor, invoice.Status,
		invoice.StatusTransitions.FinalizedAt, invoice.StatusTransitions.MarkedUncollectibleAt,
		invoice.StatusTransitions.PaidAt, invoice.StatusTransitions.VoidedAt, invoice.Subscription,
		invoice.Subtotal, invoice.SubtotalExcludingTax, invoice.TestClock, invoice.Total,
		totalDiscountAmountsJSON, invoice.TotalExcludingTax, totalTaxAmountsJSON,
		invoice.WebhooksDeliveredAt, invoice.AutomaticTax.Enabled, automaticTaxLiabilityJSON,
		invoice.AutomaticTax.Status, invoice.Issuer.Type,
	)

	if err != nil {
		log.Printf("Error creating invoice: %v", err)
		return fmt.Errorf("failed to create invoice: %w", err)
	}

	for _, item := range invoice.Lines.Data {
		if err := r.createLineItem(invoice.ID, &item); err != nil {
			return err
		}
	}

	return nil
}

func (r *invoiceRepository) GetByID(id string) (*entities.Invoice, error) {
	var invoice entities.Invoice
	var startingBalance sql.NullInt64

	var customerAddressJSON, customerShippingJSON, customerTaxIDsJSON, discountsJSON []byte
	var lastFinalizationErrorJSON, metadataJSON, paymentSettingsPaymentMethodOptionsJSON []byte
	var shippingCostJSON, shippingDetailsJSON, totalDiscountAmountsJSON, totalTaxAmountsJSON []byte
	var customFieldsJSON, automaticTaxLiabilityJSON []byte
	var fromInvoiceID sql.NullString

	row := r.db.QueryRow(`
		SELECT
			id, object, account_country, account_name, account_tax_ids, amount_due, amount_paid, 
			amount_remaining, amount_shipping, application, attempt_count, attempted, auto_advance, 
			billing_reason, collection_method, created, currency, custom_fields, customer_id, 
			customer_address, customer_email, customer_name, customer_phone, customer_shipping,
			customer_tax_exempt, customer_tax_ids, default_payment_method_id, default_source_id,
			default_tax_rates_ids, description, discounts, due_date, ending_balance, footer,
			from_invoice_id, hosted_invoice_url, invoice_pdf, last_finalization_error,
			latest_revision_id, livemode, metadata, next_payment_attempt, number, on_behalf_of_id,
			payment_settings_payment_method_options, payment_settings_payment_method_types,
			period_end, period_start, post_payment_credit_notes_amount, pre_payment_credit_notes_amount,
			receipt_number, shipping_cost, shipping_details, starting_balance, statement_descriptor,
			status, status_transitions_finalized_at, status_transitions_marked_uncollectible_at,
			status_transitions_paid_at, status_transitions_voided_at, subscription_id, subtotal,
			subtotal_excluding_tax, test_clock_id, total, total_discount_amounts, total_excluding_tax,
			total_tax_amounts, webhooks_delivered_at, automatic_tax_enabled, automatic_tax_liability,
			automatic_tax_status, issuer_type
		FROM invoices WHERE id = $1`, id)

	err := row.Scan(
		&invoice.ID, &invoice.Object, &invoice.AccountCountry, &invoice.AccountName,
		pq.Array(&invoice.AccountTaxIDs), &invoice.AmountDue, &invoice.AmountPaid,
		&invoice.AmountRemaining, &invoice.AmountShipping, &invoice.Application,
		&invoice.AttemptCount, &invoice.Attempted, &invoice.AutoAdvance, &invoice.BillingReason,
		&invoice.CollectionMethod, &invoice.Created, &invoice.Currency, &customFieldsJSON,
		&invoice.Customer, &customerAddressJSON, &invoice.CustomerEmail, &invoice.CustomerName,
		&invoice.CustomerPhone, &customerShippingJSON, &invoice.CustomerTaxExempt,
		&customerTaxIDsJSON, &invoice.DefaultPaymentMethod, &invoice.DefaultSource,
		pq.Array(&invoice.DefaultTaxRatesIDs), &invoice.Description, &discountsJSON,
		&invoice.DueDate, &invoice.EndingBalance, &invoice.Footer, &fromInvoiceID,
		&invoice.HostedInvoiceURL, &invoice.InvoicePdf, &lastFinalizationErrorJSON,
		&invoice.LatestRevision, &invoice.Livemode, &metadataJSON, &invoice.NextPaymentAttempt,
		&invoice.Number, &invoice.OnBehalfOf, &paymentSettingsPaymentMethodOptionsJSON,
		pq.Array(&invoice.PaymentSettings.PaymentMethodTypes), &invoice.PeriodEnd,
		&invoice.PeriodStart, &invoice.PostPaymentCreditNotesAmount,
		&invoice.PrePaymentCreditNotesAmount, &invoice.ReceiptNumber, &shippingCostJSON,
		&shippingDetailsJSON, &startingBalance, &invoice.StatementDescriptor,
		&invoice.Status, &invoice.StatusTransitions.FinalizedAt,
		&invoice.StatusTransitions.MarkedUncollectibleAt, &invoice.StatusTransitions.PaidAt,
		&invoice.StatusTransitions.VoidedAt, &invoice.Subscription, &invoice.Subtotal,
		&invoice.SubtotalExcludingTax, &invoice.TestClock, &invoice.Total, &totalDiscountAmountsJSON,
		&invoice.TotalExcludingTax, &totalTaxAmountsJSON, &invoice.WebhooksDeliveredAt,
		&invoice.AutomaticTax.Enabled, &automaticTaxLiabilityJSON, &invoice.AutomaticTax.Status,
		&invoice.Issuer.Type,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("invoice not found: %w", err)
		}
		return nil, fmt.Errorf("failed to scan invoice: %w", err)
	}

	// Handle starting balance
	if startingBalance.Valid {
		invoice.StartingBalance = &startingBalance.Int64
	}

	if err := unmarshalJSONFields(&invoice, customerAddressJSON, customerShippingJSON,
		customerTaxIDsJSON, discountsJSON, lastFinalizationErrorJSON, metadataJSON,
		paymentSettingsPaymentMethodOptionsJSON, shippingCostJSON, shippingDetailsJSON,
		totalDiscountAmountsJSON, totalTaxAmountsJSON, customFieldsJSON, automaticTaxLiabilityJSON); err != nil {
		return nil, err
	}

	if fromInvoiceID.Valid {
		invoice.FromInvoice = &entities.FromInvoice{Invoice: &fromInvoiceID.String}
	}

	lineItems, err := r.getLineItemsByInvoiceID(invoice.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get line items: %w", err)
	}
	invoice.Lines.Data = lineItems

	return &invoice, nil
}

// ... [Keep all other existing methods exactly the same] ...

func (r *invoiceRepository) Update(invoice *entities.Invoice) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	accountTaxIDs := pq.Array(invoice.AccountTaxIDs)
	defaultTaxRatesIDs := pq.Array(invoice.DefaultTaxRatesIDs)
	paymentMethodTypes := pq.Array(invoice.PaymentSettings.PaymentMethodTypes)

	// Handle nullable StartingBalance
	var startingBalance sql.NullInt64
	if invoice.StartingBalance != nil {
		startingBalance = sql.NullInt64{Int64: *invoice.StartingBalance, Valid: true}
	}

	customerAddressJSON, _ := json.Marshal(invoice.CustomerAddress)
	customerShippingJSON, _ := json.Marshal(invoice.CustomerShipping)
	customerTaxIDsJSON, _ := json.Marshal(invoice.CustomerTaxIDs)
	discountsJSON, _ := json.Marshal(invoice.Discounts)
	metadataJSON, _ := json.Marshal(invoice.Metadata)
	paymentMethodOptionsJSON, _ := json.Marshal(invoice.PaymentSettings.PaymentMethodOptions)
	shippingCostJSON, _ := json.Marshal(invoice.ShippingCost)
	shippingDetailsJSON, _ := json.Marshal(invoice.ShippingDetails)
	totalDiscountAmountsJSON, _ := json.Marshal(invoice.TotalDiscountAmounts)
	totalTaxAmountsJSON, _ := json.Marshal(invoice.TotalTaxAmounts)
	customFieldsJSON, _ := json.Marshal(invoice.CustomFields)
	automaticTaxLiabilityJSON, _ := json.Marshal(invoice.AutomaticTax.Liability)

	var fromInvoiceID sql.NullString
	if invoice.FromInvoice != nil && invoice.FromInvoice.Invoice != nil {
		fromInvoiceID = sql.NullString{String: *invoice.FromInvoice.Invoice, Valid: true}
	}

	_, err = tx.Exec(`
		UPDATE invoices SET
			object = $2, account_country = $3, account_name = $4, account_tax_ids = $5, 
			amount_due = $6, amount_paid = $7, amount_remaining = $8, amount_shipping = $9, 
			application = $10, attempt_count = $11, attempted = $12, auto_advance = $13, 
			billing_reason = $14, collection_method = $15, created = $16, currency = $17, 
			custom_fields = $18, customer_id = $19, customer_address = $20, customer_email = $21, 
			customer_name = $22, customer_phone = $23, customer_shipping = $24, 
			customer_tax_exempt = $25, customer_tax_ids = $26, default_payment_method_id = $27, 
			default_source_id = $28, default_tax_rates_ids = $29, description = $30, 
			discounts = $31, due_date = $32, ending_balance = $33, footer = $34, 
			from_invoice_id = $35, hosted_invoice_url = $36, invoice_pdf = $37, 
			last_finalization_error = $38, latest_revision_id = $39, livemode = $40, 
			metadata = $41, next_payment_attempt = $42, number = $43, on_behalf_of_id = $44,
			payment_settings_payment_method_options = $45, payment_settings_payment_method_types = $46, 
			period_end = $47, period_start = $48, post_payment_credit_notes_amount = $49, 
			pre_payment_credit_notes_amount = $50, receipt_number = $51, shipping_cost = $52, 
			shipping_details = $53, starting_balance = $54, statement_descriptor = $55, 
			status = $56, status_transitions_finalized_at = $57, 
			status_transitions_marked_uncollectible_at = $58, status_transitions_paid_at = $59, 
			status_transitions_voided_at = $60, subscription_id = $61, subtotal = $62, 
			subtotal_excluding_tax = $63, test_clock_id = $64, total = $65, 
			total_discount_amounts = $66, total_excluding_tax = $67, total_tax_amounts = $68, 
			webhooks_delivered_at = $69, automatic_tax_enabled = $70, automatic_tax_liability = $71,
			automatic_tax_status = $72, issuer_type = $73
		WHERE id = $1`,
		invoice.ID, invoice.Object, invoice.AccountCountry, invoice.AccountName, accountTaxIDs,
		invoice.AmountDue, invoice.AmountPaid, invoice.AmountRemaining, invoice.AmountShipping,
		invoice.Application, invoice.AttemptCount, invoice.Attempted, invoice.AutoAdvance,
		invoice.BillingReason, invoice.CollectionMethod, invoice.Created, invoice.Currency,
		customFieldsJSON, invoice.Customer, customerAddressJSON, invoice.CustomerEmail,
		invoice.CustomerName, invoice.CustomerPhone, customerShippingJSON, invoice.CustomerTaxExempt,
		customerTaxIDsJSON, invoice.DefaultPaymentMethod, invoice.DefaultSource, defaultTaxRatesIDs,
		invoice.Description, discountsJSON, invoice.DueDate, invoice.EndingBalance, invoice.Footer,
		fromInvoiceID, invoice.HostedInvoiceURL, invoice.InvoicePdf, invoice.LastFinalizationError,
		invoice.LatestRevision, invoice.Livemode, metadataJSON, invoice.NextPaymentAttempt,
		invoice.Number, invoice.OnBehalfOf, paymentMethodOptionsJSON, paymentMethodTypes,
		invoice.PeriodEnd, invoice.PeriodStart, invoice.PostPaymentCreditNotesAmount,
		invoice.PrePaymentCreditNotesAmount, invoice.ReceiptNumber, shippingCostJSON,
		shippingDetailsJSON, startingBalance, invoice.StatementDescriptor, invoice.Status,
		invoice.StatusTransitions.FinalizedAt, invoice.StatusTransitions.MarkedUncollectibleAt,
		invoice.StatusTransitions.PaidAt, invoice.StatusTransitions.VoidedAt, invoice.Subscription,
		invoice.Subtotal, invoice.SubtotalExcludingTax, invoice.TestClock, invoice.Total,
		totalDiscountAmountsJSON, invoice.TotalExcludingTax, totalTaxAmountsJSON,
		invoice.WebhooksDeliveredAt, invoice.AutomaticTax.Enabled, automaticTaxLiabilityJSON,
		invoice.AutomaticTax.Status, invoice.Issuer.Type,
	)

	if err != nil {
		return fmt.Errorf("failed to update invoice: %w", err)
	}

	_, err = tx.Exec("DELETE FROM invoice_line_items WHERE invoice_id = $1", invoice.ID)
	if err != nil {
		return fmt.Errorf("failed to delete existing line items: %w", err)
	}

	for _, item := range invoice.Lines.Data {
		if err := r.createLineItemInTx(tx, invoice.ID, &item); err != nil {
			return err
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
