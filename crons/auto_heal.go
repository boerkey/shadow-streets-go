package crons

import (
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AutoHeal(db *gorm.DB) {
	// Define active threshold - players active in the last 2 hours
	activeThreshold := time.Now().Add(-2 * time.Hour)

	// Find all active players WHO ARE NOT in active group fights
	// This prevents AutoHeal from interfering with combat damage
	var activeUsers []models.User
	if err := db.Where("last_activity > ?", activeThreshold).
		Where("id NOT IN (SELECT user_id FROM group_fight_users WHERE status = ?)", constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).
		Find(&activeUsers).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to fetch users for AutoHeal", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	// Log if user 7 is included/excluded from AutoHeal
	var user7Found bool
	for _, user := range activeUsers {
		if user.ID == 7 {
			user7Found = true
			helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 found in AutoHeal targets", map[string]interface{}{
				"user_id": 7,
				"current_health": user.Health,
				"last_activity": user.LastActivity,
			})
			break
		}
	}
	
	if !user7Found {
		// Check why user 7 was excluded
		var user7 models.User
		if err := db.First(&user7, 7).Error; err == nil {
			// Check if user 7 is in an active group fight
			var groupFightUser models.GroupFightUser
			inGroupFight := db.Where("user_id = ? AND status = ?", 7, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).First(&groupFightUser).Error == nil
			
			helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 excluded from AutoHeal", map[string]interface{}{
				"user_id": 7,
				"current_health": user7.Health,
				"last_activity": user7.LastActivity,
				"in_group_fight": inGroupFight,
				"hours_since_activity": time.Since(user7.LastActivity).Hours(),
				"excluded_reason": func() string {
					if time.Since(user7.LastActivity) > 2*time.Hour {
						return "inactive_too_long"
					} else if inGroupFight {
						return "in_group_fight"
					} else {
						return "unknown"
					}
				}(),
			})
		}
	}

	healedCount := 0
	errorCount := 0

	// Process each active user
	for _, user := range activeUsers {
		originalHealth := user.Health
		
		// Create a mock gin context for the helpers.AutoHeal function
		// Since this is a cron job, we don't have a real HTTP context
		c := &gin.Context{}
		c.Set("user_id", user.ID)
		c.Set("lang", user.Lang) // Set user's language for localization

		// Call the AutoHeal helper function
		updatedUser, err := helpers.AutoHeal(c, db, &user)
		if err != nil {
			errorCount++
			if user.ID == 7 {
				helpers.LogError(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 AutoHeal failed", map[string]interface{}{
					"user_id": 7,
					"original_health": originalHealth,
					"error": err.Error(),
				})
			}
			continue
		}

		// Check if healing actually occurred by comparing health values
		if updatedUser != nil && updatedUser.Health > originalHealth {
			healedCount++
			if user.ID == 7 {
				helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 healed by AutoHeal", map[string]interface{}{
					"user_id": 7,
					"original_health": originalHealth,
					"new_health": updatedUser.Health,
					"healing_amount": updatedUser.Health - originalHealth,
				})
			}
		} else if user.ID == 7 {
			// Log when user 7 is processed but no healing occurs
			helpers.LogDebug(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 processed by AutoHeal but no healing applied", map[string]interface{}{
				"user_id": 7,
				"health": originalHealth,
				"reason": "no_healing_needed_or_no_items",
			})
		}
	}
	
	// Log summary if user 7 was involved or if significant healing occurred
	if user7Found || healedCount > 0 || errorCount > 0 {
		helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "AutoHeal completed", map[string]interface{}{
			"total_users": len(activeUsers),
			"healed_count": healedCount,
			"error_count": errorCount,
			"user_7_processed": user7Found,
		})
	}
}