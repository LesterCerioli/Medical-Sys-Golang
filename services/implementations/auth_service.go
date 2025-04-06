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
	EncryptionKey []byte
}

type AuthRequest struct {
	ClientID string `json:"client_id,omitempty"`
	Secret   string `json:"secret,omitempty"`
}

func NewAuthTokenService(db *gorm.DB) (*AuthTokenService, error) {
	_ = godotenv.Load()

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

	err = db.AutoMigrate(&AuthToken{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &AuthTokenService{
		DB:            db,
		EncryptionKey: encryptionKey,
	}, nil
}

func (s *AuthTokenService) HandleTokenRequest(req AuthRequest) (map[string]string, error) {
	if req.ClientID == "" || req.Secret == "" { // Certifique-se de usar req.Secret
		return s.GenerateNewTokenPair()
	}

	err := s.ValidateToken(req.ClientID, req.Secret) // Certifique-se de passar req.Secret corretamente
	if err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	return s.GenerateNewTokenPair()
}

func (s *AuthTokenService) GenerateNewTokenPair() (map[string]string, error) {
	clientID := uuid.New().String()
	secret := uuid.New().String()

	encryptedClientID, err := s.EncryptData(clientID)
	if err != nil {
		fmt.Printf("Erro ao encriptar o client_id: %v\n", err)
		return nil, fmt.Errorf("failed to encrypt client ID: %w", err)
	}

	encryptedToken, err := s.EncryptData(secret)
	if err != nil {
		fmt.Printf("Erro ao encriptar o token: %v\n", err)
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
		fmt.Printf("Erro ao salvar no banco de dados: %v\n", result.Error)
		return nil, fmt.Errorf("failed to store auth token: %w", result.Error)
	}

	fmt.Println("Token gerado com sucesso.")
	return map[string]string{
		"client_id":  clientID,
		"secret":     secret,
		"expires_at": expiresAt.Format(time.RFC3339),
	}, nil
}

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

func (s *AuthTokenService) ValidateToken(clientID, secret string) error {
	fmt.Println("Iniciando validação do token...")

	encryptedClientID, err := s.EncryptData(clientID)
	if err != nil {
		fmt.Printf("Erro ao encriptar o client_id: %v\n", err)
		return fmt.Errorf("failed to encrypt client ID: %w", err)
	}
	fmt.Printf("Client ID encriptado: %s\n", encryptedClientID)

	var authToken AuthToken
	result := s.DB.Where("client_id = ? AND expired = ?", encryptedClientID, false).First(&authToken)
	if result.Error != nil {
		fmt.Printf("Erro ao buscar o client ID no banco de dados: %v\n", result.Error)
		return fmt.Errorf("invalid client ID or secret: %w", result.Error)
	}
	fmt.Printf("Registro encontrado no banco de dados: %+v\n", authToken)

	if time.Now().After(authToken.ExpiresAt) {
		fmt.Println("Token expirado.")
		return errors.New("secret has expired")
	}

	encryptedSecret, err := s.EncryptData(secret)
	if err != nil {
		fmt.Printf("Erro ao encriptar o secret: %v\n", err)
		return fmt.Errorf("failed to encrypt secret: %w", err)
	}
	fmt.Printf("Secret fornecido encriptado: %s\n", encryptedSecret)

	if encryptedSecret != authToken.Secret {
		fmt.Println("Secret inválido.")
		return errors.New("invalid secret")
	}

	authToken.Expired = true
	authToken.UpdatedAt = time.Now()
	if saveErr := s.DB.Save(&authToken).Error; saveErr != nil {
		fmt.Printf("Erro ao atualizar o status de expiração no banco: %v\n", saveErr)
		return fmt.Errorf("failed to update secret status: %w", saveErr)
	}

	fmt.Println("Secret validado com sucesso.")
	return nil
}

func (a *AuthTokenService) GetExpirationTime() time.Time {
	return time.Now().Add(24 * time.Hour)
}
