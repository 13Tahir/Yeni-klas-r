package database

import (
	"log"

	"golearn/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	var err error
	
	// Create a database file named golearn.db
	DB, err = gorm.Open(sqlite.Open("golearn.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connection established successfully")

	// Step 3: AutoMigrate models
	err = DB.AutoMigrate(
		&models.User{},
		&models.Course{},
		&models.Lesson{},
		&models.Quiz{},
		&models.Question{},
		&models.QuizResult{},
		&models.Progress{},
	)
	
	if err != nil {
		log.Fatalf("Failed to execute database migration: %v", err)
	}
	log.Println("Database migration completed successfully")
}
