package implementations

import (
	"database/sql" // For sql.NullString if used in entities, or for direct use if repo uses it
	"encoding/json"
	"errors" // For placeholder errors
	"fmt"    // For error wrapping
	"log"

	"medical-sas-api/domain/entities"
	repoContracts "medical-sas-api/domain/repositories/contracts"
	"medical-sas-api/pkg/stripeclient"
	serviceContracts "medical-sas-api/services/contracts"

	"github.com/stripe/stripe-go/v76"
	// stripeInvoice "github.com/stripe/stripe-go/v76/invoice" // Alias for Stripe's invoice package - Not strictly needed if using client.API().Invoices
)

type invoiceService struct {
	stripeClient *stripeclient.Client
	invoiceRepo  repoContracts.InvoiceRepositoryContract
	// logger, etc.
}

// NewInvoiceService creates a new instance of InvoiceService.
func NewInvoiceService(
	stripeClient *stripeclient.Client,
	invoiceRepo repoContracts.InvoiceRepositoryContract,
) serviceContracts.InvoiceServiceContract {
	return &invoiceService{
		stripeClient: stripeClient,
		invoiceRepo:  invoiceRepo,
	}
}

// --- Helper function to convert stripe.Address to entities.Address ---
func toLocalAddress(stripeAddr *stripe.Address) *entities.Address {
	if stripeAddr == nil {
		return nil
	}
	return &entities.Address{
		City:       stripeAddr.City,
		Country:    stripeAddr.Country,
		Line1:      stripeAddr.Line1,
		Line2:      stripeAddr.Line2,
		PostalCode: stripeAddr.PostalCode,
		State:      stripeAddr.State,
	}
}

// --- Helper function to convert stripe.ShippingDetails to entities.ShippingDetails ---
func toLocalShippingDetails(stripeShipping *stripe.ShippingDetails) *entities.ShippingDetails {
    if stripeShipping == nil {
        return nil
    }
    return &entities.ShippingDetails{
        Address:        toLocalAddress(stripeShipping.Address),
        Name:           stripeShipping.Name,
        Phone:          stripeShipping.Phone,
        TrackingNumber: stripeShipping.TrackingNumber,
    }
}


// --- Helper function to convert stripe.Invoice to entities.Invoice ---
// This is a complex mapping due to differences in structure and potential for expanded objects.
func toLocalInvoice(stripeInv *stripe.Invoice) *entities.Invoice {
	if stripeInv == nil {
		return nil
	}

	localInv := &entities.Invoice{
		ID:                                stripeInv.ID,
		Object:                            string(stripeInv.Object),
		AccountCountry:                    stripeInv.AccountCountry,
		AccountName:                       stripeInv.AccountName,
		// AccountTaxIDs handled below
		AmountDue:                         stripeInv.AmountDue,
		AmountPaid:                        stripeInv.AmountPaid,
		// AmountOverpaid is not directly on stripe.Invoice, this was a custom addition to entities.Invoice before.
		// Assuming it's calculated or from specific logic not in this direct mapping.
		// For now, it will remain the zero value unless explicitly set elsewhere.
		AmountRemaining:                   stripeInv.AmountRemaining,
		AmountShipping:                    stripeInv.AmountShipping,
		Application:                       stripeInv.Application, // ID of application
		AttemptCount:                      stripeInv.AttemptCount,
		Attempted:                         stripeInv.Attempted,
		AutoAdvance:                       stripeInv.AutoAdvance,
		BillingReason:                     string(stripeInv.BillingReason),
		CollectionMethod:                  string(stripeInv.CollectionMethod),
		Created:                           stripeInv.Created,
		Currency:                          string(stripeInv.Currency),
		// CustomFields handled below
		// Customer fields handled below
		// DefaultPaymentMethodID handled below
		// DefaultSourceID handled below
		// DefaultTaxRates handled below
		Description:                       stripeInv.Description,
		// Discounts (invoice level) handled below
		DueDate:                           stripeInv.DueDate,
		EndingBalance:                     stripeInv.EndingBalance,
		Footer:                            stripeInv.Footer,
		// FromInvoice handled below
		HostedInvoiceURL:                  stripeInv.HostedInvoiceURL,
		InvoicePdf:                        stripeInv.InvoicePDF,
		// LastFinalizationError handled below
		// LatestRevisionID handled below
		Livemode:                          stripeInv.Livemode,
		Metadata:                          stripeInv.Metadata,
		NextPaymentAttempt:                stripeInv.NextPaymentAttempt,
		Number:                            stripeInv.Number,
		// OnBehalfOfID handled below
		// ParentInvoiceID is not a standard Stripe field. It was in entities.Invoice.
		// PaymentSettings handled below
		PeriodEnd:                         stripeInv.PeriodEnd,
		PeriodStart:                       stripeInv.PeriodStart,
		PostPaymentCreditNotesAmount:      stripeInv.PostPaymentCreditNotesAmount,
		PrePaymentCreditNotesAmount:       stripeInv.PrePaymentCreditNotesAmount,
		ReceiptNumber:                     stripeInv.ReceiptNumber,
		// ShippingCost handled below
		// ShippingDetails (invoice level) handled below
		StartingBalance:                   stripeInv.StartingBalance,
		StatementDescriptor:               stripeInv.StatementDescriptor,
		Status:                            string(stripeInv.Status),
		// SubscriptionID handled below
		Subtotal:                          stripeInv.Subtotal,
		SubtotalExcludingTax:              stripeInv.SubtotalExcludingTax,
		// TestClockID handled below
		Total:                             stripeInv.Total,
		TotalExcludingTax:                 stripeInv.TotalExcludingTax,
		// TotalDiscountAmounts handled below
		// TotalTaxAmounts handled below
		WebhooksDeliveredAt:               stripeInv.WebhooksDeliveredAt,
		// AutomaticTax handled below
		// Issuer handled below
	}

	if len(stripeInv.AccountTaxIDs) > 0 {
		localInv.AccountTaxIDs = make([]*string, len(stripeInv.AccountTaxIDs))
		for i, taxID := range stripeInv.AccountTaxIDs {
			// Assuming AccountTaxIDs in entities.Invoice is []*string storing IDs.
			// Stripe's AccountTaxIDs are []*stripe.TaxID, which can be expanded or just IDs.
			// If it's just an ID string from Stripe:
			if taxID != nil { // taxID itself could be a pointer from an expansion
				idStr := taxID.ID // If taxID is an object
				// If stripeInv.AccountTaxIDs was []string directly: localInv.AccountTaxIDs[i] = &taxID
				localInv.AccountTaxIDs[i] = &idStr
			}
		}
	}

	if stripeInv.CustomFields != nil {
		localInv.CustomFields = make([]*entities.CustomField, len(stripeInv.CustomFields))
		for i, cf := range stripeInv.CustomFields {
			localInv.CustomFields[i] = &entities.CustomField{Name: cf.Name, Value: cf.Value}
		}
	}

	if stripeInv.Customer != nil {
		localInv.Customer = &stripeInv.Customer.ID
		localInv.CustomerEmail = stripeInv.Customer.Email
		localInv.CustomerName = stripeInv.Customer.Name
		localInv.CustomerPhone = stripeInv.Customer.Phone
		localInv.CustomerAddress = toLocalAddress(stripeInv.Customer.Address)
		localInv.CustomerShipping = toLocalShippingDetails(stripeInv.Customer.Shipping) // Map if Customer.Shipping is stripe.ShippingDetails
		localInv.CustomerTaxExempt = (*string)(stripeInv.Customer.TaxExempt) // Stripe type is CustomerTaxExempt*
		if len(stripeInv.Customer.TaxIDs) > 0 {
			localInv.CustomerTaxIDs = make([]*entities.CustomerTaxID, len(stripeInv.Customer.TaxIDs))
			for i, taxIDData := range stripeInv.Customer.TaxIDs {
				localInv.CustomerTaxIDs[i] = &entities.CustomerTaxID{
					Type:  string(taxIDData.Type),
					Value: taxIDData.Value,
				}
			}
		}
	}

	if stripeInv.DefaultPaymentMethod != nil {
		localInv.DefaultPaymentMethod = &stripeInv.DefaultPaymentMethod.ID
	}
	if stripeInv.DefaultSource != nil {
		localInv.DefaultSource = &stripeInv.DefaultSource.ID
	}

	if len(stripeInv.DefaultTaxRates) > 0 {
		localInv.DefaultTaxRates = make([]*entities.TaxRate, len(stripeInv.DefaultTaxRates))
		for i, tr := range stripeInv.DefaultTaxRates {
			localInv.DefaultTaxRates[i] = toLocalTaxRate(tr)
		}
	}

	// Discounts (Invoice level) - stripeInv.Discounts are []*stripe.Discount or []*string (IDs)
    // entities.Invoice.Discounts is *entities.Discount (singular) or []*string.
    // The SQL schema has `discounts JSONB`. This suggests it could be an array of discount objects or IDs.
    // entities.Invoice.Discount is `*entities.Discount`. This is a mismatch.
    // For now, assuming entities.Invoice.Discounts should be `[]*entities.Discount` or `[]*string` to match Stripe's array.
    // Or, if it's a single discount object on the invoice (like stripeInv.Discount), map that.
    // Stripe API has `discount` (singular object) AND `discounts` (array of discount IDs or objects for coupons applied to the invoice).
    // Let's map `stripeInv.Discount` (singular) to `localInv.Discount`
    if stripeInv.Discount != nil {
        localInv.Discount = toLocalDiscount(stripeInv.Discount)
    }
    // If `localInv.Discounts` (plural) is meant for `stripeInv.Discounts` (array of IDs/objects), that needs a different mapping.
    // The entity has `Discounts []*string` - let's assume this is for IDs of discounts.
    if len(stripeInv.Discounts) > 0 {
        localInv.Discounts = make([]*string, len(stripeInv.Discounts))
        for i, d := range stripeInv.Discounts {
            if d != nil { // d could be *stripe.Discount or *string (if not expanded)
                 // If d is *stripe.Discount:
                 // id := d.ID; localInv.Discounts[i] = &id
                 // If d is *string:
                 // localInv.Discounts[i] = d
                 // For now, assuming d is *stripe.Discount and we need its ID
                 // This part is tricky as stripe.Invoice.Discounts can be complex.
                 // Let's assume it refers to an array of discount IDs for simplicity with current entity.
                 // This requires stripeInv.Discounts to be []*stripe.Discount where each has an ID,
                 // or for it to be an array of strings directly if not expanded.
                 // The example JSON shows "discounts": ["di_xxx", "di_yyy"].
                 // stripe-go type is `[]*stripe.Discount` but often only ID is populated if not expanded.
                 // If `d` is a `*stripe.Discount`
                 idStr := d.ID
                 localInv.Discounts[i] = &idStr
            }
        }
    }


	if stripeInv.FromInvoice != nil {
		localInv.FromInvoice = &entities.FromInvoice{
			Action:  string(stripeInv.FromInvoice.Action),
			Invoice: stripeInv.FromInvoice.Invoice, // Assuming Invoice is ID string
		}
	}

	if stripeInv.Issuer != nil {
		localInv.Issuer = &entities.InvoiceIssuer{
			Type: string(stripeInv.Issuer.Type),
			Account: stripeInv.Issuer.Account.ID, // Assuming Issuer.Account is *stripe.Account and we need its ID
		}
	}

	if stripeInv.LastFinalizationError != nil {
		localInv.LastFinalizationError = &entities.Error{ // Assuming entities.Error matches stripe.Error structure
			Charge:  stripeInv.LastFinalizationError.Charge,
			Code:    (*string)(stripeInv.LastFinalizationError.Code),
			DeclineCode: stripeInv.LastFinalizationError.DeclineCode,
			DocURL:  stripeInv.LastFinalizationError.DocURL,
			Message: stripeInv.LastFinalizationError.Message,
			Param:   stripeInv.LastFinalizationError.Param,
			Type:    string(stripeInv.LastFinalizationError.Type),
			// PaymentIntent, PaymentMethod, SetupIntent, Source would need deeper mapping if not just IDs
		}
	}

	if stripeInv.LatestRevision != nil {
		localInv.LatestRevision = &stripeInv.LatestRevision.ID
	}
	if stripeInv.OnBehalfOf != nil {
		localInv.OnBehalfOf = &stripeInv.OnBehalfOf.ID
	}
    // ParentInvoiceID is not standard.
	if stripeInv.PaymentIntent != nil {
		localInv.PaymentIntent = &stripeInv.PaymentIntent.ID
	}

	if stripeInv.PaymentSettings != nil {
		localInv.PaymentSettings.DefaultMandate = stripeInv.PaymentSettings.DefaultMandate
		localInv.PaymentSettings.PaymentMethodTypes = stripeInv.PaymentSettings.PaymentMethodTypes
		// PaymentMethodOptions would need deeper mapping if not just JSONB
        if stripeInv.PaymentSettings.PaymentMethodOptions != nil {
            // Assuming entities.PaymentSettings.PaymentMethodOptions is a JSONB field to store the stripe struct
            // This requires json.Marshal later or direct assignment if types are compatible for JSONB.
            // For direct struct assignment, need to ensure entities.PaymentMethodOptions matches stripe's.
            // For now, let's assume it's a complex object that will be marshalled to JSONB in the repository.
             localInv.PaymentSettings.PaymentMethodOptions = toLocalPaymentMethodOptions(stripeInv.PaymentSettings.PaymentMethodOptions)
        }
	}

	if stripeInv.Quote != nil {
		localInv.Quote = &stripeInv.Quote.ID
	}

	if stripeInv.Rendering != nil {
        localInv.Rendering = &entities.Rendering{}
        if stripeInv.Rendering.AmountTaxDisplay != nil {
            s := string(*stripeInv.Rendering.AmountTaxDisplay)
            localInv.Rendering.AmountTaxDisplay = &s
        }
        if stripeInv.Rendering.PDF != nil {
            localInv.Rendering.Pdf = &entities.PdfOptions{PageSize: (*string)(stripeInv.Rendering.PDF.PageSize)}
        }
    }


	if stripeInv.ShippingCost != nil {
		localInv.ShippingCost = &entities.ShippingCost{
			Amount:        stripeInv.ShippingCost.Amount,
            AmountExcludingTax: stripeInv.ShippingCost.AmountExcludingTax,
			ShippingRate:  stripeInv.ShippingCost.ShippingRate.ID, // Assuming ShippingRate is expanded or just ID
			// Taxes and TaxBreakdown need mapping
		}
        if len(stripeInv.ShippingCost.Taxes) > 0 {
            localInv.ShippingCost.Taxes = make([]*entities.TaxAmount, len(stripeInv.ShippingCost.Taxes))
            for i, tax := range stripeInv.ShippingCost.Taxes {
                localInv.ShippingCost.Taxes[i] = toLocalTaxAmount(tax)
            }
        }
	}
	localInv.ShippingDetails = toLocalShippingDetails(stripeInv.ShippingDetails) // Top-level shipping_details

	if stripeInv.StatusTransitions != nil {
		localInv.StatusTransitions.FinalizedAt = stripeInv.StatusTransitions.FinalizedAt
		localInv.StatusTransitions.MarkedUncollectibleAt = stripeInv.StatusTransitions.MarkedUncollectibleAt
		localInv.StatusTransitions.PaidAt = stripeInv.StatusTransitions.PaidAt
		localInv.StatusTransitions.VoidedAt = stripeInv.StatusTransitions.VoidedAt
	}

	if stripeInv.Subscription != nil {
		localInv.Subscription = &stripeInv.Subscription.ID
	}
	if stripeInv.TestClock != nil {
		localInv.TestClock = &stripeInv.TestClock.ID
	}

	if stripeInv.TransferData != nil {
        localInv.TransferData = &entities.TransferData{
            Amount: stripeInv.TransferData.Amount,
            Destination: stripeInv.TransferData.Destination.ID, // Assuming Destination is expanded Account
        }
    }

	if len(stripeInv.TotalDiscountAmounts) > 0 {
		localInv.TotalDiscountAmounts = make([]*entities.DiscountAmount, len(stripeInv.TotalDiscountAmounts))
		for i, da := range stripeInv.TotalDiscountAmounts {
			localInv.TotalDiscountAmounts[i] = &entities.DiscountAmount{
				Amount:   da.Amount,
				Discount: da.Discount.ID, // Assuming Discount is expanded or just ID
			}
		}
	}

	if len(stripeInv.TotalTaxAmounts) > 0 {
		localInv.TotalTaxAmounts = make([]*entities.TaxAmount, len(stripeInv.TotalTaxAmounts))
		for i, ta := range stripeInv.TotalTaxAmounts {
			localInv.TotalTaxAmounts[i] = toLocalTaxAmount(ta)
		}
	}

	if stripeInv.AutomaticTax != nil {
		localInv.AutomaticTax.Enabled = stripeInv.AutomaticTax.Enabled
		localInv.AutomaticTax.Status = (*string)(stripeInv.AutomaticTax.Status)
		if stripeInv.AutomaticTax.Liability != nil {
			localInv.AutomaticTax.Liability = &entities.Liability{
				Type:    string(stripeInv.AutomaticTax.Liability.Type),
				Account: stripeInv.AutomaticTax.Liability.Account.ID, // Assuming Account is expanded
			}
		}
	}


	if stripeInv.Lines != nil {
		localInv.Lines.Object = string(stripeInv.Lines.Object)
		localInv.Lines.HasMore = stripeInv.Lines.HasMore
		localInv.Lines.TotalCount = &stripeInv.Lines.TotalCount
		localInv.Lines.URL = stripeInv.Lines.URL
		localInv.Lines.Data = make([]entities.InvoiceLineItem, len(stripeInv.Lines.Data))
		for i, item := range stripeInv.Lines.Data {
			localLineItem := entities.InvoiceLineItem{
				ID:                      item.ID,
				Object:                  string(item.Object),
				Amount:                  item.Amount,
				AmountExcludingTax:      item.AmountExcludingTax,
				Currency:                string(item.Currency),
				Description:             item.Description,
				Discountable:            item.Discountable,
				Livemode:                item.Livemode,
				Metadata:                item.Metadata,
				Period:                  entities.Period{Start: item.Period.Start, End: item.Period.End},
				Proration:               item.Proration,
				Quantity:                &item.Quantity, // Note: Stripe's Quantity is int64, entities' is *int64
				SubscriptionItem:        item.SubscriptionItem, // This is an ID string
				Type:                    string(item.Type),
				UnitAmountExcludingTax:  item.UnitAmountExcludingTax,
			}
			if item.Price != nil {
				localLineItem.Price = toLocalPrice(item.Price)
			}
			if item.Subscription != nil { // Subscription on line item is an ID string
				localLineItem.Subscription = &item.Subscription.ID
			}
			if len(item.Discounts) > 0 { // Discounts on line items
                localLineItem.Discounts = make([]*string, len(item.Discounts))
                for j, d := range item.Discounts {
                     // Assuming item.Discounts is []*stripe.Discount and we need IDs
                     // Or if it's already array of strings (discount IDs)
                    if d != nil { // d could be *stripe.Discount or *string
                        idStr := d.ID // if d is *stripe.Discount
                        localLineItem.Discounts[j] = &idStr
                    }
                }
            }
            if item.ProrationDetails != nil && item.ProrationDetails.CreditedItems != nil {
                localLineItem.ProrationDetails = &entities.ProrationDetails{
                    CreditedItems: &entities.ProrationCreditedItems{
                        Invoice: item.ProrationDetails.CreditedItems.Invoice,
                        InvoiceLineItems: item.ProrationDetails.CreditedItems.InvoiceLineItems,
                    },
                }
            }
			if len(item.TaxAmounts) > 0 {
				localLineItem.TaxAmounts = make([]*entities.TaxAmount, len(item.TaxAmounts))
				for j, ta := range item.TaxAmounts {
					localLineItem.TaxAmounts[j] = toLocalTaxAmount(ta)
				}
			}
			if len(item.TaxRates) > 0 {
				localLineItem.TaxRates = make([]*entities.TaxRate, len(item.TaxRates))
				for j, tr := range item.TaxRates {
					localLineItem.TaxRates[j] = toLocalTaxRate(tr)
				}
			}
			localInv.Lines.Data[i] = localLineItem
		}
	}
	return localInv
}

// Helper to convert stripe.TaxRate to entities.TaxRate
func toLocalTaxRate(tr *stripe.TaxRate) *entities.TaxRate {
    if tr == nil { return nil }
    return &entities.TaxRate{
        ID: tr.ID, Object: string(tr.Object), Active: tr.Active, Country: tr.Country, Created: tr.Created,
        Description: tr.Description, DisplayName: tr.DisplayName, Inclusive: tr.Inclusive, Jurisdiction: tr.Jurisdiction,
        Livemode: tr.Livemode, Metadata: tr.Metadata, Percentage: tr.Percentage, State: tr.State, TaxType: (*string)(tr.TaxType),
    }
}

// Helper to convert stripe.TaxAmount to entities.TaxAmount
func toLocalTaxAmount(ta *stripe.TaxAmount) *entities.TaxAmount {
    if ta == nil { return nil }
    taxRateID := ""
    if ta.TaxRate != nil {
        taxRateID = ta.TaxRate.ID
    }
    return &entities.TaxAmount{
        Amount: ta.Amount, Inclusive: ta.Inclusive, TaxRate: &taxRateID,
        // TaxabilityReason and TaxableAmount are part of TotalTaxAmounts on Invoice, not generic TaxAmount on line items.
    }
}

// Helper to convert stripe.Discount to entities.Discount
func toLocalDiscount(d *stripe.Discount) *entities.Discount {
    if d == nil { return nil }
    localD := &entities.Discount{
        ID: d.ID, Object: string(d.Object), End: d.End, Start: d.Start,
    }
    if d.Coupon != nil {
        localD.Coupon = &entities.Coupon{ /* map coupon fields */ ID: d.Coupon.ID, Name: d.Coupon.Name, AmountOff: d.Coupon.AmountOff, PercentOff: d.Coupon.PercentOff }
    }
    if d.Customer != nil {
        localD.Customer = &d.Customer.ID
    }
    // Map other fields like CheckoutSession, Invoice, InvoiceItem, PromotionCode, Subscription if needed in entities.Discount
    return localD
}

// Helper to convert stripe.Price to entities.Price
func toLocalPrice(p *stripe.Price) *entities.Price {
    if p == nil { return nil }
    localP := &entities.Price{
        ID: p.ID, Object: string(p.Object), Active: p.Active, BillingScheme: (*string)(p.BillingScheme), Created: p.Created,
        Currency: string(p.Currency), Livemode: p.Livemode, LookupKey: p.LookupKey, Metadata: p.Metadata, Nickname: p.Nickname,
        TaxBehavior: (*string)(p.TaxBehavior), TiersMode: (*string)(p.TiersMode), Type: string(p.Type), UnitAmount: p.UnitAmount, UnitAmountDecimal: p.UnitAmountDecimal,
    }
    if p.Product != nil {
        localP.Product = &p.Product.ID
    }
    if p.Recurring != nil {
        localP.Recurring = &entities.Recurring{ /* map fields */ Interval: string(p.Recurring.Interval), IntervalCount: p.Recurring.IntervalCount}
    }
    // Map CustomUnitAmount, Tiers, TransformQuantity if needed
    return localP
}

// Helper to convert stripe.PaymentMethodOptions to entities.PaymentMethodOptions
func toLocalPaymentMethodOptions(pmo *stripe.InvoicePaymentSettingsPaymentMethodOptions) *entities.PaymentMethodOptions {
    if pmo == nil { return nil }
    localPmo := &entities.PaymentMethodOptions{}
    if pmo.Bancontact != nil {
        localPmo.Bancontact = &entities.PaymentMethodOptionItem{PreferredLanguage: pmo.Bancontact.PreferredLanguage}
    }
    if pmo.Card != nil {
        localPmo.Card = &entities.PaymentMethodOptionItemCard{RequestThreeDSecure: (*string)(pmo.Card.RequestThreeDSecure)}
        // Map Installments, MandateOptions, Network if needed
    }
    // Map other payment method types (CustomerBalance, Konbini, UsBankAccount, etc.)
    return localPmo
}


// CreateInvoice creates an invoice in Stripe and then saves it to the local database.
func (s *invoiceService) CreateInvoice(params *stripe.InvoiceParams) (*entities.Invoice, error) {
	stripeInv, err := s.stripeClient.API().Invoices.New(params)
	if err != nil {
		log.Printf("Error creating Stripe invoice: %v", err)
		return nil, fmt.Errorf("stripe API error for CreateInvoice: %w", err)
	}

	localInvoice := toLocalInvoice(stripeInv)
	if localInvoice == nil {
		return nil, errors.New("failed to convert stripe invoice to local entity")
	}

	err = s.invoiceRepo.Create(localInvoice)
	if err != nil {
		log.Printf("Error saving local invoice %s: %v", localInvoice.ID, err)
		// TODO: Consider if Stripe invoice should be voided/deleted if local save fails.
		return nil, fmt.Errorf("database error for CreateInvoice: %w", err)
	}

	return localInvoice, nil
}

// GetInvoice retrieves an invoice, preferring local DB then falling back to Stripe (and updating local).
func (s *invoiceService) GetInvoice(invoiceID string) (*entities.Invoice, error) {
	localInv, err := s.invoiceRepo.GetByID(invoiceID)
	if err == nil && localInv != nil {
		log.Printf("Invoice %s found in DB.", invoiceID)
		return localInv, nil // Found in DB
	}
	if err != nil && !errors.Is(err, errors.New("invoice not found")) { // Crude check for specific error from repo
		// If the error is something other than "not found", return it.
		log.Printf("Error fetching invoice %s from DB: %v", invoiceID, err)
		// return nil, fmt.Errorf("database error for GetInvoice: %w", err) // Option: return DB error immediately
	}
	log.Printf("Invoice %s not found in DB or error was 'not found'. Fetching from Stripe.", invoiceID)


	// Fetch from Stripe
	// Add necessary expansions for fields used in toLocalInvoice
	params := &stripe.InvoiceParams{}
	params.AddExpand("customer")
	params.AddExpand("default_payment_method")
	params.AddExpand("default_source")
    params.AddExpand("default_tax_rates")
    params.AddExpand("discount") // singular discount object
    params.AddExpand("discounts") // array of discounts (often IDs unless expanded further)
    params.AddExpand("issuer.account") // if issuer type is account
    params.AddExpand("latest_revision")
    params.AddExpand("lines.data.price.product")
    params.AddExpand("lines.data.subscription")
    params.AddExpand("lines.data.tax_rates")
    params.AddExpand("on_behalf_of")
    params.AddExpand("payment_intent")
    params.AddExpand("quote")
    params.AddExpand("shipping_cost.shipping_rate")
    params.AddExpand("subscription")
    params.AddExpand("test_clock")
    params.AddExpand("transfer_data.destination")
    params.AddExpand("automatic_tax.liability.account")


	stripeInv, err := s.stripeClient.API().Invoices.Get(invoiceID, params)
	if err != nil {
		log.Printf("Error fetching invoice %s from Stripe: %v", invoiceID, err)
		return nil, fmt.Errorf("stripe API error for GetInvoice: %w", err)
	}

	updatedLocalInvoice := toLocalInvoice(stripeInv)
	if updatedLocalInvoice == nil {
		return nil, errors.New("failed to convert stripe invoice to local entity after fetching")
	}

	// Upsert: Try to update, if it fails (e.g. due to not existing or other constraint), try to create.
    // This logic can be complex and depends on how repo.Update signals "not found".
    // For simplicity, if original `localInv` was nil (meaning GetByID failed with "not found"), we Create.
    // Otherwise, we Update.

    var repoErr error
    if localInv == nil { // Implies it wasn't found in the DB initially
        log.Printf("Invoice %s was not in DB, creating it now after Stripe fetch.", updatedLocalInvoice.ID)
        repoErr = s.invoiceRepo.Create(updatedLocalInvoice)
    } else {
        log.Printf("Invoice %s was found in DB (or GetByID had other error), attempting update after Stripe fetch.", updatedLocalInvoice.ID)
        repoErr = s.invoiceRepo.Update(updatedLocalInvoice)
    }

	if repoErr != nil {
		log.Printf("Error saving/updating local invoice %s after Stripe fetch: %v", updatedLocalInvoice.ID, repoErr)
		// Return the fetched data anyway, but wrap the DB error
		return updatedLocalInvoice, fmt.Errorf("fetched from stripe but failed to save/update local DB: %w", repoErr)
	}

	return updatedLocalInvoice, nil
}

func (s *invoiceService) CreateInvoicePreview(params *stripe.InvoicePreviewParams) (*stripe.Invoice, error) {
	preview, err := s.stripeClient.API().Invoices.Preview(params)
	if err != nil {
		return nil, fmt.Errorf("stripe API error for CreateInvoicePreview: %w", err)
	}
	return preview, nil
}

func (s *invoiceService) ListInvoices(params *stripe.InvoiceListParams) ([]*entities.Invoice, *stripe.PagingMeta, error) {
    // Add necessary expansions
    if params.Expand == nil { params.Expand = []*string{} }
    params.AddExpand("data.customer") // Expand customer for each invoice in the list
    // Add other expansions as needed for toLocalInvoice, similar to GetInvoice

    i := s.stripeClient.API().Invoices.List(params)

    var localInvoices []*entities.Invoice
    for i.Next() {
        stripeInv := i.Invoice()
        localInv := toLocalInvoice(stripeInv)
        if localInv != nil {
            err := s.invoiceRepo.Update(localInv) // Or Upsert logic
            if err != nil {
                log.Printf("Error syncing invoice %s to local DB during ListInvoices: %v", stripeInv.ID, err)
            }
            localInvoices = append(localInvoices, localInv)
        }
    }
    if err := i.Err(); err != nil {
        return nil, nil, fmt.Errorf("stripe API error during ListInvoices iteration: %w", err)
    }

    meta := &stripe.PagingMeta{
        HasMore: i.Meta().HasMore,
        // TotalCount: i.Meta().TotalCount, // TotalCount is not directly in PagingMeta struct for List items.
        // It's usually for the list object itself, which invoice.Listable is.
        // Stripe's ListMeta often includes TotalCount if available on the resource.
        // The iterator's Meta() is *stripe.ListMeta. Let's see if we can get TotalCount from there.
        // For now, HasMore is the primary pagination signal.
    }
    if i.Meta() != nil && i.Meta().TotalCount != nil { // Check if TotalCount is available on the list meta
         // meta.TotalCount = *i.Meta().TotalCount // This field is not in PagingMeta
    }


    return localInvoices, meta, nil
}


func (s *invoiceService) UpdateInvoice(invoiceID string, params *stripe.InvoiceParams) (*entities.Invoice, error) {
	// Add necessary expansions for toLocalInvoice
    params.AddExpand("customer")
    // ... add other expansions as in GetInvoice ...

	stripeInv, err := s.stripeClient.API().Invoices.Update(invoiceID, params)
	if err != nil {
		return nil, fmt.Errorf("stripe API error for UpdateInvoice: %w", err)
	}
	localInvoice := toLocalInvoice(stripeInv)
	err = s.invoiceRepo.Update(localInvoice)
	if err != nil {
		return localInvoice, fmt.Errorf("DB error for UpdateInvoice: %w", err)
	}
	return localInvoice, nil
}

func (s *invoiceService) DeleteInvoice(invoiceID string) error {
	_, err := s.stripeClient.API().Invoices.Del(invoiceID, nil)
	if err != nil {
		return fmt.Errorf("stripe API error for DeleteInvoice: %w", err)
	}
	err = s.invoiceRepo.Delete(invoiceID)
	if err != nil {
		// Log that Stripe deletion was successful but DB failed.
        log.Printf("Stripe invoice %s deleted, but DB deletion failed: %v", invoiceID, err)
		return fmt.Errorf("DB error for DeleteInvoice: %w", err)
	}
	return nil
}

func (s *invoiceService) FinalizeInvoice(invoiceID string, params *stripe.InvoiceFinalizeParams) (*entities.Invoice, error) {
    params.AddExpand("customer") // Add expansions
    stripeInv, err := s.stripeClient.API().Invoices.Finalize(invoiceID, params)
    if err != nil { return nil, fmt.Errorf("stripe.FinalizeInvoice: %w", err)}
    localInv := toLocalInvoice(stripeInv)
    if err := s.invoiceRepo.Update(localInv); err != nil {
        return localInv, fmt.Errorf("db.Update after FinalizeInvoice: %w", err)
    }
    return localInv, nil
}

func (s *invoiceService) MarkInvoiceUncollectible(invoiceID string, params *stripe.InvoiceMarkUncollectibleParams) (*entities.Invoice, error) {
    params.AddExpand("customer") // Add expansions
    stripeInv, err := s.stripeClient.API().Invoices.MarkUncollectible(invoiceID, params)
    if err != nil { return nil, fmt.Errorf("stripe.MarkUncollectible: %w", err)}
    localInv := toLocalInvoice(stripeInv)
    if err := s.invoiceRepo.Update(localInv); err != nil {
        return localInv, fmt.Errorf("db.Update after MarkUncollectible: %w", err)
    }
    return localInv, nil
}

func (s *invoiceService) PayInvoice(invoiceID string, params *stripe.InvoicePayParams) (*entities.Invoice, error) {
    params.AddExpand("customer") // Add expansions
    stripeInv, err := s.stripeClient.API().Invoices.Pay(invoiceID, params)
    if err != nil { return nil, fmt.Errorf("stripe.PayInvoice: %w", err)}
    localInv := toLocalInvoice(stripeInv)
    if err := s.invoiceRepo.Update(localInv); err != nil {
        return localInv, fmt.Errorf("db.Update after PayInvoice: %w", err)
    }
    return localInv, nil
}

func (s *invoiceService) SearchInvoices(params *stripe.InvoiceSearchParams) ([]*entities.Invoice, *stripe.PagingMeta, error) {
    // Add expansions to search params if possible, though Search API might have limited expansion.
    // Expansions are typically done on the Get/List calls after getting IDs from search.
    // For simplicity, we'll expand after getting results if needed, or rely on default expansion.
    // The `stripe.SearchParams` does have an `Expand` field.
    if params.Expand == nil { params.Expand = []*string{} }
    params.AddExpand("data.customer") // Example expansion for search results

	searchIter := s.stripeClient.API().Search.List(&stripe.SearchParams{
		Query:    params.Query,
		Limit:    params.Limit,
		Page:     params.Page,
		Resource: stripe.String("invoice"),
        Expand:   params.Expand,
	})

    var localInvoices []*entities.Invoice
    for searchIter.Next() {
        raw := searchIter.Current()
        stripeInv, ok := raw.(*stripe.Invoice)
        if !ok {
            log.Printf("Error: Search result is not a Stripe Invoice object")
            continue
        }

        localInv := toLocalInvoice(stripeInv)
        if localInv != nil {
            err := s.invoiceRepo.Update(localInv)
            if err != nil {
                log.Printf("Error syncing invoice %s to local DB during SearchInvoices: %v", stripeInv.ID, err)
            }
            localInvoices = append(localInvoices, localInv)
        }
    }
    if err := searchIter.Err(); err != nil {
        return nil, nil, fmt.Errorf("stripe API error during SearchInvoices iteration: %w", err)
    }

    meta := &stripe.PagingMeta{
        HasMore: searchIter.Meta().HasMore,
        // NextPage: searchIter.Meta().NextPage, // If available in stripe.ListMeta
    }
    // TotalCount for search results is not directly part of PagingMeta but might be in searchIter.Meta()
    // if stripe.SearchListMeta includes it.

    return localInvoices, meta, nil
}

func (s *invoiceService) SendInvoice(invoiceID string, params *stripe.InvoiceSendParams) (*entities.Invoice, error) {
    params.AddExpand("customer") // Add expansions
    stripeInv, err := s.stripeClient.API().Invoices.Send(invoiceID, params)
    if err != nil { return nil, fmt.Errorf("stripe.SendInvoice: %w", err)}
    localInv := toLocalInvoice(stripeInv)
    if err := s.invoiceRepo.Update(localInv); err != nil {
        return localInv, fmt.Errorf("db.Update after SendInvoice: %w", err)
    }
    return localInv, nil
}

func (s *invoiceService) VoidInvoice(invoiceID string, params *stripe.InvoiceVoidParams) (*entities.Invoice, error) {
    params.AddExpand("customer") // Add expansions
    stripeInv, err := s.stripeClient.API().Invoices.Void(invoiceID, params)
    if err != nil { return nil, fmt.Errorf("stripe.VoidInvoice: %w", err)}
    localInv := toLocalInvoice(stripeInv)
    if err := s.invoiceRepo.Update(localInv); err != nil {
        return localInv, fmt.Errorf("db.Update after VoidInvoice: %w", err)
    }
    return localInv, nil
}
