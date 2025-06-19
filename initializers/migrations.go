package initializers

import (
	"log"

	"medical-sas-api/domain/entities" // Ensure this path is correct

	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) {
	log.Println("Starting database migrations...")

	// Ensure the UUID extension is enabled
	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error; err != nil {
		log.Fatalf("Error enabling uuid-ossp extension: %v", err)
	}

	// Check if the constraint exists
	var count int
	if err := db.Raw(`
		SELECT COUNT(*) FROM information_schema.constraint_column_usage 
		WHERE constraint_name = 'users_email_key'
	`).Scan(&count).Error; err != nil {
		log.Printf("Error checking for constraint 'users_email_key': %v", err)
	}

	if count > 0 {
		log.Println("Constraint 'users_email_key' found. Removing...")
		if err := db.Exec(`ALTER TABLE users DROP CONSTRAINT users_email_key;`).Error; err != nil {
			log.Printf("Error removing constraint 'users_email_key': %v", err)
		} else {
			log.Println("Constraint 'users_email_key' successfully removed.")
		}
	} else {
		log.Println("Constraint 'users_email_key' not found. Skipping removal.")
	}
	err := db.AutoMigrate(
		&entities.Organization{},
		&entities.User{},
		&entities.Patient{},
		&entities.Appointment{},
		&entities.Charge{},
		&entities.Customer{},
		&entities.Doctor{},
		&entities.MedicalRecord{}, // Moved before HistoryRecord
		&entities.HistoryRecord{},
		&entities.Log{},
		&entities.PaymentIntent{},
		&entities.Subscription{},
	)

	if err != nil {
		log.Fatalf("Error running migrations: %v", err)
	}

	log.Println("Database migrations completed successfully.")
}
