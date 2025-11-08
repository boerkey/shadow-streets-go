package crons

import (
	"log"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"gorm.io/gorm"
)

func TestNotification(db *gorm.DB) {
	// Fetch all users who have a notification ID
	var users []models.User
	if err := db.Where("push_notification_id != ''").Find(&users).Error; err != nil {
		log.Printf("Error fetching users with notification IDs: %v", err)
		return
	}

	log.Printf("Found %d users with notification IDs", len(users))

	// Send test notification to each user
	for _, user := range users {
		log.Printf("Sending test notification to user %d (%s)", user.ID, user.Name)
		if err := helpers.SendMessageToUserWithNotification(db, user.ID, "Test Notification", "This is a test notification from the system."); err != nil {
			log.Printf("Error sending notification to user %d: %v", user.ID, err)
		}
	}

	log.Printf("Test notification process completed")
}
