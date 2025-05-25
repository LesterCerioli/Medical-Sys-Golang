package initializers

import (
	"log"
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"
	"os" // Added for os.Getenv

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

	// Load AuthTokenService configuration from environment variables
	jwtSecretKey := os.Getenv("JWT_SECRET")
	authClientID := os.Getenv("AUTH_CLIENT_ID")
	authClientSecret := os.Getenv("AUTH_CLIENT_SECRET")

	// Note: NewAuthTokenService itself will validate these values (e.g., jwtSecretKey length, presence of ID/secret)
	// and return an error if they are not satisfactory.
	authTokenService, err := implementations.NewAuthTokenService(sqlDB, jwtSecretKey, authClientID, authClientSecret)
	if err != nil {
		log.Fatalf("Failed to initialize AuthTokenService: %v", err)
	}
	log.Println("AuthTokenService initialized successfully.")

	log.Println("All services initialized successfully.")

	return &Services{
		OrganizationService: organizationService,
		UserService:         userService,
		PatientService:      patientService,
		AppointmentService:  appointmentService,
		DoctorService:       doctorService,
		LogService:          logServiceImpl,
		AuthTokenService:    authTokenService,
		SubscriptionService: subscriptionService,
	}
}
