package crons

import (
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

func DeleteOldLogs(db *gorm.DB) {
	// Calculate the cutoff date (1 week ago)
	oneWeekAgo := time.Now().AddDate(0, 0, -7)
	
	// Start transaction for atomic operations
	tx := db.Begin()
	if tx.Error != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_SYSTEM, "Failed to start transaction for log cleanup", map[string]interface{}{
			"error": tx.Error.Error(),
		})
		return
	}
	defer tx.Rollback()
	
	// Delete ALL logs older than 1 week (regardless of category)
	result := tx.Where("created_at < ?", oneWeekAgo).Delete(&models.SystemLog{})
	if result.Error != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_SYSTEM, "Failed to delete old logs", map[string]interface{}{
			"error": result.Error.Error(),
		})
		return
	}
	
	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_SYSTEM, "Failed to commit log cleanup transaction", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// Log the cleanup results
	helpers.LogInfo(db, constants.LOG_CATEGORY_SYSTEM, "Log cleanup completed successfully", map[string]interface{}{
		"logs_deleted": result.RowsAffected,
		"cutoff_date":  oneWeekAgo.Format("2006-01-02 15:04:05"),
	})
}