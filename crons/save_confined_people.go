package crons

import (
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// ReleaseConfinedUsers checks if any confined players should be released
func ReleaseConfinedUsers(db *gorm.DB) {
	now := time.Now()

	// Start a transaction for atomic operations
	tx := db.Begin()
	if tx.Error != nil {
		return
	}
	defer tx.Rollback() // Will be no-op if committed

	// Fetch users whose confinement period has expired
	var users []models.User
	err := tx.Where("status_block_until IS NOT NULL AND status_block_until <= ?", now).
		Find(&users).Error

	if err != nil {
		return
	}


	// Release each user by setting their status back to normal (0)
	for _, user := range users {
		
		err := tx.Model(&user).Updates(map[string]interface{}{
			"status":             constants.USER_STATUS_FREE,   // Reset status to FREE (0)
			"status_block_until": nil, // Remove block time
		}).Error

		if err != nil {
		} else {
		}
	}

	// Handle stuck cases: users with non-FREE status but null status_block_until
	var stuckUsers []models.User
	err = tx.Where("status != ? AND status_block_until IS NULL", constants.USER_STATUS_FREE).Find(&stuckUsers).Error
	if err != nil {
		return
	}


	// Reset stuck users to FREE status
	for _, user := range stuckUsers {
		
		err := tx.Model(&user).Updates(map[string]interface{}{
			"status": constants.USER_STATUS_FREE,
			"status_block_until": nil,
		}).Error
		
		if err != nil {
		} else {
		}
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {		
		return
	}
}

// ReleaseConfinedGuards checks if any confined guards should be released
func ReleaseConfinedGuards(db *gorm.DB) {
	now := time.Now()

	// Start a transaction for atomic operations
	tx := db.Begin()
	if tx.Error != nil {
		return
	}
	defer tx.Rollback() // Will be no-op if committed

	// Fetch guards whose confinement period has expired
	var guards []models.UserGuard
	err := tx.Where("status_block_until IS NOT NULL AND status_block_until <= ?", now).
		Find(&guards).Error

	if err != nil {
		return
	}


	// Release each guard by setting their status back to normal (0)
	for _, guard := range guards {
		
		err := tx.Model(&guard).Updates(map[string]interface{}{
			"status":             constants.USER_STATUS_FREE,   // Reset status to FREE (0)
			"status_block_until": nil, // Remove block time
		}).Error

		if err != nil {
		} else {
		}
	}

	// Handle stuck cases: guards with non-FREE status but null status_block_until
	var stuckGuards []models.UserGuard
	err = tx.Where("status != ? AND status_block_until IS NULL", constants.USER_STATUS_FREE).Find(&stuckGuards).Error
	if err != nil {
		return
	}


	// Reset stuck guards to FREE status
	for _, guard := range stuckGuards {
		
		err := tx.Model(&guard).Update("status", constants.USER_STATUS_FREE).Error
		if err != nil {
		} else {
		}
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		return
	}
}


