package config

import (

	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	// Update this with your Postgres credentials
	dsn := "host=localhost user=postgres password=rizwan dbname=crud_db port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect db: %v", err)
	}

	DB = db
	log.Println("✅ PostgreSQL database connected")
}
