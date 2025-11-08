package crons

import (
	"shadow-streets/constants"
	"shadow-streets/models"

	"gorm.io/gorm"
)

// FixStuckStatuses checks and fixes both users and guards that are in an inconsistent state
func FixStuckStatuses(db *gorm.DB) {
	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		return
	}
	defer tx.Rollback()

	// Find guards with non-FREE status but null status_block_until
	var stuckGuards []models.UserGuard
	err := tx.Where("status != ? AND status_block_until IS NULL", constants.USER_STATUS_FREE).Find(&stuckGuards).Error
	if err != nil {
		return
	}

	if len(stuckGuards) > 0 {
		
		// Reset stuck guards to FREE status
		for _, guard := range stuckGuards {
			
			err := tx.Model(&guard).Updates(map[string]interface{}{
				"status": constants.USER_STATUS_FREE,
				"status_block_until": nil,
			}).Error
			
			if err != nil {
				continue
			}
			
		}
	}

	// Find users with non-FREE status but null status_block_until
	var stuckUsers []models.User
	err = tx.Where("status != ? AND status_block_until IS NULL", constants.USER_STATUS_FREE).Find(&stuckUsers).Error
	if err != nil {
		return
	}

	if len(stuckUsers) > 0 {
		
		// Reset stuck users to FREE status
		for _, user := range stuckUsers {
			
			err := tx.Model(&user).Updates(map[string]interface{}{
				"status": constants.USER_STATUS_FREE,
				"status_block_until": nil,
			}).Error
			
			if err != nil {		
				continue
			}
			
		}
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		return
	}
}