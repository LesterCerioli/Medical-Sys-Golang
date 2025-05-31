package implementations

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp" // Added import
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testJWTSecret            = "averylongandsecuretestjwtsecret!!" // 32+ chars
	testClientID             = "lts_a7f_5202l"
	testClientSecret         = "k9Hp4$mQ!2vN6rT1"
	testClientCredentials    = testClientID + ":" + testClientSecret
	anotherTestClientID      = "lts_b2n_520222"
	anotherTestClientSecret  = "3#xY8zL@wG5sDf7P"
	anotherClientCredentials = anotherTestClientID + ":" + anotherTestClientSecret
)

func newTestAuthTokenService(t *testing.T, db *sql.DB) *AuthTokenService {
	if db == nil { // If no db is provided, create a dummy one for tests that don't need db interaction
		var err error
		db, _, err = sqlmock.New() // we don't need the mock in this case
		require.NoError(t, err)
	}

	return &AuthTokenService{
		db:                db,
		jwtSecret:         []byte(testJWTSecret),
		clientCredentials: map[string]string{testClientID: testClientSecret, anotherTestClientID: anotherTestClientSecret},
	}
}

func TestNewAuthTokenService(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	clearEnvVars := func(t *testing.T) {
		t.Setenv("JWT_SECRET", "")
		for i := 1; i <= 10; i++ { // Clear a few potential test vars
			t.Setenv(fmt.Sprintf("CLIENT_ID_%d", i), "")
			t.Setenv(fmt.Sprintf("SECRET_%d", i), "")
		}
	}

	t.Run("successful creation (multiple pairs)", func(t *testing.T) {
		clearEnvVars(t)
		t.Setenv("CLIENT_ID_1", testClientID)
		t.Setenv("SECRET_1", testClientSecret)
		t.Setenv("CLIENT_ID_2", anotherTestClientID)
		t.Setenv("SECRET_2", anotherTestClientSecret)
		t.Setenv("JWT_SECRET", testJWTSecret)

		service, err := NewAuthTokenService(db)
		require.NoError(t, err)
		require.NotNil(t, service)
		assert.Equal(t, testClientSecret, service.clientCredentials[testClientID])
		assert.Equal(t, anotherTestClientSecret, service.clientCredentials[anotherTestClientID])
		assert.Len(t, service.clientCredentials, 2)
		assert.Equal(t, []byte(testJWTSecret), service.jwtSecret)
	})

	t.Run("successful creation (one pair)", func(t *testing.T) {
		clearEnvVars(t)
		t.Setenv("CLIENT_ID_1", testClientID)
		t.Setenv("SECRET_1", testClientSecret)
		t.Setenv("JWT_SECRET", testJWTSecret)

		service, err := NewAuthTokenService(db)
		require.NoError(t, err)
		require.NotNil(t, service)
		assert.Equal(t, testClientSecret, service.clientCredentials[testClientID])
		assert.Len(t, service.clientCredentials, 1)
	})

	t.Run("Error: No credentials found", func(t *testing.T) {
		clearEnvVars(t)
		t.Setenv("JWT_SECRET", testJWTSecret) // JWT_SECRET is valid

		_, err := NewAuthTokenService(db)
		require.Error(t, err)
		assert.Equal(t, "no client credentials loaded from environment", err.Error())
	})

	t.Run("Error: Missing secret for a client ID", func(t *testing.T) {
		clearEnvVars(t)
		t.Setenv("CLIENT_ID_1", testClientID)
		// SECRET_1 is not set
		t.Setenv("JWT_SECRET", testJWTSecret)

		_, err := NewAuthTokenService(db)
		require.Error(t, err)
		assert.Equal(t, fmt.Sprintf("missing secret for CLIENT_ID_1 (value: %s)", testClientID), err.Error())
	})

	t.Run("Error: Missing client ID for a secret", func(t *testing.T) {
		clearEnvVars(t)

		t.Setenv("SECRET_1", testClientSecret)
		t.Setenv("JWT_SECRET", testJWTSecret)

		_, err := NewAuthTokenService(db)
		require.Error(t, err)
		assert.Equal(t, "missing client_id for SECRET_1 (found secret but no client_id)", err.Error())
	})

	t.Run("Loop termination test", func(t *testing.T) {
		clearEnvVars(t)
		t.Setenv("CLIENT_ID_1", testClientID)
		t.Setenv("SECRET_1", testClientSecret)

		t.Setenv("CLIENT_ID_3", "some_other_id_3")
		t.Setenv("SECRET_3", "some_other_secret_3")
		t.Setenv("JWT_SECRET", testJWTSecret)

		service, err := NewAuthTokenService(db)
		require.NoError(t, err)
		require.NotNil(t, service)
		assert.Len(t, service.clientCredentials, 1) // Only the first pair should be loaded
		assert.Equal(t, testClientSecret, service.clientCredentials[testClientID])
		_, found := service.clientCredentials["some_other_id_3"]
		assert.False(t, found, "CLIENT_ID_3 should not have been loaded due to missing CLIENT_ID_2")
	})

	t.Run("missing JWT_SECRET", func(t *testing.T) {
		clearEnvVars(t)
		t.Setenv("CLIENT_ID_1", testClientID) // Need at least one credential to pass that check
		t.Setenv("SECRET_1", testClientSecret)
		// JWT_SECRET is not set by clearEnvVars by default or explicitly here

		_, err := NewAuthTokenService(db)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "JWT_SECRET should have 32+ characters")
	})

	t.Run("short JWT_SECRET", func(t *testing.T) {
		clearEnvVars(t)
		t.Setenv("CLIENT_ID_1", testClientID)
		t.Setenv("SECRET_1", testClientSecret)
		t.Setenv("JWT_SECRET", "short")

		_, err := NewAuthTokenService(db)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "JWT_SECRET should have 32+ characters")
	})
}

func TestAuthTokenService_GenerateToken(t *testing.T) {
	t.Run("valid credentials", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		require.NoError(t, err)
		defer db.Close()

		service := &AuthTokenService{
			db:                db,
			jwtSecret:         []byte(testJWTSecret),
			clientCredentials: map[string]string{testClientID: testClientSecret},
		}

		expectedSQL := `INSERT INTO auth_tokens \(client_id, jwt_token, expires_at\) VALUES \(\$1, \$2, \$3\) ON CONFLICT \(client_id\) DO UPDATE SET jwt_token = EXCLUDED.jwt_token, expires_at = EXCLUDED.expires_at`
		mock.ExpectExec(expectedSQL).
			WithArgs(testClientID, sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		tokenStr, clientID, clientSecret, err := service.GenerateToken(testClientID, testClientSecret)
		require.NoError(t, err)
		assert.NotEmpty(t, tokenStr)
		assert.Equal(t, testClientID, clientID)
		assert.Equal(t, testClientSecret, clientSecret)

		token, jwtErr := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(testJWTSecret), nil
		})
		require.NoError(t, jwtErr)
		claims, ok := token.Claims.(jwt.MapClaims)
		require.True(t, ok)
		assert.Equal(t, testClientID, claims["client_id"])
		assert.NotNil(t, claims["exp"])

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("invalid clientID", func(t *testing.T) {
		// No DB interaction expected, so no mock needed, or a dummy one.
		db, _, err := sqlmock.New()
		require.NoError(t, err)
		defer db.Close()
		service := &AuthTokenService{
			db:                db, // Can be a dummy DB if no interaction is expected
			jwtSecret:         []byte(testJWTSecret),
			clientCredentials: map[string]string{testClientID: testClientSecret},
		}
		_, _, _, err = service.GenerateToken("unknownclient", testClientSecret)
		require.Error(t, err)
		assert.Equal(t, "invalid client_id or secret", err.Error())
	})

	t.Run("invalid secret", func(t *testing.T) {
		db, _, err := sqlmock.New()
		require.NoError(t, err)
		defer db.Close()
		service := &AuthTokenService{
			db:                db,
			jwtSecret:         []byte(testJWTSecret),
			clientCredentials: map[string]string{testClientID: testClientSecret},
		}
		_, _, _, err = service.GenerateToken(testClientID, "wrongsecret")
		require.Error(t, err)
		assert.Equal(t, "invalid client_id or secret", err.Error())
	})

	t.Run("database error", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		require.NoError(t, err)
		defer db.Close()

		service := &AuthTokenService{
			db:                db,
			jwtSecret:         []byte(testJWTSecret),
			clientCredentials: map[string]string{testClientID: testClientSecret},
		}

		expectedSQL := `INSERT INTO auth_tokens \(client_id, jwt_token, expires_at\) VALUES \(\$1, \$2, \$3\) ON CONFLICT \(client_id\) DO UPDATE SET jwt_token = EXCLUDED.jwt_token, expires_at = EXCLUDED.expires_at`
		mock.ExpectExec(expectedSQL).
			WithArgs(testClientID, sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnError(errors.New("db error"))

		_, _, _, err = service.GenerateToken(testClientID, testClientSecret)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "error to save on database")

		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func generateTestTokenForValidation(t *testing.T) string {
	genMockDB, genMock, genErr := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, genErr)
	defer genMockDB.Close()

	genService := &AuthTokenService{
		db:                genMockDB,
		jwtSecret:         []byte(testJWTSecret),
		clientCredentials: map[string]string{testClientID: testClientSecret},
	}

	genMock.ExpectExec(`INSERT INTO auth_tokens`). // Regex for safety if table/cols change
							WithArgs(testClientID, sqlmock.AnyArg(), sqlmock.AnyArg()).
							WillReturnResult(sqlmock.NewResult(1, 1))

	tokenStr, _, _, genErrToken := genService.GenerateToken(testClientID, testClientSecret)
	require.NoError(t, genErrToken, "generateTestTokenForValidation: GenerateToken failed")
	require.NotEmpty(t, tokenStr, "generateTestTokenForValidation: Token string is empty")

	// Temporary parse to check token validity immediately after generation
	_, tempParseErr := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(testJWTSecret), nil
	})
	if tempParseErr != nil {
		t.Logf("generateTestTokenForValidation: Temporary parse failed: %v", tempParseErr)
	} else {
		t.Logf("generateTestTokenForValidation: Temporary parse successful.")
	}
	require.NoError(t, tempParseErr, "generateTestTokenForValidation: Token is not valid immediately after generation")

	require.NoError(t, genMock.ExpectationsWereMet(), "generateTestTokenForValidation: SQL mock expectations not met")
	return tokenStr
}

// const validateTokenSQL = `SELECT EXISTS (SELECT 1 FROM auth_tokens WHERE jwt_token = $1 AND expires_at > NOW())`
// No longer needed as expectedQueryString will be defined locally in each sub-test or as needed.

func TestAuthTokenService_ValidateToken(t *testing.T) {
	// Initialize db and mock at the beginning of the parent test
	// All sub-tests will use this shared mock instance with QueryMatcherRegexp
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	defer db.Close()

	// Service can also be initialized here if it's identical for all sub-tests,
	// or locally if sub-tests need different configurations (though for ValidateToken, it's mostly the same).
	service := &AuthTokenService{
		db:                db,
		jwtSecret:         []byte(testJWTSecret),
		clientCredentials: map[string]string{testClientID: testClientSecret}, // Consistent initialization
	}

	// Define the multi-line SQL query string once for all sub-tests that use it.
	expectedQueryString := `SELECT EXISTS (
			SELECT 1 FROM auth_tokens 
			WHERE jwt_token = $1 
			AND expires_at > NOW()
		)`
	expectedQuery := regexp.QuoteMeta(expectedQueryString)

	t.Run("valid token", func(t *testing.T) {
		// db, mock, err from parent scope
		validToken := generateTestTokenForValidation(t)

		mock.ExpectQuery(expectedQuery).
			WithArgs(validToken).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		err := service.ValidateToken(validToken)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("token not in DB or DB error (isValid false)", func(t *testing.T) {
		// db, mock, err from parent scope
		dummyToken := "dummy.token.string"
		mock.ExpectQuery(expectedQuery).
			WithArgs(dummyToken).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

		err := service.ValidateToken(dummyToken)
		require.Error(t, err)
		assert.Equal(t, "invalid token or expired", err.Error())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("token not in DB or DB error (sql.ErrNoRows)", func(t *testing.T) {
		// db, mock, err from parent scope
		dummyToken := "dummy.token.string.no.rows"
		mock.ExpectQuery(expectedQuery).
			WithArgs(dummyToken).
			WillReturnError(sql.ErrNoRows)

		err := service.ValidateToken(dummyToken)
		require.Error(t, err)
		assert.Equal(t, "invalid token or expired", err.Error())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("token parsing error (e.g. malformed)", func(t *testing.T) {
		// db, mock, err from parent scope
		malformedToken := "not.a.real.token"
		// DB check indicates token exists to allow logic to proceed to jwt.Parse()
		mock.ExpectQuery(expectedQuery).
			WithArgs(malformedToken).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		err := service.ValidateToken(malformedToken)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "token contains an invalid number of segments")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("token signed with different secret", func(t *testing.T) {
		// db, mock, err from parent scope
		otherSecret := []byte("anotherdifferentsecretthatislongenough")
		claims := jwt.MapClaims{
			"client_id": testClientID,
			"exp":       time.Now().Add(10 * time.Minute).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenSignedWithOtherSecret, signErr := token.SignedString(otherSecret)
		require.NoError(t, signErr)

		// DB check indicates token exists to allow logic to proceed to jwt.Parse()
		mock.ExpectQuery(expectedQuery).
			WithArgs(tokenSignedWithOtherSecret).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		err := service.ValidateToken(tokenSignedWithOtherSecret)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "signature is invalid")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

// TestMain can be used to set up/tear down, but for env vars, t.Setenv is preferred as it's scoped to the test.
// func TestMain(m *testing.M) {
// 	// setup
// 	exitCode := m.Run()
// 	// teardown
// 	os.Exit(exitCode)
// }
