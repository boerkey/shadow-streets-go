package crons

import (
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

func DeleteOldPropertyVisitorsAndEncounters(db *gorm.DB) {
	thresholdForPropertyVisitors := time.Now().Add(-6 * time.Hour)
	db.Where("created_at < ?", thresholdForPropertyVisitors).Delete(&models.PropertyVisitor{})


	thresholdForUserEncounters := time.Now().Add(-4 * time.Hour)
	db.Where("created_at < ?", thresholdForUserEncounters).Delete(&models.UserEncounter{})
}
