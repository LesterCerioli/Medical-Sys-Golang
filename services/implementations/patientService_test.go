package implementations_test

import (
	"encoding/json"
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"
	"path/filepath"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPatientService_Create(t *testing.T) {
	t.Run("successful creation with JSON backup", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer db.Close()()

		gormDB, err := gorm.Open(postgres.New(postgres.Config{
			Conn: db,
		}), &gorm.Config{})
		require.NoError(t, err)

		tempDir := t.TempDir()
		jsonFilePath := filepath.Join(tempDir, "patients_test.json")

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "patients"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
		mock.ExpectCommit()

		service := implementations.PatientService{
			DB:       gormDB,
			jsonFile: jsonFilePath,
		}

		patientDTO := contracts.PatientDTO{
			ID:             uuid.New(),
			OrganizationID: uuid.New(),
			CPF:            "12345678901",
			Name:           "John Doe",
			DOB:            time.Now(),
			Gender:         "M",
			Address:        "123 Main St",
			Contact:        "555-1234",
		}
		id, err := service.Create(patientDTO)

		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, id)

		fileData, err := os.ReadFile(jsonFilePath)
		assert.NoError(t, err)

		var patients []contracts.PatientDTO
		err = json.Unmarshal(fileData, &patients)
		assert.NoError(t, err)
		assert.Len(t, patients, 1)
		assert.Equal(t, patientDTO.Name, patients[0].Name)
		
		assert.NoError(t, mock.ExpectationsWereMet())




	})
	t.Run("database failure but JSON succeeds", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer db.Close()

		gormDB, err := gorm.Open(postgres.New(postgres.Config{
			Conn: db,
		}), &gorm.Config{})
		require.NoError(t, err)

		tempDir := t.TempDir()
		jsonFilePath := filepath.Join(tempDir, "patients_test_fail.json")

		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "patients"`).WillReturnError(gorm.ErrInvalidData)
		mock.ExpectRollback()

		service := implementations.PatientService{
			DB:       gormDB,
			jsonFile: jsonFilePath,
		}

		patientDTO := contracts.PatientDTO{
			ID:   uuid.New(),
			Name: "Jane Doe",
			CPF:  "98765432109",
		}

		
		id, err := service.Create(patientDTO)

		
		assert.Error(t, err)
		assert.Equal(t, uuid.Nil, id)

		
		_, err = os.Stat(jsonFilePath)
		assert.True(t, os.IsNotExist(err))
	}

}
func TestPatientService_GetByName(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	require.NoError(t, err)

	service := implementations.NewPatientService(gormDB).(*implementations.PatientService)

	
	rows := sqlmock.NewRows([]string{"id", "name", "cpf"}).
		AddRow(uuid.New(), "John Doe", "12345678901").
		AddRow(uuid.New(), "John Doe", "98765432109")

	mock.ExpectQuery(`SELECT \* FROM "patients" WHERE name = \$1`).
		WithArgs("John Doe").
		WillReturnRows(rows)

	
	patients, err := service.GetByName("John Doe")

	
	assert.NoError(t, err)
	assert.Len(t, patients, 2)
	assert.Equal(t, "John Doe", patients[0].Name)
	assert.Equal(t, "John Doe", patients[1].Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}
func TestPatientService_GetByCPF(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	require.NoError(t, err)

	service := implementations.NewPatientService(gormDB).(*implementations.PatientService)

	testCPF := "12345678901"
	expectedID := uuid.New()

	
	rows := sqlmock.NewRows([]string{"id", "name", "cpf"}).
		AddRow(expectedID, "John Doe", testCPF)

	mock.ExpectQuery(`SELECT \* FROM "patients" WHERE cpf = \$1`).
		WithArgs(testCPF).
		WillReturnRows(rows)

	
	patients, err := service.GetByCPF(testCPF)

	
	assert.NoError(t, err)
	assert.Len(t, patients, 1)
	assert.Equal(t, testCPF, patients[0].CPF)
	assert.Equal(t, expectedID, patients[0].ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}
func TestPatientService_GetPatientsList(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	require.NoError(t, err)

	service := implementations.NewPatientService(gormDB).(*implementations.PatientService)

	
	rows := sqlmock.NewRows([]string{"id", "name", "cpf"}).
		AddRow(uuid.New(), "John Doe", "11111111111").
		AddRow(uuid.New(), "Jane Doe", "22222222222")

	mock.ExpectQuery(`SELECT \* FROM "patients"`).WillReturnRows(rows)

	
	patients, err := service.GetPatientsList()

	
	assert.NoError(t, err)
	assert.Len(t, patients, 2)
	assert.Contains(t, []string{patients[0].Name, patients[1].Name}, "John Doe")
	assert.Contains(t, []string{patients[0].Name, patients[1].Name}, "Jane Doe")
	assert.NoError(t, mock.ExpectationsWereMet())
}
func TestMapPatientsToDTOs(t *testing.T) {
	now := time.Now()
	patientEntities := []entities.Patient{
		{
			ID:      uuid.New(),
			Name:    "Test Patient",
			CPF:     "12345678901",
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	
	patientDTOs := implementations.MapPatientsToDTOs(patientEntities)

	
	assert.Len(t, patientDTOs, 1)
	assert.Equal(t, patientEntities[0].ID, patientDTOs[0].ID)
	assert.Equal(t, patientEntities[0].Name, patientDTOs[0].Name)
	assert.Equal(t, patientEntities[0].CPF, patientDTOs[0].CPF)
	assert.Equal(t, patientEntities[0].CreatedAt, patientDTOs[0].CreatedAt)
}
func TestNewPatientService(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	require.NoError(t, err)

	
	tempDir := t.TempDir()

	
	oldJSONDir := filepath.Join("services", "jsontests")
	defer func() {
		
		_ = os.RemoveAll(oldJSONDir)
	}()

	t.Run("successful initialization", func(t *testing.T) {
		service := implementations.NewPatientService(gormDB).(*implementations.PatientService)
		assert.NotNil(t, service)
		assert.Equal(t, gormDB, service.DB)
		assert.Contains(t, service.jsonFile, oldJSONDir)
	})

	t.Run("initialization with custom JSON path", func(t *testing.T) {
		customJSONPath := filepath.Join(tempDir, "custom_patients.json")
		
		
		originalNew := implementations.NewPatientService
		defer func() {
			implementations.NewPatientService = originalNew
		}()
		
		implementations.NewPatientService = func(db *gorm.DB) contracts.PatientContractService {
			return &implementations.PatientService{
				DB:       db,
				jsonFile: customJSONPath,
			}
		}

		service := implementations.NewPatientService(gormDB).(*implementations.PatientService)
		assert.Equal(t, customJSONPath, service.jsonFile)
	})
}