package database

import (
	"log"
	"ops-ticket-backend/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// DB exposes the GORM database instance
var DB *gorm.DB

// InitDB initializes the SQLite database connection and auto-migrates models
func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = DB.AutoMigrate(&models.Ticket{})
	if err != nil {
		log.Fatalf("Failed to auto-migrate database: %v", err)
	}

	log.Println("[INFO] Database connected and migrated successfully")
}
