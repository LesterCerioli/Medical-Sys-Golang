package initializers

import (
	"log"

	"medical-sas-api/domain/entities" // Ensure this path is correct

	"gorm.io/gorm"
)

// RunMigrations applies database migrations.
func RunMigrations(db *gorm.DB) {
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error; err != nil {
		log.Fatalf("Error enabling uuid-ossp extension: %v", err)
	}

	// List all the models to migrate
	err := db.AutoMigrate(
		&entities.Organization{}, // Example model
		&entities.User{},         // Add other models here
		&entities.Patient{},
		&entities.Appointment{},
	)

	if err != nil {
		log.Fatalf("Error running migrations: %v", err)
	}
	log.Println("Database migrations completed successfully.")
}
