package controllers

import (
	"medical-sas-api/services/implementations"
	"net/http"
	"time"

	"fmt"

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
	// Logs para depuração
	fmt.Println("Iniciando geração de client_id e token...")

	// Gera um novo client_id e token
	clientID := uuid.New().String()
	secret := uuid.New().String()

	// Criptografa o client_id
	encryptedClientID, err := a.AuthTokenService.EncryptData(clientID)
	if err != nil {
		fmt.Printf("Erro ao encriptar o client_id: %v\n", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to encrypt client_id: " + err.Error(),
		})
	}

	// Criptografa o token
	encryptedToken, err := a.AuthTokenService.EncryptData(secret)
	if err != nil {
		fmt.Printf("Erro ao encriptar o token: %v\n", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to encrypt token: " + err.Error(),
		})
	}

	// Armazena no banco de dados
	err = a.AuthTokenService.DB.Exec(`
        INSERT INTO auth_tokens (client_id, secret, expired, created_at, updated_at) 
        VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		encryptedClientID, encryptedToken, false).Error
	if err != nil {
		fmt.Printf("Erro ao salvar no banco de dados: %v\n", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to store token in database: " + err.Error(),
		})
	}

	// Sucesso
	fmt.Println("Geração bem-sucedida.")
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"client_id":  clientID,
		"secret":     secret,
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
	// Estrutura para receber `client_id` e `secret`
	var request struct {
		ClientID string `json:"client_id"`
		Secret   string `json:"secret"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body: " + err.Error(),
		})
	}

	// Validar a existência dos campos
	if request.ClientID == "" || request.Secret == "" {
		fmt.Println("Campos obrigatórios ausentes (client_id ou secret).")
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing client_id or secret in request body",
		})
	}

	// Chamar o serviço para validar
	err := a.AuthTokenService.ValidateToken(request.ClientID, request.Secret)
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
