package implementations

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"

	"github.com/dgrijalva/jwt-go"
	"gorm.io/gorm"
)

type AuthTokenService struct {
	DB *gorm.DB
}

// ValidateToken validates the provided client_id and token.
func (s *AuthTokenService) ValidateToken(clientID, token string) error {
	encryptionKey := "your-32-byte-encryption-key" // Replace with the secure key

	// Decrypt the token
	decryptedToken, err := decryptData(token, encryptionKey)
	if err != nil {
		return errors.New("failed to decrypt token")
	}

	// Parse and validate the token
	parsedToken, err := jwt.Parse(decryptedToken, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unauthorized: invalid signing method")
		}
		return []byte(decryptedToken), nil
	})

	if err != nil {
		return errors.New("invalid or expired token")
	}

	if !parsedToken.Valid {
		return errors.New("invalid token")
	}

	// Check if the client_id exists in the database
	var dbClientID string
	err = s.DB.Raw("SELECT client_id FROM auth_tokens WHERE client_id = ?", clientID).Scan(&dbClientID).Error
	if err != nil || dbClientID == "" {
		return errors.New("client_id not found")
	}

	return nil
}

// Helper function to decrypt data using AES-GCM
func decryptData(encryptedText, secretKey string) (string, error) {
	key := []byte(secretKey)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	data, err := base64.StdEncoding.DecodeString(encryptedText)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("invalid ciphertext")
	}

	nonce, cipherText := data[:nonceSize], data[nonceSize:]
	plainText, err := gcm.Open(nil, nonce, cipherText, nil)
	if err != nil {
		return "", err
	}

	return string(plainText), nil
}
