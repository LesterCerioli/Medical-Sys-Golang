package implementations

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"golang.org/x/crypto/bcrypt" // For password hashing simulation
)

// --- Mock Data Structures ---

// UserAddress represents a user's address (simplified).
type UserAddress struct {
	Street  string
	City    string
	ZipCode string
}

// UserServiceTestUser represents a simplified user model for testing.
type UserServiceTestUser struct {
	ID                string
	FirstName         string
	LastName          string
	Email             string
	PasswordHash      string // Store hashed password
	DateOfBirth       time.Time
	Address           UserAddress
	PhoneNumber       string
	IsActive          bool
	IsEmailVerified   bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
	PreferredLanguage string
	ProfilePictureURL string
}

// UserProfileUpdateParams represents parameters for updating a user's profile.
type UserProfileUpdateParams struct {
	FirstName         *string
	LastName          *string
	DateOfBirth       *time.Time
	Address           *UserAddress
	PhoneNumber       *string
	PreferredLanguage *string
	ProfilePictureURL *string
}

// PasswordChangeParams represents parameters for changing a user's password.
type PasswordChangeParams struct {
	CurrentPassword string
	NewPassword     string
}

// MockUserService is a mock implementation of UserService.
type MockUserService struct {
	UsersByEmail       map[string]*UserServiceTestUser  // email -> UserServiceTestUser
	UsersByID          map[string]*UserServiceTestUser  // id -> UserServiceTestUser
	ShouldError        bool              // Generic error flag
	ForceNotFoundError bool              // Flag for "not found" errors
	ForceConflictError bool            // Flag for "conflict" (e.g., email exists)
	ForceAuthError     bool            // Flag for password/auth errors
	NextUserID         int
}

// UserServiceError is a custom error type for the service layer.
type UserServiceError struct {
	Message       string
	OriginalError error
	StatusCode    int // HTTP-like status code (e.g., 400, 401, 404, 409, 500)
}

func (e *UserServiceError) Error() string {
	if e.OriginalError != nil { return fmt.Sprintf("%s: %v", e.Message, e.OriginalError) }
	return e.Message
}
func (e *UserServiceError) Unwrap() error { return e.OriginalError }

// --- Mock Service Methods ---

func NewMockUserService() *MockUserService {
	return &MockUserService{
		UsersByEmail: make(map[string]*UserServiceTestUser),
		UsersByID:    make(map[string]*UserServiceTestUser),
		NextUserID:   1,
	}
}

func (m *MockUserService) generateUserID() string { id := fmt.Sprintf("user_%d", m.NextUserID); m.NextUserID++; return id }

// Helper to hash password for mock
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// Helper to check password for mock
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (m *MockUserService) CreateUser(firstName, lastName, email, password string, dob time.Time) (*UserServiceTestUser, error) {
	if m.ShouldError { return nil, &UserServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.ForceConflictError { return nil, &UserServiceError{Message: "User with this email already exists (forced)", StatusCode: 409}}

	if firstName == "" || lastName == "" || email == "" || password == "" {
		return nil, &UserServiceError{Message: "Missing required fields (name, email, password)", StatusCode: 400}
	}
	if !strings.Contains(email, "@") { // Basic email validation
		return nil, &UserServiceError{Message: "Invalid email format", StatusCode: 400}
	}
	if len(password) < 8 { // Basic password strength
		return nil, &UserServiceError{Message: "Password must be at least 8 characters long", StatusCode: 400}
	}

	if _, exists := m.UsersByEmail[email]; exists {
		return nil, &UserServiceError{Message: fmt.Sprintf("User with email %s already exists", email), StatusCode: 409}
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, &UserServiceError{Message: "Failed to hash password", OriginalError: err, StatusCode: 500}
	}

	userID := m.generateUserID()
	newUser := &UserServiceTestUser{
		ID:              userID,
		FirstName:       firstName,
		LastName:        lastName,
		Email:           email,
		PasswordHash:    hashedPassword,
		DateOfBirth:     dob,
		IsActive:        true, // Default to active
		IsEmailVerified: false, // Default to not verified
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	m.UsersByEmail[email] = newUser
	m.UsersByID[userID] = newUser
	return newUser, nil
}

func (m *MockUserService) GetUserByID(userID string) (*UserServiceTestUser, error) {
	if m.ShouldError { return nil, &UserServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.ForceNotFoundError { return nil, &UserServiceError{Message: fmt.Sprintf("User with ID %s not found (forced)", userID), StatusCode: 404}}

	user, exists := m.UsersByID[userID]
	if !exists || !user.IsActive { // Treat inactive users as not found for general retrieval
		return nil, &UserServiceError{Message: fmt.Sprintf("User with ID %s not found or inactive", userID), StatusCode: 404}
	}
	return user, nil
}

func (m *MockUserService) GetUserByEmail(email string) (*UserServiceTestUser, error) {
	if m.ShouldError { return nil, &UserServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.ForceNotFoundError { return nil, &UserServiceError{Message: fmt.Sprintf("User with email %s not found (forced)", email), StatusCode: 404}}

	user, exists := m.UsersByEmail[email]
	if !exists || !user.IsActive {
		return nil, &UserServiceError{Message: fmt.Sprintf("User with email %s not found or inactive", email), StatusCode: 404}
	}
	return user, nil
}

func (m *MockUserService) UpdateUserProfile(userID string, params UserProfileUpdateParams) (*UserServiceTestUser, error) {
	if m.ShouldError { return nil, &UserServiceError{Message: "Generic service error", StatusCode: 500} }

	user, exists := m.UsersByID[userID]
	if !exists || !user.IsActive {
		return nil, &UserServiceError{Message: fmt.Sprintf("User %s not found for update", userID), StatusCode: 404}
	}

	if params.FirstName != nil { if *params.FirstName == "" {return nil, &UserServiceError{Message: "First name cannot be empty", StatusCode: 400}}; user.FirstName = *params.FirstName }
	if params.LastName != nil { if *params.LastName == "" {return nil, &UserServiceError{Message: "Last name cannot be empty", StatusCode: 400}}; user.LastName = *params.LastName }
	if params.DateOfBirth != nil { user.DateOfBirth = *params.DateOfBirth }
	if params.Address != nil { user.Address = *params.Address }
	if params.PhoneNumber != nil { user.PhoneNumber = *params.PhoneNumber }
	if params.PreferredLanguage != nil { user.PreferredLanguage = *params.PreferredLanguage }
	if params.ProfilePictureURL != nil { user.ProfilePictureURL = *params.ProfilePictureURL }

	user.UpdatedAt = time.Now()
	m.UsersByID[userID] = user
	m.UsersByEmail[user.Email] = user // Ensure email map is also updated if email could change (not in this params struct)
	return user, nil
}

func (m *MockUserService) ChangePassword(userID string, params PasswordChangeParams) error {
	if m.ShouldError { return &UserServiceError{Message: "Generic service error", StatusCode: 500} }
	if m.ForceAuthError { return &UserServiceError{Message: "Incorrect current password (forced)", StatusCode: 401}}


	user, exists := m.UsersByID[userID]
	if !exists || !user.IsActive {
		return &UserServiceError{Message: fmt.Sprintf("User %s not found for password change", userID), StatusCode: 404}
	}

	if !checkPasswordHash(params.CurrentPassword, user.PasswordHash) {
		return &UserServiceError{Message: "Incorrect current password", StatusCode: 401} // Unauthorized
	}
	if len(params.NewPassword) < 8 {
		return &UserServiceError{Message: "New password must be at least 8 characters long", StatusCode: 400}
	}
	if params.NewPassword == params.CurrentPassword {
		return &UserServiceError{Message: "New password cannot be the same as the current password", StatusCode: 400}
	}


	newHashedPassword, err := hashPassword(params.NewPassword)
	if err != nil {
		return &UserServiceError{Message: "Failed to hash new password", OriginalError: err, StatusCode: 500}
	}
	user.PasswordHash = newHashedPassword
	user.UpdatedAt = time.Now()
	m.UsersByID[userID] = user
	m.UsersByEmail[user.Email] = user
	return nil
}


// --- Positive Test Scenarios ---

func TestCreateUser_Success(t *testing.T) {
	service := NewMockUserService()
	dob, _ := time.Parse("2006-01-02", "1995-08-10")
	email := "test.success@example.com"
	user, err := service.CreateUser("Test", "User", email, "ValidPassword123", dob)

	if err != nil { t.Fatalf("Expected no error creating user, got %v", err) }
	if user == nil { t.Fatal("Expected user object, got nil") }
	if user.Email != email { t.Errorf("Expected email %s, got %s", email, user.Email) }
	if !user.IsActive { t.Error("Expected new user to be active") }
	if _, existsID := service.UsersByID[user.ID]; !existsID { t.Error("User not found in ID map") }
	if _, existsEmail := service.UsersByEmail[email]; !existsEmail { t.Error("User not found in email map") }
}

func TestGetUserByID_Success(t *testing.T) {
	service := NewMockUserService()
	createdUser, _ := service.CreateUser("GetID", "Test", "get.id@example.com", "Pass123456", time.Now())

	retrievedUser, err := service.GetUserByID(createdUser.ID)
	if err != nil { t.Fatalf("Expected no error getting user by ID, got %v", err) }
	if retrievedUser == nil { t.Fatal("Expected user object, got nil") }
	if retrievedUser.ID != createdUser.ID { t.Errorf("Expected ID %s, got %s", createdUser.ID, retrievedUser.ID) }
}

func TestGetUserByEmail_Success(t *testing.T) {
	service := NewMockUserService()
	email := "get.email@example.com"
	createdUser, _ := service.CreateUser("GetEmail", "Test", email, "Pass123456", time.Now())

	retrievedUser, err := service.GetUserByEmail(email)
	if err != nil { t.Fatalf("Expected no error getting user by email, got %v", err) }
	if retrievedUser == nil { t.Fatal("Expected user object, got nil") }
	if retrievedUser.Email != createdUser.Email { t.Errorf("Expected email %s, got %s", createdUser.Email, retrievedUser.Email) }
}

func TestUpdateUserProfile_Success(t *testing.T) {
	service := NewMockUserService()
	createdUser, _ := service.CreateUser("Update", "Profile", "update.profile@example.com", "Pass123456", time.Now())

	newFirstName := "UpdatedFirstName"
	newLastName := "UpdatedLastName"
	newAddress := UserAddress{Street: "123 New St", City: "New City", ZipCode: "54321"}
	params := UserProfileUpdateParams{
		FirstName: &newFirstName,
		LastName:  &newLastName,
		Address:   &newAddress,
	}

	updatedUser, err := service.UpdateUserProfile(createdUser.ID, params)
	if err != nil { t.Fatalf("Expected no error updating profile, got %v", err) }
	if updatedUser == nil { t.Fatal("Expected updated user object, got nil") }
	if updatedUser.FirstName != newFirstName { t.Errorf("Expected first name '%s', got '%s'", newFirstName, updatedUser.FirstName) }
	if updatedUser.Address.City != newAddress.City { t.Errorf("Expected city '%s', got '%s'", newAddress.City, updatedUser.Address.City) }
}

func TestChangePassword_Success(t *testing.T) {
	service := NewMockUserService()
	currentPassword := "CurrentStrongPass1"
	newPassword := "NewStrongerPass2"
	createdUser, _ := service.CreateUser("Change", "Pass", "change.pass@example.com", currentPassword, time.Now())

	params := PasswordChangeParams{CurrentPassword: currentPassword, NewPassword: newPassword}
	err := service.ChangePassword(createdUser.ID, params)

	if err != nil { t.Fatalf("Expected no error changing password, got %v", err) }
	// Verify new password (cannot directly check, but can try logging in with old and new if login existed)
	// For this mock, we can check if the hash changed.
	userAfterChange := service.UsersByID[createdUser.ID]
	if checkPasswordHash(currentPassword, userAfterChange.PasswordHash) {
		t.Error("Password hash did not change, or current password still works.")
	}
	if !checkPasswordHash(newPassword, userAfterChange.PasswordHash) {
		t.Error("New password does not match the updated hash.")
	}
}


// --- Negative Test Scenarios ---

func TestCreateUser_EmailAlreadyExists(t *testing.T) {
	service := NewMockUserService()
	email := "duplicate.email@example.com"
	service.CreateUser("First", "User", email, "Password123", time.Now()) // Create user first

	// service.ForceConflictError = true; // Can use this for a direct test
	_, err := service.CreateUser("Second", "User", email, "AnotherPass456", time.Now()) // Attempt duplicate
	if err == nil { t.Fatal("Expected error for duplicate email, got nil") }
	
	userErr, ok := err.(*UserServiceError)
	if !ok || userErr.StatusCode != 409 { // 409 Conflict
		t.Fatalf("Expected UserServiceError with status 409 (Conflict), got %v", err)
	}
}

func TestGetUser_NonExistentIDOrEmail(t *testing.T) {
	service := NewMockUserService()
	// service.ForceNotFoundError = true; // Can use this for a direct test

	// Non-existent ID
	_, errID := service.GetUserByID("user_ghost_id")
	if errID == nil { t.Fatal("Expected error for non-existent ID, got nil") }
	userErrID, okID := errID.(*UserServiceError)
	if !okID || userErrID.StatusCode != 404 {
		t.Fatalf("Expected UserServiceError status 404 for non-existent ID, got %v", errID)
	}

	// Non-existent Email
	_, errEmail := service.GetUserByEmail("ghost.email@example.com")
	if errEmail == nil { t.Fatal("Expected error for non-existent email, got nil") }
	userErrEmail, okEmail := errEmail.(*UserServiceError)
	if !okEmail || userErrEmail.StatusCode != 404 {
		t.Fatalf("Expected UserServiceError status 404 for non-existent email, got %v", errEmail)
	}
}

func TestUpdateUserProfile_NonExistentUser(t *testing.T) {
	service := NewMockUserService()
	nonExistentUserID := "user_ghost_for_update"
	newName := "GhostUpdate"
	params := UserProfileUpdateParams{FirstName: &newName}

	_, err := service.UpdateUserProfile(nonExistentUserID, params)
	if err == nil { t.Fatal("Expected error updating profile for non-existent user, got nil") }
	
	userErr, ok := err.(*UserServiceError)
	if !ok || userErr.StatusCode != 404 {
		t.Fatalf("Expected UserServiceError status 404, got %v", err)
	}
}

func TestChangePassword_IncorrectCurrentPassword(t *testing.T) {
	service := NewMockUserService()
	correctCurrentPassword := "MyRealPassword1"
	user, _ := service.CreateUser("Auth", "Fail", "auth.fail@example.com", correctCurrentPassword, time.Now())

	// service.ForceAuthError = true; // Can use this for a direct test
	params := PasswordChangeParams{CurrentPassword: "WrongOldPassword", NewPassword: "NewPassUnused"}
	err := service.ChangePassword(user.ID, params)
	if err == nil { t.Fatal("Expected error for incorrect current password, got nil") }

	userErr, ok := err.(*UserServiceError)
	if !ok || userErr.StatusCode != 401 { // 401 Unauthorized
		t.Fatalf("Expected UserServiceError status 401 (Unauthorized), got %v", err)
	}
}

func TestCreateUser_InvalidData(t *testing.T) {
	service := NewMockUserService()
	dob := time.Now()

	// Badly formatted email
	_, err := service.CreateUser("Invalid", "Data", "notanemail", "GoodPass123", dob)
	if err == nil { t.Fatal("Expected error for bad email format, got nil") }
	userErr, ok := err.(*UserServiceError)
	if !ok || userErr.StatusCode != 400 || !strings.Contains(userErr.Message, "Invalid email format") {
		t.Fatalf("Expected 400 error for invalid email, got %v", err)
	}

	// Weak password (too short)
	_, err = service.CreateUser("Invalid", "Data", "valid.email@example.com", "short", dob)
	if err == nil { t.Fatal("Expected error for weak password, got nil") }
	userErr, ok = err.(*UserServiceError)
	if !ok || userErr.StatusCode != 400 || !strings.Contains(userErr.Message, "Password must be at least 8 characters") {
		t.Fatalf("Expected 400 error for weak password, got %v", err)
	}
	
	// Missing required field (e.g. first name)
	_, err = service.CreateUser("", "LastName", "another.valid@example.com", "GoodPass123", dob)
	if err == nil { t.Fatal("Expected error for missing first name, got nil") }
	userErr, ok = err.(*UserServiceError)
	if !ok || userErr.StatusCode != 400 || !strings.Contains(userErr.Message, "Missing required fields") {
		t.Fatalf("Expected 400 error for missing first name, got %v", err)
	}
}
