package main

import (
	"log"
	"medical-sas-api/controllers"
	"medical-sas-api/initializers"
	"medical-sas-api/services/implementations"
	"strings"

	_ "medical-sas-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"
	"github.com/joho/godotenv"
)

// AuthMiddleware verifica o token JWT para rotas protegidas
func AuthMiddleware(authService *implementations.AuthTokenService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Rotas públicas (não requerem autenticação)
		publicRoutes := []string{
			"/api/v1/auth/token",
			"/api/v1/auth/validate",
			"/swagger/",
			"/docs",
		}

		// Verifica se a rota atual é pública
		for _, route := range publicRoutes {
			if strings.HasPrefix(c.Path(), route) {
				return c.Next()
			}
		}

		// Extrai e valida o token para rotas protegidas
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Authorization header is required",
				"code":    401,
			})
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if err := authService.ValidateToken(token); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Invalid or expired token",
				"code":    401,
			})
		}

		return c.Next()
	}
}

// initializeRoutes configura todas as rotas da aplicação
func initializeRoutes(app *fiber.App, services *initializers.Services) {
	// Inicialização dos controllers
	authController := controllers.NewAuthController(services.AuthTokenService)
	orgController := controllers.NewOrganizationController(services.OrganizationService)
	userController := controllers.NewUserController(services.UserService)
	patientController := controllers.NewPatientController(services.PatientService)
	appointmentController := controllers.NewAppointmentController(services.AppointmentService)
	doctorController := controllers.NewDoctorController(services.DoctorService)

	// Grupo principal da API
	api := app.Group("/api/v1")

	// Rotas públicas de autenticação
	auth := api.Group("/auth")
	auth.Post("/token", authController.GenerateTokenHandler)
	auth.Post("/validate", authController.ValidateTokenHandler)

	// Aplica middleware de autenticação a todas as rotas abaixo
	api.Use(AuthMiddleware(services.AuthTokenService))

	// Rotas protegidas de Organizations
	org := api.Group("/organizations")
	org.Post("/", orgController.CreateOrganization)
	org.Get("/cnpj/:cnpj", orgController.GetByCNPJ)
	org.Get("/name/:name", orgController.GetByName)
	org.Get("/ein/:ein", orgController.GetByEIN)

	// Rotas protegidas de Users
	users := api.Group("/users")
	users.Post("/", userController.CreateUser)
	users.Get("/email/:email", userController.GetByEmail)
	users.Get("/name/:name", userController.GetByName)
	users.Get("/role/:role", userController.GetByRole)

	// Rotas protegidas de Patients
	patients := api.Group("/patients")
	patients.Post("/", patientController.CreatePatient)
	patients.Get("/:cpf", patientController.GetPatientByCPF)
	patients.Get("/:ssn", patientController.GetPatientBySSN)

	// Rotas protegidas de Appointments
	appointments := api.Group("/appointments")
	appointments.Post("/", appointmentController.CreateAppointment)
	appointments.Get("/", appointmentController.GetAllAppointments)
	appointments.Get("/search", appointmentController.GetAppointmentsByDateTime)

	// Rotas protegidas de Doctors
	doctors := api.Group("/doctors")
	doctors.Post("/", doctorController.CreateDoctor)
	doctors.Get("/", doctorController.GetDoctorList)
	doctors.Get("/name/:name", doctorController.GetDoctorsByName)
	doctors.Get("/crm/:crm", doctorController.GetDoctorsByCRM)
	doctors.Get("/cpf/:cpf", doctorController.GetDoctorByCPF)
	doctors.Get("/specialty/:specialty", doctorController.GetDoctorsBySpecialty)

	// Documentação (pública)
	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Get("/docs", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html")
	})
}

// configureMiddleware configura os middlewares globais
func configureMiddleware(app *fiber.App) {
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		ExposeHeaders:    "Content-Length",
		AllowCredentials: true,
	}))

	app.Use(logger.New(logger.Config{
		Format:     "[${time}] ${status} - ${method} ${path} (${latency})\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))
}

// main é o ponto de entrada da aplicação
func main() {
	// Carrega variáveis de ambiente
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found - using system environment variables")
	}

	// Inicializa database e migrações
	db := initializers.InitialDB()
	initializers.RunMigrations(db)

	// Inicializa serviços
	services := initializers.InitServices(db)

	// Configura a aplicação Fiber
	app := fiber.New(fiber.Config{
		AppName:      "Medical SAS API v1",
		ServerHeader: "Fiber",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Internal Server Error",
				"details": err.Error(),
			})
		},
	})

	// Configura middlewares globais
	configureMiddleware(app)

	// Configura rotas
	initializeRoutes(app, services)

	// Inicia o servidor
	log.Println("🚀 Server is running on http://localhost:3033")
	if err := app.Listen(":3033"); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
