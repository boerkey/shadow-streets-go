package helpers

import (
	"shadow-streets/models"

	"gorm.io/gorm"
)

func GetUserCountry(db *gorm.DB, userID uint) string {
	var userMarketingInfo models.UserMarketingInfo
	if err := db.First(&userMarketingInfo, "user_id = ?", userID).Error; err != nil {
		return ""
	}

	return userMarketingInfo.Country
}