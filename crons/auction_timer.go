package crons

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
)

// HandleAuctions processes all ended auctions
func HandleAuctions(db *gorm.DB) {
	helpers.LogInfo(db, constants.LOG_CATEGORY_AUCTION, "Starting auction processing", map[string]interface{}{
		"timestamp": time.Now(),
	})
	
	// Get all ended auctions
	var publicItems []models.PropertyPublicItem
	if err := db.Where("auction_end_at <= ?", time.Now()).Find(&publicItems).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_AUCTION, "Failed to fetch ended auctions", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	helpers.LogInfo(db, constants.LOG_CATEGORY_AUCTION, "Found ended auctions to process", map[string]interface{}{
		"auction_count": len(publicItems),
	})

	for _, item := range publicItems {
		helpers.LogDebug(db, constants.LOG_CATEGORY_AUCTION, "Processing auction", map[string]interface{}{
			"auction_id": item.ID,
			"item_name": item.Name,
			"end_time": item.AuctionEndAt,
		})
		
		// Get the property associated with this auction
		var property models.UserProperty
		if err := db.First(&property, item.PropertyID).Error; err != nil {
			helpers.LogError(db, constants.LOG_CATEGORY_AUCTION, "Failed to fetch property for auction", map[string]interface{}{
				"auction_id": item.ID,
				"error": err.Error(),
			})
			continue
		}

		// Skip auction processing if property is in PASSIVE maintenance status
		// This prevents auction failures when properties can't afford maintenance
		if property.Status == constants.PROPERTY_STATUS_PASSIVE {
			helpers.LogWarn(db, constants.LOG_CATEGORY_AUCTION, "Skipping auction - Property in PASSIVE maintenance status", map[string]interface{}{
				"auction_id": item.ID,
				"property_id": property.ID,
				"property_money": property.Money,
				"property_health": property.Health,
			})
			continue
		}

		// Process the auction within a transaction
		err := db.Transaction(func(tx *gorm.DB) error {
			// Reload the item within transaction to ensure consistency
			var publicItem models.PropertyPublicItem
			if err := tx.First(&publicItem, item.ID).Error; err != nil {
				return fmt.Errorf("failed to reload public item: %w", err)
			}

			if err := helpers.HandleEndedAuction(tx, &publicItem, &property, db); err != nil {
				return fmt.Errorf("failed to handle ended auction: %w", err)
			}

			return nil
		})

		if err != nil {
			helpers.LogError(db, constants.LOG_CATEGORY_AUCTION, "Failed to process auction", map[string]interface{}{
				"auction_id": item.ID,
				"error": err.Error(),
			})
		} else {
			helpers.LogInfo(db, constants.LOG_CATEGORY_AUCTION, "Successfully processed auction", map[string]interface{}{
				"auction_id": item.ID,
			})
		}
	}

	helpers.LogInfo(db, constants.LOG_CATEGORY_AUCTION, "Auction processing completed", map[string]interface{}{
		"total_processed": len(publicItems),
	})
}