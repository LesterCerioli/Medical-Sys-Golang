package implementations

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

type AuthToken struct {
	ClientID  string `gorm:"primaryKey"`
	Secret    string
	Expired   bool
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

type AuthTokenService struct {
	DB            *gorm.DB
	EncryptionKey []byte // Alterado para []byte
}

type AuthRequest struct {
	ClientID string `json:"client_id,omitempty"`
	Secret   string `json:"secret,omitempty"`
}

func NewAuthTokenService(db *gorm.DB) (*AuthTokenService, error) {
	// Carrega variáveis do .env (opcional)
	_ = godotenv.Load()

	// Decodifica a chave de Base64
	encodedKey := os.Getenv("ENCRYPTION_KEY")
	if encodedKey == "" {
		return nil, errors.New("ENCRYPTION_KEY environment variable not set")
	}

	encryptionKey, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode ENCRYPTION_KEY: %w", err)
	}

	if len(encryptionKey) != 32 {
		return nil, fmt.Errorf("ENCRYPTION_KEY must decode to 32 bytes, got %d", len(encryptionKey))
	}

	// Cria tabela se não existir
	err = db.AutoMigrate(&AuthToken{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &AuthTokenService{
		DB:            db,
		EncryptionKey: encryptionKey,
	}, nil
}

// HandleTokenRequest lida com geração e validação de tokens
func (s *AuthTokenService) HandleTokenRequest(req AuthRequest) (map[string]string, error) {
	if req.ClientID == "" || req.Secret == "" {
		return s.GenerateNewTokenPair()
	}

	err := s.ValidateToken(req.ClientID, req.Secret)
	if err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	return s.GenerateNewTokenPair()
}

// GenerateNewTokenPair gera novo par de credenciais
func (s *AuthTokenService) GenerateNewTokenPair() (map[string]string, error) {
	clientID := uuid.New().String()
	token := uuid.New().String()

	encryptedClientID, err := s.EncryptData(clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt client ID: %w", err)
	}

	encryptedToken, err := s.EncryptData(token)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt token: %w", err)
	}

	expiresAt := time.Now().Add(24 * time.Hour)

	authToken := AuthToken{
		ClientID:  encryptedClientID,
		Secret:    encryptedToken,
		Expired:   false,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result := s.DB.Create(&authToken)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to store auth token: %w", result.Error)
	}

	return map[string]string{
		"client_id":  clientID,
		"token":      token,
		"expires_at": expiresAt.Format(time.RFC3339),
	}, nil
}

// EncryptData criptografa dados usando AES-GCM
func (s *AuthTokenService) EncryptData(plainText string) (string, error) {
	block, err := aes.NewCipher(s.EncryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	cipherText := gcm.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

// ValidateToken valida um token existente
func (s *AuthTokenService) ValidateToken(clientID, token string) error {
	encryptedClientID, err := s.EncryptData(clientID)
	if err != nil {
		return fmt.Errorf("failed to encrypt client ID: %w", err)
	}

	var authToken AuthToken
	result := s.DB.Where("client_id = ? AND expired = ?", encryptedClientID, false).First(&authToken)
	if result.Error != nil {
		return fmt.Errorf("invalid client ID or token: %w", result.Error)
	}

	if time.Now().After(authToken.ExpiresAt) {
		return errors.New("token has expired")
	}

	encryptedToken, err := s.EncryptData(token)
	if err != nil {
		return fmt.Errorf("failed to encrypt token: %w", err)
	}

	if encryptedToken != authToken.Secret {
		return errors.New("invalid token")
	}

	// Marca o token antigo como expirado
	authToken.Expired = true
	authToken.UpdatedAt = time.Now()
	s.DB.Save(&authToken)

	return nil
}
func (a *AuthTokenService) GetExpirationTime() time.Time {

	return time.Now().Add(24 * time.Hour) // Example
}
