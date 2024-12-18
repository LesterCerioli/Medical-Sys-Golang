package cmd

import (
	"medical-sas-api/controllers"
	"medical-sas-api/initializers"
	"medical-sas-api/services/implementations"

	_ "medical-sas-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"
)

func initializeRoutes(app *fiber.App, services *initializers.Services) {

	organizationController := controllers.NewOrganizationController(services.OrganizationService)
	userService := implementations.NewUserService() // Inicializa UserService
	userController := controllers.NewUserController(userService)
	patientController := controllers.NewPatientController(services.PatientService)
	appointmentController := controllers.NewAppointmentController(services.AppointmentService)

	app.Post("/organizations", organizationController.CreateOrganization)  // POST - Create Organization
	app.Get("/organizations/cnpj/:cnpj", organizationController.GetByCNPJ) // GET - Get Organization by CNPJ
	app.Get("/organizations/name/:name", organizationController.GetByName) // GET - Get Organization by Name

	app.Post("/users", userController.CreateUser)                      // POST - Create User
	app.Get("/users/email/:email", userController.GetByEmail)          // GET - Get User by Email
	app.Get("/users/name/:name", userController.GetByName)             // GET - Get User by Name
	app.Get("/users/dates", userController.GetByCreatedAtAndUpdatedAt) // GET - Get Users by CreatedAt and UpdatedAt

	app.Post("/patients", patientController.CreatePatient)       // POST - Create Patient
	app.Get("/patients/:cpf", patientController.GetPatientByCPF) // GET - Get Patient by CPF

	app.Post("/appointments", appointmentController.CreateAppointment)

	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Get("/swagger/doc.json", swagger.New())
}

func configureMiddleware(app *fiber.App) {

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	app.Use(logger.New())
}

func main() {

	db := initializers.InitialDB()
	services := initializers.InitServices(db)

	app := fiber.New()

	configureMiddleware(app)

	initializeRoutes(app, services)

	println("Server is running on http://localhost:3033")

	if err := app.Listen(":3033"); err != nil {
		panic(err)
	}
}
