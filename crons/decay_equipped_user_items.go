package crons

import (
	"fmt"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	// "shadow-streets/constants" // Only needed if decayRate comes from here and is passed to helper
	"time"

	"gorm.io/gorm"
)

	
func DecayEquippedUserItems(db *gorm.DB) {
	cutoff := time.Now().Add(-24 * time.Hour) // Example: users active in the last 12 hours

	var users []models.User
	// Consider adding a limit or batching if the number of active users can be very large
	if err := db.Where("last_activity >= ?", cutoff).Find(&users).Error; err != nil {
		// Log error, e.g., fmt.Printf("Error fetching active users for item decay: %v\n", err)
		return
	}

	FixZeroDurabilityItems(db)

	for _, user := range users {
		// The decayRate is now handled within DecayEquippedItemsForUser
		if err := helpers.DecayEquippedItemsForUser(db, user.ID, user.Lang, constants.EQUIPPED_ITEMS_HOURLY_DECAY_RATE); err != nil {
			// Log error for this specific user, e.g., 
			// fmt.Printf("Error decaying items for user ID %d: %v\n", user.ID, err)
			// Continue to the next user even if one fails
		}
	}
}

// FixZeroDurabilityItems is a temporary helper to set durability to 100 for items with 0 durability.
func FixZeroDurabilityItems(db *gorm.DB) error {
	var err error

	// Fix UserWeaponItems
	resultWeapons := db.Model(&models.UserWeaponItem{}).Where("durability = ?", 0).Update("durability", 100)
	if resultWeapons.Error != nil {
		// Continue to armor even if weapons fail
	} else {
	}

	// Fix UserArmorItems
	resultArmors := db.Model(&models.UserArmorItem{}).Where("durability = ?", 0).Update("durability", 100)
	if resultArmors.Error != nil {
		// If weapons also failed, wrap the error, otherwise set it
		if err != nil {
			err = fmt.Errorf("failed to fix weapon and armor durability: %w; armor error: %v", err, resultArmors.Error)
		} else {
			err = fmt.Errorf("failed to fix armor durability: %w", resultArmors.Error)
		}
	} else {
	}

	return err
}
