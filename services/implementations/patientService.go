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

var _ contracts.PatientContractService = (*PatientService)(nil)

type PatientService struct {
	DB        *gorm.DB
	jsonFile  string
	jsonMutex sync.Mutex
}

func NewPatientService(db *gorm.DB) contracts.PatientContractService {

	jsonDir := filepath.Join("services", "jsontests")
	jsonFilePath := filepath.Join(jsonDir, "patients_backup.json")

	if err := os.MkdirAll(jsonDir, os.ModePerm); err != nil {
		panic(err)
	}

	service := &PatientService{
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
func (s *PatientService) initializeJSONFile() error {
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

func (s *PatientService) saveToJSON(patient contracts.PatientDTO) {
	go func() {
		s.jsonMutex.Lock()
		defer s.jsonMutex.Unlock()

		file, err := os.OpenFile(s.jsonFile, os.O_RDWR, 0644)
		if err != nil {
			return
		}
		defer file.Close()

		var patients []contracts.PatientDTO
		if err := json.NewDecoder(file).Decode(&patients); err != nil {
			return
		}

		patients = append(patients, patient)

		if _, err := file.Seek(0, 0); err != nil {
			return
		}

		if err := file.Truncate(0); err != nil {
			return
		}

		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")
		_ = encoder.Encode(patients)
	}()
}

func (s *PatientService) Create(patient contracts.PatientDTO) (uuid.UUID, error) {
	newPatient := entities.Patient{
		ID:             patient.ID,
		OrganizationID: patient.OrganizationID,
		CPF:            patient.CPF,
		Name:           patient.Name,
		DOB:            patient.DOB,
		Gender:         patient.Gender,
		Address:        patient.Address,
		Contact:        patient.Contact,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.DB.Create(&newPatient).Error; err != nil {
		return uuid.Nil, err
	}

	s.saveToJSON(patient)

	return newPatient.ID, nil
}

func (s *PatientService) GetByName(name string) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("name = ?", name).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}

func (s *PatientService) GetByCPF(cpf string) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("cpf = ?", cpf).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}

func (s *PatientService) GetByDOB(dob time.Time) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("dob = ?", dob).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}

func (s *PatientService) GetByCreatedAt(createdAt time.Time) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("created_at = ?", createdAt).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}

func (s *PatientService) GetByUpdatedAt(updatedAt time.Time) ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Where("updated_at = ?", updatedAt).Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}

func (s *PatientService) GetPatientsList() ([]contracts.PatientDTO, error) {
	var patients []entities.Patient
	if err := s.DB.Find(&patients).Error; err != nil {
		return nil, err
	}
	return mapPatientsToDTOs(patients), nil
}

func mapPatientsToDTOs(patients []entities.Patient) []contracts.PatientDTO {
	result := make([]contracts.PatientDTO, len(patients))
	for i, p := range patients {
		result[i] = contracts.PatientDTO{
			ID:             p.ID,
			OrganizationID: p.OrganizationID,
			CPF:            p.CPF,
			Name:           p.Name,
			DOB:            p.DOB,
			Gender:         p.Gender,
			Address:        p.Address,
			Contact:        p.Contact,
			CreatedAt:      p.CreatedAt,
			UpdatedAt:      p.UpdatedAt,
		}
	}
	return result
}
