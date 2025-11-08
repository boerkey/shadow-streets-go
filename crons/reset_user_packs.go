package crons

import (
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

func ResetUserPacks(db *gorm.DB) {

	// Reset DailyPack_1 and DailyPack_2 for all UserPack records
	// We use a map with column names as keys to update multiple columns.
	// The empty Where clause means it applies to all rows.
	now := time.Now()

	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		if timeout.DailyPacksResetAt != nil && now.Before(*timeout.DailyPacksResetAt) {
			return
		}
	}	

	// Reset daily packs
	result := db.Model(&models.UserPack{}).Where("daily_pack_1 != ? OR daily_pack_2 != ? OR daily_pack_11 != ?", 0, 0, 0).Updates(map[string]interface{}{
		"daily_pack_1": 0,
		"daily_pack_2": 0,
		"daily_pack_11": 0,
	})

	if result.Error != nil {
		return
	}

	// Reset AvailableSpecialRuns to 3 only if it's less than 3
	specialRunsResult := db.Model(&models.UserTimeout{}).Where("available_special_runs < ?", 3).Update("available_special_runs", 3)
	if specialRunsResult.Error != nil {
		return
	}

	nextReset := time.Date(
		now.Year(), now.Month(), now.Day(), 22, 0, 0, 0, now.Location(),
	)
	if now.After(nextReset) {
		nextReset = nextReset.Add(24 * time.Hour) 
	}
	timeout.DailyPacksResetAt = &nextReset
	db.Save(&timeout)
}