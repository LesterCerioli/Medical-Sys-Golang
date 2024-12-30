package controllers

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	AuthService *services.AuthService
}

// NewAuthController creates a new instance of AuthController
func NewAuthController(authService *services.AuthService) *AuthController {
	return &AuthController{AuthService: authService}
}

// GenerateTokenHandler handles token generation requests.
func (a *AuthController) GenerateTokenHandler(c *fiber.Ctx) error {
	tokenData, err := a.AuthService.GenerateToken()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to generate token",
			"details": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(tokenData)
}

// ValidateTokenHandler handles token validation requests.
func (a *AuthController) ValidateTokenHandler(c *fiber.Ctx) error {
	var request struct {
		ClientID string `json:"client_id"`
		Token    string `json:"token"`
	}

	// Parse request body
	if err := c.BodyParser(&request); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate token
	if err := a.AuthService.ValidateToken(request.ClientID, request.Token); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Token validation failed",
			"details": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Token is valid"})
}
