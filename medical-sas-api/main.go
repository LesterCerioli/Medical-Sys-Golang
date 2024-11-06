package main

import (
	"medical-sas-api/controllers"
	"medical-sas-api/models"
	"medical-sas-api/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Database connection
	dsn := "host=localhost user=youruser password=yourpassword dbname=yourdbname port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database")
	}

	// Auto migrate models
	db.AutoMigrate(&models.Organization{}, &models.User{}, &models.Patient{}, &models.Appointment{})

	// Initialize services
	organizationService := &services.OrganizationService{DB: db}
	userService := &services.UserService{DB: db}
	patientService := &services.PatientService{DB: db}
	appointmentService := &services.AppointmentService{DB: db}

	// Initialize controllers
	organizationController := &controllers.OrganizationController{Service: organizationService}
	userController := &controllers.UserController{Service: userService}
	patientController := &controllers.PatientController{Service: patientService}
	appointmentController := &controllers.AppointmentController{Service: appointmentService}

	// Set up Fiber app
	app := fiber.New()

	// Define routes
	app.Post("/organizations", organizationController.CreateOrganization)

	app.Post("/users", userController.CreateUser)

	app.Post("/patients", patientController.CreatePatient)
	app.Get("/patients/:id", patientController.GetPatientByID)

	app.Post("/appointments", appointmentController.CreateAppointment)
	app.Get("/appointments/:id", appointmentController.GetAppointmentByID)

	// Start server
	app.Listen(":3033")
}
