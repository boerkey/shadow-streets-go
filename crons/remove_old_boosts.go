package crons

import (
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

func RemoveOldBoosts(db *gorm.DB) {
	db.Where("ends_at < ?", time.Now()).Delete(&models.UserBoost{})
}
