package tests

import (
	"medical-sas-api/database"
	"medical-sas-api/models"
	"medical-sas-api/services"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

type PatientServiceTestSuite struct {
	suite.Suite
	DB             *gorm.DB
	PatientService *services.PatientService
}

func (suite *PatientServiceTestSuite) SetupSuite() {
	db := database.NewConnection()
	suite.DB = db
	suite.PatientService = services.NewPatientService(db)
}

func (suite *PatientServiceTestSuite) TearDownSuite() {
	err := suite.DB.Exec("DELETE FROM patients").Error
	if err != nil {
		suite.T().Fatal("Failed to clean up test database:", err)
	}
}

func (suite *PatientServiceTestSuite) TestCreatePatient() {
	organizationID := uuid.New()

	patient := &models.Patient{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		CPF:            "12345678909",
		Name:           "João Silva",
		DOB:            time.Now(),
		Gender:         "M",
		Address:        "Rua Teste, 123",
		Contact:        "999999999",
	}

	createdPatient, err := suite.PatientService.CreatePatient(organizationID, patient.CPF, patient.Name, patient.Gender, patient.Address, patient.Contact, patient.DOB)

	assert.Nil(suite.T(), err)
	assert.NotNil(suite.T(), createdPatient)
	assert.Equal(suite.T(), patient.CPF, createdPatient.CPF)

	invalidPatient := &models.Patient{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		CPF:            "00000000000",
		Name:           "Maria Oliveira",
		DOB:            time.Now(),
		Gender:         "F",
		Address:        "Rua Inexistente, 0",
		Contact:        "888888888",
	}

	err = invalidPatient.ValidaPaciente()

	assert.NotNil(suite.T(), err)
	assert.Equal(suite.T(), "CPF inválido", err.Error())

	createdPatient, err = suite.PatientService.CreatePatient(organizationID, invalidPatient.CPF, invalidPatient.Name, invalidPatient.Gender, invalidPatient.Address, invalidPatient.Contact, invalidPatient.DOB)
	assert.NotNil(suite.T(), err)
	assert.Nil(suite.T(), createdPatient)
}

func (suite *PatientServiceTestSuite) TestGetPatientByCPF() {
	organizationID := uuid.New()

	patient := &models.Patient{
		ID:             uuid.New(),
		OrganizationID: organizationID,
		CPF:            "99999999999",
		Name:           "Carlos Souza",
		DOB:            time.Now(),
		Gender:         "M",
		Address:        "Avenida Exemplo, 456",
		Contact:        "777777777",
	}

	createdPatient, err := suite.PatientService.CreatePatient(organizationID, patient.CPF, patient.Name, patient.Gender, patient.Address, patient.Contact, patient.DOB)
	assert.Nil(suite.T(), err)
	assert.NotNil(suite.T(), createdPatient)
	assert.NotEqual(suite.T(), uuid.Nil, createdPatient.ID)

	foundPatient, err := suite.PatientService.GetPatientByCPF(patient.CPF)
	assert.Nil(suite.T(), err)
	assert.NotNil(suite.T(), foundPatient)
	assert.Equal(suite.T(), createdPatient.CPF, foundPatient.CPF)

	nonExistentCPF := "00000000000"
	patient, err = suite.PatientService.GetPatientByCPF(nonExistentCPF)

	assert.NotNil(suite.T(), err)
	assert.Nil(suite.T(), patient)
	assert.Equal(suite.T(), "patient not found", err.Error())
}
