package crons

import (
	"log"
	"math"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"gorm.io/gorm"
)

const (
	minBountyDecay = 1.0
	maxBountyDecay = 2.5
	batchSize      = 100 // Process users in batches of 100
)

// DecayBountyPoints reduces the bounty level for all users with bounty > 0.
// This function is intended to be called periodically (e.g., hourly) by a cron scheduler.
func DecayBountyPoints(db *gorm.DB) {
	log.Println("Starting Bounty Points Decay Cron...")

	// Use FindInBatches to process users efficiently
	db.Model(&models.User{}).Where("bounty_level > 0").FindInBatches(&[]models.User{}, batchSize, func(tx *gorm.DB, batch int) error {
		log.Printf("Processing batch %d...\n", batch)
		usersInBatch := tx.Statement.Dest.(*[]models.User)
		usersToUpdate := []models.User{}

		for _, user := range *usersInBatch {
			decayAmount := helpers.RandomBetween(minBountyDecay, maxBountyDecay)
			newBountyLevel := user.BountyLevel - decayAmount
			clampedBounty := math.Max(0, newBountyLevel) // Ensure bounty doesn't go below 0

			// Only update if there's an actual change
			if clampedBounty != user.BountyLevel {
				user.BountyLevel = clampedBounty
				usersToUpdate = append(usersToUpdate, user)
			}
		}

		// Save the updated users in this batch
		if len(usersToUpdate) > 0 {
			if err := tx.Save(&usersToUpdate).Error; err != nil {
				return err // Stop processing if a batch fails to save
			}
		}

		return nil // Continue to next batch
	})
}