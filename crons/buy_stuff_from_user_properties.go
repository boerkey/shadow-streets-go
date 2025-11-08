package crons

import (
	"fmt"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Cron job timing constants
const (
	PROPERTY_ACTIVITY_CRON_INTERVAL = 2 * time.Hour // How often the cron job runs
)

// Shop simulation constants
const (
	SHOP_PURCHASE_CHANCE_PER_ITEM = 0.7 // 70% chance to purchase each available item
	SHOP_MIN_PURCHASE_AMOUNT      = 5   // Minimum items to purchase per transaction
	SHOP_MAX_PURCHASE_AMOUNT      = 10  // Maximum items to purchase per transaction
)

// Casino simulation constants
const (
	CASINO_HOUSE_WIN_CHANCE     = 0.6  // 60% chance for house to win (player loses)
	CASINO_MIN_SESSIONS         = 1    // Minimum gambling sessions per run
	CASINO_MAX_SESSIONS         = 5    // Maximum gambling sessions per run
	CASINO_MIN_BET_AMOUNT       = 100  // Minimum bet amount for simulation
	CASINO_MAX_BET_AMOUNT       = 1100 // Maximum bet amount for simulation
	CASINO_PLAYER_WIN_PAYOUT    = 1.5  // Payout multiplier when player wins
)

// Garage simulation constants
const (
	GARAGE_MIN_CRAFTING_JOBS   = 10  // Minimum crafting jobs per run
	GARAGE_MAX_CRAFTING_JOBS   = 30  // Maximum crafting jobs per run
	GARAGE_MIN_PAYMENT_PER_JOB = 50  // Minimum payment per crafting job
	GARAGE_MAX_PAYMENT_PER_JOB = 200 // Maximum payment per crafting job
)


// BuyStuffFromUserProperties is the actual implementation that accepts database
func BuyStuffFromUserProperties(db *gorm.DB) {
	startTime := time.Now()
	
	// Add debug logging to confirm the function is called
	fmt.Printf("[PROPERTY_CRON] BuyStuffFromUserProperties function called at %s\n", startTime.Format("2006-01-02 15:04:05"))
	
	helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Starting automatic property activity simulation", map[string]interface{}{
		"timestamp": startTime,
	})

	// Check timeout to prevent running too frequently
	now := time.Now()
	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		fmt.Printf("[PROPERTY_CRON] Timeout check - Reset time: %v, Current time: %v\n", timeout.BuyStuffFromUserPropertiesResetAt, now)
		if timeout.BuyStuffFromUserPropertiesResetAt != nil && now.Before(*timeout.BuyStuffFromUserPropertiesResetAt) {
			fmt.Printf("[PROPERTY_CRON] ON COOLDOWN - Next reset at: %s\n", timeout.BuyStuffFromUserPropertiesResetAt.Format(time.RFC3339))
			helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Property activity simulation on cooldown", map[string]interface{}{
				"next_reset_at": timeout.BuyStuffFromUserPropertiesResetAt.Format(time.RFC3339),
			})
			return
		}
	} else {
		fmt.Printf("[PROPERTY_CRON] No timeout record found, proceeding with execution. Error: %v\n", err)
	}

	// Get all user properties (non-system) that are open
	var userProperties []models.UserProperty
	fmt.Printf("[PROPERTY_CRON] Querying user properties with user_id != %d AND status = %d\n", constants.SYSTEM_USER_ID, constants.PROPERTY_STATUS_OPEN)
	if err := db.Preload("PublicItems").Where("user_id != ? AND status = ?", 
		constants.SYSTEM_USER_ID, constants.PROPERTY_STATUS_OPEN).Find(&userProperties).Error; err != nil {
		fmt.Printf("[PROPERTY_CRON] ERROR fetching user properties: %v\n", err)
		helpers.LogError(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to fetch user properties", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	fmt.Printf("[PROPERTY_CRON] Found %d user properties to process\n", len(userProperties))

	shopCount := 0
	casinoCount := 0
	garageCount := 0
	
	// Process each property based on its type
	for i, property := range userProperties {
		fmt.Printf("[PROPERTY_CRON] Processing property %d/%d: ID=%d, Type=%d, Name=%s\n", i+1, len(userProperties), property.ID, property.Type, property.Name)
		switch property.Type {
		case constants.PROPERTY_TYPE_SHOP:
			fmt.Printf("[PROPERTY_CRON] Processing SHOP property ID %d\n", property.ID)
			if err := simulateShopPurchases(db, &property); err != nil {
				fmt.Printf("[PROPERTY_CRON] ERROR in shop simulation for property %d: %v\n", property.ID, err)
				helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Failed to simulate shop purchases", map[string]interface{}{
					"property_id": property.ID,
					"error": err.Error(),
				})
			} else {
				shopCount++
				fmt.Printf("[PROPERTY_CRON] Successfully processed shop property %d\n", property.ID)
			}
			
		case constants.PROPERTY_TYPE_CASINO:
			fmt.Printf("[PROPERTY_CRON] Processing CASINO property ID %d\n", property.ID)
			if err := simulateCasinoActivity(db, &property); err != nil {
				fmt.Printf("[PROPERTY_CRON] ERROR in casino simulation for property %d: %v\n", property.ID, err)
				helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Failed to simulate casino activity", map[string]interface{}{
					"property_id": property.ID,
					"error": err.Error(),
				})
			} else {
				casinoCount++
				fmt.Printf("[PROPERTY_CRON] Successfully processed casino property %d\n", property.ID)
			}
			
		case constants.PROPERTY_TYPE_GARAGE:
			fmt.Printf("[PROPERTY_CRON] Processing GARAGE property ID %d\n", property.ID)
			if err := simulateGarageCrafting(db, &property); err != nil {
				fmt.Printf("[PROPERTY_CRON] ERROR in garage simulation for property %d: %v\n", property.ID, err)
				helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Failed to simulate garage crafting", map[string]interface{}{
					"property_id": property.ID,
					"error": err.Error(),
				})
			} else {
				garageCount++
				fmt.Printf("[PROPERTY_CRON] Successfully processed garage property %d\n", property.ID)
			}
		default:
			fmt.Printf("[PROPERTY_CRON] Skipping property %d with type %d (not shop/casino/garage)\n", property.ID, property.Type)
		}
	}

	// Set next reset time (run every 2 hours)
	nextReset := now.Add(PROPERTY_ACTIVITY_CRON_INTERVAL)
	timeout.BuyStuffFromUserPropertiesResetAt = &nextReset
	if err := db.Save(&timeout).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to update timeout", map[string]interface{}{
			"error": err.Error(),
		})
	}

	duration := time.Since(startTime)
	fmt.Printf("[PROPERTY_CRON] COMPLETED - Shops: %d, Casinos: %d, Garages: %d, Duration: %s, Next run: %s\n", 
		shopCount, casinoCount, garageCount, duration, nextReset.Format(time.RFC3339))
	
	helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Property activity simulation completed", map[string]interface{}{
		"shops_processed": shopCount,
		"casinos_processed": casinoCount,
		"garages_processed": garageCount,
		"duration_ms": duration.Milliseconds(),
		"next_run_at": nextReset.Format(time.RFC3339),
	})
}

// simulateShopPurchases simulates customers buying random amounts (5-10) from shop inventory
func simulateShopPurchases(db *gorm.DB, property *models.UserProperty) error {
	if len(property.PublicItems) == 0 {
		return nil // No items to purchase
	}

	// Use pessimistic locking as per memory preference
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback()

	// Lock the property for update
	var lockedProperty models.UserProperty
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", property.ID).First(&lockedProperty).Error; err != nil {
		return err
	}

	totalMoneyEarned := uint32(0)
	itemsPurchased := 0

	// Randomly select items to purchase
	for _, item := range property.PublicItems {
		// Skip items that are auctions or buy orders
		if item.AuctionEndAt != nil || item.BuyPrice > 0 {
			continue
		}

		// Check purchase chance for each item
		if rand.Float64() > SHOP_PURCHASE_CHANCE_PER_ITEM {
			continue
		}

		// Random purchase amount between min and max, but not more than available
		purchaseAmount := rand.Intn(SHOP_MAX_PURCHASE_AMOUNT-SHOP_MIN_PURCHASE_AMOUNT+1) + SHOP_MIN_PURCHASE_AMOUNT
		if purchaseAmount > item.Amount {
			purchaseAmount = item.Amount
		}

		if purchaseAmount <= 0 {
			continue
		}

		// Calculate total price
		totalPrice := float64(purchaseAmount) * item.Price
		
		// Update item amount
		if err := tx.Model(&models.PropertyPublicItem{}).Where("id = ?", item.ID).
			Update("amount", item.Amount - purchaseAmount).Error; err != nil {
			return err
		}

		// Remove item if amount reaches 0
		if item.Amount - purchaseAmount <= 0 {
			if err := tx.Delete(&models.PropertyPublicItem{}, item.ID).Error; err != nil {
				return err
			}
		}

		totalMoneyEarned += uint32(totalPrice)
		itemsPurchased++

		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Simulated shop purchase", map[string]interface{}{
			"property_id": property.ID,
			"item_id": item.ItemID,
			"item_name": item.Name,
			"amount_purchased": purchaseAmount,
			"total_price": totalPrice,
		})
	}

	// Add money to property
	if totalMoneyEarned > 0 {
		lockedProperty.Money += totalMoneyEarned
		if err := tx.Save(&lockedProperty).Error; err != nil {
			return err
		}

		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Shop earned money from simulated purchases", map[string]interface{}{
			"property_id": property.ID,
			"money_earned": totalMoneyEarned,
			"items_purchased": itemsPurchased,
		})
	}

	return tx.Commit().Error
}

// simulateCasinoActivity simulates gambling with 60% lose chance (40% win rate for house)
func simulateCasinoActivity(db *gorm.DB, property *models.UserProperty) error {
	// Use pessimistic locking as per memory preference
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback()

	// Lock the property for update
	var lockedProperty models.UserProperty
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", property.ID).First(&lockedProperty).Error; err != nil {
		return err
	}

	// Random number of gambling sessions
	sessions := rand.Intn(CASINO_MAX_SESSIONS-CASINO_MIN_SESSIONS+1) + CASINO_MIN_SESSIONS
	
	for i := 0; i < sessions; i++ {
		// Random bet amount within defined range
		betAmount := uint32(rand.Intn(CASINO_MAX_BET_AMOUNT-CASINO_MIN_BET_AMOUNT+1) + CASINO_MIN_BET_AMOUNT)

		// Check if house wins based on defined probability
		houseWins := rand.Float64() < CASINO_HOUSE_WIN_CHANCE

		if houseWins {
			// House wins - add money to property
			// Check for potential overflow
			maxSafeMoney := ^uint32(0) - lockedProperty.Money
			if betAmount > maxSafeMoney {
				betAmount = maxSafeMoney
			}
			
			lockedProperty.Money += betAmount
			
			helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Simulated casino win for house", map[string]interface{}{
				"property_id": property.ID,
				"bet_amount": betAmount,
				"result": "house_wins",
			})
		} else {
			// Player wins - deduct money from property using defined payout multiplier
			payout := uint32(float64(betAmount) * CASINO_PLAYER_WIN_PAYOUT)
			
			if lockedProperty.Money >= payout {
				lockedProperty.Money -= payout
				
				helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Simulated casino win for player", map[string]interface{}{
					"property_id": property.ID,
					"bet_amount": betAmount,
					"payout": payout,
					"result": "player_wins",
				})
			} else {
				// Not enough money in casino, skip this bet
				helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Casino lacks funds for payout", map[string]interface{}{
					"property_id": property.ID,
					"required_payout": payout,
					"available_money": lockedProperty.Money,
				})
				continue
			}
		}
	}

	if err := tx.Save(&lockedProperty).Error; err != nil {
		return err
	}

	return tx.Commit().Error
}

// simulateGarageCrafting simulates crafting activities (10-30 items) and adds money to property
func simulateGarageCrafting(db *gorm.DB, property *models.UserProperty) error {
	// Use pessimistic locking as per memory preference  
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback()

	// Lock the property for update
	var lockedProperty models.UserProperty
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", property.ID).First(&lockedProperty).Error; err != nil {
		return err
	}

	// Random number of crafting jobs within defined range
	craftingJobs := rand.Intn(GARAGE_MAX_CRAFTING_JOBS-GARAGE_MIN_CRAFTING_JOBS+1) + GARAGE_MIN_CRAFTING_JOBS

	// Random payment per crafting job within defined range
	paymentPerJob := rand.Intn(GARAGE_MAX_PAYMENT_PER_JOB-GARAGE_MIN_PAYMENT_PER_JOB+1) + GARAGE_MIN_PAYMENT_PER_JOB
	
	totalEarnings := uint32(craftingJobs * paymentPerJob)

	// Check for potential overflow
	maxSafeMoney := ^uint32(0) - lockedProperty.Money
	if totalEarnings > maxSafeMoney {
		totalEarnings = maxSafeMoney
	}

	lockedProperty.Money += totalEarnings
	
	if err := tx.Save(&lockedProperty).Error; err != nil {
		return err
	}

	helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Simulated garage crafting activity", map[string]interface{}{
		"property_id": property.ID,
		"crafting_jobs": craftingJobs,
		"payment_per_job": paymentPerJob,
		"total_earnings": totalEarnings,
	})

	return tx.Commit().Error
}