package database

import (
	"log"
	"os"

	"github.com/syetalabs/CMS-Backend/models"
	"github.com/syetalabs/CMS-Backend/utils"
)

func SeedAdmin() {
	var count int64
	DB.Model(&models.User{}).Count(&count)

	if count == 0 {
		log.Println("No users found. Seeding initial Admin...")

		password := os.Getenv("INITIAL_ADMIN_PASSWORD")
		if password == "" {
			log.Fatal("INITIAL_ADMIN_PASSWORD environment variable must be set before first run")
		}

		hashedPassword, err := utils.HashPassword(password)
		if err != nil {
			log.Fatal("Failed to hash admin password:", err)
		}

		admin := models.User{
			UserName:             "admin",
			PasswordHash:         hashedPassword,
			Role:                 models.RoleAdmin,
			Name:                 "System Administrator",
			Email:                "admin@nsapa.lk",
			ContactNumber:        "0000000000",
			CommissionPercentage: 0,
			Status:               models.UserStatusActive,
		}

		if err := DB.Create(&admin).Error; err != nil {
			log.Fatal("Failed to seed admin:", err)
		}
		log.Println("Initial Admin created with username: admin")
	}
}
