package initializers

import (
	"medical-sas-api/services"

	"gorm.io/gorm"
)

type Services struct {
	OrganizationService *services.OrganizationService
	UserService         *services.UserService
	PatientService      *services.PatientService
	AppointmentService  *services.AppointmentService
}

func InitServices(db *gorm.DB) *Services {
	return &Services{
		OrganizationService: &services.OrganizationService{DB: db},
		UserService:         &services.UserService{DB: db},
		PatientService:      &services.PatientService{DB: db},
		AppointmentService:  &services.AppointmentService{DB: db},
	}
}
