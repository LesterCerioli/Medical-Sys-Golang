package initializers

import (
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"

	"gorm.io/gorm"
)

type Services struct {
	OrganizationService contracts.OrganizationServiceContract
	UserService         contracts.UserSrviceContract
	PatientService      contracts.PatientContractService
	AppointmentService  contracts.AppointmentServiceContract
}

func InitServices(db *gorm.DB) *Services {
	return &Services{
		OrganizationService: implementations.NewOrganizationService(db),
		UserService:         implementations.NewUserService(db),
		PatientService:      implementations.NewPatientService(db),
		AppointmentService:  implementations.NewAppointmentService(db),
	}
}
