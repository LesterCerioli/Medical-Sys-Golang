package main_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"medical-sas-api/controllers"
	"medical-sas-api/initializers"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/gofiber/swagger" // To ensure swagger routes are also initialized if they are in initializeRoutes
	_ "medical-sas-api/docs" // To ensure docs are initialized for swagger
)

var app *fiber.App
var generatedToken string // To store the token from the successful generation test

// TestMain will set up the environment and the app instance
func TestMain(m *testing.M) {
	// Set environment variables for testing
	// IMPORTANT: In a real CI/test environment, use a dedicated test database.
	// For this sandbox, we'll set them but actual DB connection might be an issue.
	os.Setenv("JWT_SECRET", "testsecretfortestingpurpose12345") // Must be >= 32 chars
	os.Setenv("AUTH_CLIENT_ID", "test_client_id")
	os.Setenv("AUTH_CLIENT_SECRET", "test_client_secret")
	// Use a placeholder or an actual in-memory SQLite string if the DB setup supports it
	// For now, assuming InitialDB might handle a test mode or use a default if URL is "test"
	os.Setenv("DATABASE_URL", "postgresql://user:password@localhost:5432/test_db?sslmode=disable") // Placeholder

	// Load .env (if it exists, useful for local testing, but os.Setenv above takes precedence)
	// In a real setup, you might have a .env.test file.
	if err := godotenv.Load(); err != nil {
		log.Println("TestMain: .env file not found, relying on preset env vars or system env.")
	}
	
	// Initialize Fiber app (logic adapted from cmd/main.go)
	db := initializers.InitialDB() // This will use DATABASE_URL
	if db == nil {
		log.Fatalf("Failed to initialize database for testing. Check DATABASE_URL and DB connectivity.")
		return
	}
	initializers.RunMigrations(db) // Run migrations on the test DB

	services := initializers.InitServices(db)
	if services == nil || services.AuthTokenService == nil {
		log.Fatalf("Failed to initialize services or AuthTokenService for testing.")
		return
	}

	currentApp := fiber.New(fiber.Config{
		AppName: "Medical SAS API Test",
	})

	// Configure middleware (from cmd/main.go's configureMiddleware)
	currentApp.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))
	currentApp.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path}\n",
	}))

	// Initialize routes (from cmd/main.go's initializeRoutes)
	// This requires initializeRoutes to be accessible or its logic replicated.
	// For this test, we assume it's refactored to be callable or we replicate its core here.
	// To avoid direct dependency or complex refactoring for now, we'll define a simplified version.
	initializeTestRoutes(currentApp, services)
	
	app = currentApp

	// Run tests
	exitVal := m.Run()

	// Teardown (if any needed, e.g., closing DB connection if InitialDB doesn't manage it)
	// sqlDB, _ := db.DB()
	// if sqlDB != nil {
	//  sqlDB.Close()
	// }
	os.Exit(exitVal)
}

// Simplified/Replicated initializeRoutes for testing purposes
// In a real project, cmd/main.go's initializeRoutes would be refactored for testability.
func initializeTestRoutes(testApp *fiber.App, services *initializers.Services) {
	organizationController := controllers.NewOrganizationController(services.OrganizationService)
	// userController := controllers.NewUserController(services.UserService) // Uncomment if /users/email endpoint is used
	authController := controllers.NewAuthController(services.AuthTokenService)

	api := testApp.Group("/api/v1")

	jwtMiddleware := func(c *fiber.Ctx) error {
		excludedPaths := []string{
			"/api/v1/auth/token",
			"/api/v1/auth/validate",
		}
		for _, p := range excludedPaths {
			if c.Path() == p {
				return c.Next()
			}
		}
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing or malformed JWT"})
		}
		const bearerSchema = "Bearer "
		if len(authHeader) <= len(bearerSchema) || !strings.HasPrefix(authHeader, bearerSchema) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing or malformed JWT"})
		}
		tokenString := authHeader[len(bearerSchema):]
		err := services.AuthTokenService.ValidateToken(tokenString) // Corrected: Expect only error
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired JWT"})
		}
		// No claims returned to set in c.Locals, matching the change in main.go
		return c.Next()
	}
	api.Use(jwtMiddleware)

	auth := api.Group("/auth")
	auth.Post("/token", authController.GenerateTokenHandler)
	auth.Post("/validate", authController.ValidateTokenHandler)

	org := api.Group("/organizations")
	org.Get("/cnpj/:cnpj", organizationController.GetByCNPJ) // Example protected route

	// Swagger documentation (if initializeRoutes in main.go handles this)
	testApp.Get("/swagger/*", swagger.HandlerDefault) 
}


func TestAuthIntegration_GetTokenSuccessfully(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/token", nil)
	resp, err := app.Test(req, -1) // -1 for no timeout
	
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode, "Expected status 201 Created")

	bodyBytes, _ := io.ReadAll(resp.Body)
	var result map[string]string
	err = json.Unmarshal(bodyBytes, &result)
	assert.NoError(t, err)

	token, tokenOk := result["token"]
	expiresAt, expiresOk := result["expires_at"]

	assert.True(t, tokenOk, "Response should contain 'token'")
	assert.NotEmpty(t, token, "'token' should not be empty")
	assert.True(t, expiresOk, "Response should contain 'expires_at'")
	assert.NotEmpty(t, expiresAt, "'expires_at' should not be empty")

	// Validate expires_at format (optional, but good)
	_, err = time.Parse(time.RFC3339, expiresAt)
	assert.NoError(t, err, "expires_at should be in RFC3339 format")
	
	generatedToken = token // Store for subsequent tests
	t.Logf("Generated token: %s", generatedToken)
}

func TestAuthIntegration_AccessProtectedRoute_WithValidToken(t *testing.T) {
	if generatedToken == "" {
		t.Skip("Skipping test: No token generated from previous test.")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/organizations/cnpj/00000000000000", nil)
	req.Header.Set("Authorization", "Bearer "+generatedToken)
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)

	// For this test, we are primarily interested that we didn't get 401.
	// A 200 OK or 404 Not Found are both acceptable as they mean auth passed.
	// If the test DB had data, we'd expect 200. With no data, 404 is likely from service logic.
	assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode, "Should not be 401 Unauthorized with a valid token")
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		bodyBytes, _ := io.ReadAll(resp.Body)
		t.Logf("Protected route response with valid token (unexpected status %d): %s", resp.StatusCode, string(bodyBytes))
	}
	assert.True(t, resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNotFound, "Expected 200 OK or 404 Not Found")
}

func TestAuthIntegration_AccessProtectedRoute_WithInvalidToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/organizations/cnpj/00000000000000", nil)
	req.Header.Set("Authorization", "Bearer invalidtokenstring123.invalid.invalid")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for invalid token")
}

func TestAuthIntegration_AccessProtectedRoute_WithMissingToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/organizations/cnpj/00000000000000", nil)
	// No Authorization header
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for missing token")
}

func TestAuthIntegration_ValidateTokenEndpoint_ValidToken(t *testing.T) {
	if generatedToken == "" {
		t.Skip("Skipping test: No token generated from previous test.")
	}

	requestBody := map[string]string{"token": generatedToken}
	jsonBody, _ := json.Marshal(requestBody)
	
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode, "Expected status 200 OK for valid token validation")

	bodyBytes, _ := io.ReadAll(resp.Body)
	var result map[string]string
	err = json.Unmarshal(bodyBytes, &result)
	assert.NoError(t, err)
	assert.Equal(t, "Token is valid", result["message"], "Expected success message for valid token")
}

func TestAuthIntegration_ValidateTokenEndpoint_InvalidToken(t *testing.T) {
	requestBody := map[string]string{"token": "invalidtokenstring123.invalid.invalid"}
	jsonBody, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/validate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, "Expected status 401 Unauthorized for invalid token validation")
}

func TestAuthIntegration_ValidateTokenEndpoint_MalformedBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/validate", strings.NewReader("this is not json"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode, "Expected status 400 Bad Request for malformed body")
}
