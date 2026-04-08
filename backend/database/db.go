package database

import (
	"log"
	"os"

	glebarez "github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"secaud/backend/models"
)

var DB *gorm.DB

func Connect() {
	var db *gorm.DB
	var err error

	if os.Getenv("DB_PASSWORD") != "" || os.Getenv("DB_HOST") != "" {
		// Use PostgreSQL when DB credentials are provided
		dsn := "host=" + getEnv("DB_HOST", "localhost") +
			" user=" + getEnv("DB_USER", "postgres") +
			" password=" + getEnv("DB_PASSWORD", "") +
			" dbname=" + getEnv("DB_NAME", "secaud") +
			" port=" + getEnv("DB_PORT", "5432") +
			" sslmode=disable TimeZone=UTC"
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err != nil {
			log.Printf("PostgreSQL unavailable (%v), falling back to SQLite", err)
			db, err = openSQLite()
		}
	} else {
		db, err = openSQLite()
	}

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&models.Scan{}, &models.Finding{}, &models.Report{}); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}

	log.Println("Database connected and migrated")
	DB = db
}

func openSQLite() (*gorm.DB, error) {
	log.Println("Using SQLite database (secaud.db)")
	return gorm.Open(glebarez.Open("secaud.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
