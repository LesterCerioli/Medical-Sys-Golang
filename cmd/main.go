package main

import (
	"log"
	"medical-sas-api/controllers"
	"medical-sas-api/initializers"

	_ "medical-sas-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"
	"github.com/joho/godotenv"
)

func initializeRoutes(app *fiber.App, services *initializers.Services) {

	organizationController := controllers.NewOrganizationController(services.OrganizationService)
	userController := controllers.NewUserController(services.UserService)
	patientController := controllers.NewPatientController(services.PatientService)
	appointmentController := controllers.NewAppointmentController(services.AppointmentService)
	authController := controllers.NewAuthController(services.AuthTokenService)

	api := app.Group("/api/v1")

	auth := api.Group("/auth")
	auth.Post("/token", authController.GenerateTokenHandler)    // POST /api/v1/auth/token
	auth.Post("/validate", authController.ValidateTokenHandler) // POST /api/v1/auth/validate

	org := api.Group("/organizations")
	org.Post("/", organizationController.CreateOrganization) // POST /api/v1/organizations
	org.Get("/cnpj/:cnpj", organizationController.GetByCNPJ) // GET /api/v1/organizations/cnpj/:cnpj
	org.Get("/name/:name", organizationController.GetByName) // GET /api/v1/organizations/name/:name

	users := api.Group("/users")
	users.Post("/", userController.CreateUser)            // POST /api/v1/users
	users.Get("/email/:email", userController.GetByEmail) // GET /api/v1/users/email/:email

	patients := api.Group("/patients")
	patients.Post("/", patientController.CreatePatient)      // POST /api/v1/patients
	patients.Get("/:cpf", patientController.GetPatientByCPF) // GET /api/v1/patients/:cpf

	appointments := api.Group("/appointments")
	appointments.Post("/", appointmentController.CreateAppointment) // POST /api/v1/appointments

	app.Get("/swagger/*", swagger.HandlerDefault) // /swagger/index.html
	app.Get("/docs", func(c *fiber.Ctx) error {   // Redirect to Swagger UI
		return c.Redirect("/swagger/index.html")
	})
}

func configureMiddleware(app *fiber.App) {

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path}\n",
	}))
}

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	db := initializers.InitialDB()
	initializers.RunMigrations(db)

	services := initializers.InitServices(db)

	app := fiber.New(fiber.Config{
		AppName: "Medical SAS API v1",
	})

	configureMiddleware(app)

	initializeRoutes(app, services)

	log.Println("🚀 Server is running on http://localhost:3033")
	if err := app.Listen(":3033"); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
