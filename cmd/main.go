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
	// Initialize controllers
	organizationController := controllers.NewOrganizationController(services.OrganizationService)
	userController := controllers.NewUserController(services.UserService)
	patientController := controllers.NewPatientController(services.PatientService)
	appointmentController := controllers.NewAppointmentController(services.AppointmentService)
	authController := controllers.NewAuthController(services.AuthTokenService)
	doctorController := controllers.NewDoctorController(services.DoctorService)

	// API v1 grouping
	api := app.Group("/api/v1")

	// JWT Middleware
	jwtMiddleware := func(c *fiber.Ctx) error {
		// Exclude specific paths from JWT authentication
		excludedPaths := []string{
			"/api/v1/auth/token",
			"/api/v1/auth/validate",
		}
		for _, p := range excludedPaths {
			if c.Path() == p {
				return c.Next()
			}
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing or malformed JWT"})
		}

		// Expecting "Bearer <token>"
		const bearerSchema = "Bearer "
		if len(authHeader) <= len(bearerSchema) || authHeader[:len(bearerSchema)] != bearerSchema {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing or malformed JWT"})
		}
		tokenString := authHeader[len(bearerSchema):]

		claims, err := services.AuthTokenService.ValidateToken(tokenString)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired JWT"})
		}

		// Store claims in context for downstream handlers if needed
		c.Locals("userClaims", claims)
		return c.Next()
	}

	// Apply JWT middleware to the /api/v1 group
	api.Use(jwtMiddleware)

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/token", authController.GenerateTokenHandler)    // POST /api/v1/auth/token
	auth.Post("/validate", authController.ValidateTokenHandler) // POST /api/v1/auth/validate

	// Organization routes
	org := api.Group("/organizations")
	org.Post("/", organizationController.CreateOrganization) // POST /api/v1/organizations
	org.Get("/cnpj/:cnpj", organizationController.GetByCNPJ) // GET /api/v1/organizations/cnpj/:cnpj
	org.Get("/name/:name", organizationController.GetByName) // GET /api/v1/organizations/name/:name
	org.Get("/ein/:ein", organizationController.GetByEIN)    // GET /api/v1/organizations/ein/:ein

	// User routes
	users := api.Group("/users")
	users.Post("/", userController.CreateUser)            // POST /api/v1/users
	users.Get("/email/:email", userController.GetByEmail) // GET /api/v1/users/email/:email
	users.Get("/name/:name", userController.GetByName)    // GET /api/v1/users/name/:name
	users.Get("/role/:role", userController.GetByRole)    // GET /api/v1/users/role/:role

	// Patient routes
	patients := api.Group("/patients")
	patients.Post("/", patientController.CreatePatient)      // POST /api/v1/patients
	patients.Get("/:cpf", patientController.GetPatientByCPF) // GET /api/v1/patients/:cpf
	patients.Get("/:ssn", patientController.GetPatientBySSN) // GET /api/v1/patients/:ssn

	// Appointment routes
	appointments := api.Group("/appointments")
	appointments.Post("/", appointmentController.CreateAppointment)
	appointments.Get("/", appointmentController.GetAllAppointments)
	appointments.Get("/search", appointmentController.GetAppointmentsByDateTime)

	// Doctor routes
	doctors := api.Group("/doctors")
	doctors.Post("/", doctorController.CreateDoctor)                             // POST /api/v1/doctors
	doctors.Get("/", doctorController.GetDoctorList)                             // GET /api/v1/doctors (lista todos)
	doctors.Get("/name/:name", doctorController.GetDoctorsByName)                // GET /api/v1/doctors/name/:name
	doctors.Get("/crm/:crm", doctorController.GetDoctorsByCRM)                   // GET /api/v1/doctors/crm/:crm
	doctors.Get("/cpf/:cpf", doctorController.GetDoctorByCPF)                    // GET /api/v1/doctors/cpf/:cpf
	doctors.Get("/specialty/:specialty", doctorController.GetDoctorsBySpecialty) // GET /api/v1/doctors/specialty/:specialty

	// Swagger documentation
	// These routes should be defined BEFORE the api group if they are under a common prefix like /api
	// and you want to exclude them from a group-level middleware.
	// However, since /swagger/* and /docs are at the app root, they are not affected by api.Use(jwtMiddleware).
	app.Get("/swagger/*", swagger.HandlerDefault) // /swagger/index.html
	app.Get("/docs", func(c *fiber.Ctx) error {   // Redirect to Swagger UI
		return c.Redirect("/swagger/index.html")
	})
}

func configureMiddleware(app *fiber.App) {
	// CORS configuration
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Request logging
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path}\n",
	}))
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Initialize database
	db := initializers.InitialDB()
	initializers.RunMigrations(db)

	// Initialize services
	services := initializers.InitServices(db)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Medical SAS API v1",
	})

	// Configure middleware
	configureMiddleware(app)

	// Initialize routes
	initializeRoutes(app, services)

	// Start server
	log.Println("🚀 Server is running on http://localhost:3033")
	if err := app.Listen(":3033"); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
