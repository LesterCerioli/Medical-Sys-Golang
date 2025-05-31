package contracts

import (
	"medical-sas-api/domain/entities"
)

type LogServiceContract interface {
	CreateLog(log entities.Log) error
	GetLogsByService(serviceName string) ([]entities.Log, error)
	GetLogsByStatus(status string) ([]entities.Log, error)
	GetLogsByServiceName(serviceName string) ([]entities.Log, error)
	GetLogByID(id uint) (*entities.Log, error)
	UpdateLog(log *entities.Log) error
	DeleteLogByID(id uint) error
}
