package contracts

import (
	domain "medical-sas-api/domain/dtos"
	"time"

	"github.com/google/uuid"
)

type PaymentIntentRepositoryContract interface {
	Create(paymentIntent *domain.PaymentIntentDTO) (*domain.PaymentIntentDTO, error)

	GetByID(id uuid.UUID) (*domain.PaymentIntentDTO, error)

	GetByCustomerID(customerID string) ([]domain.PaymentIntentDTO, error)

	GetByStatus(status string) ([]domain.PaymentIntentDTO, error)

	GetByDateRange(start, end time.Time) ([]domain.PaymentIntentDTO, error)

	GetByAmountRange(min, max int64) ([]domain.PaymentIntentDTO, error)

	Update(paymentIntent *domain.PaymentIntentDTO) (*domain.PaymentIntentDTO, error)

	Cancel(id uuid.UUID) (*domain.PaymentIntentDTO, error)

	Capture(id uuid.UUID) (*domain.PaymentIntentDTO, error)

	Confirm(id uuid.UUID) (*domain.PaymentIntentDTO, error)

	GetByMetadataField(key, value string) ([]domain.PaymentIntentDTO, error)

	GetByInvoiceID(invoiceID string) ([]domain.PaymentIntentDTO, error)

	GetByPaymentMethod(paymentMethodID string) ([]domain.PaymentIntentDTO, error)

	Delete(id uuid.UUID) error

	List(limit, offset int) ([]domain.PaymentIntentDTO, error)

	Search(filters map[string]interface{}) ([]domain.PaymentIntentDTO, error)
}
