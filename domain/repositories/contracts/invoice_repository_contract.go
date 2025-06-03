package contracts

import "medical-sas-api/domain/entities"

type ListInvoiceParams struct {
	CustomerID     *string
	SubscriptionID *string
	Status         *string
	Limit          int
	Offset         int
}
type InvoiceRepositoryContract interface {
	Create(invoice *entities.Invoice) error
	GeGettByID(id string) (*entities.Invoice, error)
	GetByStatus(status string) (*entities.Invoice, error)
	List(params ListInvoiceParams) ([]*entities.Invoice, int, error) // Returns invoices, total count, and error
	Update(invoice *entities.Invoice) error
	Delete(id string) error
}
