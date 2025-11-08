package crons

import (
	"fmt"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

func PropertyItemProduction(db *gorm.DB) {
	startTime := time.Now()
	fmt.Println("Starting PropertyItemProduction cron...")

	// 1. Update all PREPARING productions to ACTIVE
	preparingUpdateResult := db.Model(&models.PropertyItemProduction{}).
		Where("status = ?", constants.PRODUCTION_STATUS_PREPARING).
		Update("status", constants.PRODUCTION_STATUS_ACTIVE)

	if preparingUpdateResult.Error != nil {
		// Continue execution even if this fails, as active productions might still need processing
	}

	// 2. Get distinct PropertyIDs with ACTIVE productions
	var propertyIDs []uint
	err := db.Model(&models.PropertyItemProduction{}).
		Where("status = ?", constants.PRODUCTION_STATUS_ACTIVE).
		Distinct("property_id").
		Pluck("property_id", &propertyIDs).Error

	if err != nil {
		return
	}

	if len(propertyIDs) == 0 {
		return
	}

	processedCount := 0
	errorCount := 0
	// 3. Iterate through unique property IDs and process all their timers
	for _, propertyID := range propertyIDs {
		if err := helpers.CheckAndUpdateAllProductionItemTimers(db, propertyID, true); err != nil {
			errorCount++
		}
		processedCount++
	}

	duration := time.Since(startTime)
	fmt.Printf("PropertyItemProduction: Finished processing. Properties checked: %d. Errors encountered: %d. Duration: %s\n", processedCount, errorCount, duration)
}
