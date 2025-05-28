package implementations

import (
	"fmt"
	"strings"
	"testing"
	"time"
	// "errors" // Can be used if needed
)

// --- Mock Data Structures ---

type Address struct {
	Street   string
	City     string
	State    string
	ZipCode  string
	Country  string
}

type ContactInfo struct {
	PhoneNumber string
	Email       string
}

type InsuranceInfo struct {
	ProviderName string
	PolicyNumber string
	GroupID      string
}

// Patient represents a simplified patient model for testing.
type Patient struct {
	ID            string
	FirstName     string
	LastName      string
	DateOfBirth   time.Time
	Gender        string // "Male", "Female", "Other", "PreferNotToSay"
	Address       Address
	Contact       ContactInfo
	Insurance     InsuranceInfo
	MedicalHistoryIDs []string // List of IDs linking to medical records or history entries
	IsActive      bool
	RegisteredAt  time.Time
	UpdatedAt     time.Time
}

// MockPatientService is a mock implementation of PatientService.
type MockPatientService struct {
	Patients           map[string]Patient // Stores patients: patientID -> Patient
	ShouldError        bool               // Generic error flag
	ForceNotFoundError bool               // Flag for "not found" errors
	ForceDuplicateError bool            // Flag for "duplicate" (e.g., already exists) errors
	NextPatientID      int
}

// Custom error type for more specific error messages.
type PatientError struct {
	Message    string
	StatusCode int // e.g., 400, 404, 409, 500
}

func (e *PatientError) Error() string {
	return e.Message
}

// --- Mock Service Methods ---

func NewMockPatientService() *MockPatientService {
	return &MockPatientService{
		Patients:      make(map[string]Patient),
		NextPatientID: 1,
	}
}

func (m *MockPatientService) generatePatientID() string {
	id := fmt.Sprintf("pat_%d", m.NextPatientID)
	m.NextPatientID++
	return id
}

func (m *MockPatientService) RegisterPatient(firstName, lastName string, dob time.Time, gender string, address Address, contact ContactInfo, insurance InsuranceInfo) (*Patient, error) {
	if m.ShouldError {
		return nil, &PatientError{Message: "Service unavailable during patient registration", StatusCode: 500}
	}
	if firstName == "" || lastName == "" || dob.IsZero() {
		return nil, &PatientError{Message: "Missing required fields (firstName, lastName, dateOfBirth)", StatusCode: 400}
	}
	// Validate contact info (basic example)
	if contact.PhoneNumber != "" && len(contact.PhoneNumber) < 10 { // Simplified
		return nil, &PatientError{Message: "Invalid phone number format", StatusCode: 400}
	}
	if contact.Email != "" && !strings.Contains(contact.Email, "@") {
		return nil, &PatientError{Message: "Invalid email format", StatusCode: 400}
	}

	// Simulate duplicate check (e.g., based on name and DOB)
	if m.ForceDuplicateError {
		return nil, &PatientError{Message: "Patient with similar details already exists (forced error)", StatusCode: 409}
	}
	for _, p := range m.Patients {
		if p.FirstName == firstName && p.LastName == lastName && p.DateOfBirth.Equal(dob) && p.IsActive {
			return nil, &PatientError{Message: "Patient with same name and date of birth already exists", StatusCode: 409}
		}
	}

	newPatient := Patient{
		ID:           m.generatePatientID(),
		FirstName:    firstName,
		LastName:     lastName,
		DateOfBirth:  dob,
		Gender:       gender,
		Address:      address,
		Contact:      contact,
		Insurance:    insurance,
		IsActive:     true,
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.Patients[newPatient.ID] = newPatient
	return &newPatient, nil
}

func (m *MockPatientService) GetPatientDetails(patientID string) (*Patient, error) {
	if m.ShouldError {
		return nil, &PatientError{Message: "Service unavailable retrieving patient details", StatusCode: 500}
	}
	if m.ForceNotFoundError {
		return nil, &PatientError{Message: fmt.Sprintf("Patient %s not found (forced)", patientID), StatusCode: 404}
	}

	patient, exists := m.Patients[patientID]
	if !exists || !patient.IsActive {
		return nil, &PatientError{Message: fmt.Sprintf("Patient %s not found or is inactive", patientID), StatusCode: 404}
	}
	return &patient, nil
}

// UpdatePatientInfo uses a map for updates; a more type-safe approach would be specific update structs or optional fields.
func (m *MockPatientService) UpdatePatientInfo(patientID string, updates map[string]interface{}) (*Patient, error) {
	if m.ShouldError {
		return nil, &PatientError{Message: "Service unavailable during patient info update", StatusCode: 500}
	}

	patient, exists := m.Patients[patientID]
	if !exists || !patient.IsActive {
		return nil, &PatientError{Message: fmt.Sprintf("Patient %s not found for update", patientID), StatusCode: 404}
	}

	// Simulate applying updates
	for key, value := range updates {
		switch key {
		case "address":
			if addr, ok := value.(Address); ok {
				patient.Address = addr
			} else {
				return nil, &PatientError{Message: "Invalid data type for address", StatusCode: 400}
			}
		case "contact":
			if contact, ok := value.(ContactInfo); ok {
				if contact.PhoneNumber != "" && len(contact.PhoneNumber) < 10 {
					return nil, &PatientError{Message: "Invalid phone number format in update", StatusCode: 400}
				}
				if contact.Email != "" && !strings.Contains(contact.Email, "@") {
					return nil, &PatientError{Message: "Invalid email format in update", StatusCode: 400}
				}
				patient.Contact = contact
			} else {
				return nil, &PatientError{Message: "Invalid data type for contact info", StatusCode: 400}
			}
		case "insurance":
			if ins, ok := value.(InsuranceInfo); ok {
				patient.Insurance = ins
			} else {
				return nil, &PatientError{Message: "Invalid data type for insurance info", StatusCode: 400}
			}
		// Add other updatable fields like FirstName, LastName etc. with validation
		case "firstName":
			if fn, ok := value.(string); ok && fn != "" { patient.FirstName = fn } else { return nil, &PatientError{Message: "First name cannot be empty", StatusCode: 400} }
		case "lastName":
			if ln, ok := value.(string); ok && ln != "" { patient.LastName = ln } else { return nil, &PatientError{Message: "Last name cannot be empty", StatusCode: 400} }
		}
	}
	patient.UpdatedAt = time.Now()
	m.Patients[patientID] = patient
	return &patient, nil
}

func (m *MockPatientService) SearchPatients(query string, searchBy string) ([]*Patient, error) {
	if m.ShouldError {
		return nil, &PatientError{Message: "Service unavailable during patient search", StatusCode: 500}
	}
	if query == "" {
		return nil, &PatientError{Message: "Search query cannot be empty", StatusCode: 400}
	}

	var results []*Patient
	for id := range m.Patients {
		patient := m.Patients[id] // Get a copy
		if !patient.IsActive {
			continue
		}
		match := false
		switch searchBy {
		case "name":
			if strings.Contains(strings.ToLower(patient.FirstName), strings.ToLower(query)) ||
				strings.Contains(strings.ToLower(patient.LastName), strings.ToLower(query)) {
				match = true
			}
		case "id":
			if patient.ID == query {
				match = true
			}
		case "email":
			if strings.EqualFold(patient.Contact.Email, query) {
				match = true
			}
		default:
			return nil, &PatientError{Message: fmt.Sprintf("Unsupported searchBy criterion: %s", searchBy), StatusCode: 400}
		}
		if match {
			results = append(results, &patient)
		}
	}
	// No specific error if no results, just empty slice, which is common.
	// A test could check for this.
	return results, nil
}

func (m *MockPatientService) DeactivatePatient(patientID string) error {
	if m.ShouldError {
		return &PatientError{Message: "Service unavailable during patient deactivation", StatusCode: 500}
	}

	patient, exists := m.Patients[patientID]
	if !exists {
		return &PatientError{Message: fmt.Sprintf("Patient %s not found for deactivation", patientID), StatusCode: 404}
	}
	if !patient.IsActive {
		return &PatientError{Message: fmt.Sprintf("Patient %s is already inactive", patientID), StatusCode: 400}
	}

	patient.IsActive = false
	patient.UpdatedAt = time.Now()
	m.Patients[patientID] = patient
	return nil
}


// --- Positive Test Scenarios ---

func TestRegisterPatient_Success(t *testing.T) {
	service := NewMockPatientService()
	dob, _ := time.Parse("2006-01-02", "1990-05-15")
	address := Address{Street: "123 Health St", City: "Wellness Town", State: "CA", ZipCode: "90210"}
	contact := ContactInfo{PhoneNumber: "5551234567", Email: "john.doe@example.com"}
	insurance := InsuranceInfo{ProviderName: "HealthFirst", PolicyNumber: "HF123"}

	patient, err := service.RegisterPatient("John", "Doe", dob, "Male", address, contact, insurance)

	if err != nil {
		t.Fatalf("Expected no error during patient registration, got %v", err)
	}
	if patient == nil {
		t.Fatal("Expected patient object, got nil")
	}
	if patient.FirstName != "John" || patient.LastName != "Doe" {
		t.Errorf("Patient name mismatch. Got %s %s", patient.FirstName, patient.LastName)
	}
	if !patient.IsActive {
		t.Error("Expected new patient to be active")
	}
	if _, exists := service.Patients[patient.ID]; !exists {
		t.Error("Patient was not added to the mock service's map")
	}
}

func TestGetPatientDetails_Success(t *testing.T) {
	service := NewMockPatientService()
	dob, _ := time.Parse("2006-01-02", "1985-10-20")
	registeredPatient, _ := service.RegisterPatient("Jane", "Smith", dob, "Female", Address{}, ContactInfo{}, InsuranceInfo{})

	details, err := service.GetPatientDetails(registeredPatient.ID)
	if err != nil {
		t.Fatalf("Expected no error retrieving patient details, got %v", err)
	}
	if details == nil {
		t.Fatal("Expected patient details, got nil")
	}
	if details.ID != registeredPatient.ID {
		t.Errorf("Retrieved patient ID %s does not match registered ID %s", details.ID, registeredPatient.ID)
	}
}

func TestUpdatePatientInfo_Success(t *testing.T) {
	service := NewMockPatientService()
	dob, _ := time.Parse("2006-01-02", "1978-03-25")
	patient, _ := service.RegisterPatient("Alice", "Wonder", dob, "Female", Address{}, ContactInfo{}, InsuranceInfo{})

	newAddress := Address{Street: "456 New Lane", City: "Updated City", State: "NY", ZipCode: "10001"}
	newContact := ContactInfo{PhoneNumber: "5559876543", Email: "alice.new@example.com"}
	updates := map[string]interface{}{
		"address": newAddress,
		"contact": newContact,
		"lastName": "Wonderland", // Test updating a top-level field too
	}

	updatedPatient, err := service.UpdatePatientInfo(patient.ID, updates)
	if err != nil {
		t.Fatalf("Expected no error updating patient info, got %v", err)
	}
	if updatedPatient == nil {
		t.Fatal("Expected updated patient object, got nil")
	}
	if updatedPatient.Address.Street != newAddress.Street || updatedPatient.Contact.Email != newContact.Email {
		t.Errorf("Patient info not updated correctly. Address: %+v, Contact: %+v", updatedPatient.Address, updatedPatient.Contact)
	}
	if updatedPatient.LastName != "Wonderland" {
		t.Errorf("Expected LastName to be 'Wonderland', got '%s'", updatedPatient.LastName)
	}
}

func TestSearchPatients_Success(t *testing.T) {
	service := NewMockPatientService()
	dob1, _ := time.Parse("2006-01-02", "1992-07-01")
	dob2, _ := time.Parse("2006-01-02", "1995-02-10")
	pat1, _ := service.RegisterPatient("Robert", "Smith", dob1, "Male", Address{}, ContactInfo{Email: "rob.smith@example.com"}, InsuranceInfo{})
	service.RegisterPatient("Roberta", "Jones", dob2, "Female", Address{}, ContactInfo{Email: "roberta.j@example.com"}, InsuranceInfo{})

	// Search by partial name
	resultsName, err := service.SearchPatients("Rob", "name")
	if err != nil {
		t.Fatalf("Error searching by name: %v", err)
	}
	if len(resultsName) != 2 { // Robert and Roberta
		t.Errorf("Expected 2 patients for name search 'Rob', got %d. Results: %+v", len(resultsName), resultsName)
	}

	// Search by ID
	resultsID, err := service.SearchPatients(pat1.ID, "id")
	if err != nil {
		t.Fatalf("Error searching by ID: %v", err)
	}
	if len(resultsID) != 1 || resultsID[0].ID != pat1.ID {
		t.Errorf("Expected 1 patient for ID search, got %d or wrong patient. Results: %+v", len(resultsID), resultsID)
	}
	
	// Search by email
	resultsEmail, err := service.SearchPatients("rob.smith@example.com", "email")
	if err != nil {
		t.Fatalf("Error searching by email: %v", err)
	}
	if len(resultsEmail) != 1 || resultsEmail[0].ID != pat1.ID {
		t.Errorf("Expected 1 patient for email search, got %d or wrong patient. Results: %+v", len(resultsEmail), resultsEmail)
	}
}

func TestDeactivatePatient_Success(t *testing.T) {
	service := NewMockPatientService()
	dob, _ := time.Parse("2006-01-02", "2000-12-01")
	patient, _ := service.RegisterPatient("Chris", "Deactiv", dob, "Other", Address{}, ContactInfo{}, InsuranceInfo{})

	err := service.DeactivatePatient(patient.ID)
	if err != nil {
		t.Fatalf("Expected no error during patient deactivation, got %v", err)
	}

	deactivatedPatientRec, existsInMap := service.Patients[patient.ID]
	if !existsInMap {
		t.Fatal("Patient record disappeared from map after deactivation attempt")
	}
	if deactivatedPatientRec.IsActive {
		t.Error("Expected patient to be inactive after deactivation")
	}

	// GetPatientDetails should now fail for this patient
	_, getErr := service.GetPatientDetails(patient.ID)
	if getErr == nil {
		t.Error("Expected error when trying to GetPatientDetails for a deactivated patient")
	}
}


// --- Negative Test Scenarios ---

func TestRegisterPatient_MissingRequiredFields(t *testing.T) {
	service := NewMockPatientService()
	dob, _ := time.Parse("2006-01-02", "1990-01-01")

	// Missing LastName
	_, err := service.RegisterPatient("Test", "", dob, "Male", Address{}, ContactInfo{}, InsuranceInfo{})
	if err == nil {
		t.Fatal("Expected error for missing last name, got nil")
	}
	patErr, ok := err.(*PatientError)
	if !ok || patErr.StatusCode != 400 {
		t.Fatalf("Expected PatientError with status 400 for missing last name, got %v", err)
	}

	// Missing DateOfBirth (zero time)
	_, err = service.RegisterPatient("Test", "User", time.Time{}, "Male", Address{}, ContactInfo{}, InsuranceInfo{})
	if err == nil {
		t.Fatal("Expected error for missing date of birth, got nil")
	}
	patErr, ok = err.(*PatientError)
	if !ok || patErr.StatusCode != 400 {
		t.Fatalf("Expected PatientError with status 400 for missing DOB, got %v", err)
	}
}

func TestGetPatientDetails_NotFound(t *testing.T) {
	service := NewMockPatientService()
	// service.ForceNotFoundError = true; // Can use this, or just try non-existent ID

	_, err := service.GetPatientDetails("pat_nonexistent123")
	if err == nil {
		t.Fatal("Expected error when getting details for non-existent patient, got nil")
	}
	patErr, ok := err.(*PatientError)
	if !ok || patErr.StatusCode != 404 {
		t.Fatalf("Expected PatientError with status 404, got %v", err)
	}
}

func TestUpdatePatientInfo_InvalidData(t *testing.T) {
	service := NewMockPatientService()
	dob, _ := time.Parse("2006-01-02", "1980-06-10")
	patient, _ := service.RegisterPatient("UpdateTest", "User", dob, "Female", Address{}, ContactInfo{}, InsuranceInfo{})

	// Invalid contact email format
	updatesInvalidEmail := map[string]interface{}{
		"contact": ContactInfo{Email: "not-an-email", PhoneNumber: "5551112222"},
	}
	_, err := service.UpdatePatientInfo(patient.ID, updatesInvalidEmail)
	if err == nil {
		t.Fatal("Expected error updating with invalid email format, got nil")
	}
	patErr, ok := err.(*PatientError)
	if !ok || patErr.StatusCode != 400 {
		t.Fatalf("Expected PatientError status 400 for invalid email, got %v", err)
	}

	// Invalid phone number format
	updatesInvalidPhone := map[string]interface{}{
		"contact": ContactInfo{Email: "valid@example.com", PhoneNumber: "123"},
	}
	_, err = service.UpdatePatientInfo(patient.ID, updatesInvalidPhone)
	if err == nil {
		t.Fatal("Expected error updating with invalid phone format, got nil")
	}
	patErr, ok = err.(*PatientError)
	if !ok || patErr.StatusCode != 400 {
		t.Fatalf("Expected PatientError status 400 for invalid phone, got %v", err)
	}
}

func TestSearchPatients_NoResults(t *testing.T) {
	service := NewMockPatientService()
	dob, _ := time.Parse("2006-01-02", "1990-01-01")
	service.RegisterPatient("Existing", "Person", dob, "Male", Address{}, ContactInfo{}, InsuranceInfo{})

	results, err := service.SearchPatients("NonExistentName", "name")
	if err != nil {
		// Depending on implementation, an error might not be returned for no results.
		// The common pattern is an empty slice and nil error.
		t.Fatalf("Search returned an unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("Expected 0 results for non-existent search criteria, got %d", len(results))
	}
}

func TestRegisterPatient_DuplicateExists(t *testing.T) {
	service := NewMockPatientService()
	dob, _ := time.Parse("2006-01-02", "1993-11-30")
	firstName := "Duplicate"
	lastName := "Test"
	// Register first patient
	service.RegisterPatient(firstName, lastName, dob, "Female", Address{}, ContactInfo{}, InsuranceInfo{})

	// Attempt to register the same patient again
	// service.ForceDuplicateError = true; // Can use this for a more direct test of the flag
	_, err := service.RegisterPatient(firstName, lastName, dob, "Female", Address{}, ContactInfo{}, InsuranceInfo{})
	if err == nil {
		t.Fatal("Expected error when registering a duplicate patient, got nil")
	}
	patErr, ok := err.(*PatientError)
	if !ok || patErr.StatusCode != 409 { // 409 Conflict
		t.Fatalf("Expected PatientError with status 409 (Conflict) for duplicate patient, got %v", err)
	}
}
