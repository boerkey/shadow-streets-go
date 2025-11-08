package crons

import (
	"time"

	"shadow-streets/helpers"
	"shadow-streets/models"

	"gorm.io/gorm"
)

func ResetDailyQuests(db *gorm.DB) {
	// Only reset daily quests for users active in the last 2 days
	twoDaysAgo := time.Now().Add(-48 * time.Hour)
	var users []models.User
	if err := db.Where("last_activity >= ?", twoDaysAgo).Find(&users).Error; err != nil {
		return
	}
	
	now := time.Now()

	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		if timeout.DailyQuestsResetAt != nil && now.Before(*timeout.DailyQuestsResetAt) {
			return
		}
	}

	// CreateOrResetDailyQuests now handles everything: creating, updating, resetting, and cleanup
	for _, user := range users {
		helpers.CreateOrResetDailyQuests(db, user.Lang, user.ID)
	}

	nextReset := time.Date(
		now.Year(), now.Month(), now.Day(), 22, 0, 0, 0, now.Location(),
	)
	if now.After(nextReset) {
		nextReset = nextReset.Add(24 * time.Hour) 
	}
	timeout.DailyQuestsResetAt = &nextReset
	db.Save(&timeout)		
}
