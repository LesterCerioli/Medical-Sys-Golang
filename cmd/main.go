package cmd

import (
	"medical-sas-api/controllers"
	"medical-sas-api/initializers"

	_ "medical-sas-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"
)

func initializeRoutes(app *fiber.App, services *initializers.Services) {
	// Create controller instances
	organizationController := controllers.NewOrganizationController(services.OrganizationService)
	//userController := controllers.NewUserController(services.UserService)
	patientController := controllers.NewPatientController(services.PatientService)
	appointmentController := controllers.NewAppointmentController(services.AppointmentService)

	// Organization routes
	app.Post("/organizations", organizationController.CreateOrganization)  // POST - Create Organization
	app.Get("/organizations/cnpj/:cnpj", organizationController.GetByCNPJ) // GET - Get Organization by CNPJ
	app.Get("/organizations/name/:name", organizationController.GetByName) // GET - Get Organization by Name

	// User routes
	//app.Post("/users", userController.CreateUser)

	// Patient routes
	app.Post("/patients", patientController.CreatePatient)
	app.Get("/patients/:cpf", patientController.GetPatientByCPF)

	// Appointment routes
	app.Post("/appointments", appointmentController.CreateAppointment)
	// Uncomment the following routes when implemented:
	// app.Put("/appointments/:id", appointmentController.UpdateAppointment)
	// app.Get("/appointments/datetime/:datetime", appointmentController.FindByDateTime)
	// app.Get("/appointments", appointmentController.GetAllAppointments)

	// Swagger routes
	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Get("/swagger/doc.json", swagger.New())
}

func configureMiddleware(app *fiber.App) {
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))
}

func main() {

	db := initializers.InitDB()
	services := initializers.InitServices(db)

	app := fiber.New()
	configureMiddleware(app)
	initializeRoutes(app, services)

	if err := app.Listen(":3033"); err != nil {
		panic(err)
	}
}
