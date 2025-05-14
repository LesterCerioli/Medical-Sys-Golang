package implementations_test

import (
	"encoding/json"
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"
	"os"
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

func TestAppointmentService_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	require.NoError(t, err)

	tempDir := t.TempDir()
	jsonFilePath := filepath.Join(tempDir, "appointments_test.json")

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "appointments"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	mock.ExpectCommit()

	service := implementations.AppointmentService{
		DB:       gormDB,
		jsonFile: jsonFilePath,
	}

	appointmentDTO := contracts.AppointmentDTO{
		OrganizationID: uuid.New(),
		PatientID:      uuid.New(),
		UserID:         uuid.New(),
		DateTime:       time.Now(),
		Status:         "scheduled",
	}

	id, err := service.Create(appointmentDTO)

	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)

	fileData, err := os.ReadFile(jsonFilePath)
	assert.NoError(t, err)

	var appointments []interface{}
	err = json.Unmarshal(fileData, &appointments)
	assert.NoError(t, err)
	assert.Len(t, appointments, 1)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAppointmentService_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	require.NoError(t, err)

	tempDir := t.TempDir()
	jsonFilePath := filepath.Join(tempDir, "appointments_update_test.json")

	appointmentID := uuid.New()

	mock.ExpectQuery(`SELECT \* FROM "appointments" WHERE id = \$1`).
		WithArgs(appointmentID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "status"}).
			AddRow(appointmentID, "scheduled"))

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "appointments"`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	service := implementations.AppointmentService{
		DB:       gormDB,
		jsonFile: jsonFilePath,
	}

	appointmentDTO := contracts.AppointmentDTO{
		ID:       appointmentID,
		Status:   "completed",
		DateTime: time.Now(),
	}

	err = service.Update(appointmentDTO)
	assert.NoError(t, err)

	fileData, err := os.ReadFile(jsonFilePath)
	assert.NoError(t, err)

	var logs []interface{}
	err = json.Unmarshal(fileData, &logs)
	assert.NoError(t, err)
	assert.Len(t, logs, 1)

	assert.NoError(t, mock.ExpectationsWereMet())
}
