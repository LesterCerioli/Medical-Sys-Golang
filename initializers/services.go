package initializers

import (
	"log"
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"

	"gorm.io/gorm"
)

type Services struct {
	OrganizationService  contracts.OrganizationServiceContract
	UserService          contracts.UserServiceContract
	PatientService       contracts.PatientContractService
	AppointmentService   contracts.AppointmentServiceContract
	DoctorService        contracts.DoctorServiceContract
	LogService           contracts.LogServiceContract
	AuthTokenService     *implementations.AuthTokenService
	SubscriptionService  contracts.SubscriptionServiceContract
	ChargeService        contracts.ChargeServiceContract
	CustomerService      contracts.CustomerServiceContract
	MedicalRecordService contracts.MedicalRecordServiceContract
}

func InitServices(db *gorm.DB) *Services {
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get SQL DB: %v", err)
	}
	log.Println("Initializing services...")

	organizationService := implementations.NewOrganizationService(db)
	log.Println("OrganizationService initialized successfully.")

	userService := implementations.NewUserService(db)
	log.Println("UserService initialized successfully.")

	patientService := implementations.NewPatientService(db)
	log.Println("PatientService initialized successfully.")

	appointmentService := implementations.NewAppointmentService(db)
	log.Println("AppointmentService initialized successfully.")

	doctorService := implementations.NewDoctorService(db)
	log.Println("DoctorService initialized successfully.")

	logServiceImpl := implementations.NewLogServiceImpl(db)
	log.Println("LogService initialized successfully.")

	subscriptionService := implementations.NewSubscriptionService(db)
	log.Println("SubscriptionService initialized successfully.")

	chargeService := implementations.NewChargeService(db)
	log.Println("Charge Service initialized successfully.")

	medicalRecordService := implementations.NewMedicalRecordService(db)
	log.Println("MedicalRecordService initialized successfully.")

	authTokenService, err := implementations.NewAuthTokenService(sqlDB)
	if err != nil {
		log.Fatalf("Failed to initialize AuthTokenService: %v", err)
	}

	log.Println("All services initialized successfully.")

	return &Services{
		OrganizationService:  organizationService,
		UserService:          userService,
		PatientService:       patientService,
		AppointmentService:   appointmentService,
		DoctorService:        doctorService,
		LogService:           logServiceImpl,
		AuthTokenService:     authTokenService,
		SubscriptionService:  subscriptionService,
		ChargeService:        chargeService,
		MedicalRecordService: medicalRecordService,
	}
}
