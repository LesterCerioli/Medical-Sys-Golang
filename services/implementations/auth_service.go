package implementations

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings" // Added import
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

	credsString := os.Getenv("CLIENT_CREDENTIALS")
	if credsString == "" {
		return nil, errors.New("CLIENT_CREDENTIALS not configured or empty")
	}

	clientCredentials := make(map[string]string)
	pairs := strings.Split(credsString, ",")
	for _, pair := range pairs {
		parts := strings.SplitN(strings.TrimSpace(pair), ":", 2)
		if len(parts) == 2 {
			clientCredentials[parts[0]] = parts[1]
		} else {
			return nil, fmt.Errorf("invalid format in CLIENT_CREDENTIALS for pair: %s", pair)
		}
	}

	if len(clientCredentials) == 0 {
		return nil, errors.New("no valid client credentials parsed from CLIENT_CREDENTIALS")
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
