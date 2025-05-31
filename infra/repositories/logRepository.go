package repositories

import (
	"errors"
	"fmt"
	"medical-sas-api/domain/entities"
	repoContracts "medical-sas-api/domain/repositories/contracts"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormLogRepository struct {
	db *gorm.DB
}

func NewLogRepository(db *gorm.DB) repoContracts.LogRepository {
	return &GormLogRepository{db: db}
}

func (r *GormLogRepository) Create(log *entities.Log) error {
	if err := r.db.Create(log).Error; err != nil {
		return fmt.Errorf("failed to create log: %w", err)
	}
	return nil
}

func (r *GormLogRepository) GetByID(id uuid.UUID) (*entities.Log, error) {
	var log entities.Log
	if err := r.db.First(&log, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("log not found with ID %s", id)
		}
		return nil, fmt.Errorf("failed to get log by ID: %w", err)
	}
	return &log, nil
}

func (r *GormLogRepository) GetByServiceName(serviceName string) ([]entities.Log, error) {
	var logs []entities.Log
	if err := r.db.Where("service_name = ?", serviceName).Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("failed to get logs for service %s: %w", serviceName, err)
	}
	return logs, nil
}

func (r *GormLogRepository) GetByStatus(status entities.LogLevel) ([]entities.Log, error) {
	var logs []entities.Log
	if err := r.db.Where("status = ?", status).Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("failed to get logs with status %s: %w", status, err)
	}
	return logs, nil
}

func (r *GormLogRepository) GetByTimeRange(start, end time.Time) ([]entities.Log, error) {
	var logs []entities.Log
	if err := r.db.Where("start_date BETWEEN ? AND ?", start, end).Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("failed to get logs between %s and %s: %w", start, end, err)
	}
	return logs, nil
}

func (r *GormLogRepository) GetByServiceAndStatus(serviceName string, status entities.LogLevel) ([]entities.Log, error) {
	var logs []entities.Log
	if err := r.db.Where("service_name = ? AND status = ?", serviceName, status).Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("failed to get logs for service %s with status %s: %w", serviceName, status, err)
	}
	return logs, nil
}

func (r *GormLogRepository) DeleteOldLogs(retentionPeriod time.Duration) error {
	cutoffDate := time.Now().Add(-retentionPeriod)
	result := r.db.Where("start_date < ?", cutoffDate).Delete(&entities.Log{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete old logs: %w", result.Error)
	}
	return nil
}

var _ repoContracts.LogRepository = &GormLogRepository{}