package implementations

import (
	"fmt"
	"medical-sas-api/domain/entities"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LogServiceImpl struct {
	DB *gorm.DB
}
type Log struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	ServiceName    string    `gorm:"type:varchar(100)"`
	StartDate      time.Time `gorm:"type:timestamptz"`
	StartTimes     int       `gorm:"type:int4"`
	DurationMs     int64     `gorm:"type:int8"`
	Status         string    `gorm:"type:varchar(20)"`
	LogDescription string    `gorm:"type:text"`
	ErrorDetails   string    `gorm:"type:text"`
	CreatedAt      time.Time `gorm:"type:timestamptz"`
}

func NewLogServiceImpl(db *gorm.DB) *LogServiceImpl {
	return &LogServiceImpl{DB: db}
}
func (s *LogServiceImpl) CreateLog(log entities.Log) error {

	if log.ServiceName == "" {
		return fmt.Errorf("service name cannot be empty")
	}

	if log.ID == uuid.Nil {
		log.ID = uuid.New()
	}

	if log.StartDate.IsZero() {
		log.StartDate = time.Now()
	}

	statusStr := string(log.Status) // Conversão explícita
	if statusStr == "" {
		return fmt.Errorf("status cannot be empty")
	}

	validStatuses := map[string]bool{"success": true, "error": true, "pending": true}
	if !validStatuses[statusStr] {
		return fmt.Errorf("invalid status: %s", statusStr)
	}

	if len(log.LogDescription) > 10000 {
		return fmt.Errorf("log description is too long")
	}

	if len(log.ErrorDetails) > 10000 {
		return fmt.Errorf("error details are too long")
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
func (s *LogServiceImpl) GetLogsByService(serviceName string) ([]entities.Log, error) {
	var logs []entities.Log
	result := s.DB.Where("service_name = ?", serviceName).Find(&logs)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve logs: %v", result.Error)
	}
	return logs, nil
}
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
func (s *LogServiceImpl) GetLogsByServiceName(serviceName string) ([]entities.Log, error) {
	return s.GetLogsByService(serviceName)
}
func (s *LogServiceImpl) GetLogByID(id uint) (*entities.Log, error) {
	var log entities.Log
	result := s.DB.First(&log, id)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to retrieve log: %v", result.Error)
	}
	return &log, nil
}
func (s *LogServiceImpl) UpdateLog(log *entities.Log) error {
	result := s.DB.Save(log)
	if result.Error != nil {
		return fmt.Errorf("failed to update log: %v", result.Error)
	}
	return nil
}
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
