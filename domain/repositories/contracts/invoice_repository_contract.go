package contracts

import "medical-sas-api/domain/entities"

// ListInvoiceParams will hold parameters for listing invoices (can be expanded later)
type ListInvoiceParams struct {
	CustomerID     *string
	SubscriptionID *string
	Status         *string
	Limit          int
	Offset         int
}

// InvoiceRepositoryContract defines the methods for interacting with invoice data.
type InvoiceRepositoryContract interface {
	Create(invoice *entities.Invoice) error
	GetByID(id string) (*entities.Invoice, error)
	List(params ListInvoiceParams) ([]*entities.Invoice, int, error) // Returns invoices, total count, and error
	Update(invoice *entities.Invoice) error
	Delete(id string) error

	// Helper methods for line items and list details if managed separately by the repo
	// For now, assume Create/Update/GetByID handle them internally.
}
