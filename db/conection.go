package db

import (
	"goApiBoilerplate/models"
	"log"

	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitDBConnection(envConfig *models.EnvConfig) *gorm.DB {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db, err := gorm.Open(sqlite.Open(envConfig.DBPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to DB_PATH: %v", err)
	}

	if err := db.AutoMigrate(); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}

	log.Printf("Connected to SQLite DB: %s", envConfig.DBPath)

	return db
}
