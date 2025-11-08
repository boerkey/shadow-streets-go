package crons

import (
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

func CalculateUserBonuses(db *gorm.DB) {
	cutoff := time.Now().Add(-12 * time.Hour)

	var users []models.User
	if err := db.Where("last_activity >= ?", cutoff).Find(&users).Error; err != nil {
		return
	}

	for _, user := range users {
		helpers.CalculateUserBonuses(db, &user)
	}
}
