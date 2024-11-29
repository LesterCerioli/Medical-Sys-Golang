package main

import (
	"medical-sas-api/controllers"
	"medical-sas-api/models"
	"medical-sas-api/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	dsn := "host=localhost user=youruser password=yourpassword dbname=yourdbname port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database")
	}

	db.AutoMigrate(&models.Patient{})

	organizationService := &services.OrganizationService{DB: db}
	userService := &services.UserService{DB: db}
	appointmentService := &services.AppointmentService{DB: db}
	patientService := &services.PatientService{DB: db}
	fileService := &services.LocalFileService{}

	organizationController := &controllers.OrganizationController{Service: organizationService}
	userController := &controllers.UserController{Service: userService}
	patientController := &controllers.PatientController{PatientService: patientService}
	appointmentController := &controllers.AppointmentController{Service: appointmentService}
	fileController := controllers.NewFileController(fileService)

	app := fiber.New()

	app.Post("/organizations", organizationController.CreateOrganization)
	app.Post("/users", userController.CreateUser)
	app.Post("/patients", patientController.CreatePatient)
	app.Get("/patients/:cpf", patientController.GetPatientByCPF)
	app.Post("/appointments", appointmentController.CreateAppointment)
	app.Get("/appointments/:id", appointmentController.GetAppointmentByID)

	app.Post("/upload", fileController.UploadFileHandler)

	app.Get("/swagger/*", swagger.HandlerDefault)

	app.Listen(":3033")
}
