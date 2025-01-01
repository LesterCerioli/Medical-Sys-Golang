package wfs

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
)

type DoctorWorkflowService struct {
	AppointmentServiceURL string
}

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

	data, err := json.Marshal(payload)
	if err != nil {
		log.Println("Failed to marshal payload:", err)
		return err
	}

	resp, err := http.Post(d.AppointmentServiceURL+"/api/doctors", "application/json", bytes.NewBuffer(data))
	if err != nil {
		log.Println("Failed to send request to appointment service:", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Appointment service returned status code %d\n", resp.StatusCode)
		return err
	}

	log.Printf("Successfully notified appointment service about doctor ID %s\n", doctorID)
	return nil
}

// HandleDoctorUpdated processes the event of doctor update
func (d *DoctorWorkflowService) HandleDoctorUpdated(doctorID uuid.UUID, updatedFields map[string]interface{}) error {
	payload := map[string]interface{}{
		"id":     doctorID,
		"fields": updatedFields,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Println("Failed to marshal payload:", err)
		return err
	}

	resp, err := http.Post(d.AppointmentServiceURL+"/api/doctors/update", "application/json", bytes.NewBuffer(data))
	if err != nil {
		log.Println("Failed to send update request to appointment service:", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Appointment service returned status code %d\n", resp.StatusCode)
		return err
	}

	log.Printf("Successfully notified appointment service about doctor update for ID %s\n", doctorID)
	return nil
}
