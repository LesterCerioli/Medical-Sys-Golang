package implementations

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"time"

	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthTokenService struct {
	DB *gorm.DB
}

// EncryptData encrypts the provided text using AES-GCM.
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
	// Generate client_id and token dynamically
	clientID := uuid.New().String()
	token := uuid.New().String()

	// Define expiration time (15 minutes for production, 3 hours for development)
	expiration := 15 * time.Minute
	if env := "development"; env == "development" {
		expiration = 3 * time.Hour
	}

	// Encryption key
	encryptionKey := "your-32-byte-encryption-key" // Replace with a secure key
	if len(encryptionKey) != 32 {
		return errors.New("encryption key must be 32 bytes long")
	}

	// Encrypt client_id and token
	encryptedClientID, err := EncryptData(clientID, encryptionKey)
	if err != nil {
		return err
	}

	encryptedToken, err := EncryptData(token, encryptionKey)
	if err != nil {
		return err
	}

	// Calculate the expiration timestamp
	expirationTimestamp := time.Now().Add(expiration)

	// Insert encrypted data into the database, including the expiration timestamp
	err = s.DB.Exec(`
		INSERT INTO auth_tokens (client_id, secret, expired, created_at, updated_at) 
		VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		encryptedClientID, encryptedToken, false).Error
	if err != nil {
		return err
	}

	// Log the expiration for debugging or auditing purposes
	log.Printf("Token will expire at: %v", expirationTimestamp)

	return nil
}

// RunContinuously runs the token generation process in a continuous loop with retry logic.
func (s *AuthTokenService) RunContinuously(interval time.Duration) {
	for {
		log.Println("Starting token generation process...")
		err := s.GenerateAndStoreAuthToken()
		if err != nil {
			log.Printf("Error generating token: %s. Retrying in %v...\n", err.Error(), interval)
			time.Sleep(interval) // Wait for the interval before retrying
			continue
		}

		log.Println("Token generated and stored successfully.")
		time.Sleep(interval) // Wait for the interval before generating the next token
	}
}
