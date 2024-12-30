package implementations_test

import (
	"testing"

	"medical-sas-api/services/implementations"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestGenerateAndStoreAuthToken(t *testing.T) {
	// Step 1: Create a new sqlmock database connection
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	// Step 2: Create a GORM database instance
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // Silent logs for clean test output
	})
	assert.NoError(t, err)

	// Step 3: Initialize the AuthTokenService
	service := &implementations.AuthTokenService{DB: gormDB}

	// Step 4: Set up mock expectations
	mock.ExpectExec("INSERT INTO auth_tokens").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), false). // Matching any encrypted values
		WillReturnResult(sqlmock.NewResult(1, 1))            // Simulating successful insertion

	// Step 5: Call the GenerateAndStoreAuthToken method
	err = service.GenerateAndStoreAuthToken()
	assert.NoError(t, err)

	// Step 6: Ensure all expectations were met
	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}
