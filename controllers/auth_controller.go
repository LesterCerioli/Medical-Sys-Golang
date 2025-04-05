package controllers

import (
	"medical-sas-api/services/implementations"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AuthController struct {
	AuthTokenService *implementations.AuthTokenService
}

// NewAuthController creates a new instance of AuthController
func NewAuthController(authService *implementations.AuthTokenService) *AuthController {
	return &AuthController{AuthTokenService: authService}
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

	// Encrypt using the service's method
	encryptedClientID, err := a.AuthTokenService.EncryptData(clientID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to encrypt client_id: " + err.Error(),
		})
	}

	encryptedToken, err := a.AuthTokenService.EncryptData(token)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to encrypt token: " + err.Error(),
		})
	}

	// Store in the database
	err = a.AuthTokenService.DB.Exec(`
		INSERT INTO auth_tokens (client_id, secret, expired, created_at, updated_at) 
		VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		encryptedClientID, encryptedToken, false).Error
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to store token in database: " + err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"client_id":  clientID,
		"token":      token,
		"expires_at": a.AuthTokenService.GetExpirationTime().Format(time.RFC3339),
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

	if err := c.BodyParser(&request); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body: " + err.Error(),
		})
	}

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
