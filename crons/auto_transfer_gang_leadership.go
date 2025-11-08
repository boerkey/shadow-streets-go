package crons

import (
	"log"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

func AutoTransferGangLeadership(db *gorm.DB) {
	log.Println("Starting AutoTransferGangLeadership...")

	// Define AFK thresholds
	leaderAFKThreshold := time.Now().Add(-7 * 24 * time.Hour)  // 1 week ago
	memberAFKThreshold := time.Now().Add(-24 * time.Hour)      // 1 day ago

	// Find all gangs where the leader has been AFK for more than 1 week
	var gangsWithAFKLeaders []models.Gang
	if err := db.Table("gangs").
		Joins("JOIN users ON users.id = gangs.owner_id").
		Where("users.last_activity < ?", leaderAFKThreshold).
		Find(&gangsWithAFKLeaders).Error; err != nil {
		log.Printf("Error finding gangs with AFK leaders: %v", err)
		return
	}

	log.Printf("Found %d gangs with AFK leaders", len(gangsWithAFKLeaders))

	for _, gang := range gangsWithAFKLeaders {
		// Find the best candidate for new leadership
		// Criteria: 
		// 1. Not AFK for more than 1 day
		// 2. Highest prestige among eligible members
		// 3. If tied on prestige, highest level
		// 4. If still tied, random selection among tied members
		var bestCandidate models.User
		if err := db.Where("gang_id = ? AND last_activity >= ? AND id != ?", 
			gang.ID, memberAFKThreshold, gang.OwnerID).
			Order("prestige DESC, level DESC, id ASC").
			First(&bestCandidate).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				log.Printf("No suitable candidate found for gang %s (ID: %d) - all members are AFK", gang.Name, gang.ID)
				continue
			}
			log.Printf("Error finding candidate for gang %s (ID: %d): %v", gang.Name, gang.ID, err)
			continue
		}

		// Get the current leader for logging and notification purposes
		var currentLeader models.User
		if err := db.First(&currentLeader, gang.OwnerID).Error; err != nil {
			log.Printf("Error fetching current leader for gang %s (ID: %d): %v", gang.Name, gang.ID, err)
			continue
		}

		// Transfer leadership
		gang.OwnerID = uint64(bestCandidate.ID)
		if err := db.Save(&gang).Error; err != nil {
			log.Printf("Error transferring leadership for gang %s (ID: %d): %v", gang.Name, gang.ID, err)
			continue
		}

		// Send notification to new leader
		title := helpers.GetLocalizedMessageFromUser(bestCandidate.Lang, "gang.autoTransfer.newLeaderTitle")
		message := helpers.GetLocalizedMessageFromUser(bestCandidate.Lang, "gang.autoTransfer.newLeaderMessage")
		if err := helpers.SendMessageToUserWithNotification(db, bestCandidate.ID, title, message); err != nil {
			log.Printf("Error sending notification to new leader %s (ID: %d): %v", bestCandidate.Name, bestCandidate.ID, err)
		}

		// Send system message to gang chat
		systemMessage := "Leadership has been automatically transferred due to the previous leader being inactive."
		go helpers.SendSystemMessageToGangChat(db, uint(gang.ID), systemMessage)

		// Log the successful transfer
		log.Printf("Successfully transferred leadership of gang %s (ID: %d) from %s (ID: %d, last active: %s) to %s (ID: %d, prestige: %.2f, level: %d)",
			gang.Name, gang.ID,
			currentLeader.Name, currentLeader.ID, currentLeader.LastActivity.Format("2006-01-02 15:04:05"),
			bestCandidate.Name, bestCandidate.ID, bestCandidate.Prestige, bestCandidate.Level)
	}

	log.Printf("AutoTransferGangLeadership completed. Processed %d gangs.", len(gangsWithAFKLeaders))
}