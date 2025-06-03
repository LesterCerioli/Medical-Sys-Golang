package contracts

import (
	"medical-sas-api/domain/entities"
	"github.com/stripe/stripe-go/v76"
)

// InvoiceServiceContract defines the methods for managing invoices,
// interacting with both the Stripe API and the local database.
type InvoiceServiceContract interface {
	CreateInvoice(params *stripe.InvoiceParams) (*entities.Invoice, error)
	CreateInvoicePreview(params *stripe.InvoicePreviewParams) (*stripe.Invoice, error) // Preview usually not persisted
	GetInvoice(invoiceID string) (*entities.Invoice, error)
	ListInvoices(params *stripe.InvoiceListParams) ([]*entities.Invoice, *stripe.PagingMeta, error) // Return local entities and Stripe meta for pagination
	UpdateInvoice(invoiceID string, params *stripe.InvoiceParams) (*entities.Invoice, error)
	DeleteInvoice(invoiceID string) error
	// AttachPaymentToInvoice - This is covered by PayInvoice with a source parameter
	FinalizeInvoice(invoiceID string, params *stripe.InvoiceFinalizeParams) (*entities.Invoice, error)
	MarkInvoiceUncollectible(invoiceID string, params *stripe.InvoiceMarkUncollectibleParams) (*entities.Invoice, error)
	PayInvoice(invoiceID string, params *stripe.InvoicePayParams) (*entities.Invoice, error)
	SearchInvoices(params *stripe.InvoiceSearchParams) ([]*entities.Invoice, *stripe.PagingMeta, error) // Search directly on Stripe
	SendInvoice(invoiceID string, params *stripe.InvoiceSendParams) (*entities.Invoice, error)
	VoidInvoice(invoiceID string, params *stripe.InvoiceVoidParams) (*entities.Invoice, error)
}
