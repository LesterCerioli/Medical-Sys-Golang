package controllers

import (
	"medical-sas-api/services/implementations"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	AuthTokenService *implementations.AuthTokenService // Use the correct service name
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
	// Call the AuthTokenService to generate the token
	err := a.AuthTokenService.GenerateAndStoreAuthToken()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "Token generated and stored successfully",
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
