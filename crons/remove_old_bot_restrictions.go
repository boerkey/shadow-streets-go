package crons

import (
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

func RemoveOldBotRestrictions(db *gorm.DB) {
	var restrictedUsers []models.RestrictedUser
	db.Where("type = ?", constants.USER_STATUS_BOT_RESTRICTED).Find(&restrictedUsers)
	for _, restrictedUser := range restrictedUsers {
		if restrictedUser.RestrictionEndsAt.Before(time.Now()) {
			db.Delete(&restrictedUser)
		}
	}
}