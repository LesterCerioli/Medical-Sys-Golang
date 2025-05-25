package implementations

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt"
	// godotenv and os are removed as env var reading is moved out
)

type AuthTokenService struct {
	db            *sql.DB
	jwtSecret     []byte
	fixedClientID string
	// fixedSecret is not used in GenerateToken or ValidateToken, consider removing if not needed elsewhere
	// For now, keeping it as per original structure, but noting it.
	fixedSecret string 
}

// NewAuthTokenService now accepts configuration parameters directly.
// The responsibility of loading these from .env or os.Getenv is moved to the application's main setup.
func NewAuthTokenService(db *sql.DB, jwtSecretKey string, clientID string, clientSecret string) (*AuthTokenService, error) {
	if len(jwtSecretKey) < 32 {
		return nil, errors.New("JWT_SECRET should have 32+ characters")
	}

	if clientID == "" || clientSecret == "" {
		// Although clientSecret is passed, it's not actively used in Generate/Validate.
		// This check is kept for consistency with original logic.
		return nil, errors.New("credentials no configured")
	}

	return &AuthTokenService{
		db:            db,
		jwtSecret:     []byte(jwtSecretKey),
		fixedClientID: clientID,
		fixedSecret:   clientSecret, // Stored, but not used in current token methods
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
		return "", fmt.Errorf("error to save on database: %w", err)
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
