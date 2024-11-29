package services

import (
	"encoding/json"
	"fmt"
	"medical-sas-api/models"
	"os"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LogEntry struct {
	Timestamp      time.Time `json:"timestamp"`
	Action         string    `json:"action"`
	PatientID      uuid.UUID `json:"patient_id,omitempty"`
	CPF            string    `json:"cpf,omitempty"`
	Contact        string    `json:"contact,omitempty"`
	OrganizationID uuid.UUID `json:"organization_id,omitempty"`
	Error          string    `json:"error,omitempty"`
}

type PatientService struct {
	DB *gorm.DB
}

func NewPatientService(db *gorm.DB) *PatientService {
	return &PatientService{DB: db}
}

func logToFile(entry LogEntry) {
	file, err := os.OpenFile("data/patient_logs.json", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Erro ao abrir o arquivo de log:", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(entry)
	if err != nil {
		fmt.Println("Erro ao escrever no arquivo de log:", err)
	}
}

func (s *PatientService) CreatePatient(organizationID uuid.UUID, cpf, name, gender, address, contact string, dob time.Time) (*models.Patient, error) {
	patient := models.Patient{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		CPF:            cpf,
		Name:           name,
		DOB:            dob,
		Gender:         gender,
		Address:        address,
		Contact:        contact,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	err := s.DB.Create(&patient).Error

	if err != nil {
		logEntry := LogEntry{
			Timestamp:      time.Now(),
			Action:         "CreatePatient",
			PatientID:      patient.ID,
			CPF:            cpf,
			Contact:        contact,
			OrganizationID: organizationID,
			Error:          fmt.Sprintf("%v", err),
		}
		logToFile(logEntry)
	}

	return &patient, err
}

func (s *PatientService) GetPatientByCPF(cpf string) (*models.Patient, error) {
	var patient models.Patient

	if err := models.ValidaCPF(cpf); err != nil {
		logEntry := LogEntry{
			Timestamp: time.Now(),
			Action:    "GetPatientByCPF",
			CPF:       cpf,
			Error:     fmt.Sprintf("Validação de CPF falhou: %v", err),
		}
		logToFile(logEntry)
		return nil, err
	}

	err := s.DB.First(&patient, "cpf = ?", cpf).Error

	if err != nil {
		logEntry := LogEntry{
			Timestamp: time.Now(),
			Action:    "GetPatientByCPF",
			CPF:       cpf,
			Error:     fmt.Sprintf("%v", err),
		}
		logToFile(logEntry)
	}

	return &patient, err
}
