package initializers

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitialDB initializes the database connection and returns the *gorm.DB instance.
func InitialDB() *gorm.DB {
	// Retrieve necessary environment variables
	dbPassword := getEnv("DB_PASSWORD", "joMuG4Dx1CfooedaEraYMMIBD7yV2wVY")

	// Ensure the password is not empty
	if dbPassword == "" {
		log.Fatal("Environment variable DB_PASSWORD is required but not set.")
	}

	// Build the DSN (Data Source Name) for PostgreSQL
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=require TimeZone=%s",
		getEnv("DB_HOST", "dpg-cv7mrqaj1k6c739g604g-a.oregon-postgres.render.com"),
		getEnv("DB_USER", "sandoval"),
		dbPassword, // Use the retrieved password
		getEnv("DB_NAME", "medical_db_6jt7"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_TIMEZONE", "UTC"),
	)

	// Mask the password for logging
	maskedDsn := maskSensitiveInfo(dsn, dbPassword)

	// Log the masked DSN (for debugging without exposing sensitive information)
	log.Printf("Connecting to database with DSN: %s", maskedDsn)

	// Configure custom logger for GORM
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // Use standard logger
		logger.Config{
			SlowThreshold: time.Second, // Slow SQL query threshold
			LogLevel:      logger.Info, // Log level
			Colorful:      true,        // Enable color
		},
	)

	// Attempt to connect to the database
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}

	// Verify the database connection with a ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Error getting DB instance: %v", err)
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatalf("Error pinging the database: %v", err)
	}

	log.Println("Connection to the database successfully initialized.")
	return db
}

// getEnv retrieves an environment variable or returns a fallback value if not set.
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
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
