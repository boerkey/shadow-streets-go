package migrations

import (
	"log"
	"shadow-streets/constants"
	"shadow-streets/models"

	"gorm.io/gorm"
)

func CreateSystemUser(db *gorm.DB) {
	var existing models.User
	if err := db.First(&existing, constants.SYSTEM_USER_ID).Error; err == nil {
		log.Println("System user already exists. Skipping creation.")
		return
	}

	user := models.User{
		ID:   constants.SYSTEM_USER_ID,
		Name: "System",
	}

	if err := db.Create(&user).Error; err != nil {
		log.Fatalf("Failed to seed system user: %v", err)
	}
	log.Println("System user seeded successfully")
}
