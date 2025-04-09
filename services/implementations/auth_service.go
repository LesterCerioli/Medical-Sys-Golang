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
	// 1. Carrega variáveis do .env
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("erro ao carregar .env: %w", err)
	}

	// 2. Valida JWT_SECRET
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return nil, errors.New("JWT_SECRET deve ter 32+ caracteres")
	}

	// 3. Valida credenciais fixas
	clientID := os.Getenv("AUTH_CLIENT_ID")
	clientSecret := os.Getenv("AUTH_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return nil, errors.New("credenciais não configuradas")
	}

	return &AuthTokenService{
		db:            db,
		jwtSecret:     []byte(jwtSecret),
		fixedClientID: clientID,
		fixedSecret:   clientSecret,
	}, nil
}

func (s *AuthTokenService) GenerateToken() (string, error) {
	// 1. Gera token JWT (sem encriptação)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"client_id": s.fixedClientID,
		"exp":       time.Now().Add(10 * time.Minute).Unix(),
	})

	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("erro ao gerar token: %w", err)
	}

	// 2. Armazena no PostgreSQL (token em texto puro)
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
		return "", fmt.Errorf("erro ao salvar token: %w", err)
	}

	return tokenString, nil
}

func (s *AuthTokenService) ValidateToken(tokenString string) error {
	// 1. Verifica se o token existe e está ativo no banco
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
		return errors.New("token inválido ou expirado")
	}

	// 2. Valida a assinatura JWT
	_, err = jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})

	return err
}
