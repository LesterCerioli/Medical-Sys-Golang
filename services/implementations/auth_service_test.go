package implementations_test

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"medical-sas-api/services/implementations"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-jwt/jwt"
	"github.com/stretchr/testify/assert"
)

const (
	testClientID     = "test-client-id"
	testClientSecret = "test-client-secret"
	// A 35-byte secret key for HS256, to be absolutely sure about length check
	testJWTSecret = "a_very_supersecretjwtkeythatis35bytes!"
)

// Helper to manage environment variables for a single test or subtest.
// Usage:
//
//	cleanup := manageEnvs(t, map[string]string{
//		"MY_VAR": "value",
//		"OTHER_VAR": "__UNSET__", // To explicitly unset a var
//	})
// Environment variable management helpers (like manageEnvs) are removed as they are no longer needed.

func TestNewAuthTokenService(t *testing.T) {
	db, _, err := sqlmock.New() // Mock DB, not used directly by NewAuthTokenService constructor logic
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	t.Run("Success", func(t *testing.T) {
		service, err := implementations.NewAuthTokenService(db, testJWTSecret, testClientID, testClientSecret)
		assert.NoError(t, err)
		assert.NotNil(t, service)
	})

	t.Run("Fail_ShortJWTSecret", func(t *testing.T) {
		service, err := implementations.NewAuthTokenService(db, "short", testClientID, testClientSecret)
		assert.Error(t, err)
		assert.Nil(t, service)
		assert.EqualError(t, err, "JWT_SECRET should have 32+ characters")
	})

	t.Run("Fail_MissingClientID", func(t *testing.T) {
		service, err := implementations.NewAuthTokenService(db, testJWTSecret, "", testClientSecret)
		assert.Error(t, err)
		assert.Nil(t, service)
		assert.EqualError(t, err, "credentials no configured")
	})

	t.Run("Fail_MissingClientSecret", func(t *testing.T) {
		service, err := implementations.NewAuthTokenService(db, testJWTSecret, testClientID, "")
		assert.Error(t, err)
		assert.Nil(t, service)
		assert.EqualError(t, err, "credentials no configured")
	})
}

// newTestAuthService sets up the service with proper config for tests that need a valid service instance.
func newTestAuthService(t *testing.T) (*implementations.AuthTokenService, *sql.DB, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	// Pass test constants directly to the constructor
	service, err := implementations.NewAuthTokenService(db, testJWTSecret, testClientID, testClientSecret)
	if err != nil {
		db.Close() // Close mock DB if service creation fails
		t.Fatalf("error creating test auth service in newTestAuthService: %v", err)
	}
	
	return service, db, mock // db is returned so the caller can defer its Close()
}

func TestAuthTokenService_GenerateToken(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		service, db, mock := newTestAuthService(t)
		defer db.Close()

		// Corrected SQL regex for sqlmock
		expectedSQL := `INSERT INTO auth_tokens \(client_id, jwt_token, expires_at\) VALUES \(\$1, \$2, \$3\) ON CONFLICT \(client_id\) DO UPDATE SET jwt_token = EXCLUDED\.jwt_token, expires_at = EXCLUDED\.expires_at`
		mock.ExpectExec(expectedSQL).
			WithArgs(testClientID, sqlmock.AnyArg(), sqlmock.AnyArg()). // token string and expiry are dynamic
			WillReturnResult(sqlmock.NewResult(1, 1))

		token, err := service.GenerateToken()

		assert.NoError(t, err)
		assert.NotEmpty(t, token)
		assert.NoError(t, mock.ExpectationsWereMet(), "SQL mock expectations were not met")
	})

	t.Run("Fail_DBError", func(t *testing.T) {
		service, db, mock := newTestAuthService(t)
		defer db.Close()

		dbErr := errors.New("database insert error")
		// Corrected SQL regex for sqlmock
		expectedSQL := `INSERT INTO auth_tokens \(client_id, jwt_token, expires_at\) VALUES \(\$1, \$2, \$3\) ON CONFLICT \(client_id\) DO UPDATE SET jwt_token = EXCLUDED\.jwt_token, expires_at = EXCLUDED\.expires_at`
		mock.ExpectExec(expectedSQL).
			WithArgs(testClientID, sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnError(dbErr)

		token, err := service.GenerateToken()

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "error to save on database") // Check for wrapped error
		assert.ErrorIs(t, err, dbErr) // Check if it wraps the specific dbErr
		assert.NoError(t, mock.ExpectationsWereMet(), "SQL mock expectations were not met")
	})
}

func TestAuthTokenService_ValidateToken(t *testing.T) {
	// Helper to generate a valid token for testing ValidateToken_Success
	generateTestTokenForValidation := func() string {
		claims := jwt.MapClaims{
			"client_id": testClientID,
			"exp":       time.Now().Add(10 * time.Minute).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(testJWTSecret))
		if err != nil {
			t.Fatalf("Failed to sign test token: %v", err)
		}
		return tokenString
	}
	
	validToken := generateTestTokenForValidation()

	t.Run("Success", func(t *testing.T) {
		service, db, mock := newTestAuthService(t)
		defer db.Close()
		
		// Corrected SQL regex for sqlmock
		expectedSQL := `SELECT EXISTS \( SELECT 1 FROM auth_tokens WHERE jwt_token = \$1 AND expires_at > NOW\(\) \)`
		mock.ExpectQuery(expectedSQL).
			WithArgs(validToken).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		err := service.ValidateToken(validToken)
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet(), "SQL mock expectations were not met")
	})

	t.Run("Fail_TokenNotFoundOrExpiredInDB", func(t *testing.T) {
		service, db, mock := newTestAuthService(t)
		defer db.Close()

		someToken := "some.test.token"
		// Corrected SQL regex for sqlmock
		expectedSQL := `SELECT EXISTS \( SELECT 1 FROM auth_tokens WHERE jwt_token = \$1 AND expires_at > NOW\(\) \)`
		mock.ExpectQuery(expectedSQL).
			WithArgs(someToken).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false)) // Token does not exist or expired

		err := service.ValidateToken(someToken)
		assert.Error(t, err)
		assert.EqualError(t, err, "invalid token or expired")
		assert.NoError(t, mock.ExpectationsWereMet(), "SQL mock expectations were not met")
	})

	t.Run("Fail_DBQueryError", func(t *testing.T) {
		service, db, mock := newTestAuthService(t)
		defer db.Close()
		
		dbQueryErr := errors.New("db query error")
		someToken := "some.test.token"
		// Corrected SQL regex for sqlmock
		expectedSQL := `SELECT EXISTS \( SELECT 1 FROM auth_tokens WHERE jwt_token = \$1 AND expires_at > NOW\(\) \)`
		mock.ExpectQuery(expectedSQL).
			WithArgs(someToken).
			WillReturnError(dbQueryErr)

		err := service.ValidateToken(someToken)
		assert.Error(t, err)
		assert.EqualError(t, err, "invalid token or expired") // Service currently returns this generic error
		assert.NoError(t, mock.ExpectationsWereMet(), "SQL mock expectations were not met")
	})

	t.Run("Fail_MalformedJWTToken_AfterDBCheck", func(t *testing.T) {
		service, db, mock := newTestAuthService(t)
		defer db.Close()

		malformedToken := "this.is.notavalidjwt"
		// Corrected SQL regex for sqlmock
		expectedSQL := `SELECT EXISTS \( SELECT 1 FROM auth_tokens WHERE jwt_token = \$1 AND expires_at > NOW\(\) \)`
		mock.ExpectQuery(expectedSQL).
			WithArgs(malformedToken).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true)) // DB says it's fine (hypothetically)

		err := service.ValidateToken(malformedToken)
		assert.Error(t, err) // Error should come from jwt.Parse
		// Example: "token contains an invalid number of segments" or similar from jwt-go
		var jwtErr *jwt.ValidationError
		isJwtError := errors.As(err, &jwtErr)
		assert.True(t, isJwtError, fmt.Sprintf("Expected a jwt.ValidationError, got %T: %v", err, err))
		assert.NoError(t, mock.ExpectationsWereMet(), "SQL mock expectations were not met")
	})
	
	t.Run("Fail_InvalidSignature_AfterDBCheck", func(t *testing.T) {
		service, db, mock := newTestAuthService(t)
		defer db.Close()

		// Generate a token with a different secret
		wrongSecret := "anothersecretkeythatisalso32bytes!"
		claims := jwt.MapClaims{
			"client_id": testClientID,
			"exp":       time.Now().Add(10 * time.Minute).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenSignedWithWrongSecret, _ := token.SignedString([]byte(wrongSecret))

		// Corrected SQL regex for sqlmock
		expectedSQL := `SELECT EXISTS \( SELECT 1 FROM auth_tokens WHERE jwt_token = \$1 AND expires_at > NOW\(\) \)`
		mock.ExpectQuery(expectedSQL).
			WithArgs(tokenSignedWithWrongSecret).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true)) // DB says it's fine

		err := service.ValidateToken(tokenSignedWithWrongSecret)
		assert.Error(t, err)
		var jwtErr *jwt.ValidationError
		isJwtError := errors.As(err, &jwtErr)
		assert.True(t, isJwtError, fmt.Sprintf("Expected a jwt.ValidationError, got %T: %v", err, err))
		assert.True(t, errors.Is(err, jwt.ErrSignatureInvalid) || (jwtErr != nil && jwtErr.Inner == jwt.ErrSignatureInvalid), "Expected jwt.ErrSignatureInvalid")
		assert.NoError(t, mock.ExpectationsWereMet(), "SQL mock expectations were not met")
	})
}
