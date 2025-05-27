package implementations

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4" // Explicitly use v4
	"github.com/joho/godotenv"
)

type AuthTokenService struct {
	db                *sql.DB
	jwtSecret         []byte
	clientCredentials map[string]string // Updated field
}

func NewAuthTokenService(db *sql.DB) (*AuthTokenService, error) {

	// Attempt to load .env file but don't fail if it's not present,
	// as environment variables might be set through other means (e.g., system environment, Docker, tests).
	_ = godotenv.Load() // We ignore the error, os.Getenv will be used next.

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return nil, errors.New("JWT_SECRET should have 32+ characters")
	}

	clientCredentials := make(map[string]string)
	for n := 1; n <= 100; n++ { // Loop with an upper limit of 100 pairs
		clientIDKey := fmt.Sprintf("CLIENT_ID_%d", n)
		secretKey := fmt.Sprintf("SECRET_%d", n)

		clientID := os.Getenv(clientIDKey)
		secret := os.Getenv(secretKey)

		if clientID == "" && secret == "" && n > 1 { // Break if both are empty, but ensure we try at least CLIENT_ID_1
			break
		}
		if clientID == "" && n == 1 && secret == "" { // Specific break for n=1 if nothing is found
             break
        }


		if clientID != "" && secret != "" {
			clientCredentials[clientID] = secret
		} else if clientID != "" && secret == "" {
			return nil, fmt.Errorf("missing secret for %s (value: %s)", clientIDKey, clientID)
		} else if clientID == "" && secret != "" {
			return nil, fmt.Errorf("missing client_id for %s (found secret but no client_id)", secretKey)
		} else if clientID == "" { // If clientID is empty, and we haven't broken above (e.g. n=1 and secret is also empty)
            break // Stop if no more client IDs are found sequentially.
        }
	}

	if len(clientCredentials) == 0 {
		return nil, errors.New("no client credentials loaded from environment")
	}

	return &AuthTokenService{
		db:                db,
		jwtSecret:         []byte(jwtSecret),
		clientCredentials: clientCredentials, // Updated initialization
	}, nil
}

func (s *AuthTokenService) GenerateToken(clientID string, clientSecret string) (string, string, string, error) {

	storedSecret, ok := s.clientCredentials[clientID]
	if !ok || storedSecret != clientSecret {
		return "", "", "", errors.New("invalid client_id or secret")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"client_id": clientID, // Use provided clientID
		"exp":       time.Now().Add(10 * time.Minute).Unix(),
	})

	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", "", fmt.Errorf("erro ao gerar token: %w", err)
	}

	_, err = s.db.Exec(
		`INSERT INTO auth_tokens (client_id, jwt_token, expires_at) 
		VALUES ($1, $2, $3) 
		ON CONFLICT (client_id) DO UPDATE SET
			jwt_token = EXCLUDED.jwt_token,
			expires_at = EXCLUDED.expires_at`,
		clientID, // Use provided clientID
		tokenString,
		time.Now().Add(10*time.Minute),
	)

	if err != nil {
		return "", "", "", fmt.Errorf("error to save on database: %w", err)
	}

	return tokenString, clientID, clientSecret, nil
}

func (s *AuthTokenService) ValidateToken(tokenString string) error {

	var isValid bool
	err := s.db.QueryRow(
		`SELECT EXISTS (
			SELECT 1 FROM auth_tokens 
			WHERE jwt_token = $1 
			AND expires_at > NOW()
		)`,
		tokenString,
	).Scan(&isValid)

	if err != nil || !isValid {
		return errors.New("invalid token or expired")
	}

	_, err = jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})

	return err
}
