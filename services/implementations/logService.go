package implementations

import (
	"fmt"
	"medical-sas-api/domain/entities"

	"gorm.io/gorm"
)

type LogServiceImpl struct {
	DB *gorm.DB
}

// Verificação de implementação da interface
//var _ contracts.LogServiceContract = (*LogServiceImpl)(nil)

func NewLogServiceImpl(db *gorm.DB) *LogServiceImpl {
	return &LogServiceImpl{DB: db}
}

// CreateLog implementa a criação de um novo registro de log
func (s *LogServiceImpl) CreateLog(log entities.Log) error {
	// Verifica se o log é válido
	if log.ServiceName == "" {
		return fmt.Errorf("service name cannot be empty")
	}

	result := s.DB.Create(&log)
	if result.Error != nil {
		return fmt.Errorf("failed to create log: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("no rows were affected")
	}

	return nil
}

// GetLogsByService retorna logs filtrados por nome de serviço
func (s *LogServiceImpl) GetLogsByService(serviceName string) ([]entities.Log, error) {
	var logs []entities.Log
	result := s.DB.Where("service_name = ?", serviceName).Find(&logs)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve logs: %v", result.Error)
	}
	return logs, nil
}

// GetLogsByStatus retorna logs filtrados por status
func (s *LogServiceImpl) GetLogsByStatus(status string) ([]entities.Log, error) {
	var logs []entities.Log
	result := s.DB.Where("status = ?", status).
		Order("created_at DESC").
		Find(&logs)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve logs: %v", result.Error)
	}
	return logs, nil
}

// GetLogsByServiceName mantém compatibilidade
func (s *LogServiceImpl) GetLogsByServiceName(serviceName string) ([]entities.Log, error) {
	return s.GetLogsByService(serviceName)
}

// GetLogByID retorna um log específico
func (s *LogServiceImpl) GetLogByID(id uint) (*entities.Log, error) {
	var log entities.Log
	result := s.DB.First(&log, id)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve log: %v", result.Error)
	}
	return &log, nil
}

// UpdateLog atualiza um registro existente
func (s *LogServiceImpl) UpdateLog(log *entities.Log) error {
	result := s.DB.Save(log)
	if result.Error != nil {
		return fmt.Errorf("failed to update log: %v", result.Error)
	}
	return nil
}

// DeleteLogByID remove um registro de log pelo ID
func (s *LogServiceImpl) DeleteLogByID(id uint) error {
	if id == 0 {
		return fmt.Errorf("ID cannot be zero")
	}

	result := s.DB.Delete(&entities.Log{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete log: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("log not found with ID: %d", id)
	}

	return nil
}
