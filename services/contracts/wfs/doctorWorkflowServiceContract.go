package wfs

import "github.com/google/uuid"

type DoctorWfsServiceContract interface {
	HandleDoctorCreated(doctorID uuid.UUID, fullName string) error
	HandleDoctorUpdated(doctorID uuid.UUID, updatedFields map[string]interface{}) error
}
