package initializers

import (
	"fmt"
	"log"
	"os"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitialDB initializes the database connection and returns the *gorm.DB instance.
func InitialDB() *gorm.DB {
	// Building the DSN (Data Source Name) for PostgreSQL
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "1234"),
		getEnv("DB_NAME", "medicaldb"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_TIMEZONE", "UTC"),
	)

	// Mask the password for logging
	maskedDsn := maskSensitiveInfo(dsn, getEnv("DB_PASSWORD", "1234"))

	// Log the masked DSN (for debugging without exposing sensitive information)
	log.Printf("Connecting to database with DSN: %s", maskedDsn)

	// Attempt to connect to the database
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}

	log.Println("Connection to the database successfully initialized.")
	return db
}

// getEnv retrieves an environment variable or returns a fallback value if not set.
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		if key == "DB_PASSWORD" {
			log.Fatalf("Environment variable %s is required but not set.", key)
		}
		return fallback
	}
	return value
}

// maskSensitiveInfo redacts sensitive information like passwords from a string.
func maskSensitiveInfo(dsn, secret string) string {
	if secret != "" {
		return strings.Replace(dsn, secret, "*****", -1)
	}
	return dsn
}
