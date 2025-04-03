package implementations

import (
	"fmt"
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LogServiceImpl struct {
	DB *gorm.DB
}

var _ contracts.LogServiceContract = (*LogServiceImpl)(nil)

func NewLogService(db *gorm.DB) contracts.LogServiceContract {
	return &LogServiceImpl{DB: db}
}
func (s *LogServiceImpl) CreateLog(log entities.Log) error {

	result := s.DB.Exec(`
        INSERT INTO service_logs 
        (service_name, start_date, start_times_running, duration_ms, status, log_description, error_details, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		log.ServiceName,
		log.StartDate,
		log.StartTimes,
		log.DurationMs,
		log.Status,
		log.LogDescription,
		log.ErrorDetails,
	)

	if result.Error != nil {
		return fmt.Errorf("failed to create log: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no rows were inserted")
	}

	return nil
}
func (s *LogServiceImpl) GetLogsByServiceName(serviceName string) ([]entities.Log, error) {
	var logs []entities.Log

	result := s.DB.Raw(`
        SELECT service_name, start_date, start_times_running, duration_ms, 
               status, log_description, error_details, created_at
        FROM service_logs 
        WHERE service_name = ?`,
		serviceName,
	).Scan(&logs)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve logs by service name: %v", result.Error)
	}

	return logs, nil
}
func (s *LogServiceImpl) GetLogsByStatus(status entities.LogLevel) ([]entities.Log, error) {
	var logs []entities.Log

	query := `
        SELECT 
            id,
            service_name, 
            start_date, 
            start_times_running, 
            duration_ms, 
            status, 
            log_description, 
            error_details, 
            created_at
        FROM service_logs 
        WHERE status = ?
        ORDER BY created_at DESC
    `

	result := s.DB.Raw(query, status).Scan(&logs)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve logs by status: %v", result.Error)
	}

	return logs, nil
}
func (s *LogServiceImpl) DeleteLogByID(id uuid.UUID) error {
	query := `
        DELETE FROM service_logs 
        WHERE id = ?
    `

	result := s.DB.Exec(query, id)

	if result.Error != nil {
		return fmt.Errorf("failed to delete log: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no log found with id %s", id)
	}

	return nil
}

func (s *LogServiceImpl) GetByServiceName(serviceName string) ([]entities.Log, error) {
	var logs []entities.Log

	result := s.DB.Raw(`
        SELECT service_name, start_date, start_times_running, 
               duration_ms, status, log_description, error_details, created_at
        FROM service_logs 
        WHERE service_name = ?`,
		serviceName,
	).Scan(&logs)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve logs: %v", result.Error)
	}

	return logs, nil
}
