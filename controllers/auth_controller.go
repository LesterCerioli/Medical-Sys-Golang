package controllers

import (
	"medical-sas-api/services/implementations"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	authService *implementations.AuthTokenService
}

func NewAuthController(authService *implementations.AuthTokenService) *AuthController {
	return &AuthController{authService: authService}
}

// GenerateTokenHandler handles token generation requests
// @Summary Generate Token
// @Description Generates a new JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Success 201 {object} fiber.Map
// @Failure 500 {object} fiber.Map
// @Router /auth/token [post]
func (a *AuthController) GenerateTokenHandler(c *fiber.Ctx) error {
	token, err := a.authService.GenerateToken()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to generate token",
			"details": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"token":      token,
		"expires_at": time.Now().Add(10 * time.Minute).Format(time.RFC3339),
	})
}

// ValidateTokenHandler handles token validation requests
// @Summary Validate Token
// @Description Validates a JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param token body string true "JWT Token"
// @Success 200 {object} fiber.Map
// @Failure 400 {object} fiber.Map
// @Failure 401 {object} fiber.Map
// @Router /auth/validate [post]
func (a *AuthController) ValidateTokenHandler(c *fiber.Ctx) error {
	var request struct {
		Token string `json:"token"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := a.authService.ValidateToken(request.Token); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Invalid token",
			"details": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Token is valid",
	})
}
