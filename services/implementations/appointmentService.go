package implementations

import (
	"encoding/json"
	"medical-sas-api/domain/entities"
	"medical-sas-api/services/contracts"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var _ contracts.AppointmentServiceContract = (*AppointmentService)(nil)

type AppointmentService struct {
	DB        *gorm.DB
	jsonFile  string
	jsonMutex sync.Mutex
}

func NewAppointmentService(db *gorm.DB) contracts.AppointmentServiceContract {

	jsonDir := filepath.Join("services", "jsontests")
	jsonFilePath := filepath.Join(jsonDir, "appointment_service_log.json")

	if err := os.MkdirAll(jsonDir, os.ModePerm); err != nil {
		panic(err)
	}

	service := &AppointmentService{
		DB:       db,
		jsonFile: jsonFilePath,
	}

	if _, err := os.Stat(service.jsonFile); os.IsNotExist(err) {
		if err := service.initializeJSONFile(); err != nil {
			panic(err)
		}
	}

	return service
}

func (s *AppointmentService) initializeJSONFile() error {
	s.jsonMutex.Lock()
	defer s.jsonMutex.Unlock()

	file, err := os.Create(s.jsonFile)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString("[]")
	return err
}

func (s *AppointmentService) saveToJSON(data interface{}) {
	go func() {
		s.jsonMutex.Lock()
		defer s.jsonMutex.Unlock()

		file, err := os.OpenFile(s.jsonFile, os.O_RDWR, 0644)
		if err != nil {
			return
		}
		defer file.Close()

		var existingData []interface{}
		if err := json.NewDecoder(file).Decode(&existingData); err != nil {
			return
		}

		existingData = append(existingData, data)

		if _, err := file.Seek(0, 0); err != nil {
			return
		}

		if err := file.Truncate(0); err != nil {
			return
		}

		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")
		_ = encoder.Encode(existingData)
	}()
}

func (s *AppointmentService) Create(appointment contracts.AppointmentDTO) (uuid.UUID, error) {
	newAppointment := entities.Appointment{
		ID:             uuid.New(),
		OrganizationID: appointment.OrganizationID,
		PatientID:      appointment.PatientID,
		UserID:         appointment.UserID,
		DateTime:       appointment.DateTime,
		Status:         appointment.Status,
		Notes:          appointment.Notes,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	err := s.DB.Create(&newAppointment).Error
	if err != nil {
		return uuid.Nil, err
	}

	s.saveToJSON(appointment)

	return newAppointment.ID, nil
}

func (s *AppointmentService) Update(appointment contracts.AppointmentDTO) error {
	existingAppointment := entities.Appointment{}
	err := s.DB.Where("id = ?", appointment.ID).First(&existingAppointment).Error
	if err != nil {
		return err
	}

	existingAppointment.OrganizationID = appointment.OrganizationID
	existingAppointment.PatientID = appointment.PatientID
	existingAppointment.UserID = appointment.UserID
	existingAppointment.DateTime = appointment.DateTime
	existingAppointment.Notes = appointment.Notes
	existingAppointment.Status = appointment.Status
	existingAppointment.UpdatedAt = time.Now()

	err = s.DB.Save(&existingAppointment).Error
	if err != nil {
		return err
	}

	s.saveToJSON(map[string]interface{}{
		"action":      "update",
		"appointment": appointment,
		"updated_at":  time.Now(),
	})

	return nil
}

func (s *AppointmentService) FindByDateTime(dateTime time.Time) ([]contracts.AppointmentDTO, error) {
	var appointments []entities.Appointment
	err := s.DB.Where("date_time = ?", dateTime).Find(&appointments).Error
	if err != nil {
		return nil, err
	}

	result := make([]contracts.AppointmentDTO, len(appointments))
	for i, a := range appointments {
		result[i] = contracts.AppointmentDTO{
			ID:             a.ID,
			OrganizationID: a.OrganizationID,
			PatientID:      a.PatientID,
			UserID:         a.UserID,
			DateTime:       a.DateTime,
			Status:         a.Status,
			Notes:          a.Notes,
			CreatedAt:      a.CreatedAt,
			UpdatedAt:      a.UpdatedAt,
		}
	}
	return result, nil
}

func (s *AppointmentService) GetAll() ([]contracts.AppointmentDTO, error) {
	var appointments []entities.Appointment
	err := s.DB.Find(&appointments).Error
	if err != nil {
		return nil, err
	}

	result := make([]contracts.AppointmentDTO, len(appointments))
	for i, a := range appointments {
		result[i] = contracts.AppointmentDTO{
			ID:             a.ID,
			OrganizationID: a.OrganizationID,
			PatientID:      a.PatientID,
			UserID:         a.UserID,
			DateTime:       a.DateTime,
			Status:         a.Status,
			Notes:          a.Notes,
			CreatedAt:      a.CreatedAt,
			UpdatedAt:      a.UpdatedAt,
		}
	}
	return result, nil
}
