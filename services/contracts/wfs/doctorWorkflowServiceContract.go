package contracts

import "github.com/google/uuid"

type DoctorWorkflowServiceContract interface {
	HandleDoctorCreated(doctorID uuid.UUID, fullName string) error
	HandleDoctorUpdated(doctorID uuid.UUID, updatedFields map[string]interface{}) error
}
