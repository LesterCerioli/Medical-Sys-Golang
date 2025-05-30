package initializers

import (
	"log"
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"
	// Import repositories package
	repoImpl "medical-sas-api/infra/repositories"

	"gorm.io/gorm"
)

type Services struct {
	OrganizationService contracts.OrganizationServiceContract
	UserService         contracts.UserServiceContract
	PatientService      contracts.PatientContractService
	AppointmentService  contracts.AppointmentServiceContract
	DoctorService       contracts.DoctorServiceContract
	LogService          contracts.LogServiceContract
	AuthTokenService    *implementations.AuthTokenService
	SubscriptionService contracts.SubscriptionServiceContract
	MedicalRecordService contracts.MedicalRecordServiceContract // Added MedicalRecordService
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

	authTokenService, err := implementations.NewAuthTokenService(sqlDB)
	if err != nil {
		log.Fatalf("Failed to initialize AuthTokenService: %v", err)
	}

	log.Println("All services initialized successfully.")

	// Initialize repositories
	patientRepository := repoImpl.NewPatientRepository(db)
	log.Println("PatientRepository initialized successfully for MedicalRecordService.") // Assuming NewPatientRepository exists
	medicalRecordRepository := repoImpl.NewMedicalRecordRepository(db)
	log.Println("MedicalRecordRepository initialized successfully.")
	historyMedicalRepository := repoImpl.NewHistoryMedicalRepository(db)
	log.Println("HistoryMedicalRepository initialized successfully.")

	// Initialize MedicalRecordService
	medicalRecordService := implementations.NewMedicalRecordService(db, medicalRecordRepository, historyMedicalRepository, patientRepository)
	log.Println("MedicalRecordService initialized successfully.")


	return &Services{
		OrganizationService: organizationService,
		UserService:         userService,
		PatientService:      patientService, // This is PatientContractService, ensure patientRepository is compatible or PatientService provides the contract needed by MedicalRecordService
		AppointmentService:  appointmentService,
		DoctorService:       doctorService,
		LogService:          logServiceImpl,
		AuthTokenService:    authTokenService,
		SubscriptionService: subscriptionService,
		MedicalRecordService: medicalRecordService, // Added MedicalRecordService
	}
}
