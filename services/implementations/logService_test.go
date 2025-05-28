package implementations

import (
	"fmt"
	"testing"
	"time"
	"strings"
	// "errors" // Can be used if needed
)

// --- Log Level Definitions ---
type LogLevel string

const (
	LevelInfo    LogLevel = "INFO"
	LevelWarning LogLevel = "WARNING"
	LevelError   LogLevel = "ERROR"
	LevelDebug   LogLevel = "DEBUG" // Adding debug for completeness
	LevelFatal   LogLevel = "FATAL" // For more critical errors
)

var SupportedLogLevels = map[LogLevel]bool{
	LevelInfo:    true,
	LevelWarning: true,
	LevelError:   true,
	LevelDebug:   true,
	LevelFatal:   true,
}

// --- Mock Data Structures ---

// LogEntry represents a simplified log entry model for testing.
type LogEntry struct {
	ID          string
	Timestamp   time.Time
	Level       LogLevel
	ServiceName string
	Message     string
	Details     map[string]interface{} // For structured logging details
}

// MockLogService is a mock implementation of LogService.
type MockLogService struct {
	LogEntries         []LogEntry        // In-memory store for log entries
	ShouldError        bool              // Generic error flag for some tests
	DestinationError   bool              // Simulate error writing to destination
	MaxMessageSize     int               // Simulate max message size limit
	NextID             int               // Simple ID generator
	LogOutput          *strings.Builder  // Simulate writing to an output destination
}

// Custom error type for more specific error messages.
type LogError struct {
	Message    string
	StatusCode int // e.g., 400 for bad request, 500 for internal server error
}

func (e *LogError) Error() string {
	return e.Message
}

// --- Mock Service Methods ---

func NewMockLogService() *MockLogService {
	return &MockLogService{
		LogEntries:     make([]LogEntry, 0),
		NextID:         1,
		MaxMessageSize: 1024, // Default max message size for tests
		LogOutput:      new(strings.Builder),
	}
}

func (m *MockLogService) generateID() string {
	id := fmt.Sprintf("log_%d", m.NextID)
	m.NextID++
	return id
}

// Log simulates creating and storing a log entry.
func (m *MockLogService) Log(level LogLevel, serviceName, message string, details map[string]interface{}) (*LogEntry, error) {
	if m.ShouldError {
		return nil, &LogError{Message: "Generic service error during logging", StatusCode: 500}
	}
	if !SupportedLogLevels[level] {
		return nil, &LogError{Message: fmt.Sprintf("Invalid log level: %s", level), StatusCode: 400}
	}
	if serviceName == "" {
		return nil, &LogError{Message: "Service name cannot be empty", StatusCode: 400}
	}
	if message == "" {
		return nil, &LogError{Message: "Log message cannot be empty", StatusCode: 400}
	}
	if m.MaxMessageSize > 0 && len(message) > m.MaxMessageSize {
		return nil, &LogError{Message: fmt.Sprintf("Message exceeds maximum size of %d characters", m.MaxMessageSize), StatusCode: 400}
	}
	if m.DestinationError {
		// Simulate failure to write to destination but still return an error
		return nil, &LogError{Message: "Failed to write log to destination", StatusCode: 503} // 503 Service Unavailable
	}

	entry := LogEntry{
		ID:          m.generateID(),
		Timestamp:   time.Now(),
		Level:       level,
		ServiceName: serviceName,
		Message:     message,
		Details:     details,
	}
	m.LogEntries = append(m.LogEntries, entry)
	
	// Simulate writing to a log output
	logLine := fmt.Sprintf("[%s] %s (%s): %s %v\n", entry.Timestamp.Format(time.RFC3339), entry.Level, entry.ServiceName, entry.Message, entry.Details)
	m.LogOutput.WriteString(logLine)

	return &entry, nil
}

// GetLogsFilter allows specifying filter criteria for retrieving logs.
type GetLogsFilter struct {
	Level       LogLevel
	ServiceName string
	StartDate   time.Time
	EndDate     time.Time
}

// GetLogs simulates retrieving log entries based on filters.
func (m *MockLogService) GetLogs(filter GetLogsFilter) ([]*LogEntry, error) {
	if m.ShouldError {
		return nil, &LogError{Message: "Service unavailable when retrieving logs", StatusCode: 500}
	}
	if !filter.StartDate.IsZero() && !filter.EndDate.IsZero() && filter.StartDate.After(filter.EndDate) {
		return nil, &LogError{Message: "Start date cannot be after end date", StatusCode: 400}
	}
	// Simulate invalid date format error if a specific format was expected but not met
	// (Here, time.Time handles it, but a string input might need parsing and validation)
	if filter.Level != "" && !SupportedLogLevels[filter.Level] {
         return nil, &LogError{Message: fmt.Sprintf("Invalid log level in filter: %s", filter.Level), StatusCode: 400}
    }


	var results []*LogEntry
	for i := range m.LogEntries {
		entry := m.LogEntries[i] // Make a copy or use index to get pointer
		match := true
		if filter.Level != "" && entry.Level != filter.Level {
			match = false
		}
		if filter.ServiceName != "" && entry.ServiceName != filter.ServiceName {
			match = false
		}
		if !filter.StartDate.IsZero() && entry.Timestamp.Before(filter.StartDate) {
			match = false
		}
		if !filter.EndDate.IsZero() && entry.Timestamp.After(filter.EndDate) {
			match = false
		}
		if match {
			results = append(results, &m.LogEntries[i])
		}
	}
	return results, nil
}

// SimulateLogRotation is a placeholder for testing log rotation.
// In a real scenario, this would involve checking file sizes, dates, or mock file system interactions.
func (m *MockLogService) SimulateLogRotation(maxEntries int) (int, error) {
	if m.ShouldError {
		return 0, &LogError{Message: "Error during log rotation simulation", StatusCode: 500}
	}
	if maxEntries < 0 {
		return 0, &LogError{Message: "maxEntries for rotation cannot be negative", StatusCode: 400}
	}
	
	rotatedCount := 0
	if len(m.LogEntries) > maxEntries {
		rotatedCount = len(m.LogEntries) - maxEntries
		m.LogEntries = m.LogEntries[rotatedCount:] // Keep only the newest maxEntries
		m.LogOutput.Reset() // Simulate the old log file being archived
		// Re-populate LogOutput with current entries for consistency in other tests
		for _, entry := range m.LogEntries {
			logLine := fmt.Sprintf("[%s] %s (%s): %s %v\n", entry.Timestamp.Format(time.RFC3339), entry.Level, entry.ServiceName, entry.Message, entry.Details)
			m.LogOutput.WriteString(logLine)
		}
	}
	return rotatedCount, nil
}


// --- Positive Test Scenarios ---

func TestLog_Success_DifferentLevels(t *testing.T) {
	service := NewMockLogService()
	testCases := []LogLevel{LevelInfo, LevelWarning, LevelError, LevelDebug, LevelFatal}
	serviceName := "TestService"
	message := "This is a test log message."

	for _, level := range testCases {
		t.Run(string(level), func(t *testing.T) {
			entry, err := service.Log(level, serviceName, message, nil)
			if err != nil {
				t.Fatalf("Expected no error logging at level %s, got %v", level, err)
			}
			if entry == nil {
				t.Fatal("Expected log entry, got nil")
			}
			if entry.Level != level {
				t.Errorf("Expected log level %s, got %s", level, entry.Level)
			}
			if entry.ServiceName != serviceName {
				t.Errorf("Expected service name %s, got %s", serviceName, entry.ServiceName)
			}
			if !strings.Contains(service.LogOutput.String(), message) {
				t.Errorf("Expected message '%s' in LogOutput, but not found. Output: %s", message, service.LogOutput.String())
			}
		})
	}
	if len(service.LogEntries) != len(testCases) {
		t.Errorf("Expected %d log entries, got %d", len(testCases), len(service.LogEntries))
	}
}

func TestGetLogs_Success_WithFilters(t *testing.T) {
	service := NewMockLogService()
	now := time.Now()
	service.Log(LevelInfo, "AuthService", "User login", map[string]interface{}{"userID": "user1"})
	time.Sleep(10 * time.Millisecond) // Ensure distinct timestamps
	service.Log(LevelError, "PaymentService", "Payment failed", map[string]interface{}{"error": "insufficient_funds"})
	time.Sleep(10 * time.Millisecond)
	service.Log(LevelInfo, "AuthService", "User logout", map[string]interface{}{"userID": "user1"})

	// Filter by Level
	infoLogs, err := service.GetLogs(GetLogsFilter{Level: LevelInfo})
	if err != nil {
		t.Fatalf("Error getting INFO logs: %v", err)
	}
	if len(infoLogs) != 2 {
		t.Errorf("Expected 2 INFO logs, got %d", len(infoLogs))
	}

	// Filter by ServiceName
	authLogs, err := service.GetLogs(GetLogsFilter{ServiceName: "AuthService"})
	if err != nil {
		t.Fatalf("Error getting AuthService logs: %v", err)
	}
	if len(authLogs) != 2 {
		t.Errorf("Expected 2 AuthService logs, got %d", len(authLogs))
	}

	// Filter by Date Range (should include all three)
	dateFilteredLogs, err := service.GetLogs(GetLogsFilter{StartDate: now.Add(-time.Second), EndDate: time.Now().Add(time.Second)})
	if err != nil {
		t.Fatalf("Error getting logs by date range: %v", err)
	}
	if len(dateFilteredLogs) != 3 {
		t.Errorf("Expected 3 logs in date range, got %d", len(dateFilteredLogs))
	}
}

func TestLog_SuccessfulCreationWithDetails(t *testing.T) {
	service := NewMockLogService()
	details := map[string]interface{}{"userID": "user123", "action": "create_post"}
	entry, err := service.Log(LevelInfo, "PostService", "User created a new post", details)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if entry == nil {
		t.Fatal("Expected log entry, got nil")
	}
	if entry.Details["userID"] != "user123" {
		t.Errorf("Expected detail 'userID' to be 'user123', got %v", entry.Details["userID"])
	}
	if !strings.Contains(service.LogOutput.String(), "user123") {
		t.Error("Expected details to be in the log output string")
	}
}

func TestLog_OutputToCorrectDestination(t *testing.T) {
	service := NewMockLogService()
	serviceName := "OrderService"
	message := "Order #12345 processed successfully."
	
	_, err := service.Log(LevelInfo, serviceName, message, nil)
	if err != nil {
		t.Fatalf("Failed to log: %v", err)
	}

	output := service.LogOutput.String()
	if !strings.Contains(output, string(LevelInfo)) {
		t.Errorf("Log output does not contain log level. Output: %s", output)
	}
	if !strings.Contains(output, serviceName) {
		t.Errorf("Log output does not contain service name. Output: %s", output)
	}
	if !strings.Contains(output, message) {
		t.Errorf("Log output does not contain message. Output: %s", output)
	}
}

func TestLog_SimulateLogRotation_Success(t *testing.T) {
	service := NewMockLogService()
	for i := 0; i < 10; i++ {
		service.Log(LevelInfo, "TestRotate", fmt.Sprintf("Log entry %d", i+1), nil)
	}
	
	maxEntries := 5
	rotatedCount, err := service.SimulateLogRotation(maxEntries)
	if err != nil {
		t.Fatalf("Error during log rotation simulation: %v", err)
	}
	if rotatedCount != (10 - maxEntries) {
		t.Errorf("Expected %d entries to be rotated, got %d", (10-maxEntries), rotatedCount)
	}
	if len(service.LogEntries) != maxEntries {
		t.Errorf("Expected %d log entries after rotation, got %d", maxEntries, len(service.LogEntries))
	}
	// Check if the oldest entries are gone
	if !strings.Contains(service.LogEntries[0].Message, "Log entry 6") {
		t.Errorf("Expected first remaining log to be 'Log entry 6', got '%s'", service.LogEntries[0].Message)
	}
    if !strings.Contains(service.LogOutput.String(), "Log entry 6") {
        t.Errorf("Expected LogOutput to contain 'Log entry 6' after rotation, got: %s", service.LogOutput.String())
    }
    // Log the content of LogOutput for debugging
    t.Logf("LogOutput content after rotation and re-population: %s", service.LogOutput.String())
    // Check for "Log entry 1" followed by " map[]" to distinguish from "Log entry 10"
    if strings.Contains(service.LogOutput.String(), "Log entry 1 map[]") { 
        t.Errorf("Expected LogOutput to not contain 'Log entry 1 map[]' after rotation, got: %s", service.LogOutput.String())
    }
}


// --- Negative Test Scenarios ---

func TestLog_InvalidLogLevel(t *testing.T) {
	service := NewMockLogService()
	_, err := service.Log(LogLevel("INVALID_LEVEL"), "TestService", "Test message", nil)

	if err == nil {
		t.Fatal("Expected error for invalid log level, got nil")
	}
	logErr, ok := err.(*LogError)
	if !ok {
		t.Fatalf("Expected LogError, got %T", err)
	}
	if logErr.StatusCode != 400 {
		t.Errorf("Expected status code 400, got %d. Error: %s", logErr.StatusCode, logErr.Message)
	}
}

func TestGetLogs_InvalidDateRange(t *testing.T) {
	service := NewMockLogService()
	now := time.Now()
	_, err := service.GetLogs(GetLogsFilter{StartDate: now, EndDate: now.Add(-24 * time.Hour)}) // Start date after end date

	if err == nil {
		t.Fatal("Expected error for invalid date range, got nil")
	}
	logErr, ok := err.(*LogError)
	if !ok {
		t.Fatalf("Expected LogError, got %T", err)
	}
	if logErr.StatusCode != 400 {
		t.Errorf("Expected status code 400, got %d. Error: %s", logErr.StatusCode, logErr.Message)
	}
}

func TestLog_MessageTooLarge(t *testing.T) {
	service := NewMockLogService()
	service.MaxMessageSize = 10 // Set a small max size for testing
	longMessage := "This message is definitely longer than ten characters."

	_, err := service.Log(LevelInfo, "TestService", longMessage, nil)
	if err == nil {
		t.Fatal("Expected error for message too large, got nil")
	}
	logErr, ok := err.(*LogError)
	if !ok {
		t.Fatalf("Expected LogError, got %T", err)
	}
	if logErr.StatusCode != 400 {
		t.Errorf("Expected status code 400, got %d. Error: %s", logErr.StatusCode, logErr.Message)
	}
}

func TestLog_DestinationUnavailable(t *testing.T) {
	service := NewMockLogService()
	service.DestinationError = true // Simulate destination error

	_, err := service.Log(LevelError, "CriticalService", "Cannot write this log!", nil)
	if err == nil {
		t.Fatal("Expected error for destination unavailable, got nil")
	}
	logErr, ok := err.(*LogError)
	if !ok {
		t.Fatalf("Expected LogError, got %T", err)
	}
	if logErr.StatusCode != 503 {
		t.Errorf("Expected status code 503 (Service Unavailable), got %d. Error: %s", logErr.StatusCode, logErr.Message)
	}
	// Even if destination fails, the mock might still store it in memory, or not.
	// For this mock, we assume it doesn't get added to LogEntries if DestinationError is true.
	if len(service.LogEntries) > 0 {
		t.Error("Expected no log entries to be stored if destination is unavailable.")
	}
}

func TestLog_MissingMandatoryFields(t *testing.T) {
	service := NewMockLogService()

	// Missing ServiceName
	_, err := service.Log(LevelInfo, "", "Message without service name", nil)
	if err == nil {
		t.Fatal("Expected error for missing service name, got nil")
	}
	logErr, ok := err.(*LogError)
	if !ok || logErr.StatusCode != 400 || !strings.Contains(logErr.Message, "Service name cannot be empty") {
		t.Fatalf("Expected 400 error for missing service name, got %v", err)
	}

	// Missing Message
	_, err = service.Log(LevelInfo, "TestService", "", nil)
	if err == nil {
		t.Fatal("Expected error for missing message, got nil")
	}
	logErr, ok = err.(*LogError)
	if !ok || logErr.StatusCode != 400 || !strings.Contains(logErr.Message, "Log message cannot be empty") {
		t.Fatalf("Expected 400 error for missing message, got %v", err)
	}
}
