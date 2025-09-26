package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"productswithchannelsandgoroutines/models"
)

var DB *gorm.DB

// InitDB initializes the database connection.
func InitDB(dbPath string) {
	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Auto-migrate the database schema.
	DB.AutoMigrate(&models.Product{})
}

// GetDB returns the GORM database instance.
func GetDB() *gorm.DB {
	return DB
}
