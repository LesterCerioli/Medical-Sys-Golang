package cmd

import (
	"medical-sas-api/controllers"
	_ "medical-sas-api/docs"
	"medical-sas-api/models"
	"medical-sas-api/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	dsn := "host=localhost user=postgres dbname=sla sslmode=disable password=1234"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database")
	}

	db.AutoMigrate(&models.Patient{})

	organizationService := &services.OrganizationService{DB: db}
	userService := &services.UserService{DB: db}
	appointmentService := &services.AppointmentService{DB: db}
	patientService := &services.PatientService{DB: db}
	//fileService := &services.LocalFileService{}

	organizationController := &controllers.OrganizationController{Service: organizationService}
	userController := &controllers.UserController{Service: userService}
	patientController := &controllers.PatientController{PatientService: patientService}
	appointmentController := &controllers.AppointmentController{Service: appointmentService}
	//fileController := controllers.NewFileController(fileService)

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",                                           // Permitir todas as origens
		AllowMethods: "GET,POST,PUT,DELETE",                         // Métodos permitidos
		AllowHeaders: "Origin, Content-Type, Accept, Authorization", // Cabeçalhos permitidos
	}))

	app.Post("/organizations", organizationController.CreateOrganization)
	app.Post("/users", userController.CreateUser)
	app.Post("/patients", patientController.CreatePatient)
	app.Get("/patients/:cpf", patientController.GetPatientByCPF)
	app.Post("/appointments", appointmentController.CreateAppointment)
	app.Get("/appointments/:id", appointmentController.GetAppointmentByID)

	app.Get("/swagger/*", swagger.HandlerDefault) // Rota para o Swagger UI

	app.Get("/swagger/doc.json", swagger.New())

	//app.Post("/upload", fileController.UploadFileHandler)

	app.Listen(":3033")
}
