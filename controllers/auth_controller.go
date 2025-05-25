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
// @Summary Generate Authentication Token
// @Description Generates a new JWT token for client application authentication. No request body is required.
// @Tags Auth
// @Produce json
// @Success 201 {object} TokenResponse "Successfully generated token"
// @Failure 500 {object} ErrorResponse "Failed to generate token"
// @Router /auth/token [post]
func (a *AuthController) GenerateTokenHandler(c *fiber.Ctx) error {
	token, err := a.authService.GenerateToken()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(ErrorResponse{
			Error:   "Failed to generate token",
			Details: err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(TokenResponse{
		Token:     token,
		ExpiresAt: time.Now().Add(10 * time.Minute).Format(time.RFC3339),
	})
}

// ValidateTokenHandler handles token validation requests
// @Summary Validate Authentication Token
// @Description Validates a JWT token. Expects a JSON request body with the token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param token body ValidateTokenRequest true "Token to validate"
// @Success 200 {object} ValidateTokenResponse "Token is valid"
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Failure 401 {object} ErrorResponse "Invalid or expired token"
// @Router /auth/validate [post]
func (a *AuthController) ValidateTokenHandler(c *fiber.Ctx) error {
	var request ValidateTokenRequest // Use the defined struct

	if err := c.BodyParser(&request); err != nil {
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{
			Error: "Invalid request body",
		})
	}

	if request.Token == "" { // Add basic validation for the token itself
		return c.Status(http.StatusBadRequest).JSON(ErrorResponse{
			Error: "Token cannot be empty in request body",
		})
	}

	if err := a.authService.ValidateToken(request.Token); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(ErrorResponse{
			Error:   "Invalid token",
			Details: err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(ValidateTokenResponse{ // Use StatusOK for 200
		Message: "Token is valid",
	})
}
