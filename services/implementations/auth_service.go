package implementations

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/joho/godotenv"
)

type AuthTokenService struct {
	db            *sql.DB
	jwtSecret     []byte
	fixedClientID string
	fixedSecret   string
}

func NewAuthTokenService(db *sql.DB) (*AuthTokenService, error) {

	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("erro ao carregar .env: %w", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return nil, errors.New("JWT_SECRET should have 32+ characters")
	}

	clientID := os.Getenv("AUTH_CLIENT_ID")
	clientSecret := os.Getenv("AUTH_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return nil, errors.New("credentials no configured")
	}

	return &AuthTokenService{
		db:            db,
		jwtSecret:     []byte(jwtSecret),
		fixedClientID: clientID,
		fixedSecret:   clientSecret,
	}, nil
}

func (s *AuthTokenService) GenerateToken() (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"client_id": s.fixedClientID,
		"exp":       time.Now().Add(10 * time.Minute).Unix(),
	})

	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("erro ao gerar token: %w", err)
	}

	_, err = s.db.Exec(
		`INSERT INTO auth_tokens (client_id, jwt_token, expires_at) 
		VALUES ($1, $2, $3) 
		ON CONFLICT (client_id) DO UPDATE SET
			jwt_token = EXCLUDED.jwt_token,
			expires_at = EXCLUDED.expires_at`,
		s.fixedClientID,
		tokenString,
		time.Now().Add(10*time.Minute),
	)

	if err != nil {
		return "", fmt.Errorf("error to save on databasen: %w", err)
	}

	return tokenString, nil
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
