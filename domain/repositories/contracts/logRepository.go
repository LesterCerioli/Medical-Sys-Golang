package contracts

import (
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
)

type LogRepository interface {
	Create(log *entities.Log) error
	GetByID(id uuid.UUID) (*entities.Log, error)
	GetByServiceName(serviceName string) ([]entities.Log, error)
	GetByStatus(status entities.LogLevel) ([]entities.Log, error)
	GetByTimeRange(start, end time.Time) ([]entities.Log, error)
	GetByServiceAndStatus(serviceName string, status entities.LogLevel) ([]entities.Log, error)
	DeleteOldLogs(retentionPeriod time.Duration) error
}