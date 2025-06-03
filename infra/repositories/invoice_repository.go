package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt" // Added for potential fmt.Errorf
	"log" // Added for logging errors, can be replaced by a proper logger

	"medical-sas-api/domain/entities"
	"medical-sas-api/domain/repositories/contracts"

	"github.com/lib/pq" // PostgreSQL driver
)

type invoiceRepository struct {
	db *sql.DB
}

// NewInvoiceRepository creates a new instance of InvoiceRepository.
func NewInvoiceRepository(db *sql.DB) contracts.InvoiceRepositoryContract {
	return &invoiceRepository{db: db}
}

// Create inserts a new invoice and its associated data into the database.
func (r *invoiceRepository) Create(invoice *entities.Invoice) error {
	tx, err := r.db.Begin()
	if err != nil {
		log.Printf("Error beginning transaction: %v", err)
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p) // re-throw panic after Rollback
		} else if err != nil {
			tx.Rollback() // err is non-nil; don't change it
		} else {
			err = tx.Commit() // if err is nil, Commit will return the error
			if err != nil {
				log.Printf("Error committing transaction: %v", err)
			}
		}
	}()

	// Marshal JSONB fields from invoice struct
	customerAddressJSON, err := json.Marshal(invoice.CustomerAddress)
	if err != nil {
		log.Printf("Error marshalling CustomerAddress: %v", err)
		return fmt.Errorf("marshalling CustomerAddress: %w", err)
	}
	if string(customerAddressJSON) == "null" { // Handle empty address object
		customerAddressJSON = nil
	}


	customerShippingJSON, err := json.Marshal(invoice.CustomerShipping)
	if err != nil {
		log.Printf("Error marshalling CustomerShipping: %v", err)
		return fmt.Errorf("marshalling CustomerShipping: %w", err)
	}
	if string(customerShippingJSON) == "null" {
		customerShippingJSON = nil
	}

	customerTaxIDsJSON, err := json.Marshal(invoice.CustomerTaxIDs)
	if err != nil {
		log.Printf("Error marshalling CustomerTaxIDs: %v", err)
		return fmt.Errorf("marshalling CustomerTaxIDs: %w", err)
	}
    if string(customerTaxIDsJSON) == "null" {
		customerTaxIDsJSON = nil
	}

	discountsJSON, err := json.Marshal(invoice.Discounts) // Top-level discounts
	if err != nil {
		log.Printf("Error marshalling Discounts: %v", err)
		return fmt.Errorf("marshalling Discounts: %w", err)
	}
    if string(discountsJSON) == "null" {
		discountsJSON = nil
	}

	lastFinalizationErrorJSON, err := json.Marshal(invoice.LastFinalizationError)
	if err != nil {
		log.Printf("Error marshalling LastFinalizationError: %v", err)
		return fmt.Errorf("marshalling LastFinalizationError: %w", err)
	}
    if string(lastFinalizationErrorJSON) == "null" {
		lastFinalizationErrorJSON = nil
	}

	metadataJSON, err := json.Marshal(invoice.Metadata)
	if err != nil {
		log.Printf("Error marshalling Metadata: %v", err)
		return fmt.Errorf("marshalling Metadata: %w", err)
	}
    if string(metadataJSON) == "null" { // Ensure empty map becomes {} not null
        metadataJSON, _ = json.Marshal(map[string]string{})
    }


	paymentSettingsPaymentMethodOptionsJSON, err := json.Marshal(invoice.PaymentSettings.PaymentMethodOptions)
	if err != nil {
		log.Printf("Error marshalling PaymentMethodOptions: %v", err)
		return fmt.Errorf("marshalling PaymentMethodOptions: %w", err)
	}
    if string(paymentSettingsPaymentMethodOptionsJSON) == "null" {
		paymentSettingsPaymentMethodOptionsJSON = nil
	}

	shippingCostJSON, err := json.Marshal(invoice.ShippingCost)
	if err != nil {
		log.Printf("Error marshalling ShippingCost: %v", err)
		return fmt.Errorf("marshalling ShippingCost: %w", err)
	}
    if string(shippingCostJSON) == "null" {
		shippingCostJSON = nil
	}

	shippingDetailsJSON, err := json.Marshal(invoice.ShippingDetails)
	if err != nil {
		log.Printf("Error marshalling ShippingDetails: %v", err)
		return fmt.Errorf("marshalling ShippingDetails: %w", err)
	}
    if string(shippingDetailsJSON) == "null" {
		shippingDetailsJSON = nil
	}

    totalDiscountAmountsJSON, err := json.Marshal(invoice.TotalDiscountAmounts)
    if err != nil {
        log.Printf("Error marshalling TotalDiscountAmounts: %v", err)
        return fmt.Errorf("marshalling TotalDiscountAmounts: %w", err)
    }
    if string(totalDiscountAmountsJSON) == "null" {
        totalDiscountAmountsJSON = nil
    }

    totalTaxAmountsJSON, err := json.Marshal(invoice.TotalTaxAmounts)
    if err != nil {
        log.Printf("Error marshalling TotalTaxAmounts: %v", err)
        return fmt.Errorf("marshalling TotalTaxAmounts: %w", err)
    }
    if string(totalTaxAmountsJSON) == "null" {
        totalTaxAmountsJSON = nil
    }

    automaticTaxLiabilityJSON, err := json.Marshal(invoice.AutomaticTax.Liability)
    if err != nil {
        log.Printf("Error marshalling AutomaticTax.Liability: %v", err)
        return fmt.Errorf("marshalling AutomaticTax.Liability: %w", err)
    }
    if string(automaticTaxLiabilityJSON) == "null" {
        automaticTaxLiabilityJSON = nil
    }

    customFieldsJSON, err := json.Marshal(invoice.CustomFields)
    if err != nil {
        log.Printf("Error marshalling CustomFields: %v", err)
        return fmt.Errorf("marshalling CustomFields: %w", err)
    }
    if string(customFieldsJSON) == "null" {
		customFieldsJSON = nil
	}


	stmt := `
		INSERT INTO invoices (
			id, object, account_country, account_name, account_tax_ids, amount_due, amount_paid, amount_remaining, amount_shipping,
			application, attempt_count, attempted, auto_advance, billing_reason, collection_method, created, currency,
			custom_fields, customer_id, customer_address, customer_email, customer_name, customer_phone, customer_shipping,
			customer_tax_exempt, customer_tax_ids, default_payment_method_id, default_source_id, default_tax_rates_ids,
			description, discounts, due_date, ending_balance, footer, from_invoice_id, hosted_invoice_url, invoice_pdf,
			last_finalization_error, latest_revision_id, livemode, metadata, next_payment_attempt, number, on_behalf_of_id,
			payment_settings_payment_method_options, payment_settings_payment_method_types, period_end, period_start,
			post_payment_credit_notes_amount, pre_payment_credit_notes_amount, receipt_number, shipping_cost, shipping_details,
			starting_balance, statement_descriptor, status, status_transitions_finalized_at,
			status_transitions_marked_uncollectible_at, status_transitions_paid_at, status_transitions_voided_at,
			subscription_id, subtotal, subtotal_excluding_tax, test_clock_id, total, total_discount_amounts,
			total_excluding_tax, total_tax_amounts, webhooks_delivered_at, automatic_tax_enabled, automatic_tax_liability,
			automatic_tax_status, issuer_type
			-- parent_invoice_id, issuer_user_id, issuer_organization_id are omitted as they are not standard Stripe fields used in entities
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36, $37, $38, $39, $40,
			$41, $42, $43, $44, $45, $46, $47, $48, $49, $50, $51, $52, $53, $54, $55, $56, $57, $58, $59, $60,
			$61, $62, $63, $64, $65, $66, $67, $68, $69, $70, $71, $72
		)`
	_, err = tx.Exec(stmt,
		invoice.ID, invoice.Object, invoice.AccountCountry, invoice.AccountName, pq.Array(invoice.AccountTaxIDs), invoice.AmountDue, invoice.AmountPaid, invoice.AmountRemaining, invoice.AmountShipping,
		invoice.Application, invoice.AttemptCount, invoice.Attempted, invoice.AutoAdvance, invoice.BillingReason, invoice.CollectionMethod, invoice.Created, invoice.Currency,
		customFieldsJSON, invoice.Customer, customerAddressJSON, invoice.CustomerEmail, invoice.CustomerName, invoice.CustomerPhone, customerShippingJSON,
		invoice.CustomerTaxExempt, customerTaxIDsJSON, invoice.DefaultPaymentMethod, invoice.DefaultSource, pq.Array(invoice.DefaultTaxRatesIDs), // Assuming DefaultTaxRatesIDs is a helper on entities.Invoice from []*TaxRate
		invoice.Description, discountsJSON, invoice.DueDate, invoice.EndingBalance, invoice.Footer, invoice.FromInvoice.Invoice, // Assuming FromInvoice.Invoice is the ID
		invoice.HostedInvoiceURL, invoice.InvoicePdf, lastFinalizationErrorJSON, invoice.LatestRevision, invoice.Livemode, metadataJSON, invoice.NextPaymentAttempt, invoice.Number, invoice.OnBehalfOf,
		paymentSettingsPaymentMethodOptionsJSON, pq.Array(invoice.PaymentSettings.PaymentMethodTypes), invoice.PeriodEnd, invoice.PeriodStart,
		invoice.PostPaymentCreditNotesAmount, invoice.PrePaymentCreditNotesAmount, invoice.ReceiptNumber, shippingCostJSON, shippingDetailsJSON,
		invoice.StartingBalance, invoice.StatementDescriptor, invoice.Status, invoice.StatusTransitions.FinalizedAt,
		invoice.StatusTransitions.MarkedUncollectibleAt, invoice.StatusTransitions.PaidAt, invoice.StatusTransitions.VoidedAt,
		invoice.Subscription, invoice.Subtotal, invoice.SubtotalExcludingTax, invoice.TestClock, invoice.Total, totalDiscountAmountsJSON,
		invoice.TotalExcludingTax, totalTaxAmountsJSON, invoice.WebhooksDeliveredAt, invoice.AutomaticTax.Enabled, automaticTaxLiabilityJSON,
		invoice.AutomaticTax.Status, invoice.Issuer.Type,
	)
	if err != nil {
		log.Printf("Error inserting invoice: %v", err)
		return fmt.Errorf("inserting invoice: %w", err)
	}

	for _, lineItem := range invoice.Lines.Data {
		lineItemMetadataJSON, err := json.Marshal(lineItem.Metadata)
		if err != nil {
            log.Printf("Error marshalling line item metadata: %v", err)
			return fmt.Errorf("marshalling line item metadata: %w", err)
		}
        if string(lineItemMetadataJSON) == "null" {
             lineItemMetadataJSON, _ = json.Marshal(map[string]string{})
        }

		lineItemDiscountsJSON, err := json.Marshal(lineItem.Discounts)
		if err != nil {
            log.Printf("Error marshalling line item discounts: %v", err)
			return fmt.Errorf("marshalling line item discounts: %w", err)
		}
        if string(lineItemDiscountsJSON) == "null" {
			lineItemDiscountsJSON = nil
		}

        lineItemTaxAmountsJSON, err := json.Marshal(lineItem.TaxAmounts)
        if err != nil {
            log.Printf("Error marshalling line item tax amounts: %v", err)
            return fmt.Errorf("marshalling line item tax amounts: %w", err)
        }
        if string(lineItemTaxAmountsJSON) == "null" {
			lineItemTaxAmountsJSON = nil
		}

        lineItemTaxRatesJSON, err := json.Marshal(lineItem.TaxRates)
         if err != nil {
            log.Printf("Error marshalling line item tax rates: %v", err)
            return fmt.Errorf("marshalling line item tax rates: %w", err)
        }
        if string(lineItemTaxRatesJSON) == "null" {
			lineItemTaxRatesJSON = nil
		}

        prorationDetailsJSON, err := json.Marshal(lineItem.ProrationDetails)
        if err != nil {
            log.Printf("Error marshalling line item proration details: %v", err)
            return fmt.Errorf("marshalling line item proration details: %w", err)
        }
        if string(prorationDetailsJSON) == "null" {
			prorationDetailsJSON = nil
		}


		stmtLines := `
			INSERT INTO invoice_line_items (
				id, invoice_id, object, amount, amount_excluding_tax, currency, description, discountable, discounts,
				livemode, metadata, period_start, period_end, price_id, proration, proration_details, quantity,
				subscription_id, subscription_item_id, tax_amounts, tax_rates, type, unit_amount_excluding_tax
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)`
		_, err = tx.Exec(stmtLines,
			lineItem.ID, invoice.ID, lineItem.Object, lineItem.Amount, lineItem.AmountExcludingTax, lineItem.Currency, lineItem.Description, lineItem.Discountable, lineItemDiscountsJSON,
			lineItem.Livemode, lineItemMetadataJSON, lineItem.Period.Start, lineItem.Period.End, lineItem.Price.ID, // Assuming Price.ID
			lineItem.Proration, prorationDetailsJSON, lineItem.Quantity, lineItem.Subscription, lineItem.SubscriptionItem,
			lineItemTaxAmountsJSON, lineItemTaxRatesJSON, lineItem.Type, lineItem.UnitAmountExcludingTax,
		)
		if err != nil {
			log.Printf("Error inserting line item %s: %v", lineItem.ID, err)
			return fmt.Errorf("inserting line item %s: %w", lineItem.ID, err)
		}
	}

	stmtListDetails := `INSERT INTO invoice_list_details (invoice_id, object, has_more, total_count, url) VALUES ($1, $2, $3, $4, $5)`
	_, err = tx.Exec(stmtListDetails, invoice.ID, invoice.Lines.Object, invoice.Lines.HasMore, invoice.Lines.TotalCount, invoice.Lines.URL)
	if err != nil {
		log.Printf("Error inserting invoice list details: %v", err)
		return fmt.Errorf("inserting invoice list details: %w", err)
	}

	return nil // Error will be handled by defer func for commit/rollback
}

// GetByID retrieves an invoice by its ID.
func (r *invoiceRepository) GetByID(id string) (*entities.Invoice, error) {
	var invoice entities.Invoice
	// Placeholders for JSONB fields from DB
	var customerAddressJSON, customerShippingJSON, customerTaxIDsJSON, discountsJSON, lastFinalizationErrorJSON, metadataJSON []byte
	var paymentSettingsPaymentMethodOptionsJSON, shippingCostJSON, shippingDetailsJSON, totalDiscountAmountsJSON, totalTaxAmountsJSON []byte
    var automaticTaxLiabilityJSON, customFieldsJSON []byte
    var fromInvoiceID sql.NullString // For nullable from_invoice_id

	// Need to select all fields that were inserted in Create
	// This is a simplified list for brevity in the placeholder
	row := r.db.QueryRow(`
		SELECT
			id, object, account_country, account_name, account_tax_ids, amount_due, amount_paid, amount_remaining, amount_shipping,
			application, attempt_count, attempted, auto_advance, billing_reason, collection_method, created, currency,
			custom_fields, customer_id, customer_address, customer_email, customer_name, customer_phone, customer_shipping,
			customer_tax_exempt, customer_tax_ids, default_payment_method_id, default_source_id, default_tax_rates_ids,
			description, discounts, due_date, ending_balance, footer, from_invoice_id, hosted_invoice_url, invoice_pdf,
			last_finalization_error, latest_revision_id, livemode, metadata, next_payment_attempt, number, on_behalf_of_id,
			payment_settings_payment_method_options, payment_settings_payment_method_types, period_end, period_start,
			post_payment_credit_notes_amount, pre_payment_credit_notes_amount, receipt_number, shipping_cost, shipping_details,
			starting_balance, statement_descriptor, status, status_transitions_finalized_at,
			status_transitions_marked_uncollectible_at, status_transitions_paid_at, status_transitions_voided_at,
			subscription_id, subtotal, subtotal_excluding_tax, test_clock_id, total, total_discount_amounts,
			total_excluding_tax, total_tax_amounts, webhooks_delivered_at, automatic_tax_enabled, automatic_tax_liability,
			automatic_tax_status, issuer_type
		FROM invoices WHERE id = $1`, id)

	err := row.Scan(
		&invoice.ID, &invoice.Object, &invoice.AccountCountry, &invoice.AccountName, pq.Array(&invoice.AccountTaxIDs), &invoice.AmountDue, &invoice.AmountPaid, &invoice.AmountRemaining, &invoice.AmountShipping,
		&invoice.Application, &invoice.AttemptCount, &invoice.Attempted, &invoice.AutoAdvance, &invoice.BillingReason, &invoice.CollectionMethod, &invoice.Created, &invoice.Currency,
		&customFieldsJSON, &invoice.Customer, &customerAddressJSON, &invoice.CustomerEmail, &invoice.CustomerName, &invoice.CustomerPhone, &customerShippingJSON,
		&invoice.CustomerTaxExempt, &customerTaxIDsJSON, &invoice.DefaultPaymentMethod, &invoice.DefaultSource, pq.Array(&invoice.DefaultTaxRatesIDs),
		&invoice.Description, &discountsJSON, &invoice.DueDate, &invoice.EndingBalance, &invoice.Footer, &fromInvoiceID,
		&invoice.HostedInvoiceURL, &invoice.InvoicePdf, &lastFinalizationErrorJSON, &invoice.LatestRevision, &invoice.Livemode, &metadataJSON, &invoice.NextPaymentAttempt, &invoice.Number, &invoice.OnBehalfOf,
		&paymentSettingsPaymentMethodOptionsJSON, pq.Array(&invoice.PaymentSettings.PaymentMethodTypes), &invoice.PeriodEnd, &invoice.PeriodStart,
		&invoice.PostPaymentCreditNotesAmount, &invoice.PrePaymentCreditNotesAmount, &invoice.ReceiptNumber, &shippingCostJSON, &shippingDetailsJSON,
		&invoice.StartingBalance, &invoice.StatementDescriptor, &invoice.Status, &invoice.StatusTransitions.FinalizedAt,
		&invoice.StatusTransitions.MarkedUncollectibleAt, &invoice.StatusTransitions.PaidAt, &invoice.StatusTransitions.VoidedAt,
		&invoice.Subscription, &invoice.Subtotal, &invoice.SubtotalExcludingTax, &invoice.TestClock, &invoice.Total, &totalDiscountAmountsJSON,
		&invoice.TotalExcludingTax, &totalTaxAmountsJSON, &invoice.WebhooksDeliveredAt, &invoice.AutomaticTax.Enabled, &automaticTaxLiabilityJSON,
		&invoice.AutomaticTax.Status, &invoice.Issuer.Type,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("invoice not found")
		}
		log.Printf("Error scanning invoice %s: %v", id, err)
		return nil, fmt.Errorf("scanning invoice %s: %w", id, err)
	}

    if fromInvoiceID.Valid {
        invoice.FromInvoice = &entities.FromInvoice{Invoice: &fromInvoiceID.String} // Assuming action is implicit or not stored directly
    }

	// Unmarshal JSONB fields
	if customerAddressJSON != nil {
		if err := json.Unmarshal(customerAddressJSON, &invoice.CustomerAddress); err != nil {
            log.Printf("Error unmarshalling CustomerAddress for invoice %s: %v", id, err)
			return nil, fmt.Errorf("unmarshalling CustomerAddress for invoice %s: %w", id, err)
		}
	}
    if customerShippingJSON != nil {
		if err := json.Unmarshal(customerShippingJSON, &invoice.CustomerShipping); err != nil {
            log.Printf("Error unmarshalling CustomerShipping for invoice %s: %v", id, err)
			return nil, fmt.Errorf("unmarshalling CustomerShipping for invoice %s: %w", id, err)
		}
	}
    if customerTaxIDsJSON != nil {
        if err := json.Unmarshal(customerTaxIDsJSON, &invoice.CustomerTaxIDs); err != nil {
            log.Printf("Error unmarshalling CustomerTaxIDs for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling CustomerTaxIDs for invoice %s: %w", id, err)
        }
    }
    if discountsJSON != nil {
        if err := json.Unmarshal(discountsJSON, &invoice.Discounts); err != nil {
             log.Printf("Error unmarshalling Discounts for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling Discounts for invoice %s: %w", id, err)
        }
    }
    if lastFinalizationErrorJSON != nil {
        if err := json.Unmarshal(lastFinalizationErrorJSON, &invoice.LastFinalizationError); err != nil {
            log.Printf("Error unmarshalling LastFinalizationError for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling LastFinalizationError for invoice %s: %w", id, err)
        }
    }
	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &invoice.Metadata); err != nil {
            log.Printf("Error unmarshalling Metadata for invoice %s: %v", id, err)
			return nil, fmt.Errorf("unmarshalling Metadata for invoice %s: %w", id, err)
		}
	}
    if paymentSettingsPaymentMethodOptionsJSON != nil {
        if err := json.Unmarshal(paymentSettingsPaymentMethodOptionsJSON, &invoice.PaymentSettings.PaymentMethodOptions); err != nil {
            log.Printf("Error unmarshalling PaymentMethodOptions for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling PaymentMethodOptions for invoice %s: %w", id, err)
        }
    }
    if shippingCostJSON != nil {
        if err := json.Unmarshal(shippingCostJSON, &invoice.ShippingCost); err != nil {
            log.Printf("Error unmarshalling ShippingCost for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling ShippingCost for invoice %s: %w", id, err)
        }
    }
    if shippingDetailsJSON != nil {
        if err := json.Unmarshal(shippingDetailsJSON, &invoice.ShippingDetails); err != nil {
            log.Printf("Error unmarshalling ShippingDetails for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling ShippingDetails for invoice %s: %w", id, err)
        }
    }
    if totalDiscountAmountsJSON != nil {
        if err := json.Unmarshal(totalDiscountAmountsJSON, &invoice.TotalDiscountAmounts); err != nil {
            log.Printf("Error unmarshalling TotalDiscountAmounts for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling TotalDiscountAmounts for invoice %s: %w", id, err)
        }
    }
    if totalTaxAmountsJSON != nil {
        if err := json.Unmarshal(totalTaxAmountsJSON, &invoice.TotalTaxAmounts); err != nil {
            log.Printf("Error unmarshalling TotalTaxAmounts for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling TotalTaxAmounts for invoice %s: %w", id, err)
        }
    }
    if automaticTaxLiabilityJSON != nil {
        if err := json.Unmarshal(automaticTaxLiabilityJSON, &invoice.AutomaticTax.Liability); err != nil {
            log.Printf("Error unmarshalling AutomaticTax.Liability for invoice %s: %v", id, err)
            return nil, fmt.Errorf("unmarshalling AutomaticTax.Liability for invoice %s: %w", id, err)
        }
    }
    if customFieldsJSON != nil {
		if err := json.Unmarshal(customFieldsJSON, &invoice.CustomFields); err != nil {
			log.Printf("Error unmarshalling CustomFields for invoice %s: %v", id, err)
			return nil, fmt.Errorf("unmarshalling CustomFields for invoice %s: %w", id, err)
		}
	}


	// Query invoice_line_items
	lineItemRows, err := r.db.Query(`
		SELECT id, object, amount, amount_excluding_tax, currency, description, discountable, discounts,
		       livemode, metadata, period_start, period_end, price_id, proration, proration_details, quantity,
		       subscription_id, subscription_item_id, tax_amounts, tax_rates, type, unit_amount_excluding_tax
		FROM invoice_line_items WHERE invoice_id = $1`, id)
	if err != nil {
		log.Printf("Error querying line items for invoice %s: %v", id, err)
		return nil, fmt.Errorf("querying line items for invoice %s: %w", id, err)
	}
	defer lineItemRows.Close()

	var lineItems []entities.InvoiceLineItem
	for lineItemRows.Next() {
		var item entities.InvoiceLineItem
		var lineItemMetadataJSON, lineItemDiscountsJSON, lineItemTaxAmountsJSON, lineItemTaxRatesJSON, prorationDetailsJSON []byte
        var priceID sql.NullString // For nullable price_id

		err := lineItemRows.Scan(
			&item.ID, &item.Object, &item.Amount, &item.AmountExcludingTax, &item.Currency, &item.Description, &item.Discountable, &lineItemDiscountsJSON,
			&item.Livemode, &lineItemMetadataJSON, &item.Period.Start, &item.Period.End, &priceID, &item.Proration, &prorationDetailsJSON, &item.Quantity,
			&item.Subscription, &item.SubscriptionItem, &lineItemTaxAmountsJSON, &lineItemTaxRatesJSON, &item.Type, &item.UnitAmountExcludingTax,
		)
		if err != nil {
			log.Printf("Error scanning line item for invoice %s: %v", id, err)
			return nil, fmt.Errorf("scanning line item for invoice %s: %w", id, err)
		}

        if priceID.Valid {
            item.Price = &entities.Price{ID: priceID.String} // Simplified; only populating ID
        }

		if lineItemMetadataJSON != nil {
			if err := json.Unmarshal(lineItemMetadataJSON, &item.Metadata); err != nil {
                log.Printf("Error unmarshalling line item metadata for invoice %s: %v", id, err)
				return nil, fmt.Errorf("unmarshalling line item metadata for invoice %s: %w", id, err)
			}
		}
        if lineItemDiscountsJSON != nil {
            if err := json.Unmarshal(lineItemDiscountsJSON, &item.Discounts); err != nil {
                log.Printf("Error unmarshalling line item discounts for invoice %s: %v", id, err)
                return nil, fmt.Errorf("unmarshalling line item discounts for invoice %s: %w", id, err)
            }
        }
        if lineItemTaxAmountsJSON != nil {
            if err := json.Unmarshal(lineItemTaxAmountsJSON, &item.TaxAmounts); err != nil {
                log.Printf("Error unmarshalling line item tax amounts for invoice %s: %v", id, err)
                return nil, fmt.Errorf("unmarshalling line item tax amounts for invoice %s: %w", id, err)
            }
        }
        if lineItemTaxRatesJSON != nil {
            if err := json.Unmarshal(lineItemTaxRatesJSON, &item.TaxRates); err != nil {
                log.Printf("Error unmarshalling line item tax rates for invoice %s: %v", id, err)
                return nil, fmt.Errorf("unmarshalling line item tax rates for invoice %s: %w", id, err)
            }
        }
        if prorationDetailsJSON != nil {
            if err := json.Unmarshal(prorationDetailsJSON, &item.ProrationDetails); err != nil {
                log.Printf("Error unmarshalling line item proration details for invoice %s: %v", id, err)
                return nil, fmt.Errorf("unmarshalling line item proration details for invoice %s: %w", id, err)
            }
        }
		lineItems = append(lineItems, item)
	}
	invoice.Lines.Data = lineItems

	// Query invoice_list_details
	rowList := r.db.QueryRow(`SELECT object, has_more, total_count, url FROM invoice_list_details WHERE invoice_id = $1`, id)
	err = rowList.Scan(&invoice.Lines.Object, &invoice.Lines.HasMore, &invoice.Lines.TotalCount, &invoice.Lines.URL)
	if err != nil {
		if err == sql.ErrNoRows { // It's possible an invoice might not have list details if no lines were ever added.
            log.Printf("No invoice_list_details found for invoice %s, might be acceptable.", id)
        } else {
            log.Printf("Error scanning invoice list details for invoice %s: %v", id, err)
		    return nil, fmt.Errorf("scanning invoice list details for invoice %s: %w", id, err)
        }
	}

	return &invoice, nil
}

// List retrieves a list of invoices.
func (r *invoiceRepository) List(params contracts.ListInvoiceParams) ([]*entities.Invoice, int, error) {
	// Implementation will involve constructing a dynamic query based on params.
	// Will also need to fetch related data for each invoice (similar to GetByID, likely in a loop or with JOINs if optimized).
	// A separate query for total count for pagination.
	// This is a complex method.
	log.Println("List method called, but not fully implemented.")
	return nil, 0, errors.New("List method not fully implemented")
}

// Update updates an existing invoice.
func (r *invoiceRepository) Update(invoice *entities.Invoice) error {
	// Similar complexity to Create, involving transactions and multiple tables.
	// 1. Begin transaction.
	// 2. Update `invoices` table.
	// 3. Handle `invoice_line_items`: This could be complex.
	//    - Delete existing line items for the invoice.
	//    - Insert new line items from `invoice.Lines.Data`.
	//    (Or, more advanced: diff and update/insert/delete individual line items)
	// 4. Update `invoice_list_details`.
	// 5. Commit transaction.
	log.Printf("Update method called for invoice %s, but not fully implemented.", invoice.ID)
	return errors.New("Update method not fully implemented")
}

// Delete removes an invoice by ID.
func (r *invoiceRepository) Delete(id string) error {
	tx, err := r.db.Begin()
    if err != nil {
        log.Printf("Error beginning transaction for delete: %v", err)
        return fmt.Errorf("beginning transaction for delete: %w", err)
    }
    defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
			if err != nil {
				log.Printf("Error committing transaction for delete: %v", err)
			}
		}
	}()

    // invoice_list_details and invoice_line_items should be deleted by ON DELETE CASCADE

	_, err = tx.Exec(`DELETE FROM invoices WHERE id = $1`, id)
	if err != nil {
		log.Printf("Error deleting invoice %s: %v", id, err)
		return fmt.Errorf("deleting invoice %s: %w", id, err)
	}
	log.Printf("Delete method called for invoice %s, processed.", id)
	return nil // Error handled by defer
}
