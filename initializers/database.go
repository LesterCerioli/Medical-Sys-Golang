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

func InitialDB() *gorm.DB {

	dbPassword := getEnv("DB_PASSWORD", "salessa")

	if dbPassword == "" {
		log.Fatal("Environment variable DB_PASSWORD is required but not set.")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "sandoval"),
		dbPassword,
		getEnv("DB_NAME", "medical_db"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_TIMEZONE", "UTC"),
	)

	maskedDsn := maskSensitiveInfo(dsn, dbPassword)

	log.Printf("Connecting to database with DSN: %s", maskedDsn)

	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // Use standard logger
		logger.Config{
			SlowThreshold: time.Second, // Slow SQL query threshold
			LogLevel:      logger.Info, // Log level
			Colorful:      true,        // Enable color
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}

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

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func maskSensitiveInfo(dsn, secret string) string {
	if secret != "" {
		return strings.Replace(dsn, secret, "*****", -1)
	}
	return dsn
}
