package wfs

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// --- Workflow States and Steps ---

type WorkflowState string

const (
	StateNotStarted           WorkflowState = "NotStarted"
	StateApplicationPending   WorkflowState = "ApplicationPending"   // Doctor initiated, basic info submitted
	StateDocumentsRequested   WorkflowState = "DocumentsRequested"   // System requests documents
	StateDocumentsSubmitted   WorkflowState = "DocumentsSubmitted"   // Doctor submitted documents
	StateVerificationPending  WorkflowState = "VerificationPending"  // Admin/System is verifying
	StateAwaitingReferences   WorkflowState = "AwaitingReferences"   // If reference checks are a step
	StateReferencesComplete   WorkflowState = "ReferencesComplete"
	StateApproved             WorkflowState = "Approved"
	StateRejected             WorkflowState = "Rejected"
	StateOnboardingComplete   WorkflowState = "OnboardingComplete" // Final active state
)

type WorkflowStep struct {
	Name        string
	Required    bool
	CompletedAt *time.Time
	Data        map[string]interface{} // e.g., {"document_id": "doc123", "verified_by": "adminX"}
}

// DoctorWorkflow represents the state of a doctor's onboarding workflow.
type DoctorWorkflow struct {
	WorkflowID   string
	DoctorID     string // The ID of the doctor this workflow belongs to
	CurrentState WorkflowState
	History      []WorkflowState // Track state transitions
	Steps        map[string]WorkflowStep // StepName -> StepDetails
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Notes        string // Admin notes, rejection reasons etc.
}

// WorkflowActionParams for submitting data or decisions.
type WorkflowActionParams struct {
	DoctorID   string
	StepName   string                 // Optional, for step-specific actions
	Action     string                 // e.g., "submit_documents", "approve_application", "reject_application"
	Data       map[string]interface{} // Documents, verification results, rejection reason
	PerformedBy string                // User/Admin performing the action
}

// MockDoctorWorkflowService simulates workflow operations.
type MockDoctorWorkflowService struct {
	WorkflowsByDoctorID map[string]*DoctorWorkflow // DoctorID -> Workflow
	WorkflowsByWfID     map[string]*DoctorWorkflow // WorkflowID -> Workflow
	Doctors             map[string]bool            // DoctorID -> true (simulates existing doctors)
	ShouldError         bool
	ForceStateError     bool // To simulate inability to transition state
	NextWorkflowID      int
}

// WorkflowError custom error type.
type WorkflowError struct {
	Message    string
	StatusCode int // 400 Bad Request, 403 Forbidden, 404 Not Found, 409 Conflict, 500 Internal
}

func (e *WorkflowError) Error() string { return e.Message }

// --- Mock Service Methods ---

func NewMockDoctorWorkflowService() *MockDoctorWorkflowService {
	return &MockDoctorWorkflowService{
		WorkflowsByDoctorID: make(map[string]*DoctorWorkflow),
		WorkflowsByWfID:     make(map[string]*DoctorWorkflow),
		Doctors:             make(map[string]bool),
		NextWorkflowID:      1,
	}
}

func (m *MockDoctorWorkflowService) generateWfID() string { id := fmt.Sprintf("wf_%d", m.NextWorkflowID); m.NextWorkflowID++; return id }
func (m *MockDoctorWorkflowService) AddMockDoctor(doctorID string) { m.Doctors[doctorID] = true }

func (m *MockDoctorWorkflowService) InitiateOnboarding(doctorID, performedBy string) (*DoctorWorkflow, error) {
	if m.ShouldError { return nil, &WorkflowError{Message: "Service unavailable", StatusCode: 500} }
	if !m.Doctors[doctorID] { return nil, &WorkflowError{Message: fmt.Sprintf("Doctor %s not found", doctorID), StatusCode: 404} }
	if _, exists := m.WorkflowsByDoctorID[doctorID]; exists {
		// Depending on policy, might allow re-initiation if previous was rejected, or not.
		// For this test, assume no re-initiation if any workflow exists.
		return nil, &WorkflowError{Message: fmt.Sprintf("Workflow already exists for doctor %s", doctorID), StatusCode: 409}
	}

	wfID := m.generateWfID()
	now := time.Now()
	wf := &DoctorWorkflow{
		WorkflowID:   wfID,
		DoctorID:     doctorID,
		CurrentState: StateApplicationPending,
		History:      []WorkflowState{StateNotStarted, StateApplicationPending},
		Steps:        make(map[string]WorkflowStep), // Initialize steps map
		CreatedAt:    now,
		UpdatedAt:    now,
		Notes:        fmt.Sprintf("Onboarding initiated by %s", performedBy),
	}
	// Define initial steps (example)
	wf.Steps["SubmitApplicationForm"] = WorkflowStep{Name: "SubmitApplicationForm", Required: true, CompletedAt: &now, Data: map[string]interface{}{"submitted_by": performedBy}}
	wf.Steps["UploadDocuments"] = WorkflowStep{Name: "UploadDocuments", Required: true}
	wf.Steps["VerifyDocuments"] = WorkflowStep{Name: "VerifyDocuments", Required: true}


	m.WorkflowsByDoctorID[doctorID] = wf
	m.WorkflowsByWfID[wfID] = wf
	return wf, nil
}

func (m *MockDoctorWorkflowService) SubmitStepData(params WorkflowActionParams) (*DoctorWorkflow, error) {
	if m.ShouldError { return nil, &WorkflowError{Message: "Service unavailable", StatusCode: 500} }
	
	wf, exists := m.WorkflowsByDoctorID[params.DoctorID]
	if !exists { return nil, &WorkflowError{Message: fmt.Sprintf("Workflow not found for doctor %s", params.DoctorID), StatusCode: 404} }

	if m.ForceStateError { return nil, &WorkflowError{Message: "Cannot process step in current state (forced error)", StatusCode: 400} }

	// Example: Document Submission Logic
	if params.Action == "submit_documents" {
		if wf.CurrentState != StateApplicationPending && wf.CurrentState != StateDocumentsRequested { // Allow submission if pending or explicitly requested
			return nil, &WorkflowError{Message: "Cannot submit documents in current state: " + string(wf.CurrentState), StatusCode: 400}
		}
		if params.Data == nil || params.Data["document_ids"] == nil {
			return nil, &WorkflowError{Message: "Document IDs missing for submission", StatusCode: 400}
		}
		step, stepExists := wf.Steps["UploadDocuments"]
		if !stepExists { return nil, &WorkflowError{Message: "UploadDocuments step not defined in workflow", StatusCode: 500}}
		now := time.Now()
		step.CompletedAt = &now
		step.Data = params.Data
		step.Data["submitted_by"] = params.PerformedBy
		wf.Steps["UploadDocuments"] = step
		
		// Transition state
		wf.CurrentState = StateDocumentsSubmitted
		wf.History = append(wf.History, StateDocumentsSubmitted)
		wf.Notes = fmt.Sprintf("Documents submitted by %s. Files: %v", params.PerformedBy, params.Data["document_ids"])
	} else {
		return nil, &WorkflowError{Message: fmt.Sprintf("Action %s not recognized for SubmitStepData", params.Action), StatusCode: 400}
	}

	wf.UpdatedAt = time.Now()
	return wf, nil
}

func (m *MockDoctorWorkflowService) ProcessDecision(params WorkflowActionParams) (*DoctorWorkflow, error) {
	if m.ShouldError { return nil, &WorkflowError{Message: "Service unavailable", StatusCode: 500} }
	
	wf, exists := m.WorkflowsByDoctorID[params.DoctorID]
	if !exists { return nil, &WorkflowError{Message: fmt.Sprintf("Workflow not found for doctor %s", params.DoctorID), StatusCode: 404} }

	if m.ForceStateError { return nil, &WorkflowError{Message: "Cannot process decision in current state (forced error)", StatusCode: 400} }

	previousState := wf.CurrentState
	var nextState WorkflowState

	switch params.Action {
	case "approve_documents":
		if wf.CurrentState != StateDocumentsSubmitted {
			return nil, &WorkflowError{Message: "Cannot approve documents if not in DocumentsSubmitted state", StatusCode: 400}
		}
		nextState = StateVerificationPending // Or directly to Approved if no more steps
		step, stepExists := wf.Steps["VerifyDocuments"]
		if !stepExists { return nil, &WorkflowError{Message: "VerifyDocuments step not defined", StatusCode: 500}}
		now := time.Now()
		step.CompletedAt = &now
		step.Data = map[string]interface{}{"verified_by": params.PerformedBy, "outcome": "approved"}
		wf.Steps["VerifyDocuments"] = step
		wf.Notes = fmt.Sprintf("Documents approved by %s.", params.PerformedBy)

	case "reject_documents":
		if wf.CurrentState != StateDocumentsSubmitted && wf.CurrentState != StateVerificationPending {
			return nil, &WorkflowError{Message: "Cannot reject documents if not in submitted/pending verification state", StatusCode: 400}
		}
		nextState = StateRejected
		if params.Data == nil || params.Data["rejection_reason"] == "" {
			return nil, &WorkflowError{Message: "Rejection reason required", StatusCode: 400}
		}
		wf.Notes = fmt.Sprintf("Documents rejected by %s. Reason: %s", params.PerformedBy, params.Data["rejection_reason"])
	
	case "approve_application": // Final approval
		// Check if all required steps are complete (simplified check)
		allStepsComplete := true
		for _, step := range wf.Steps {
			if step.Required && step.CompletedAt == nil {
				allStepsComplete = false
				break
			}
		}
		if !allStepsComplete || (wf.CurrentState != StateVerificationPending && wf.CurrentState != StateReferencesComplete) { // Example states for final approval
			return nil, &WorkflowError{Message: "Application cannot be approved: not all steps completed or not in correct state. Current: "+string(wf.CurrentState), StatusCode: 400}
		}
		nextState = StateApproved
		wf.Notes = fmt.Sprintf("Application approved by %s.", params.PerformedBy)
		// Optionally transition to OnboardingComplete if Approved is not the final active state
		// wf.History = append(wf.History, StateApproved, StateOnboardingComplete)
		// wf.CurrentState = StateOnboardingComplete

	case "reject_application": // Final rejection
		nextState = StateRejected
		if params.Data == nil || params.Data["rejection_reason"] == "" {
			return nil, &WorkflowError{Message: "Rejection reason required for application", StatusCode: 400}
		}
		wf.Notes = fmt.Sprintf("Application rejected by %s. Reason: %s", params.PerformedBy, params.Data["rejection_reason"])

	default:
		return nil, &WorkflowError{Message: fmt.Sprintf("Decision action %s not recognized", params.Action), StatusCode: 400}
	}

	wf.CurrentState = nextState
	wf.History = append(wf.History, nextState)
	wf.UpdatedAt = time.Now()
	return wf, nil
}

func (m *MockDoctorWorkflowService) GetWorkflowStatus(doctorID string) (*DoctorWorkflow, error) {
	if m.ShouldError { return nil, &WorkflowError{Message: "Service unavailable", StatusCode: 500} }
	wf, exists := m.WorkflowsByDoctorID[doctorID]
	if !exists { return nil, &WorkflowError{Message: fmt.Sprintf("Workflow not found for doctor %s", doctorID), StatusCode: 404} }
	return wf, nil
}

// --- Positive Test Scenarios ---

func TestInitiateOnboarding_Success(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc123_init_success"
	service.AddMockDoctor(doctorID)

	wf, err := service.InitiateOnboarding(doctorID, "adminUser")
	if err != nil { t.Fatalf("Expected no error, got %v", err) }
	if wf == nil { t.Fatal("Expected workflow object, got nil") }
	if wf.DoctorID != doctorID { t.Errorf("Expected DoctorID %s, got %s", doctorID, wf.DoctorID) }
	if wf.CurrentState != StateApplicationPending { t.Errorf("Expected state %s, got %s", StateApplicationPending, wf.CurrentState) }
	if len(wf.Steps) == 0 { t.Error("Expected initial steps to be defined") }
}

func TestSubmitStepData_Success_DocumentSubmission(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc456_submit_docs"
	service.AddMockDoctor(doctorID)
	service.InitiateOnboarding(doctorID, "system") // Initial state: ApplicationPending

	params := WorkflowActionParams{
		DoctorID: doctorID, Action: "submit_documents", PerformedBy: doctorID,
		Data: map[string]interface{}{"document_ids": []string{"doc_id_1", "doc_id_2"}},
	}
	wf, err := service.SubmitStepData(params)
	if err != nil { t.Fatalf("Expected no error, got %v", err) }
	if wf.CurrentState != StateDocumentsSubmitted { t.Errorf("Expected state %s, got %s", StateDocumentsSubmitted, wf.CurrentState) }
	step := wf.Steps["UploadDocuments"]
	if step.CompletedAt == nil { t.Error("Expected UploadDocuments step to be marked complete") }
	if step.Data["document_ids"] == nil { t.Error("Expected document IDs in step data") }
}

func TestProcessDecision_Success_ApproveApplication(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc789_approve_app"
	service.AddMockDoctor(doctorID)
	wf, _ := service.InitiateOnboarding(doctorID, "system")
	// Simulate completing necessary steps
	wf.CurrentState = StateVerificationPending // Set to a state from which approval is possible
	now := time.Now()
	wf.Steps["UploadDocuments"] = WorkflowStep{Name:"UploadDocuments", Required:true, CompletedAt:&now}
	wf.Steps["VerifyDocuments"] = WorkflowStep{Name:"VerifyDocuments", Required:true, CompletedAt:&now} // Mark as complete for test
	service.WorkflowsByDoctorID[doctorID] = wf // Update mock store

	params := WorkflowActionParams{DoctorID: doctorID, Action: "approve_application", PerformedBy: "adminUser"}
	updatedWf, err := service.ProcessDecision(params)
	if err != nil { t.Fatalf("Expected no error, got %v", err) }
	if updatedWf.CurrentState != StateApproved { t.Errorf("Expected state %s, got %s", StateApproved, updatedWf.CurrentState) }
}

func TestWorkflowTransition_Success_MultipleSteps(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc101_multi_step"
	service.AddMockDoctor(doctorID)

	// 1. Initiate
	wf, _ := service.InitiateOnboarding(doctorID, "adminUser")
	if wf.CurrentState != StateApplicationPending { t.Fatalf("Expected %s, got %s", StateApplicationPending, wf.CurrentState)}

	// 2. Submit Documents
	docParams := WorkflowActionParams{DoctorID: doctorID, Action: "submit_documents", Data: map[string]interface{}{"document_ids": []string{"cert1"}}, PerformedBy: doctorID}
	wf, _ = service.SubmitStepData(docParams)
	if wf.CurrentState != StateDocumentsSubmitted { t.Fatalf("Expected %s, got %s", StateDocumentsSubmitted, wf.CurrentState)}

	// 3. Approve Documents (leads to VerificationPending)
	approveDocsParams := WorkflowActionParams{DoctorID: doctorID, Action: "approve_documents", PerformedBy: "verifierAdmin"}
	wf, _ = service.ProcessDecision(approveDocsParams)
	if wf.CurrentState != StateVerificationPending { t.Fatalf("Expected %s, got %s", StateVerificationPending, wf.CurrentState)}
	
	// 4. Final Approve Application
	finalApproveParams := WorkflowActionParams{DoctorID: doctorID, Action: "approve_application", PerformedBy: "boardAdmin"}
	wf, err := service.ProcessDecision(finalApproveParams)
	if err != nil {t.Fatalf("Final approval failed: %v", err)}
	if wf.CurrentState != StateApproved { t.Fatalf("Expected %s, got %s", StateApproved, wf.CurrentState)}
	if len(wf.History) < 4 { t.Errorf("Expected at least 4 states in history, got %d", len(wf.History))}
}

func TestGetWorkflowStatus_Success(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc112_get_status"
	service.AddMockDoctor(doctorID)
	initiatedWf, _ := service.InitiateOnboarding(doctorID, "system")
	initiatedWf.Notes = "Initial status check." // Add a note

	retrievedWf, err := service.GetWorkflowStatus(doctorID)
	if err != nil { t.Fatalf("Expected no error, got %v", err) }
	if retrievedWf == nil { t.Fatal("Expected workflow status object, got nil") }
	if retrievedWf.WorkflowID != initiatedWf.WorkflowID { t.Errorf("WorkflowID mismatch") }
	if retrievedWf.Notes != "Initial status check." { t.Errorf("Notes mismatch, expected 'Initial status check.', got '%s'", retrievedWf.Notes)}
}


// --- Negative Test Scenarios ---

func TestInitiateOnboarding_Fail_DoctorAlreadyHasWorkflow(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc113_already_exists"
	service.AddMockDoctor(doctorID)
	service.InitiateOnboarding(doctorID, "system") // First initiation

	_, err := service.InitiateOnboarding(doctorID, "system_again") // Second attempt
	if err == nil { t.Fatal("Expected error for existing workflow, got nil") }
	wfError, ok := err.(*WorkflowError)
	if !ok || wfError.StatusCode != 409 { t.Fatalf("Expected WorkflowError status 409, got %v", err) }
}

func TestSubmitStepData_Fail_StepOutOfOrder(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc114_step_out_order"
	service.AddMockDoctor(doctorID)
	wf, _ := service.InitiateOnboarding(doctorID, "system")
	// Workflow is in ApplicationPending. Trying to submit data for a later step or an invalid action.
	// For this mock, SubmitStepData only handles "submit_documents". Let's try that when it's not the right time.
	wf.CurrentState = StateVerificationPending // Manually set to a state where doc submission is not allowed.
	service.WorkflowsByDoctorID[doctorID] = wf


	params := WorkflowActionParams{DoctorID: doctorID, Action: "submit_documents", Data: map[string]interface{}{"doc_ids":[]string{"d1"}}}
	_, err := service.SubmitStepData(params)
	if err == nil { t.Fatal("Expected error for step out of order, got nil") }
	wfError, ok := err.(*WorkflowError)
	if !ok || wfError.StatusCode != 400 { t.Fatalf("Expected WorkflowError status 400, got %v", err) }
	if !strings.Contains(err.Error(), "Cannot submit documents in current state") {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestProcessDecision_Fail_RejectApplicationMissingReason(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc115_reject_no_reason"
	service.AddMockDoctor(doctorID)
	wf, _ := service.InitiateOnboarding(doctorID, "system")
	wf.CurrentState = StateVerificationPending // A state where rejection is possible
	service.WorkflowsByDoctorID[doctorID] = wf

	params := WorkflowActionParams{DoctorID: doctorID, Action: "reject_application", PerformedBy: "adminUser", Data: map[string]interface{}{"rejection_reason": ""}} // Empty reason
	_, err := service.ProcessDecision(params)
	if err == nil { t.Fatal("Expected error for missing rejection reason, got nil") }
	wfError, ok := err.(*WorkflowError)
	if !ok || wfError.StatusCode != 400 { t.Fatalf("Expected WorkflowError status 400, got %v", err) }
	if !strings.Contains(err.Error(), "Rejection reason required") {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestProcessDecision_Fail_ApproveIncompleteApplication(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc116_approve_incomplete"
	service.AddMockDoctor(doctorID)
	wf, _ := service.InitiateOnboarding(doctorID, "system")
	// Keep wf.Steps["UploadDocuments"] as not completed
	wf.CurrentState = StateVerificationPending // Even if in correct state, steps aren't done
	service.WorkflowsByDoctorID[doctorID] = wf

	params := WorkflowActionParams{DoctorID: doctorID, Action: "approve_application", PerformedBy: "adminUser"}
	_, err := service.ProcessDecision(params)
	if err == nil { t.Fatal("Expected error for approving incomplete application, got nil") }
	wfError, ok := err.(*WorkflowError)
	if !ok || wfError.StatusCode != 400 { t.Fatalf("Expected WorkflowError status 400, got %v", err) }
	if !strings.Contains(err.Error(), "not all steps completed") {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestSubmitStepData_Fail_RequiredInfoMissing(t *testing.T) {
	service := NewMockDoctorWorkflowService()
	doctorID := "doc117_missing_info_submit"
	service.AddMockDoctor(doctorID)
	service.InitiateOnboarding(doctorID, "system") // State: ApplicationPending

	params := WorkflowActionParams{DoctorID: doctorID, Action: "submit_documents", PerformedBy: doctorID, Data: map[string]interface{}{"some_other_data": "stuff"}} // Missing "document_ids"
	_, err := service.SubmitStepData(params)
	if err == nil { t.Fatal("Expected error for missing document IDs, got nil") }
	wfError, ok := err.(*WorkflowError)
	if !ok || wfError.StatusCode != 400 { t.Fatalf("Expected WorkflowError status 400, got %v", err) }
	if !strings.Contains(err.Error(), "Document IDs missing") {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}
