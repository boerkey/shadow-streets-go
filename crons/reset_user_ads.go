package crons

import (
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// ResetUserAds resets the daily ad counters for all users.
// Assumes this cron runs exactly once per day (e.g., at midnight).
func ResetUserAds(db *gorm.DB) {

	now := time.Now()
	updateMap := map[string]interface{}{
		"gained_shadow_coins": 0,
		"watched_ads_count":       0,
		"last_reset_at":           now,
	}

	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		if timeout.DailyAdsResetAt != nil && now.Before(*timeout.DailyAdsResetAt) {
			return
		}
	}
	// Update all UserAd records
	result := db.Model(&models.UserAd{}).Where("1 = 1").Updates(updateMap) // Update all rows

	if result.Error != nil {
		return
	} else {
		// Set next reset time to 22:00 today or tomorrow
		nextReset := time.Date(
			now.Year(), now.Month(), now.Day(), 22, 0, 0, 0, now.Location(),
		)
		if now.After(nextReset) {
			nextReset = nextReset.Add(24 * time.Hour) 
		}
		timeout.DailyAdsResetAt = &nextReset
		db.Save(&timeout)
	}

	// Optional: Cleanup logic for very old UserAd records can remain separate if needed.
}
