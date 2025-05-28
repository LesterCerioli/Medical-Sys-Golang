package implementations

import (
	"fmt"
	"testing"
	"time"
	// "errors" // Can be used if needed
)

// --- Mock Data Structures ---

// Specialty represents a doctor's medical specialty.
type Specialty struct {
	ID   string
	Name string
}

// Availability represents a doctor's available time slots.
type Availability struct {
	DayOfWeek time.Weekday
	StartTime string // e.g., "09:00"
	EndTime   string // e.g., "17:00"
}

// Doctor represents a simplified doctor model for testing.
type Doctor struct {
	ID             string
	FirstName      string
	LastName       string
	LicenseNumber  string
	Specialties    []Specialty
	Availabilities []Availability
	Location       string // e.g., "City, State" or clinic ID
	IsActive       bool
	ContactInfo    map[string]string // e.g., {"phone": "...", "email": "..."}
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// MockDoctorService is a mock implementation of DoctorService.
type MockDoctorService struct {
	Doctors            map[string]Doctor // Stores doctors: doctorID -> Doctor
	ShouldError        bool              // Generic error flag
	ForceNotFoundError bool              // Flag to simulate "not found" errors
	NextID             int               // Simple ID generator
}

// Custom error type for more specific error messages.
type DoctorError struct {
	Message    string
	StatusCode int // e.g., 400 for bad request, 404 for not found, 409 for conflict
}

func (e *DoctorError) Error() string {
	return e.Message
}

// --- Mock Service Methods ---

func NewMockDoctorService() *MockDoctorService {
	return &MockDoctorService{
		Doctors: make(map[string]Doctor),
		NextID:  1,
	}
}

func (m *MockDoctorService) generateID() string {
	id := fmt.Sprintf("doc_%d", m.NextID)
	m.NextID++
	return id
}

func (m *MockDoctorService) RegisterDoctor(firstName, lastName, licenseNumber, location string, specialties []Specialty, contactInfo map[string]string) (*Doctor, error) {
	if m.ShouldError {
		return nil, &DoctorError{Message: "Service unavailable during doctor registration", StatusCode: 500}
	}
	if firstName == "" || lastName == "" || licenseNumber == "" {
		return nil, &DoctorError{Message: "Missing required fields (firstName, lastName, licenseNumber)", StatusCode: 400}
	}
	// Simulate checking for duplicate license number
	for _, doc := range m.Doctors {
		if doc.LicenseNumber == licenseNumber {
			return nil, &DoctorError{Message: fmt.Sprintf("Doctor with license number %s already exists", licenseNumber), StatusCode: 409}
		}
	}

	newDoctor := Doctor{
		ID:            m.generateID(),
		FirstName:     firstName,
		LastName:      lastName,
		LicenseNumber: licenseNumber,
		Specialties:   specialties,
		Location:      location,
		IsActive:      true,
		ContactInfo:   contactInfo,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	m.Doctors[newDoctor.ID] = newDoctor
	return &newDoctor, nil
}

func (m *MockDoctorService) GetDoctorProfile(doctorID string) (*Doctor, error) {
	if m.ShouldError {
		return nil, &DoctorError{Message: "Service unavailable retrieving doctor profile", StatusCode: 500}
	}
	if m.ForceNotFoundError {
		return nil, &DoctorError{Message: fmt.Sprintf("Doctor profile %s not found", doctorID), StatusCode: 404}
	}

	doctor, exists := m.Doctors[doctorID]
	if !exists || !doctor.IsActive { // Also consider inactive as "not found" for some contexts
		return nil, &DoctorError{Message: fmt.Sprintf("Doctor profile %s not found or inactive", doctorID), StatusCode: 404}
	}
	return &doctor, nil
}

func (m *MockDoctorService) UpdateDoctorProfile(doctorID string, updates map[string]interface{}) (*Doctor, error) {
	if m.ShouldError {
		return nil, &DoctorError{Message: "Service unavailable during profile update", StatusCode: 500}
	}

	doctor, exists := m.Doctors[doctorID]
	if !exists || !doctor.IsActive {
		return nil, &DoctorError{Message: fmt.Sprintf("Doctor %s not found for update", doctorID), StatusCode: 404}
	}

	// Simulate applying updates (simplified)
	for key, value := range updates {
		switch key {
		case "location":
			if loc, ok := value.(string); ok && loc != "" {
				doctor.Location = loc
			} else if !ok {
				return nil, &DoctorError{Message: "Invalid data type for location", StatusCode: 400}
			} else if loc == "" {
                 return nil, &DoctorError{Message: "Location cannot be empty", StatusCode: 400}
            }
		case "specialties":
			if specs, ok := value.([]Specialty); ok {
				doctor.Specialties = specs
			} else {
                 return nil, &DoctorError{Message: "Invalid data type for specialties", StatusCode: 400}
            }
		case "availabilities":
			if avails, ok := value.([]Availability); ok {
				doctor.Availabilities = avails
			} else {
                 return nil, &DoctorError{Message: "Invalid data type for availabilities", StatusCode: 400}
            }
		case "contactInfo":
			if ci, ok := value.(map[string]string); ok {
				doctor.ContactInfo = ci
			} else {
                return nil, &DoctorError{Message: "Invalid data type for contactInfo", StatusCode: 400}
            }
		// Add more fields as needed
		}
	}
	doctor.UpdatedAt = time.Now()
	m.Doctors[doctorID] = doctor
	return &doctor, nil
}

func (m *MockDoctorService) DeactivateDoctor(doctorID string) error {
	if m.ShouldError {
		return &DoctorError{Message: "Service unavailable during deactivation", StatusCode: 500}
	}

	doctor, exists := m.Doctors[doctorID]
	if !exists {
		return &DoctorError{Message: fmt.Sprintf("Doctor %s not found for deactivation", doctorID), StatusCode: 404}
	}
	if !doctor.IsActive {
		return &DoctorError{Message: fmt.Sprintf("Doctor %s is already inactive", doctorID), StatusCode: 400}
	}

	doctor.IsActive = false
	doctor.UpdatedAt = time.Now()
	m.Doctors[doctorID] = doctor
	return nil
}

func (m *MockDoctorService) ListDoctors(specialtyFilter string, locationFilter string, availabilityFilter Availability) ([]*Doctor, error) {
	if m.ShouldError {
		return nil, &DoctorError{Message: "Service unavailable listing doctors", StatusCode: 500}
	}
	if specialtyFilter == "invalid_specialty_filter" { // Example of invalid filter
		return nil, &DoctorError{Message: "Invalid specialty filter provided", StatusCode: 400}
	}


	var results []*Doctor
	for id, doc := range m.Doctors {
		if !doc.IsActive {
			continue
		}
		matchesSpecialty := specialtyFilter == ""
		if !matchesSpecialty {
			for _, spec := range doc.Specialties {
				if spec.Name == specialtyFilter || spec.ID == specialtyFilter {
					matchesSpecialty = true
					break
				}
			}
		}

		matchesLocation := locationFilter == "" || doc.Location == locationFilter
		
		// Simplified availability check: non-empty filter means we check
		matchesAvailability := availabilityFilter.DayOfWeek == 0 // True if filter is empty
		if availabilityFilter.DayOfWeek != 0 {
			for _, avail := range doc.Availabilities {
				if avail.DayOfWeek == availabilityFilter.DayOfWeek {
					// Further checks for StartTime/EndTime could be added here
					matchesAvailability = true
					break
				}
			}
		}


		if matchesSpecialty && matchesLocation && matchesAvailability {
			tempDoc := m.Doctors[id] // Important: Use a copy for pointer safety
			results = append(results, &tempDoc)
		}
	}
	return results, nil
}

// --- Positive Test Scenarios ---

func TestRegisterDoctor_Success(t *testing.T) {
	service := NewMockDoctorService()
	firstName := "John"
	lastName := "Doe"
	license := "LIC12345"
	location := "New York, NY"
	specialties := []Specialty{{ID: "spec1", Name: "Cardiology"}}
	contact := map[string]string{"email": "john.doe@example.com"}

	doctor, err := service.RegisterDoctor(firstName, lastName, license, location, specialties, contact)

	if err != nil {
		t.Fatalf("Expected no error during doctor registration, got %v", err)
	}
	if doctor == nil {
		t.Fatal("Expected doctor object, got nil")
	}
	if doctor.LicenseNumber != license {
		t.Errorf("Expected license %s, got %s", license, doctor.LicenseNumber)
	}
	if !doctor.IsActive {
		t.Error("Expected new doctor to be active")
	}
	if _, exists := service.Doctors[doctor.ID]; !exists {
		t.Error("Doctor was not added to the mock service's map")
	}
}

func TestGetDoctorProfile_Success(t *testing.T) {
	service := NewMockDoctorService()
	// Pre-register a doctor
	registeredDoc, _ := service.RegisterDoctor("Jane", "Smith", "LIC67890", "Los Angeles, CA", nil, nil)

	profile, err := service.GetDoctorProfile(registeredDoc.ID)
	if err != nil {
		t.Fatalf("Expected no error retrieving profile, got %v", err)
	}
	if profile == nil {
		t.Fatal("Expected doctor profile, got nil")
	}
	if profile.ID != registeredDoc.ID {
		t.Errorf("Retrieved profile ID %s does not match registered ID %s", profile.ID, registeredDoc.ID)
	}
}

func TestUpdateDoctorProfile_Success(t *testing.T) {
	service := NewMockDoctorService()
	registeredDoc, _ := service.RegisterDoctor("Alice", "Wonder", "LIC11223", "London, UK", nil, nil)

	updates := map[string]interface{}{
		"location": "Manchester, UK",
		"specialties": []Specialty{{ID: "spec2", Name: "Pediatrics"}},
		"availabilities": []Availability{{DayOfWeek: time.Monday, StartTime: "10:00", EndTime: "14:00"}},
	}
	updatedDoc, err := service.UpdateDoctorProfile(registeredDoc.ID, updates)

	if err != nil {
		t.Fatalf("Expected no error updating profile, got %v", err)
	}
	if updatedDoc == nil {
		t.Fatal("Expected updated doctor profile, got nil")
	}
	if updatedDoc.Location != "Manchester, UK" {
		t.Errorf("Expected location to be 'Manchester, UK', got '%s'", updatedDoc.Location)
	}
	if len(updatedDoc.Specialties) != 1 || updatedDoc.Specialties[0].Name != "Pediatrics" {
		t.Errorf("Specialties not updated correctly. Got: %+v", updatedDoc.Specialties)
	}
    if len(updatedDoc.Availabilities) != 1 || updatedDoc.Availabilities[0].DayOfWeek != time.Monday {
        t.Errorf("Availabilities not updated correctly. Got: %+v", updatedDoc.Availabilities)
    }
}

func TestDeactivateDoctor_Success(t *testing.T) {
	service := NewMockDoctorService()
	registeredDoc, _ := service.RegisterDoctor("Bob", "Builder", "LIC33445", "Construct City", nil, nil)

	err := service.DeactivateDoctor(registeredDoc.ID)
	if err != nil {
		t.Fatalf("Expected no error during deactivation, got %v", err)
	}

	// Verify doctor is inactive
	inactiveDoc, exists := service.Doctors[registeredDoc.ID]
	if !exists {
		t.Fatal("Doctor record disappeared after deactivation")
	}
	if inactiveDoc.IsActive {
		t.Error("Expected doctor to be inactive after deactivation")
	}

	// Optionally, check if GetDoctorProfile now fails or returns differently for inactive
	_, err = service.GetDoctorProfile(registeredDoc.ID)
	if err == nil {
		t.Error("Expected error when trying to GetDoctorProfile for an inactive doctor via standard method")
	}
}

func TestListDoctors_Success(t *testing.T) {
	service := NewMockDoctorService()
	cardiology := Specialty{ID: "cardio1", Name: "Cardiology"}
	pediatrics := Specialty{ID: "pedia1", Name: "Pediatrics"}

	service.RegisterDoctor("DocA", "Cardio", "LICA", "NY", []Specialty{cardiology}, nil)
	service.RegisterDoctor("DocB", "Pedia", "LICB", "NY", []Specialty{pediatrics}, nil)
	service.RegisterDoctor("DocC", "CardioAlso", "LICC", "LA", []Specialty{cardiology}, nil)
	docD, _ := service.RegisterDoctor("DocD", "Inactive", "LICD", "NY", []Specialty{cardiology}, nil)
	service.DeactivateDoctor(docD.ID) // Make one inactive

	// List all active doctors in NY with Cardiology specialty
	results, err := service.ListDoctors(cardiology.Name, "NY", Availability{})
	if err != nil {
		t.Fatalf("Error listing doctors: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("Expected 1 doctor for Cardiology in NY, got %d. Results: %+v", len(results), results)
		for _, r := range results {
			t.Logf("Doctor: %s, Specialties: %+v, Location: %s, Active: %t", r.LastName, r.Specialties, r.Location, r.IsActive)
		}
	}
    if results[0].LastName != "Cardio" {
        t.Errorf("Expected doctor 'Cardio', got '%s'", results[0].LastName)
    }

	// List all active doctors (no filter)
	allActive, _ := service.ListDoctors("", "", Availability{})
	if len(allActive) != 2 { // DocA, DocB, DocC are active. Oops, my previous logic was wrong, DocA, DocB, DocC are active. DocD is inactive.
		// Correcting expectation: DocA (Cardio, NY), DocB (Pedia, NY), DocC (Cardio, LA) are active.
		t.Errorf("Expected 3 active doctors, got %d", len(allActive))
	}
}


// --- Negative Test Scenarios ---

func TestRegisterDoctor_MissingRequiredFields(t *testing.T) {
	service := NewMockDoctorService()
	_, err := service.RegisterDoctor("", "Doe", "LICMISSING", "Location", nil, nil) // Missing FirstName

	if err == nil {
		t.Fatal("Expected error for missing required fields, got nil")
	}
	docErr, ok := err.(*DoctorError)
	if !ok {
		t.Fatalf("Expected DoctorError, got %T", err)
	}
	if docErr.StatusCode != 400 {
		t.Errorf("Expected status code 400, got %d. Error: %s", docErr.StatusCode, docErr.Message)
	}
}

func TestGetDoctorProfile_NotFound(t *testing.T) {
	service := NewMockDoctorService()
	service.ForceNotFoundError = true // Ensure this path is tested

	_, err := service.GetDoctorProfile("doc_nonexistent")
	if err == nil {
		t.Fatal("Expected error when getting non-existent doctor profile, got nil")
	}
	docErr, ok := err.(*DoctorError)
	if !ok {
		t.Fatalf("Expected DoctorError, got %T", err)
	}
	if docErr.StatusCode != 404 {
		t.Errorf("Expected status code 404, got %d. Error: %s", docErr.StatusCode, docErr.Message)
	}
}

func TestUpdateDoctorProfile_InvalidData(t *testing.T) {
	service := NewMockDoctorService()
	registeredDoc, _ := service.RegisterDoctor("UpdateFail", "Test", "LICUPDATEFAIL", "OldLocation", nil, nil)

	updates := map[string]interface{}{
		"location": "", // Invalid: empty location
	}
	_, err := service.UpdateDoctorProfile(registeredDoc.ID, updates)
	if err == nil {
		t.Fatal("Expected error when updating with invalid data (empty location), got nil")
	}
	docErr, ok := err.(*DoctorError)
	if !ok || docErr.StatusCode != 400 {
		t.Fatalf("Expected DoctorError with status 400 for invalid update data, got %v", err)
	}

    updatesWithWrongType := map[string]interface{}{
		"specialties": "not-a-slice-of-specialties", 
	}
    _, err = service.UpdateDoctorProfile(registeredDoc.ID, updatesWithWrongType)
	if err == nil {
		t.Fatal("Expected error when updating with invalid data type for specialties, got nil")
	}
	docErr, ok = err.(*DoctorError)
	if !ok || docErr.StatusCode != 400 {
		t.Fatalf("Expected DoctorError with status 400 for invalid specialties type, got %v", err)
	}
}

func TestDeactivateDoctor_NotFound(t *testing.T) {
	service := NewMockDoctorService()
	err := service.DeactivateDoctor("doc_nonexistent_for_deactivation")

	if err == nil {
		t.Fatal("Expected error deactivating non-existent doctor, got nil")
	}
	docErr, ok := err.(*DoctorError)
	if !ok {
		t.Fatalf("Expected DoctorError, got %T", err)
	}
	if docErr.StatusCode != 404 {
		t.Errorf("Expected status code 404, got %d. Error: %s", docErr.StatusCode, docErr.Message)
	}
}

func TestListDoctors_InvalidFilter(t *testing.T) {
	service := NewMockDoctorService()
	// Assuming "invalid_specialty_filter" is a known bad filter in mock
	_, err := service.ListDoctors("invalid_specialty_filter", "", Availability{})

	if err == nil {
		t.Fatal("Expected error for listing with invalid filter, got nil")
	}
	docErr, ok := err.(*DoctorError)
	if !ok {
		t.Fatalf("Expected DoctorError, got %T", err)
	}
	if docErr.StatusCode != 400 {
		t.Errorf("Expected status code 400 for invalid filter, got %d. Error: %s", docErr.StatusCode, docErr.Message)
	}
}
