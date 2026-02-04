package database

import (
	"log"

	"fiber-auth-neon-cube/models"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	var err error
	DB, err = gorm.Open(sqlite.Open("auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB.AutoMigrate(&models.User{})
	seedDemoUser()

	log.Println("✅ Database connected and migrated")
}

func seedDemoUser() {
	var count int64
	DB.Model(&models.User{}).Where("phone = ?", "+1 (555) 123-4567").Count(&count)

	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("demo2024"), bcrypt.DefaultCost)
		demoUser := models.User{
			Email:    "demo@example.com",
			Phone:    "+1 (555) 123-4567",
			Password: string(hashedPassword),
		}
		DB.Create(&demoUser)
		log.Println("✅ Demo user created: demo@example.com / demo2024")
	}
}
