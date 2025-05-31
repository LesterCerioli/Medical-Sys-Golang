package implementations

import (
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SubscriptionServiceImpl struct {
	DB *gorm.DB
}

func NewSubscriptionService(db *gorm.DB) *SubscriptionServiceImpl {
	return &SubscriptionServiceImpl{DB: db}
}

func (s *SubscriptionServiceImpl) Create(subscription contracts.SubscriptionDTO) (uuid.UUID, error) {
	// Query: INSERT INTO subscriptions (id, subscription_number, organization_id, plan,
	// start_date, end_date, status, created_at, updated_at)
	// VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	newSubscription := map[string]interface{}{
		"id":                  uuid.New(),
		"subscription_number": subscription.SubscriptionNumber,
		"organization_id":     subscription.OrganizationID,
		"plan":                subscription.Plan,
		"start_date":          subscription.StartDate,
		"end_date":            subscription.EndDate,
		"status":              subscription.Status,
		"created_at":          time.Now(),
		"updated_at":          time.Now(),
	}

	err := s.DB.Table("subscriptions").Create(&newSubscription).Error
	if err != nil {
		return uuid.Nil, err
	}

	return newSubscription["id"].(uuid.UUID), nil
}

func (s *SubscriptionServiceImpl) GetBySubscriptionNumber(subscriptionNumber string) (*contracts.SubscriptionDTO, error) {
	// Query: SELECT * FROM subscriptions WHERE subscription_number = ? LIMIT 1
	var result contracts.SubscriptionDTO
	err := s.DB.Table("subscriptions").
		Where("subscription_number = ?", subscriptionNumber).
		First(&result).Error

	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *SubscriptionServiceImpl) GetByStartDate(start_date time.Time) ([]contracts.SubscriptionDTO, error) {
	// Query: SELECT * FROM subscriptions WHERE start_date = ?
	var results []contracts.SubscriptionDTO
	err := s.DB.Table("subscriptions").
		Where("start_date = ?", start_date).
		Find(&results).Error

	if err != nil {
		return nil, err
	}
	return results, nil
}

func (s *SubscriptionServiceImpl) GetByEndDate(end_date time.Time) ([]contracts.SubscriptionDTO, error) {
	// Query: SELECT * FROM subscriptions WHERE end_date = ?
	var results []contracts.SubscriptionDTO
	err := s.DB.Table("subscriptions").
		Where("end_date = ?", end_date).
		Find(&results).Error

	if err != nil {
		return nil, err
	}
	return results, nil
}

func (s *SubscriptionServiceImpl) GetByStatus(status string) ([]contracts.SubscriptionDTO, error) {
	// Query: SELECT * FROM subscriptions WHERE status = ?
	var results []contracts.SubscriptionDTO
	err := s.DB.Table("subscriptions").
		Where("status = ?", status).
		Find(&results).Error

	if err != nil {
		return nil, err
	}
	return results, nil
}

func (s *SubscriptionServiceImpl) GetByCreatedAt(created_at time.Time) ([]contracts.SubscriptionDTO, error) {
	// Query: SELECT * FROM subscriptions WHERE created_at = ?
	var results []contracts.SubscriptionDTO
	err := s.DB.Table("subscriptions").
		Where("created_at = ?", created_at).
		Find(&results).Error

	if err != nil {
		return nil, err
	}
	return results, nil
}

func (s *SubscriptionServiceImpl) GetByUpdatedAt(updated_at time.Time) ([]contracts.SubscriptionDTO, error) {
	// Query: SELECT * FROM subscriptions WHERE updated_at = ?
	var results []contracts.SubscriptionDTO
	err := s.DB.Table("subscriptions").
		Where("updated_at = ?", updated_at).
		Find(&results).Error

	if err != nil {
		return nil, err
	}
	return results, nil
}
