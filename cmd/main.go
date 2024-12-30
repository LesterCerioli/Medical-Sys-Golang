package main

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
	// Initialize controllers
	organizationController := controllers.NewOrganizationController(services.OrganizationService)
	userController := controllers.NewUserController(services.UserService)
	patientController := controllers.NewPatientController(services.PatientService)
	appointmentController := controllers.NewAppointmentController(services.AppointmentService)
	authController := controllers.NewAuthController(&implementations.AuthTokenService{})

	// Organization routes
	app.Post("/organizations", organizationController.CreateOrganization)
	app.Get("/organizations/cnpj/:cnpj", organizationController.GetByCNPJ)
	app.Get("/organizations/name/:name", organizationController.GetByName)

	// User routes
	app.Post("/users", userController.CreateUser)             // POST - Create User
	app.Get("/users/email/:email", userController.GetByEmail) // GET - Get User by Email

	// Patient routes
	app.Post("/patients", patientController.CreatePatient)       // POST - Create Patient
	app.Get("/patients/:cpf", patientController.GetPatientByCPF) // GET - Get Patient by CPF

	// Auth routes
	app.Post("/auth/token", authController.GenerateTokenHandler)
	app.Post("/auth/validate", authController.ValidateTokenHandler)

	// Appointment routes
	app.Post("/appointments", appointmentController.CreateAppointment)

	// Swagger documentation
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
	// Initialize database connection
	db := initializers.InitialDB()

	initializers.RunMigrations(db)

	// Initialize services
	services := initializers.InitServices(db)

	// Create a new Fiber app
	app := fiber.New()

	app.Get("/docs/*", swagger.HandlerDefault)

	// Configure middleware
	configureMiddleware(app)

	// Initialize routes
	initializeRoutes(app, services)

	// Start the server
	println("Server is running on http://localhost:3033")
	if err := app.Listen(":3033"); err != nil {
		panic(err)
	}
}
