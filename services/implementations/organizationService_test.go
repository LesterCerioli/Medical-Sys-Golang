package implementations

import (
	"fmt"
	"strings"
	"testing"
	"time"
	// "errors" // Can be used if needed
)

// --- Mock Data Structures ---

// OrganizationMember represents a user within an organization.
// For simplicity, we might just use a UserID string or a simplified User struct.
type OrganizationMember struct {
	UserID string
	Role   string // e.g., "admin", "member", "billing_contact"
}

// Organization represents a simplified organization model for testing.
type Organization struct {
	ID            string
	Name          string
	TaxID         string // e.g., EIN, VAT ID
	Address       string
	ContactEmail  string
	ContactPhone  string
	Members       map[string]OrganizationMember // UserID -> Member details
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	CreatedByUserID string // User who created the org
}

// MockOrganizationService is a mock implementation of OrganizationService.
type MockOrganizationService struct {
	Organizations      map[string]Organization // Stores organizations: organizationID -> Organization
	Users              map[string]bool         // Simulates a list of existing users: UserID -> true
	ShouldError        bool                    // Generic error flag
	ForceNotFoundError bool                    // Flag for "not found" errors
	ForceConflictError bool                  // Flag for "conflict" (e.g., already exists) errors
	NextOrgID          int
}

// Custom error type for more specific error messages.
type OrganizationError struct {
	Message    string
	StatusCode int // e.g., 400, 403, 404, 409, 500
}

func (e *OrganizationError) Error() string {
	return e.Message
}

// --- Mock Service Methods ---

func NewMockOrganizationService() *MockOrganizationService {
	return &MockOrganizationService{
		Organizations: make(map[string]Organization),
		Users:         make(map[string]bool), // Initialize mock user store
		NextOrgID:     1,
	}
}

func (m *MockOrganizationService) generateOrgID() string {
	id := fmt.Sprintf("org_%d", m.NextOrgID)
	m.NextOrgID++
	return id
}

// Helper to add mock users for testing membership scenarios
func (m *MockOrganizationService) AddMockUser(userID string) {
	m.Users[userID] = true
}

func (m *MockOrganizationService) CreateOrganization(name, taxID, address, email, phone, createdByUserID string) (*Organization, error) {
	if m.ShouldError {
		return nil, &OrganizationError{Message: "Service unavailable during organization creation", StatusCode: 500}
	}
	if name == "" || taxID == "" {
		return nil, &OrganizationError{Message: "Organization name and Tax ID are required", StatusCode: 400}
	}
	if !m.Users[createdByUserID] && createdByUserID != "" { // Allow empty createdByUserID for some tests, or enforce it
		// For this test, let's assume createdByUserID must be a valid, existing user.
		// return nil, &OrganizationError{Message: fmt.Sprintf("User %s attempting to create organization not found", createdByUserID), StatusCode: 404}
	}
	// Simulate checking for duplicate Tax ID or Name if needed
	for _, org := range m.Organizations {
		if org.TaxID == taxID && org.IsActive { // Only conflict with active orgs
			return nil, &OrganizationError{Message: fmt.Sprintf("Organization with Tax ID %s already exists", taxID), StatusCode: 409}
		}
	}
	if m.ForceConflictError { // Generic conflict for testing
		return nil, &OrganizationError{Message: "Organization already exists (forced conflict)", StatusCode: 409}
	}


	newOrg := Organization{
		ID:            m.generateOrgID(),
		Name:          name,
		TaxID:         taxID,
		Address:       address,
		ContactEmail:  email,
		ContactPhone:  phone,
		Members:       make(map[string]OrganizationMember),
		IsActive:      true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		CreatedByUserID: createdByUserID,
	}
	// Automatically add creator as an admin member
	if createdByUserID != "" && m.Users[createdByUserID] {
		newOrg.Members[createdByUserID] = OrganizationMember{UserID: createdByUserID, Role: "admin"}
	}

	m.Organizations[newOrg.ID] = newOrg
	return &newOrg, nil
}

func (m *MockOrganizationService) GetOrganization(orgID string) (*Organization, error) {
	if m.ShouldError {
		return nil, &OrganizationError{Message: "Service unavailable retrieving organization", StatusCode: 500}
	}
	if m.ForceNotFoundError {
		return nil, &OrganizationError{Message: fmt.Sprintf("Organization %s not found (forced)", orgID), StatusCode: 404}
	}

	org, exists := m.Organizations[orgID]
	if !exists || !org.IsActive {
		return nil, &OrganizationError{Message: fmt.Sprintf("Organization %s not found or is inactive", orgID), StatusCode: 404}
	}
	return &org, nil
}

func (m *MockOrganizationService) UpdateOrganizationInfo(orgID string, updates map[string]string) (*Organization, error) {
	if m.ShouldError {
		return nil, &OrganizationError{Message: "Service unavailable during organization update", StatusCode: 500}
	}

	org, exists := m.Organizations[orgID]
	if !exists || !org.IsActive {
		return nil, &OrganizationError{Message: fmt.Sprintf("Organization %s not found for update", orgID), StatusCode: 404}
	}

	// Simulate applying updates
	for key, value := range updates {
		switch key {
		case "name":
			if value == "" { return nil, &OrganizationError{Message: "Organization name cannot be empty", StatusCode: 400}}
			org.Name = value
		case "address":
			org.Address = value
		case "contactEmail":
			// Basic email validation example (can be more complex)
			if value != "" && !strings.Contains(value, "@") {
				return nil, &OrganizationError{Message: "Invalid contact email format", StatusCode: 400}
			}
			org.ContactEmail = value
		case "contactPhone":
			org.ContactPhone = value
		// TaxID usually not updatable or requires special process
		}
	}
	org.UpdatedAt = time.Now()
	m.Organizations[orgID] = org
	return &org, nil
}

func (m *MockOrganizationService) DeactivateOrganization(orgID string) error {
	if m.ShouldError {
		return &OrganizationError{Message: "Service unavailable during deactivation", StatusCode: 500}
	}

	org, exists := m.Organizations[orgID]
	if !exists {
		return &OrganizationError{Message: fmt.Sprintf("Organization %s not found for deactivation", orgID), StatusCode: 404}
	}
	if !org.IsActive {
		return &OrganizationError{Message: fmt.Sprintf("Organization %s is already inactive", orgID), StatusCode: 400}
	}

	org.IsActive = false
	org.UpdatedAt = time.Now()
	m.Organizations[orgID] = org
	return nil
}

func (m *MockOrganizationService) AddUserToOrganization(orgID, userID, role string) (*Organization, error) {
	if m.ShouldError {
		return nil, &OrganizationError{Message: "Service unavailable adding user", StatusCode: 500}
	}

	org, exists := m.Organizations[orgID]
	if !exists || !org.IsActive {
		return nil, &OrganizationError{Message: fmt.Sprintf("Organization %s not found or inactive", orgID), StatusCode: 404}
	}
	if !m.Users[userID] { // Check if user exists in the system
		return nil, &OrganizationError{Message: fmt.Sprintf("User %s not found in system", userID), StatusCode: 404}
	}
	if _, alreadyMember := org.Members[userID]; alreadyMember {
		return nil, &OrganizationError{Message: fmt.Sprintf("User %s is already a member of organization %s", userID, orgID), StatusCode: 409} // Conflict
	}
	if role == "" {
		return nil, &OrganizationError{Message: "User role cannot be empty", StatusCode: 400}
	}


	org.Members[userID] = OrganizationMember{UserID: userID, Role: role}
	org.UpdatedAt = time.Now()
	m.Organizations[orgID] = org
	return &org, nil
}

func (m *MockOrganizationService) RemoveUserFromOrganization(orgID, userID string) (*Organization, error) {
	if m.ShouldError {
		return nil, &OrganizationError{Message: "Service unavailable removing user", StatusCode: 500}
	}

	org, exists := m.Organizations[orgID]
	if !exists || !org.IsActive { // Typically can't modify inactive org members either
		return nil, &OrganizationError{Message: fmt.Sprintf("Organization %s not found or inactive", orgID), StatusCode: 404}
	}
	if _, isMember := org.Members[userID]; !isMember {
		return nil, &OrganizationError{Message: fmt.Sprintf("User %s is not a member of organization %s", userID, orgID), StatusCode: 404} // Or 400
	}
	// Prevent removing the last admin or owner (simplified logic)
	if org.Members[userID].Role == "admin" && len(org.Members) == 1 {
		return nil, &OrganizationError{Message: "Cannot remove the last admin member from the organization", StatusCode: 400}
	}


	delete(org.Members, userID)
	org.UpdatedAt = time.Now()
	m.Organizations[orgID] = org
	return &org, nil
}


// --- Positive Test Scenarios ---

func TestCreateOrganization_Success(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreator1"
	service.AddMockUser(creatorID) // Ensure creator exists

	name := "Test Corp"
	taxID := "TX123456789"
	org, err := service.CreateOrganization(name, taxID, "123 Main St", "contact@testcorp.com", "555-1234", creatorID)

	if err != nil {
		t.Fatalf("Expected no error during organization creation, got %v", err)
	}
	if org == nil {
		t.Fatal("Expected organization object, got nil")
	}
	if org.Name != name || org.TaxID != taxID {
		t.Errorf("Organization details mismatch. Got Name: %s, TaxID: %s", org.Name, org.TaxID)
	}
	if !org.IsActive {
		t.Error("Expected new organization to be active")
	}
	if _, exists := service.Organizations[org.ID]; !exists {
		t.Error("Organization was not added to the mock service's map")
	}
	if _, isMember := org.Members[creatorID]; !isMember || org.Members[creatorID].Role != "admin" {
		t.Errorf("Creator %s was not added as an admin member. Members: %+v", creatorID, org.Members)
	}
}

func TestGetOrganization_Success(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreator2"
	service.AddMockUser(creatorID)
	createdOrg, _ := service.CreateOrganization("GetMe Inc.", "TXGETME", "456 Info Ave", "info@getme.com", "555-5678", creatorID)

	retrievedOrg, err := service.GetOrganization(createdOrg.ID)
	if err != nil {
		t.Fatalf("Expected no error retrieving organization, got %v", err)
	}
	if retrievedOrg == nil {
		t.Fatal("Expected retrieved organization object, got nil")
	}
	if retrievedOrg.ID != createdOrg.ID {
		t.Errorf("Retrieved org ID %s does not match created ID %s", retrievedOrg.ID, createdOrg.ID)
	}
}

func TestUpdateOrganizationInfo_Success(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreator3"
	service.AddMockUser(creatorID)
	org, _ := service.CreateOrganization("Updatable LLC", "TXUPDATE", "789 Old Rd", "old@updatable.com", "555-0000", creatorID)

	updates := map[string]string{
		"name":         "Updatable Inc.",
		"address":      "101 New Way",
		"contactEmail": "new@updatable.com",
	}
	updatedOrg, err := service.UpdateOrganizationInfo(org.ID, updates)

	if err != nil {
		t.Fatalf("Expected no error updating organization info, got %v", err)
	}
	if updatedOrg == nil {
		t.Fatal("Expected updated organization object, got nil")
	}
	if updatedOrg.Name != updates["name"] || updatedOrg.Address != updates["address"] || updatedOrg.ContactEmail != updates["contactEmail"] {
		t.Errorf("Organization info not updated correctly. Got Name: %s, Address: %s, Email: %s", updatedOrg.Name, updatedOrg.Address, updatedOrg.ContactEmail)
	}
}

func TestDeactivateOrganization_Success(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreator4"
	service.AddMockUser(creatorID)
	org, _ := service.CreateOrganization("ToDeactivate Ltd.", "TXDEACT", "321 Exit St", "bye@todeactivate.com", "555-9999", creatorID)

	err := service.DeactivateOrganization(org.ID)
	if err != nil {
		t.Fatalf("Expected no error during deactivation, got %v", err)
	}

	inactiveOrg, existsInMap := service.Organizations[org.ID]
	if !existsInMap {
		t.Fatal("Organization record disappeared from map after deactivation attempt")
	}
	if inactiveOrg.IsActive {
		t.Error("Expected organization to be inactive after deactivation")
	}

	// GetOrganization should now fail for this org
	_, getErr := service.GetOrganization(org.ID)
	if getErr == nil {
		t.Error("Expected error when trying to GetOrganization for a deactivated org")
	}
}

func TestAddAndRemoveUserFromOrganization_Success(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreator5"
	memberUserID := "userMember1"
	service.AddMockUser(creatorID)
	service.AddMockUser(memberUserID) // Ensure member user exists in system

	org, _ := service.CreateOrganization("Team Players Co.", "TXTEAM", "1 Teamwork Plaza", "hr@teamplayers.com", "555- teamwork", creatorID)

	// Add user
	updatedOrg, err := service.AddUserToOrganization(org.ID, memberUserID, "member")
	if err != nil {
		t.Fatalf("Error adding user to organization: %v", err)
	}
	if _, isMember := updatedOrg.Members[memberUserID]; !isMember {
		t.Fatalf("User %s was not added to organization members. Members: %+v", memberUserID, updatedOrg.Members)
	}
	if updatedOrg.Members[memberUserID].Role != "member" {
		t.Errorf("Expected user role 'member', got '%s'", updatedOrg.Members[memberUserID].Role)
	}

	// Remove user
	finalOrg, err := service.RemoveUserFromOrganization(org.ID, memberUserID)
	if err != nil {
		t.Fatalf("Error removing user from organization: %v", err)
	}
	if _, isStillMember := finalOrg.Members[memberUserID]; isStillMember {
		t.Errorf("User %s was not removed from organization members. Members: %+v", memberUserID, finalOrg.Members)
	}
}


// --- Negative Test Scenarios ---

func TestCreateOrganization_MissingRequiredFields(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreatorNeg1"
	service.AddMockUser(creatorID)

	// Missing Name
	_, err := service.CreateOrganization("", "TXREQFAIL1", "Addr", "email@example.com", "phone", creatorID)
	if err == nil {
		t.Fatal("Expected error for missing organization name, got nil")
	}
	orgErr, ok := err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 400 {
		t.Fatalf("Expected OrganizationError with status 400 for missing name, got %v", err)
	}

	// Missing TaxID
	_, err = service.CreateOrganization("NoTax Corp", "", "Addr", "email@example.com", "phone", creatorID)
	if err == nil {
		t.Fatal("Expected error for missing Tax ID, got nil")
	}
	orgErr, ok = err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 400 {
		t.Fatalf("Expected OrganizationError with status 400 for missing Tax ID, got %v", err)
	}
}

func TestGetOrganization_NotFound(t *testing.T) {
	service := NewMockOrganizationService()
	// service.ForceNotFoundError = true; // Can use this, or just try a non-existent ID

	_, err := service.GetOrganization("org_nonexistent123")
	if err == nil {
		t.Fatal("Expected error when getting non-existent organization, got nil")
	}
	orgErr, ok := err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 404 {
		t.Fatalf("Expected OrganizationError with status 404, got %v", err)
	}
}

func TestUpdateOrganizationInfo_InvalidData(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreatorNeg2"
	service.AddMockUser(creatorID)
	org, _ := service.CreateOrganization("ValidOrg ForInvalidUpdate", "TXVALIDUPDATE", "Addr", "valid@example.com", "phone", creatorID)

	// Invalid: empty name
	updatesEmptyName := map[string]string{"name": ""}
	_, err := service.UpdateOrganizationInfo(org.ID, updatesEmptyName)
	if err == nil {
		t.Fatal("Expected error when updating with empty name, got nil")
	}
	orgErr, ok := err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 400 {
		t.Fatalf("Expected OrganizationError with status 400 for empty name, got %v", err)
	}

	// Invalid: bad email format
	updatesBadEmail := map[string]string{"contactEmail": "notanemail"}
	_, err = service.UpdateOrganizationInfo(org.ID, updatesBadEmail)
	if err == nil {
		t.Fatal("Expected error when updating with invalid email format, got nil")
	}
	orgErr, ok = err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 400 {
		t.Fatalf("Expected OrganizationError with status 400 for invalid email, got %v", err)
	}
}

func TestAddUserToOrganization_UserOrOrgNotFound(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreatorNeg3"
	existingUserID := "userExisting1"
	service.AddMockUser(creatorID)
	service.AddMockUser(existingUserID)
	org, _ := service.CreateOrganization("Existing Org", "TXEXISTING", "Addr", "exist@org.com", "phone", creatorID)

	// User not found in system
	_, err := service.AddUserToOrganization(org.ID, "user_nonexistent_in_system", "member")
	if err == nil {
		t.Fatal("Expected error adding non-existent user (system-wise) to org, got nil")
	}
	orgErr, ok := err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 404 {
		t.Fatalf("Expected OrganizationError status 404 for non-existent user, got %v", err)
	}

	// Organization not found
	_, err = service.AddUserToOrganization("org_nonexistent_for_add", existingUserID, "member")
	if err == nil {
		t.Fatal("Expected error adding user to non-existent org, got nil")
	}
	orgErr, ok = err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 404 {
		t.Fatalf("Expected OrganizationError status 404 for non-existent org, got %v", err)
	}
}

func TestRemoveUserFromOrganization_UserNotMemberOrLastAdmin(t *testing.T) {
	service := NewMockOrganizationService()
	creatorID := "userCreatorNeg4" // This user will be the first admin
	otherUserID := "userOther1"
	service.AddMockUser(creatorID)
	service.AddMockUser(otherUserID)

	org, _ := service.CreateOrganization("Membership Test Org", "TXMEMBERTEST", "Addr", "member@org.com", "phone", creatorID)
	// Creator is implicitly admin. Add another user to test non-member removal.
	// service.AddUserToOrganization(org.ID, otherUserID, "viewer") // Don't add, to test "not a member"

	// Try removing a user who is not a member
	_, err := service.RemoveUserFromOrganization(org.ID, otherUserID) // otherUserID was never added
	if err == nil {
		t.Fatal("Expected error removing non-member user, got nil")
	}
	orgErr, ok := err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 404 { // Or 400 depending on desired behavior
		t.Fatalf("Expected OrganizationError status 404/400 for non-member removal, got %v", err)
	}

	// Try removing the last admin (creatorID in this case, as they are the only member and admin)
	_, err = service.RemoveUserFromOrganization(org.ID, creatorID)
	if err == nil {
		t.Fatal("Expected error removing last admin member, got nil")
	}
	orgErr, ok = err.(*OrganizationError)
	if !ok || orgErr.StatusCode != 400 {
		t.Fatalf("Expected OrganizationError status 400 for removing last admin, got %v", err)
	}
}
