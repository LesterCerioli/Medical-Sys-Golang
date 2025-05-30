package initializers

import (
	"log"
	"medical-sas-api/infra/repositories"
	"medical-sas-api/services/contracts"
	"medical-sas-api/services/implementations"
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
	MedicalRecordService contracts.MedicalRecordServiceContract
}

func InitServices(db *gorm.DB) *Services {
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get SQL DB: %v", err)
	}
	log.Println("Initializing services...")

	// Initialize all repositories first
	organizationRepo := repositories.NewOrganizationRepository(db)
	userRepo := repositories.NewUserRepository(db)
	patientRepo := repositories.NewPatientRepository(db)
	appointmentRepo := repositories.NewAppointmentRepository(db)
	doctorRepo := repositories.NewDoctorRepository(db)
	logRepo := repositories.NewLogRepository(db) 
	subscriptionRepo := repositories.NewSubscriptionRepository(db)
	medicalRecordRepo := repositories.NewMedicalRecordRepository(db)
	historyMedicalRepo := repositories.NewHistoryMedicalRepository(db)

	log.Println("All repositories initialized successfully")

	// Initialize services with their dependencies
	organizationService := implementations.NewOrganizationService(organizationRepo, db)
	userService := implementations.NewUserService(userRepo)
	patientService := implementations.NewPatientService(patientRepo)
	appointmentService := implementations.NewAppointmentService(appointmentRepo)
	doctorService := implementations.NewDoctorService(doctorRepo)
	logService := implementations.NewLogService(logRepo) 
	subscriptionService := implementations.NewSubscriptionService(subscriptionRepo)
	authTokenService, err := implementations.NewAuthTokenService(sqlDB)
	if err != nil {
		log.Fatalf("Failed to initialize AuthTokenService: %v", err)
	}
	medicalRecordService := implementations.NewMedicalRecordService(
		db,
		medicalRecordRepo,
		historyMedicalRepo,
		patientRepo,
	)

	log.Println("All services initialized successfully")

	return &Services{
		OrganizationService: organizationService,
		UserService:         userService,
		PatientService:      patientService,
		AppointmentService:  appointmentService,
		DoctorService:       doctorService,
		LogService:          logService, 
		AuthTokenService:    authTokenService,
		SubscriptionService: subscriptionService,
		MedicalRecordService: medicalRecordService,
	}
}