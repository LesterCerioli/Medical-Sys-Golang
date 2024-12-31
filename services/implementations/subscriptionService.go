package implementations

import (
	"errors"
	"medical-sas-api/services/contracts"
	"time"

	"github.com/google/uuid"
)

type subscriptionServiceImpl struct {
	subscriptions []contracts.SubscriptionDTO
}

func NewSubscriptionService() contracts.SubscriptionServiceContract {
	return &subscriptionServiceImpl{
		subscriptions: []contracts.SubscriptionDTO{},
	}
}
func (s *subscriptionServiceImpl) Create(subscription contracts.SubscriptionDTO) (uuid.UUID, error) {
	subscription.ID = uuid.New()
	subscription.CreatedAt = time.Now()
	subscription.UpdatedAt = time.Now()

	s.subscriptions = append(s.subscriptions, subscription)

	return subscription.ID, nil
}
func (s *subscriptionServiceImpl) GetByStartDate(startDate time.Time) ([]contracts.SubscriptionDTO, error) {
	var result []contracts.SubscriptionDTO
	for _, subscription := range s.subscriptions {
		if subscription.StartDate.Equal(startDate) {
			result = append(result, subscription)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no subscriptions found for the given start date")
	}
	return result, nil
}
func (s *subscriptionServiceImpl) GetByEndDate(endDate time.Time) ([]contracts.SubscriptionDTO, error) {
	var result []contracts.SubscriptionDTO
	for _, subscription := range s.subscriptions {
		if subscription.EndDate != nil && subscription.EndDate.Equal(endDate) {
			result = append(result, subscription)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no subscriptions found for the given end date")
	}
	return result, nil
}
func (s *subscriptionServiceImpl) GetByStatus(status string) ([]contracts.SubscriptionDTO, error) {
	var result []contracts.SubscriptionDTO
	for _, subscription := range s.subscriptions {
		if subscription.Status == status {
			result = append(result, subscription)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no subscriptions found for the given status")
	}
	return result, nil
}
func (s *subscriptionServiceImpl) GetByCreatedAt(createdAt time.Time) ([]contracts.SubscriptionDTO, error) {
	var result []contracts.SubscriptionDTO
	for _, subscription := range s.subscriptions {
		if subscription.CreatedAt.Truncate(24 * time.Hour).Equal(createdAt.Truncate(24 * time.Hour)) {
			result = append(result, subscription)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no subscriptions found for the given creation date")
	}
	return result, nil
}
func (s *subscriptionServiceImpl) GetByUpdatedAt(updatedAt time.Time) ([]contracts.SubscriptionDTO, error) {
	var result []contracts.SubscriptionDTO
	for _, subscription := range s.subscriptions {
		if subscription.UpdatedAt.Truncate(24 * time.Hour).Equal(updatedAt.Truncate(24 * time.Hour)) {
			result = append(result, subscription)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no subscriptions found for the given update date")
	}
	return result, nil
}
