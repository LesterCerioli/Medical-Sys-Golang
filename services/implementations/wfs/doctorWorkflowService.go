package implementations

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
)

// DoctorWorkflowService implements the DoctorWfsServiceContract interface
type DoctorWorkflowService struct {
	AppointmentServiceURL string
}

// NewDoctorWorkflowService creates a new instance of DoctorWorkflowService
func NewDoctorWorkflowService(appointmentServiceURL string) *DoctorWorkflowService {
	return &DoctorWorkflowService{
		AppointmentServiceURL: appointmentServiceURL,
	}
}

// HandleDoctorCreated processes the event of doctor creation
func (d *DoctorWorkflowService) HandleDoctorCreated(doctorID uuid.UUID, fullName string) error {
	payload := map[string]interface{}{
		"id":   doctorID,
		"name": fullName,
	}

	if err := d.sendRequest("/api/doctors", payload); err != nil {
		return fmt.Errorf("error handling doctor creation: %w", err)
	}

	log.Printf("Successfully notified appointment service about doctor creation with ID %s\n", doctorID)
	return nil
}

// HandleDoctorUpdated processes the event of doctor update
func (d *DoctorWorkflowService) HandleDoctorUpdated(doctorID uuid.UUID, updatedFields map[string]interface{}) error {
	payload := map[string]interface{}{
		"id":     doctorID,
		"fields": updatedFields,
	}

	if err := d.sendRequest("/api/doctors/update", payload); err != nil {
		return fmt.Errorf("error handling doctor update: %w", err)
	}

	log.Printf("Successfully notified appointment service about doctor update for ID %s\n", doctorID)
	return nil
}

// sendRequest is a helper method to send HTTP POST requests
func (d *DoctorWorkflowService) sendRequest(endpoint string, payload map[string]interface{}) error {
	// Marshal the payload into JSON
	data, err := json.Marshal(payload)
	if err != nil {
		log.Println("Failed to marshal payload:", err)
		return err
	}

	// Send the POST request
	resp, err := http.Post(d.AppointmentServiceURL+endpoint, "application/json", bytes.NewBuffer(data))
	if err != nil {
		log.Println("Failed to send request:", err)
		return err
	}
	defer resp.Body.Close()

	// Check the response status code
	if resp.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("service returned status code %d", resp.StatusCode)
		log.Println(errMsg)
		return errors.New(errMsg)
	}

	return nil
}
