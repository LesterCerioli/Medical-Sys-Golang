package repositories

import (
	domain "medical-sas-api/domain/dtos"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentIntentRepository struct {
	DB *gorm.DB
}

func NewPaymentIntentRepository(db *gorm.DB) *PaymentIntentRepository {
	return &PaymentIntentRepository{DB: db}

}
func (r *PaymentIntentRepository) Create(paymentIntent *domain.PaymentIntentDTO) (*domain.PaymentIntentDTO, error) {
	err := r.DB.Create(paymentIntent).Error
	return paymentIntent, err
}
func (r *PaymentIntentRepository) GetByID(id uuid.UUID) (*domain.PaymentIntentDTO, error) {
	var paymentIntent domain.PaymentIntentDTO
	err := r.DB.First(&paymentIntent, "id = ?", id).Error
	return &paymentIntent, err
}
func (r *PaymentIntentRepository) GetByCustomerID(customerID string) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	err := r.DB.Find(&paymentIntents, "customer_id = ?", customerID).Error
	return paymentIntents, err
}
func (r *PaymentIntentRepository) GetByStatus(status string) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	err := r.DB.Find(&paymentIntents, "status = ?", status).Error
	return paymentIntents, err
}

func (r *PaymentIntentRepository) GetByDateRange(start, end time.Time) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	err := r.DB.Where("created_at BETWEEN ? AND ?", start, end).Find(&paymentIntents).Error
	return paymentIntents, err
}

func (r *PaymentIntentRepository) GetByAmountRange(min, max int64) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	err := r.DB.Where("amount BETWEEN ? AND ?", min, max).Find(&paymentIntents).Error
	return paymentIntents, err
}

func (r *PaymentIntentRepository) Update(paymentIntent *domain.PaymentIntentDTO) (*domain.PaymentIntentDTO, error) {
	err := r.DB.Save(paymentIntent).Error
	return paymentIntent, err
}

func (r *PaymentIntentRepository) Cancel(id uuid.UUID) (*domain.PaymentIntentDTO, error) {
	var paymentIntent domain.PaymentIntentDTO
	err := r.DB.Model(&paymentIntent).Where("id = ?", id).Update("status", "canceled").Error
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *PaymentIntentRepository) Capture(id uuid.UUID) (*domain.PaymentIntentDTO, error) {
	var paymentIntent domain.PaymentIntentDTO
	err := r.DB.Model(&paymentIntent).Where("id = ?", id).Update("status", "captured").Error
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *PaymentIntentRepository) Confirm(id uuid.UUID) (*domain.PaymentIntentDTO, error) {
	var paymentIntent domain.PaymentIntentDTO
	err := r.DB.Model(&paymentIntent).Where("id = ?", id).Update("status", "confirmed").Error
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *PaymentIntentRepository) GetByMetadataField(key, value string) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	err := r.DB.Where("metadata ->> ? = ?", key, value).Find(&paymentIntents).Error
	return paymentIntents, err
}

func (r *PaymentIntentRepository) GetByInvoiceID(invoiceID string) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	err := r.DB.Find(&paymentIntents, "invoice_id = ?", invoiceID).Error
	return paymentIntents, err
}

func (r *PaymentIntentRepository) GetByPaymentMethod(paymentMethodID string) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	err := r.DB.Find(&paymentIntents, "payment_method_id = ?", paymentMethodID).Error
	return paymentIntents, err
}

func (r *PaymentIntentRepository) Delete(id uuid.UUID) error {
	return r.DB.Delete(&domain.PaymentIntentDTO{}, "id = ?", id).Error
}

func (r *PaymentIntentRepository) List(limit, offset int) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	err := r.DB.Limit(limit).Offset(offset).Find(&paymentIntents).Error
	return paymentIntents, err
}

func (r *PaymentIntentRepository) Search(filters map[string]interface{}) ([]domain.PaymentIntentDTO, error) {
	var paymentIntents []domain.PaymentIntentDTO
	query := r.DB.Model(&domain.PaymentIntentDTO{})

	for key, value := range filters {
		query = query.Where(key+" = ?", value)
	}

	err := query.Find(&paymentIntents).Error
	return paymentIntents, err
}
