package implementations_test

import (
	"errors"
	"medical-sas-api/domain"
	"medical-sas-api/services/implementations"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestMedicalRecordService(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	dialector := postgres.New(postgres.Config{
		DSN:                  "mock_dsn",
		Conn:                 db,
		PreferSimpleProtocol: true,
	})
	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	assert.NoError(t, err)

	service := implementations.MedicalRecordService{DB: gormDB}

	// Positive Test Case: Create Medical Record
	t.Run("Create Medical Record - Success", func(t *testing.T) {
		recordID := uuid.New()
		patientID := uuid.New()
		doctorID := uuid.New()

		mock.ExpectExec("INSERT INTO medical_records").
			WithArgs(recordID, patientID, doctorID, "Diagnosis", "Treatment", "Notes", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		mock.ExpectExec("INSERT INTO logs").
			WithArgs(sqlmock.AnyArg(), patientID, "CreateMedicalRecordSuccess", "Record created successfully.", sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		record := domain.MedicalRecordRequestDTO{
			PatientID: patientID,
			DoctorID:  doctorID,
			Diagnosis: "Diagnosis",
			Treatment: "Treatment",
			Notes:     "Notes",
		}

		id, err := service.Create(record)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, id)
	})

	// Negative Test Case: Create Medical Record Failure
	t.Run("Create Medical Record - Failure", func(t *testing.T) {
		patientID := uuid.New()
		doctorID := uuid.New()

		mock.ExpectExec("INSERT INTO medical_records").
			WithArgs(sqlmock.AnyArg(), patientID, doctorID, "Diagnosis", "Treatment", "Notes", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnError(errors.New("insert error"))

		mock.ExpectExec("INSERT INTO logs").
			WithArgs(sqlmock.AnyArg(), patientID, "CreateMedicalRecordFailed", "insert error", sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		record := domain.MedicalRecordRequestDTO{
			PatientID: patientID,
			DoctorID:  doctorID,
			Diagnosis: "Diagnosis",
			Treatment: "Treatment",
			Notes:     "Notes",
		}

		id, err := service.Create(record)
		assert.Error(t, err)
		assert.Equal(t, uuid.Nil, id)
	})

	// Positive Test Case: GetByCreatedAt
	t.Run("GetByCreatedAt - Success", func(t *testing.T) {
		createdAt := time.Now()
		expectedRows := sqlmock.NewRows([]string{
			"id", "patient_id", "doctor_id", "diagnosis", "treatment", "notes", "created_at", "updated_at", "patient_name",
		}).AddRow(uuid.New(), uuid.New(), uuid.New(), "Diagnosis", "Treatment", "Notes", createdAt, createdAt, "John Doe")

		mock.ExpectQuery("SELECT .* FROM medical_records").
			WithArgs(createdAt.Format("2006-01-02")).
			WillReturnRows(expectedRows)

		records, err := service.GetByCreatedAt(createdAt)
		assert.NoError(t, err)
		assert.Len(t, records, 1)
	})

	// Negative Test Case: GetByCreatedAt Failure
	t.Run("GetByCreatedAt - Failure", func(t *testing.T) {
		createdAt := time.Now()

		mock.ExpectQuery("SELECT .* FROM medical_records").
			WithArgs(createdAt.Format("2006-01-02")).
			WillReturnError(errors.New("query error"))

		records, err := service.GetByCreatedAt(createdAt)
		assert.Error(t, err)
		assert.Nil(t, records)
	})

	// Positive Test Case: LogAction
	t.Run("LogAction - Success", func(t *testing.T) {
		logID := uuid.New()
		userID := uuid.New()

		mock.ExpectExec("INSERT INTO logs").
			WithArgs(logID, userID, "Action", "Details", sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		err := service.LogAction(userID, "Action", "Details")
		assert.NoError(t, err)
	})

	// Negative Test Case: LogAction Failure
	t.Run("LogAction - Failure", func(t *testing.T) {
		userID := uuid.New()

		mock.ExpectExec("INSERT INTO logs").
			WithArgs(sqlmock.AnyArg(), userID, "Action", "Details", sqlmock.AnyArg()).
			WillReturnError(errors.New("insert error"))

		err := service.LogAction(userID, "Action", "Details")
		assert.Error(t, err)
	})
}
