package controllers

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"

	"io"
	"medical-sas-api/services/implementations"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AuthController struct {
	AuthTokenService *implementations.AuthTokenService // Use the correct service name
}

// NewAuthController creates a new instance of AuthController
func NewAuthController(authService *implementations.AuthTokenService) *AuthController {
	return &AuthController{AuthTokenService: authService}
}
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

// GenerateTokenHandler handles token generation requests.
// @Summary Generate Token
// @Description Generates a new client_id and token
// @Tags Auth
// @Accept json
// @Produce json
// @Success 201 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /auth/token [post]
func (a *AuthController) GenerateTokenHandler(c *fiber.Ctx) error {
	// Generate `client_id` and `token`
	clientID := uuid.New().String()
	token := uuid.New().String()

	// Encryption key
	encryptionKey := "your-32-byte-encryption-key"
	if len(encryptionKey) != 32 {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "The encryption key must be 32 bytes",
		})
	}

	// Encrypt `client_id` and `token`
	encryptedClientID, err := EncryptData(clientID, encryptionKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to encrypt client_id",
		})
	}

	encryptedToken, err := EncryptData(token, encryptionKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to encrypt token",
		})
	}

	// Store in the database
	err = a.AuthTokenService.DB.Exec(`
		INSERT INTO auth_tokens (client_id, secret, expired, created_at, updated_at) 
		VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		encryptedClientID, encryptedToken, false).Error
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to store token in database",
		})
	}

	// Return the unencrypted `client_id` and `token`
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"client_id": clientID,
		"token":     token,
	})
}

// ValidateTokenHandler handles token validation requests.
// @Summary Validate Token
// @Description Validates a provided client_id and token
// @Tags Auth
// @Accept json
// @Produce json
// @Param authValidationRequest body AuthRequest true "Auth Validation Data"
// @Success 200 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Router /auth/validate [post]
func (a *AuthController) ValidateTokenHandler(c *fiber.Ctx) error {
	var request struct {
		ClientID string `json:"client_id"`
		Token    string `json:"token"`
	}

	// Parse the request body
	if err := c.BodyParser(&request); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate token using AuthTokenService
	err := a.AuthTokenService.ValidateToken(request.ClientID, request.Token)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Token validation failed",
			"details": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Token is valid",
	})
}
