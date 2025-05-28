package implementations

import (
	"testing"
	"time"
	// "errors" // Using standard errors package for some cases
)

// --- Mock Data Structures ---

// User represents a simplified user model for testing.
type User struct {
	ID       string
	Username string
	Email    string
	Password string // In a real app, this would be a hash
}

// Token represents a simplified authentication token.
type Token struct {
	Value     string
	UserID    string
	ExpiresAt time.Time
}

// MockAuthService is a mock implementation of AuthService.
type MockAuthService struct {
	Users       map[string]User // Stores registered users: username -> User
	Tokens      map[string]Token // Stores active tokens: tokenValue -> Token
	ShouldError bool           // Generic error flag for some tests
	ForceUserExists bool       // Flag to simulate user already exists error
	ForceTokenInvalid bool   // Flag to simulate token invalid error
}

// Custom error type for more specific error messages.
type AuthError struct {
	Message    string
	StatusCode int // e.g., 400 for bad request, 401 for unauthorized, 404 for not found
}

func (e *AuthError) Error() string {
	return e.Message
}

// --- Mock Service Methods ---

func NewMockAuthService() *MockAuthService {
	return &MockAuthService{
		Users:  make(map[string]User),
		Tokens: make(map[string]Token),
	}
}

func (m *MockAuthService) Register(username, email, password string) (*User, error) {
	if m.ShouldError {
		return nil, &AuthError{Message: "Service unavailable during registration", StatusCode: 500}
	}
	if m.ForceUserExists || m.Users[username].Username != "" {
		return nil, &AuthError{Message: "User already exists", StatusCode: 409} // 409 Conflict
	}
	if username == "" || email == "" || password == "" {
		return nil, &AuthError{Message: "Missing required fields for registration", StatusCode: 400}
	}

	newUser := User{
		ID:       "user_" + time.Now().Format("20060102150405"),
		Username: username,
		Email:    email,
		Password: password, // In real app, hash this
	}
	m.Users[username] = newUser
	return &newUser, nil
}

func (m *MockAuthService) Login(username, password string) (*User, *Token, error) {
	if m.ShouldError {
		return nil, nil, &AuthError{Message: "Service unavailable during login", StatusCode: 500}
	}

	user, exists := m.Users[username]
	if !exists {
		return nil, nil, &AuthError{Message: "User not found", StatusCode: 404}
	}
	// Simplified password check for mock
	if user.Password != password {
		return nil, nil, &AuthError{Message: "Incorrect password", StatusCode: 401}
	}

	// Generate a mock token
	tokenValue := "mock_token_" + user.ID + "_" + time.Now().Format("150405")
	mockToken := Token{
		Value:     tokenValue,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	m.Tokens[tokenValue] = mockToken

	return &user, &mockToken, nil
}

func (m *MockAuthService) GenerateToken(userID string) (*Token, error) {
	if m.ShouldError {
		return nil, &AuthError{Message: "Failed to generate token", StatusCode: 500}
	}
	// Check if user exists (simplified)
	var userExists bool
	for _, u := range m.Users {
		if u.ID == userID {
			userExists = true
			break
		}
	}
	if !userExists {
		return nil, &AuthError{Message: "User not found for token generation", StatusCode: 404}
	}

	tokenValue := "refreshed_mock_token_" + userID + "_" + time.Now().Format("150405")
	mockToken := Token{
		Value:     tokenValue,
		UserID:    userID,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	m.Tokens[tokenValue] = mockToken
	return &mockToken, nil
}

func (m *MockAuthService) ValidateToken(tokenValue string) (*User, error) {
	if m.ShouldError || m.ForceTokenInvalid {
		return nil, &AuthError{Message: "Token validation service error", StatusCode: 500}
	}

	token, exists := m.Tokens[tokenValue]
	if !exists {
		return nil, &AuthError{Message: "Token not found or invalid", StatusCode: 401}
	}
	if time.Now().After(token.ExpiresAt) {
		delete(m.Tokens, tokenValue) // Remove expired token
		return nil, &AuthError{Message: "Token expired", StatusCode: 401}
	}

	// Find user associated with token (in a real scenario, token might contain user claims)
	var user User
	var userFound bool
	for _, u := range m.Users {
		if u.ID == token.UserID {
			user = u
			userFound = true
			break
		}
	}
	if !userFound {
		return nil, &AuthError{Message: "User associated with token not found", StatusCode: 404}
	}
	return &user, nil
}

func (m *MockAuthService) RequestPasswordReset(email string) (string, error) {
	if m.ShouldError {
		return "", &AuthError{Message: "Password reset service error", StatusCode: 500}
	}

	var userFound bool
	var userID string
	for _, u := range m.Users {
		if u.Email == email {
			userFound = true
			userID = u.ID
			break
		}
	}
	if !userFound {
		return "", &AuthError{Message: "User with that email not found", StatusCode: 404}
	}
	
	// Simulate generating a password reset token/code
	resetToken := "reset_code_" + userID + "_" + time.Now().Format("150405")
	return resetToken, nil
}


// --- Positive Test Scenarios ---

func TestRegister_Success(t *testing.T) {
	service := NewMockAuthService()
	username := "testuser"
	email := "test@example.com"
	password := "password123"

	user, err := service.Register(username, email, password)

	if err != nil {
		t.Fatalf("Expected no error during registration, got %v", err)
	}
	if user == nil {
		t.Fatal("Expected user object, got nil")
	}
	if user.Username != username {
		t.Errorf("Expected username %s, got %s", username, user.Username)
	}
	if _, exists := service.Users[username]; !exists {
		t.Errorf("User was not added to the mock service's user map")
	}
}

func TestLogin_Success(t *testing.T) {
	service := NewMockAuthService()
	username := "testuser"
	password := "password123"
	// Pre-register user
	service.Register(username, "test@example.com", password)

	user, token, err := service.Login(username, password)

	if err != nil {
		t.Fatalf("Expected no error during login, got %v", err)
	}
	if user == nil {
		t.Fatal("Expected user object, got nil")
	}
	if token == nil {
		t.Fatal("Expected token object, got nil")
	}
	if user.Username != username {
		t.Errorf("Expected username %s, got %s", username, user.Username)
	}
	if _, exists := service.Tokens[token.Value]; !exists {
		t.Errorf("Token was not added to the mock service's token map")
	}
}

func TestGenerateToken_Success(t *testing.T) {
	service := NewMockAuthService()
	// Pre-register user
	registeredUser, _ := service.Register("testuser", "test@example.com", "password123")

	token, err := service.GenerateToken(registeredUser.ID)

	if err != nil {
		t.Fatalf("Expected no error generating token, got %v", err)
	}
	if token == nil {
		t.Fatal("Expected token, got nil")
	}
	if token.UserID != registeredUser.ID {
		t.Errorf("Token generated for incorrect UserID. Expected %s, got %s", registeredUser.ID, token.UserID)
	}
}

func TestValidateToken_Success(t *testing.T) {
	service := NewMockAuthService()
	// Pre-register user and login to get a token
	registeredUser, _ := service.Register("testuser", "test@example.com", "password123")
	_, authToken, _ := service.Login("testuser", "password123")

	user, err := service.ValidateToken(authToken.Value)
	if err != nil {
		t.Fatalf("Expected no error validating token, got %v", err)
	}
	if user == nil {
		t.Fatal("Expected user from token validation, got nil")
	}
	if user.ID != registeredUser.ID {
		t.Errorf("Validated token returned incorrect user. Expected ID %s, got %s", registeredUser.ID, user.ID)
	}
}

func TestRequestPasswordReset_Success(t *testing.T) {
	service := NewMockAuthService()
	email := "reset@example.com"
	// Pre-register user
	service.Register("resetuser", email, "password123")

	resetToken, err := service.RequestPasswordReset(email)
	if err != nil {
		t.Fatalf("Expected no error requesting password reset, got %v", err)
	}
	if resetToken == "" {
		t.Errorf("Expected a reset token, got empty string")
	}
}

// --- Negative Test Scenarios ---

func TestRegister_UserAlreadyExists(t *testing.T) {
	service := NewMockAuthService()
	username := "existinguser"
	email := "existing@example.com"
	password := "password123"
	// Pre-register user
	service.Register(username, email, password)

	// Attempt to register again
	service.ForceUserExists = true // More explicit way to test this path in mock
	_, err := service.Register(username, "another@example.com", "newpass")

	if err == nil {
		t.Fatal("Expected error when registering existing user, got nil")
	}
	authErr, ok := err.(*AuthError)
	if !ok {
		t.Fatalf("Expected AuthError, got %T", err)
	}
	if authErr.StatusCode != 409 { // 409 Conflict
		t.Errorf("Expected status code 409, got %d. Error: %s", authErr.StatusCode, authErr.Message)
	}
}

func TestLogin_IncorrectPassword(t *testing.T) {
	service := NewMockAuthService()
	username := "testuser"
	// Pre-register user
	service.Register(username, "test@example.com", "correctpassword")

	_, _, err := service.Login(username, "wrongpassword")

	if err == nil {
		t.Fatal("Expected error for incorrect password, got nil")
	}
	authErr, ok := err.(*AuthError)
	if !ok {
		t.Fatalf("Expected AuthError, got %T", err)
	}
	if authErr.StatusCode != 401 { // 401 Unauthorized
		t.Errorf("Expected status code 401, got %d. Error: %s", authErr.StatusCode, authErr.Message)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	service := NewMockAuthService()
	_, _, err := service.Login("nonexistentuser", "password123")

	if err == nil {
		t.Fatal("Expected error for non-existent user, got nil")
	}
	authErr, ok := err.(*AuthError)
	if !ok {
		t.Fatalf("Expected AuthError, got %T", err)
	}
	if authErr.StatusCode != 404 { // 404 Not Found
		t.Errorf("Expected status code 404, got %d. Error: %s", authErr.StatusCode, authErr.Message)
	}
}

func TestValidateToken_InvalidOrExpired(t *testing.T) {
	service := NewMockAuthService()
	// Test with a completely non-existent token
	_, err := service.ValidateToken("invalid_token_value")
	if err == nil {
		t.Fatal("Expected error for invalid token, got nil (non-existent)")
	}
	authErr, ok := err.(*AuthError)
	if !ok || authErr.StatusCode != 401 { // 401 Unauthorized
		t.Fatalf("Expected AuthError with status 401 for non-existent token, got %v", err)
	}

	// Test with an expired token
	service.Register("testuser", "test@example.com", "password123")
	_, loginToken, _ := service.Login("testuser", "password123")
	// Manually expire the token for testing
	expiredToken := service.Tokens[loginToken.Value]
	expiredToken.ExpiresAt = time.Now().Add(-2 * time.Hour) // Set expiry in the past
	service.Tokens[loginToken.Value] = expiredToken
	
	_, err = service.ValidateToken(loginToken.Value)
	if err == nil {
		t.Fatal("Expected error for expired token, got nil")
	}
	authErr, ok = err.(*AuthError)
	if !ok || authErr.StatusCode != 401 || authErr.Message != "Token expired" {
		t.Fatalf("Expected AuthError with status 401 and message 'Token expired', got %v", err)
	}
}

func TestRequestPasswordReset_UserNotFound(t *testing.T) {
	service := NewMockAuthService()
	_, err := service.RequestPasswordReset("nonexistent@example.com")

	if err == nil {
		t.Fatal("Expected error for password reset on non-existent user, got nil")
	}
	authErr, ok := err.(*AuthError)
	if !ok {
		t.Fatalf("Expected AuthError, got %T", err)
	}
	if authErr.StatusCode != 404 { // 404 Not Found
		t.Errorf("Expected status code 404, got %d. Error: %s", authErr.StatusCode, authErr.Message)
	}
}
