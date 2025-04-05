package contracts

import (
	"medical-sas-api/domain/entities"

	"github.com/google/uuid"
)

type LogServiceContract interface {
	CreateLog(log entities.Log) error
	GetLogsByServiceName(serviceName string) ([]entities.Log, error)
	GetLogsByStatus(status entities.LogLevel) ([]entities.Log, error)
	DeleteLogByID(id uuid.UUID) error
	GetByServiceName(serviceName string) ([]entities.Log, error)
}
