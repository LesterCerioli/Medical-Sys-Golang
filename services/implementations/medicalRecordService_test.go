package implementations

import (
	"fmt"
	"testing"
	"time"
	// "errors" // Can be used if needed
)

// --- Mock Data Structures ---

// PatientInfo represents basic patient identification.
type PatientInfo struct {
	ID   string
	Name string // For context in tests
}

// RecordEntry represents a single entry in a medical record (e.g., diagnosis, prescription, note).
type RecordEntry struct {
	EntryID     string
	Timestamp   time.Time
	EntryType   string // "Diagnosis", "Prescription", "Note", "LabResult"
	Description string
	DoctorID    string // ID of the doctor who made the entry
	Details     map[string]interface{}
}

// MedicalRecord represents a patient's medical record.
type MedicalRecord struct {
	RecordID      string
	PatientID     string
	Entries       []RecordEntry
	CreatedAt     time.Time
	UpdatedAt     time.Time
	IsArchived    bool
	AccessingUser string // For authorization checks in tests
}

// MockMedicalRecordService is a mock implementation of MedicalRecordService.
type MockMedicalRecordService struct {
	Records            map[string]MedicalRecord // Stores records: recordID -> MedicalRecord
	Patients           map[string]PatientInfo   // Simulates a patient directory: patientID -> PatientInfo
	ShouldError        bool                     // Generic error flag
	ForceNotFoundError bool                     // Flag for "not found" errors
	UnauthorizedAccess bool                   // Flag for authorization errors
	NextRecordID       int
	NextEntryID        int
}

// Custom error type for more specific error messages.
type MedicalRecordError struct {
	Message    string
	StatusCode int // e.g., 400, 403, 404, 500
}

func (e *MedicalRecordError) Error() string {
	return e.Message
}

// --- Mock Service Methods ---

func NewMockMedicalRecordService() *MockMedicalRecordService {
	return &MockMedicalRecordService{
		Records:  make(map[string]MedicalRecord),
		Patients: make(map[string]PatientInfo), // Initialize mock patient store
		NextRecordID: 1,
		NextEntryID:  1,
	}
}

func (m *MockMedicalRecordService) generateRecordID() string {
	id := fmt.Sprintf("rec_%d", m.NextRecordID)
	m.NextRecordID++
	return id
}

func (m *MockMedicalRecordService) generateEntryID() string {
	id := fmt.Sprintf("entry_%d", m.NextEntryID)
	m.NextEntryID++
	return id
}

// Helper to add mock patients for testing
func (m *MockMedicalRecordService) AddMockPatient(id, name string) {
	m.Patients[id] = PatientInfo{ID: id, Name: name}
}


func (m *MockMedicalRecordService) CreateMedicalRecord(patientID string, initialEntry RecordEntry, accessingUserID string) (*MedicalRecord, error) {
	if m.ShouldError {
		return nil, &MedicalRecordError{Message: "Service unavailable during record creation", StatusCode: 500}
	}
	if m.UnauthorizedAccess && accessingUserID != "authorized_user_for_"+patientID { // Simple auth check
		return nil, &MedicalRecordError{Message: "User not authorized to create record", StatusCode: 403}
	}
	// Moved this check up: patientID is a primary identifier for the record itself.
	if patientID == "" || initialEntry.Description == "" || initialEntry.EntryType == "" {
		return nil, &MedicalRecordError{Message: "Missing mandatory fields for record creation (patientID, entry description/type)", StatusCode: 400}
	}
	if _, patientExists := m.Patients[patientID]; !patientExists {
		return nil, &MedicalRecordError{Message: fmt.Sprintf("Patient %s not found", patientID), StatusCode: 404}
	}
	// Check if record already exists for patient (assuming one primary record per patient for simplicity here)
	for _, rec := range m.Records {
		if rec.PatientID == patientID && !rec.IsArchived {
			return nil, &MedicalRecordError{Message: fmt.Sprintf("Active record already exists for patient %s", patientID), StatusCode: 409} // Conflict
		}
	}

	initialEntry.EntryID = m.generateEntryID()
	if initialEntry.Timestamp.IsZero() { // Only set if not already provided by test
		initialEntry.Timestamp = time.Now()
	}

	newRecord := MedicalRecord{
		RecordID:   m.generateRecordID(),
		PatientID:  patientID,
		Entries:    []RecordEntry{initialEntry},
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		IsArchived: false,
		AccessingUser: accessingUserID,
	}
	m.Records[newRecord.RecordID] = newRecord
	return &newRecord, nil
}

func (m *MockMedicalRecordService) GetMedicalRecord(patientID string, accessingUserID string) (*MedicalRecord, error) {
	if m.ShouldError {
		return nil, &MedicalRecordError{Message: "Service unavailable retrieving record", StatusCode: 500}
	}
	if m.UnauthorizedAccess && accessingUserID != "authorized_user_for_"+patientID {
		return nil, &MedicalRecordError{Message: "User not authorized to access this record", StatusCode: 403}
	}

	for _, rec := range m.Records {
		if rec.PatientID == patientID && !rec.IsArchived {
			// Simulate updating AccessingUser for this specific operation if needed
			// rec.AccessingUser = accessingUserID 
			// m.Records[rec.RecordID] = rec // if we were to persist this temporary access context
			return &rec, nil
		}
	}
	return nil, &MedicalRecordError{Message: fmt.Sprintf("Medical record for patient %s not found", patientID), StatusCode: 404}
}

func (m *MockMedicalRecordService) AddRecordEntry(recordID string, newEntry RecordEntry, accessingUserID string) (*MedicalRecord, error) {
	if m.ShouldError {
		return nil, &MedicalRecordError{Message: "Service unavailable adding entry", StatusCode: 500}
	}
	
	record, exists := m.Records[recordID]
	if !exists || record.IsArchived {
		return nil, &MedicalRecordError{Message: fmt.Sprintf("Record %s not found or is archived", recordID), StatusCode: 404}
	}
	if m.UnauthorizedAccess && accessingUserID != "authorized_user_for_"+record.PatientID {
		return nil, &MedicalRecordError{Message: "User not authorized to update this record", StatusCode: 403}
	}
	if newEntry.Description == "" || newEntry.EntryType == "" {
		return nil, &MedicalRecordError{Message: "Missing mandatory fields for record entry (description/type)", StatusCode: 400}
	}


	newEntry.EntryID = m.generateEntryID()
	if newEntry.Timestamp.IsZero() { // Only set if not already provided by test
		newEntry.Timestamp = time.Now()
	}
	record.Entries = append(record.Entries, newEntry)
	record.UpdatedAt = time.Now()
	record.AccessingUser = accessingUserID // Update context
	m.Records[recordID] = record
	return &record, nil
}

func (m *MockMedicalRecordService) ArchiveMedicalRecord(recordID string, accessingUserID string) error {
	if m.ShouldError {
		return &MedicalRecordError{Message: "Service unavailable during archiving", StatusCode: 500}
	}

	record, exists := m.Records[recordID]
	if !exists {
		return &MedicalRecordError{Message: fmt.Sprintf("Record %s not found for archiving", recordID), StatusCode: 404}
	}
	if m.UnauthorizedAccess && accessingUserID != "authorized_admin_user" { // Archiving might need higher privileges
		return &MedicalRecordError{Message: "User not authorized to archive records", StatusCode: 403}
	}
	if record.IsArchived {
		return &MedicalRecordError{Message: fmt.Sprintf("Record %s is already archived", recordID), StatusCode: 400}
	}

	record.IsArchived = true
	record.UpdatedAt = time.Now()
	m.Records[recordID] = record
	return nil
}

func (m *MockMedicalRecordService) ListRecordEntries(recordID string, filterStartDate, filterEndDate time.Time, accessingUserID string) ([]RecordEntry, error) {
	if m.ShouldError {
		return nil, &MedicalRecordError{Message: "Service unavailable listing entries", StatusCode: 500}
	}
	
	record, exists := m.Records[recordID]
	if !exists || record.IsArchived {
		return nil, &MedicalRecordError{Message: fmt.Sprintf("Record %s not found or is archived", recordID), StatusCode: 404}
	}
	if m.UnauthorizedAccess && accessingUserID != "authorized_user_for_"+record.PatientID {
		return nil, &MedicalRecordError{Message: "User not authorized to list entries for this record", StatusCode: 403}
	}
    if !filterStartDate.IsZero() && !filterEndDate.IsZero() && filterStartDate.After(filterEndDate) {
        return nil, &MedicalRecordError{Message: "Start date cannot be after end date in filter", StatusCode: 400}
    }

	var results []RecordEntry
	for _, entry := range record.Entries {
		match := true
		if !filterStartDate.IsZero() && entry.Timestamp.Before(filterStartDate) {
			match = false
		}
		if !filterEndDate.IsZero() && entry.Timestamp.After(filterEndDate) {
			match = false
		}
		if match {
			results = append(results, entry)
		}
	}
	return results, nil
}


// --- Positive Test Scenarios ---

func TestCreateMedicalRecord_Success(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient1"
	service.AddMockPatient(patientID, "John Smith") // Ensure patient exists
	initialEntry := RecordEntry{EntryType: "Initial Consultation", Description: "Patient presented with flu-like symptoms.", DoctorID: "doc123"}
	accessingUser := "authorized_user_for_" + patientID

	record, err := service.CreateMedicalRecord(patientID, initialEntry, accessingUser)

	if err != nil {
		t.Fatalf("Expected no error during record creation, got %v", err)
	}
	if record == nil {
		t.Fatal("Expected medical record object, got nil")
	}
	if record.PatientID != patientID {
		t.Errorf("Expected patient ID %s, got %s", patientID, record.PatientID)
	}
	if len(record.Entries) != 1 || record.Entries[0].Description != initialEntry.Description {
		t.Errorf("Initial entry not set correctly. Expected '%s', got '%+v'", initialEntry.Description, record.Entries)
	}
	if _, exists := service.Records[record.RecordID]; !exists {
		t.Error("Record was not added to the mock service's map")
	}
}

func TestGetMedicalRecord_Success(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient2"
	service.AddMockPatient(patientID, "Jane Doe")
	initialEntry := RecordEntry{EntryType: "Checkup", Description: "Routine checkup.", DoctorID: "doc456"}
	accessingUser := "authorized_user_for_" + patientID
	createdRecord, _ := service.CreateMedicalRecord(patientID, initialEntry, accessingUser)

	retrievedRecord, err := service.GetMedicalRecord(patientID, accessingUser)
	if err != nil {
		t.Fatalf("Expected no error retrieving record, got %v", err)
	}
	if retrievedRecord == nil {
		t.Fatal("Expected retrieved record object, got nil")
	}
	if retrievedRecord.RecordID != createdRecord.RecordID {
		t.Errorf("Retrieved record ID %s does not match created ID %s", retrievedRecord.RecordID, createdRecord.RecordID)
	}
}

func TestAddRecordEntry_Success(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient3"
	service.AddMockPatient(patientID, "Alice Wonderland")
	accessingUser := "authorized_user_for_" + patientID
	record, _ := service.CreateMedicalRecord(patientID, RecordEntry{EntryType: "Initial", Description: "Base record.", DoctorID: "doc789"}, accessingUser)

	newEntry := RecordEntry{EntryType: "Diagnosis", Description: "Common cold.", DoctorID: "doc789", Details: map[string]interface{}{"severity": "mild"}}
	updatedRecord, err := service.AddRecordEntry(record.RecordID, newEntry, accessingUser)

	if err != nil {
		t.Fatalf("Expected no error adding entry, got %v", err)
	}
	if updatedRecord == nil {
		t.Fatal("Expected updated record object, got nil")
	}
	if len(updatedRecord.Entries) != 2 {
		t.Errorf("Expected 2 entries after adding, got %d", len(updatedRecord.Entries))
	}
	if updatedRecord.Entries[1].Description != newEntry.Description {
		t.Errorf("New entry description mismatch. Expected '%s', got '%s'", newEntry.Description, updatedRecord.Entries[1].Description)
	}
}

func TestArchiveMedicalRecord_Success(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient4"
	service.AddMockPatient(patientID, "Bob The Builder")
	// Archiving might need a specific user role
	adminUser := "authorized_admin_user" 
	record, _ := service.CreateMedicalRecord(patientID, RecordEntry{EntryType: "Initial", Description: "Record to be archived.", DoctorID: "doc101"}, "creator_user_for_patient4")


	err := service.ArchiveMedicalRecord(record.RecordID, adminUser)
	if err != nil {
		t.Fatalf("Expected no error during archiving, got %v", err)
	}

	archivedRec, exists := service.Records[record.RecordID]
	if !exists {
		t.Fatal("Record disappeared from map after archiving attempt")
	}
	if !archivedRec.IsArchived {
		t.Error("Expected record to be marked as archived")
	}
	// Attempting to get the record normally should now fail or return differently
	_, getErr := service.GetMedicalRecord(patientID, "any_user_for_patient4")
	if getErr == nil {
		t.Error("Expected error when trying to GetMedicalRecord for an archived record via standard method")
	}
}

func TestListRecordEntries_Success(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient5"
	service.AddMockPatient(patientID, "Charlie Brown")
	accessingUser := "authorized_user_for_" + patientID
	record, _ := service.CreateMedicalRecord(patientID, RecordEntry{EntryType: "Initial", Description: "Old entry.", DoctorID: "doc202", Timestamp: time.Now().Add(-48 * time.Hour)}, accessingUser)
	
	time.Sleep(10 * time.Millisecond) // ensure distinct timestamps
	entryToday := RecordEntry{EntryType: "Follow-up", Description: "Today's visit.", DoctorID: "doc202", Timestamp: time.Now()}
	service.AddRecordEntry(record.RecordID, entryToday, accessingUser)
	
	time.Sleep(10 * time.Millisecond)
	entryTomorrow := RecordEntry{EntryType: "Scheduled", Description: "Future appointment note.", DoctorID: "doc202", Timestamp: time.Now().Add(24 * time.Hour)}
	service.AddRecordEntry(record.RecordID, entryTomorrow, accessingUser)


	// List all entries for today
	startDate := time.Now().Truncate(24 * time.Hour) // Beginning of today
	endDate := startDate.Add(24*time.Hour - time.Nanosecond)   // End of today

	entries, err := service.ListRecordEntries(record.RecordID, startDate, endDate, accessingUser)
	if err != nil {
		t.Fatalf("Error listing record entries: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("Expected 1 entry for today, got %d. Entries: %+v", len(entries), entries)
		for _, e := range service.Records[record.RecordID].Entries {
			t.Logf("Entry TS: %s, Desc: %s", e.Timestamp, e.Description)
		}
		t.Logf("Filter Start: %s, Filter End: %s", startDate, endDate)
	}
    if len(entries) == 1 && entries[0].Description != "Today's visit." {
         t.Errorf("Expected entry 'Today's visit.', got '%s'", entries[0].Description)
    }
}


// --- Negative Test Scenarios ---

func TestCreateMedicalRecord_NonExistentPatient(t *testing.T) {
	service := NewMockMedicalRecordService()
	// DO NOT call service.AddMockPatient("non_existent_patient", "Ghost User")
	initialEntry := RecordEntry{EntryType: "Initial", Description: "Test", DoctorID: "docGhost"}
	
	_, err := service.CreateMedicalRecord("non_existent_patient", initialEntry, "any_user")
	if err == nil {
		t.Fatal("Expected error when creating record for non-existent patient, got nil")
	}
	mrError, ok := err.(*MedicalRecordError)
	if !ok || mrError.StatusCode != 404 {
		t.Fatalf("Expected MedicalRecordError with status 404, got %v", err)
	}
}

func TestGetMedicalRecord_NoRecordFound(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient_with_no_record"
	service.AddMockPatient(patientID, "Recordless User") // Patient exists, but no record
	
	_, err := service.GetMedicalRecord(patientID, "any_user_for_"+patientID)
	if err == nil {
		t.Fatal("Expected error when getting record for patient with none, got nil")
	}
	mrError, ok := err.(*MedicalRecordError)
	if !ok || mrError.StatusCode != 404 {
		t.Fatalf("Expected MedicalRecordError with status 404, got %v", err)
	}
}

func TestAddRecordEntry_UnauthorizedUser(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient_auth_test"
	service.AddMockPatient(patientID, "Auth Test User")
	// Create record with an authorized user
	record, _ := service.CreateMedicalRecord(patientID, RecordEntry{EntryType: "Initial", Description: "Base", DoctorID: "docAuth"}, "authorized_user_for_"+patientID)
	
	service.UnauthorizedAccess = true // Enable mock unauthorized behavior
	newEntry := RecordEntry{EntryType: "Diagnosis", Description: "Attempted by unauthorized.", DoctorID: "docUnauthorized"}
	
	_, err := service.AddRecordEntry(record.RecordID, newEntry, "unauthorized_user_for_"+patientID)
	if err == nil {
		t.Fatal("Expected error when adding entry by unauthorized user, got nil")
	}
	mrError, ok := err.(*MedicalRecordError)
	if !ok || mrError.StatusCode != 403 {
		t.Fatalf("Expected MedicalRecordError with status 403 (Forbidden), got %v", err)
	}
}

func TestCreateMedicalRecord_MissingMandatoryFields(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient_missing_fields"
	service.AddMockPatient(patientID, "Test User")

	// Missing entry description
	_, err := service.CreateMedicalRecord(patientID, RecordEntry{EntryType: "Consultation", Description: "", DoctorID: "docValid"}, "user_for_"+patientID)
	if err == nil {
		t.Fatal("Expected error for missing entry description, got nil")
	}
	mrError, ok := err.(*MedicalRecordError)
	if !ok || mrError.StatusCode != 400 {
		t.Fatalf("Expected 400 error for missing description, got %v", err)
	}

	// Missing patientID (though CreateMedicalRecord takes patientID as param, if it were inside the entry struct)
	// This test is more for the logic within the service if it expects patientID in another way or for other fields.
	// For this mock, the direct patientID parameter is checked, so an empty string would be the test here.
	_, err = service.CreateMedicalRecord("", RecordEntry{EntryType: "Consultation", Description: "Valid Desc", DoctorID: "docValid"}, "any_user")
	if err == nil {
		t.Fatal("Expected error for missing patientID, got nil")
	}
	mrError, ok = err.(*MedicalRecordError)
	if !ok || mrError.StatusCode != 400 { // Assuming it's a bad request
		t.Fatalf("Expected 400 error for missing patientID, got %v", err)
	}
}

func TestAccessMedicalRecord_Unauthorized(t *testing.T) {
	service := NewMockMedicalRecordService()
	patientID := "patient_sec"
	service.AddMockPatient(patientID, "Secure User")
	accessingUser := "authorized_user_for_" + patientID
	service.CreateMedicalRecord(patientID, RecordEntry{EntryType: "Initial", Description: "Secure Data", DoctorID: "docSec"}, accessingUser)

	service.UnauthorizedAccess = true // Enable mock unauthorized behavior
	unauthorizedUser := "hacker_user_for_" + patientID

	// Test GetMedicalRecord unauthorized
	_, err := service.GetMedicalRecord(patientID, unauthorizedUser)
	if err == nil {
		t.Fatal("Expected error when GETTING record due to unauthorized access, got nil")
	}
	mrError, ok := err.(*MedicalRecordError)
	if !ok || mrError.StatusCode != 403 {
		t.Fatalf("Expected MedicalRecordError with status 403 on GET, got %v", err)
	}

	// Test ListRecordEntries unauthorized (assuming recordID is known)
	// To get a recordID for this, we'd need to iterate or find it. For simplicity, let's assume it's "rec_1" if it was the first.
	// However, the mock GetMedicalRecord already blocks, so we need a valid recordID.
	// Let's find the record ID from the service's internal map (for test setup only).
	var recordID string
	for _, rec := range service.Records {
		if rec.PatientID == patientID {
			recordID = rec.RecordID
			break
		}
	}
	if recordID == "" {
		t.Fatal("Setup error: could not find recordID for patient_sec to test list entries")
	}
	
	service.UnauthorizedAccess = true // ensure it's set
	_, err = service.ListRecordEntries(recordID, time.Time{}, time.Time{}, unauthorizedUser)
	if err == nil {
		t.Fatal("Expected error when LISTING entries due to unauthorized access, got nil")
	}
	mrError, ok = err.(*MedicalRecordError)
	if !ok || mrError.StatusCode != 403 {
		t.Fatalf("Expected MedicalRecordError with status 403 on LIST, got %v", err)
	}
}
