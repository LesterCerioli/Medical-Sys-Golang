package cmd

import (
	"medical-sas-api/controllers"
	"medical-sas-api/initializers" // Módulo para inicializar serviços, banco de dados, etc.

	_ "medical-sas-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"
)

func main() {
	// Inicializar banco de dados e serviços
	db := initializers.InitDB()
	services := initializers.InitServices(db)

	// Criar instâncias de controladores
	organizationController := controllers.NewOrganizationController(services.OrganizationService)
	userController := controllers.NewUserController(services.UserService)
	patientController := controllers.NewPatientController(services.PatientService)
	appointmentController := controllers.NewAppointmentController(services.AppointmentService)

	// Configurar Fiber
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Definir rotas
	app.Post("/organizations", organizationController.CreateOrganization)
	app.Post("/users", userController.CreateUser)
	app.Post("/patients", patientController.CreatePatient)
	app.Get("/patients/:cpf", patientController.GetPatientByCPF)
	app.Post("/appointments", appointmentController.CreateAppointment)
	app.Get("/appointments/:id", appointmentController.GetAppointmentByID)

	// Rotas para Swagger
	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Get("/swagger/doc.json", swagger.New())

	// Iniciar o servidor
	app.Listen(":3033")
}
