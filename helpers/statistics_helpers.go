package helpers

import (
	"shadow-streets/models"

	"gorm.io/gorm"
)

// AddToUserStatistic increases a specified field in UserStatistic by a given value (default is 1).
func AddToUserStatistic(db *gorm.DB, userID uint, keyToChange string, value ...float64) error {
	increment := 1.0
	if len(value) > 0 {
		increment = value[0]
	}

	// Build the SQL update using gorm.Expr to safely increment the column
	return db.Model(&models.UserStatistic{}).
		Where("user_id = ?", userID).
		UpdateColumn(keyToChange, gorm.Expr(keyToChange+" + ?", increment)).
		Error
}
