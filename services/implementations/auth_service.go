package implementations

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type AuthTokenService struct {
	DB *gorm.DB
}

func NewAuthTokenService() (*AuthTokenService, error) {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		return nil, errors.New("failed to load .env file")
	}

	// Retrieve database connection details from environment variables
	dsn := "host=" + os.Getenv("DB_HOST") +
		" user=" + os.Getenv("DB_USER") +
		" password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + os.Getenv("DB_NAME") +
		" port=" + os.Getenv("DB_PORT") +
		" sslmode=disable TimeZone=" + os.Getenv("DB_TIMEZONE")

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return &AuthTokenService{DB: db}, nil
}

// EncryptData encrypts the text using AES-GCM.
func EncryptData(plainText, secretKey string) (string, error) {
	key := []byte(secretKey)
	block, err := aes.NewCipher(key)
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

// GenerateAndStoreAuthToken generates, encrypts, and stores a token in the database.
func (s *AuthTokenService) GenerateAndStoreAuthToken() error {
	// Generate `client_id` and `token`
	clientID := uuid.New().String()
	token := uuid.New().String()

	// Chave de criptografia
	encryptionKey := "your-32-byte-encryption-key" // Substitua por uma chave segura
	if len(encryptionKey) != 32 {
		return errors.New("a chave de criptografia deve ter 32 bytes")
	}

	// Encryption key
	encryptedClientID, err := EncryptData(clientID, encryptionKey)
	if err != nil {
		return err
	}

	encryptedToken, err := EncryptData(token, encryptionKey)
	if err != nil {
		return err
	}

	// Insert the encrypted data into the database
	err = s.DB.Exec(`
		INSERT INTO auth_tokens (client_id, secret, expired, created_at, updated_at) 
		VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		encryptedClientID, encryptedToken, false).Error
	if err != nil {
		return err
	}

	log.Println("Token gerado e armazenado com sucesso.")
	return nil
}

// ValidateToken validates a provided token and client_id.
func (s *AuthTokenService) ValidateToken(clientID, encryptedToken string) error {
	encryptionKey := "your-32-byte-encryption-key" // Substitua por uma chave segura
	if len(encryptionKey) != 32 {
		return errors.New("a chave de criptografia deve ter 32 bytes")
	}

	// Decrypt the provided token
	decryptedToken, err := EncryptData(encryptedToken, encryptionKey)
	if err != nil {
		return errors.New("falha ao descriptografar o token")
	}

	// Verify if the token is valid
	var storedToken string
	err = s.DB.Raw(`
		SELECT secret FROM auth_tokens 
		WHERE client_id = ? AND expired = false`, clientID).Scan(&storedToken).Error
	if err != nil {
		return errors.New("token não encontrado ou inválido")
	}

	if decryptedToken != storedToken {
		return errors.New("token inválido")
	}

	return nil
}
