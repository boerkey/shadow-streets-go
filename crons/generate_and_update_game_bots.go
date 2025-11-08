package crons

import (
	// Need for gorm.ErrRecordNotFound
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand" // Need for shuffling
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time" // Need for seeding random

	"gorm.io/gorm"
)

const (
	// Static Bot Constants
	STATIC_BOTS_PER_LEVEL_TIER = 5     // Number of static bots per 5-level tier
	STATIC_BOT_LEVEL_TIER_SIZE = 5     // Level increment for static bot tiers
	STATIC_BOT_MAX_LEVEL = 50          // Maximum level for static bots
	
	// Dynamic Bot Constants
	DYNAMIC_BOTS_PER_USER_RATIO = 2    // Target 2 dynamic bots for every 1 real user
	MAX_DYNAMIC_BOTS = 300             // Maximum number of dynamic bots
	
	// General Bot Constants
	STAT_VARIANCE_PERCENT = 0.2        // e.g., 0.2 means +/- 20% variance (reduced from 0.3)
	LEVEL_VARIANCE = 3                 // e.g., 3 means +/- 3 levels (reduced from 6)
	MIN_BOT_LEVEL = 1                  // Minimum level for a bot
	MIN_BOT_STAT = 1.0                 // Minimum value for any stat
	MIN_BOT_MONEY = 1000.0             // Minimum money for a bot
	MAX_BOT_MONEY = 50000.0            // Maximum money for a bot
	BOT_SPAWN_TRIBUTE_PERCENTAGE = 0.2 // 20% of bot's initial money
	MAX_TRIBUTE_AMOUNT_CAP = 500       // Maximum tribute a bot can pay at once
	
	// Bot Weakness Constants - Make bots weaker than players
	BOT_STAT_WEAKNESS_MULTIPLIER = 0.7  // Bots get 70% of player stats
	BOT_LEVEL_WEAKNESS_PENALTY = 3      // Bots are 3 levels lower than target
	BOT_EQUIPMENT_WEAKNESS_MULTIPLIER = 0.6 // Bot equipment is 60% as effective
	
	// Elite bot creation constants (for dynamic bots) - Reduced from before
	ELITE_BOT_CHANCE = 0.15            // 15% chance to create an elite bot (reduced from 25%)
	ELITE_LEVEL_BONUS = 5              // Levels to add above max player level (reduced from 10)
	ELITE_STAT_MULTIPLIER = 1.2        // Multiplier for elite bot stats (reduced from 1.5)
)

// processBotTribute handles the logic for a bot paying tribute to the district owner.
// The bot's money is modified in place (pointer receiver).
// The caller is responsible for saving the bot object after this function.
func processBotTribute(tx *gorm.DB, bot *models.User, districtID uint, botTypeForLog string) {
	if districtID == 0 {
		log.Printf("[TRIBUTE_DEBUG] processBotTribute called for %s bot %d (Name: %s) with invalid districtID 0. Skipping tribute.", botTypeForLog, bot.ID, bot.Name)
		return
	}

	log.Printf("[TRIBUTE_DEBUG] Processing tribute for %s bot %d (Name: %s). Initial Bot Money: %.2f, DistrictID: %d", botTypeForLog, bot.ID, bot.Name, bot.Money, districtID)

	var districtOwner models.DistrictOwner
	errOwner := tx.Where("district_id = ? AND owning_ends_at > ?", districtID, time.Now()).First(&districtOwner).Error
	if errOwner == nil && districtOwner.OwnerGangID != 0 {
		tributeAmountFloat := bot.Money * BOT_SPAWN_TRIBUTE_PERCENTAGE
		log.Printf("[TRIBUTE_DEBUG] %s Bot ID %d: Calculated pre-cap tributeAmountFloat: %.2f (BotMoney: %.2f, TributePercent: %.2f)", botTypeForLog, bot.ID, tributeAmountFloat, bot.Money, BOT_SPAWN_TRIBUTE_PERCENTAGE)

		// --- Apply Tribute Cap ---
		if tributeAmountFloat > MAX_TRIBUTE_AMOUNT_CAP {
			log.Printf("[TRIBUTE_DEBUG] %s Bot ID %d: Tribute amount %.2f exceeded cap %.2f. Capping tribute to %.2f.", botTypeForLog, bot.ID, tributeAmountFloat, MAX_TRIBUTE_AMOUNT_CAP, MAX_TRIBUTE_AMOUNT_CAP)
			tributeAmountFloat = MAX_TRIBUTE_AMOUNT_CAP
		}
		// --- End Tribute Cap ---

		if bot.Money >= tributeAmountFloat && tributeAmountFloat > 0 {
			// Fetch the actual owner gang for logging and verification
			var actualOwnerGang models.Gang
			errGang := tx.First(&actualOwnerGang, districtOwner.OwnerGangID).Error
			if errGang == nil {
				log.Printf("[TRIBUTE_DEBUG] %s Bot ID %d: Processing tribute for Owner Gang ID %d (Name: %s) of District %d.", botTypeForLog, bot.ID, actualOwnerGang.ID, actualOwnerGang.Name, districtID)
				bot.Money -= tributeAmountFloat // Deduct from bot (in memory)

				// Successfully deducted from bot, now update DistrictOwner's collected tribute
				districtOwner.CollectedTributeAmount += uint(tributeAmountFloat) // Assuming tributeAmountFloat can be safely converted to uint
				if errSaveDistrictOwner := tx.Save(&districtOwner).Error; errSaveDistrictOwner != nil {
					log.Printf("Warning: Failed to update CollectedTributeAmount for DistrictOwner %d (Gang %d, District %d) from %s bot %d: %v. Bot money was reduced, but collected amount not tracked.", districtOwner.ID, actualOwnerGang.ID, districtID, botTypeForLog, bot.ID, errSaveDistrictOwner)
					// Bot's money is already updated in memory. If DistrictOwner save fails, this tribute is "lost" in terms of accounting for DistrictOwner.
					// The calling function will save the bot with the reduced money.
				} else {
					log.Printf("[TRIBUTE_SUCCESS] %s Bot ID %d (Name: %s) paid %.2f tribute for District %d (Owner Gang: %s, ID: %d). DistrictOwner CollectedTribute updated to: %d.", botTypeForLog, bot.ID, bot.Name, tributeAmountFloat, districtID, actualOwnerGang.Name, actualOwnerGang.ID, districtOwner.CollectedTributeAmount)
				}
			} else {
				log.Printf("[TRIBUTE_WARN] Could not find owner gang ID %d for tribute from %s bot %d (Name: %s) in District %d: %v. Tribute not processed.", districtOwner.OwnerGangID, botTypeForLog, bot.ID, bot.Name, districtID, errGang)
				// If the gang doesn't exist, the bot does not pay the tribute.
			}
		} else {
			log.Printf("[TRIBUTE_DEBUG] %s Bot ID %d: Skipping tribute. Condition not met (bot.Money >= tributeAmountFloat && tributeAmountFloat > 0). Bot Money: %.2f, Tribute Amount: %.2f", botTypeForLog, bot.ID, bot.Money, tributeAmountFloat)
		}
	} else if errOwner == nil && districtOwner.OwnerGangID == 0 {
		log.Printf("[TRIBUTE_DEBUG] %s Bot ID %d: No owner gang ID set for District %d. Skipping tribute.", botTypeForLog, bot.ID, districtID)
	} else if errors.Is(errOwner, gorm.ErrRecordNotFound) {
		log.Printf("[TRIBUTE_DEBUG] %s Bot ID %d: No active district owner found for District %d. Skipping tribute.", botTypeForLog, bot.ID, districtID)
	} else if errOwner != nil {
		log.Printf("[TRIBUTE_WARN] Error checking district owner for tribute from %s bot %d (Name: %s) in District %d: %v", botTypeForLog, bot.ID, bot.Name, districtID, errOwner)
	}
}

// randomizeStat generates a randomized value around an average using percentage variance.
func randomizeStat(avg, variancePercent float64, minValue float64) float64 {
	if avg <= 0 {
		avg = minValue
	}
	variance := avg * variancePercent
	min := avg - variance
	max := avg + variance
	
	// Ensure the range is valid
	if min > max {
		min, max = max, min // Swap if min is greater than max
	}

	// Generate random value within the calculated range
	value := helpers.RandomBetween(min, max)

	// Ensure the value doesn't go below the minimum allowed stat value
	if value < minValue {
		return minValue
	}
	return value
}

// randomizeLevel generates a randomized level around an average level using fixed variance.
func randomizeLevel(avgLevel float64, levelVariance int, minLevel uint16) uint16 {
	avg := int(math.Round(avgLevel))
	if avg < int(minLevel) {
		avg = int(minLevel)
	}

	min := avg - levelVariance
	max := avg + levelVariance

	if min < int(minLevel) {
		min = int(minLevel)
	}

	// Generate random level within the calculated range (inclusive)
	level := uint16(math.Round(helpers.RandomBetween(float64(min), float64(max))))

	if level < minLevel { // Ensure minimum level after rounding
		level = minLevel
	}

	return level
}

func GenerateAndUpdateGameBots(db *gorm.DB) {
	log.Printf("=== STARTING BOT GENERATION CYCLE ===")
	startTime := time.Now()
	
	now := time.Now()
	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		if timeout.GameBotsResetAt != nil && now.Before(*timeout.GameBotsResetAt) {
			log.Printf("Bot generation on cooldown until %v. Skipping this cycle.", timeout.GameBotsResetAt)
			return
		}
	}	

	// --- Fetch Game Stats --- 
	var gameStats models.GameStats
	if err := db.First(&gameStats, 1).Error; err != nil {
		// If stats don't exist (e.g., first run), use defaults
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("⚠️  GameStats record not found. Using default values for bot generation.")
			gameStats = models.GameStats{
				AverageLevel:        float32(MIN_BOT_LEVEL),
				AverageStrength:     5.0,
				AverageDexterity:    5.0,
				AverageIntelligence: 5.0,
				AverageCharisma:     5.0,
				AverageMoney:        1000.0,
			}
		} else {
			log.Printf("❌ Error fetching GameStats: %v. Cannot proceed.", err)
			return // Critical error, stop execution
		}
	}

	log.Printf("📊 Using Game Stats - AvgLevel: %.2f, AvgMoney: %.2f, AvgStr: %.2f, AvgDex: %.2f, AvgInt: %.2f, AvgCha: %.2f", 
		gameStats.AverageLevel, gameStats.AverageMoney, gameStats.AverageStrength, gameStats.AverageDexterity, gameStats.AverageIntelligence, gameStats.AverageCharisma)

	// --- 1. Count Users and Bots ---
	var userCount int64
	if err := db.Model(&models.User{}).Where("role = ?", constants.ROLE_USER).Count(&userCount).Error; err != nil {
		log.Printf("❌ Error counting users: %v", err)
		return
	}

	var staticBotCount int64
	if err := db.Model(&models.User{}).Where("role = ?", constants.ROLE_STATIC_BOT).Count(&staticBotCount).Error; err != nil {
		log.Printf("❌ Error counting static bots: %v", err)
		return
	}

	var dynamicBotCount int64
	if err := db.Model(&models.User{}).Where("role = ?", constants.ROLE_DYNAMIC_BOT).Count(&dynamicBotCount).Error; err != nil {
		log.Printf("❌ Error counting dynamic bots: %v", err)
		return
	}

	log.Printf("👥 Current Population - Users: %d, Static Bots: %d, Dynamic Bots: %d (Total Bots: %d)", 
		userCount, staticBotCount, dynamicBotCount, staticBotCount+dynamicBotCount)

	// --- 2. Handle Static Bots ---
	log.Printf("🏗️  Phase 1: Managing Static Bots...")
	manageStaticBots(db, &gameStats)

	// --- 3. Handle Dynamic Bots ---
	log.Printf("⚡ Phase 2: Managing Dynamic Bots...")
	manageDynamicBots(db, &gameStats, userCount)

	// --- 4. Final Statistics ---
	var finalStaticCount, finalDynamicCount int64
	db.Model(&models.User{}).Where("role = ?", constants.ROLE_STATIC_BOT).Count(&finalStaticCount)
	db.Model(&models.User{}).Where("role = ?", constants.ROLE_DYNAMIC_BOT).Count(&finalDynamicCount)
	
	log.Printf("📈 Final Bot Counts - Static: %d, Dynamic: %d (Total: %d)", 
		finalStaticCount, finalDynamicCount, finalStaticCount+finalDynamicCount)

	// Set next reset time
	nextReset := now.Add(time.Hour * 6)
	timeout.GameBotsResetAt = &nextReset
	db.Save(&timeout)

	// Heal all bots to full health
	var bots []models.User
	if err := db.Where("role IN ?", []int{constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT}).Find(&bots).Error; err != nil {
		log.Printf("[CRON] [ERROR] GenerateAndUpdateGameBots: Failed to fetch bots: %v", err)
		return
	}

	for _, bot := range bots {
		maxHealth := helpers.GetMaxHealth(db, &bot)
		if err := db.Model(&bot).Update("health", maxHealth).Error; err != nil {
			log.Printf("[CRON] [ERROR] GenerateAndUpdateGameBots: Failed to heal bot %d: %v", bot.ID, err)
			continue
		}
		log.Printf("[CRON] [INFO] GenerateAndUpdateGameBots: Healed bot %d to full health: %.2f", bot.ID, float64(maxHealth))
	}

	elapsed := time.Since(startTime)
	log.Printf("✅ BOT GENERATION CYCLE COMPLETED in %v. Next cycle at: %v", elapsed, nextReset)
	log.Printf("=== END BOT GENERATION CYCLE ===")
}

// manageStaticBots handles the creation and updating of static bots (5 bots per 5-level tier up to level 50)
func manageStaticBots(db *gorm.DB, gameStats *models.GameStats) {
	log.Printf("🔧 Managing static bots...")
	
	// Calculate how many static bots we should have
	totalStaticBotsNeeded := (STATIC_BOT_MAX_LEVEL / STATIC_BOT_LEVEL_TIER_SIZE) * STATIC_BOTS_PER_LEVEL_TIER
	log.Printf("📋 Target: %d static bots (%d level tiers × %d bots per tier)", 
		totalStaticBotsNeeded, STATIC_BOT_MAX_LEVEL/STATIC_BOT_LEVEL_TIER_SIZE, STATIC_BOTS_PER_LEVEL_TIER)
	
	// Count existing static bots
	var existingStaticBots []models.User
	if err := db.Where("role = ?", constants.ROLE_STATIC_BOT).Find(&existingStaticBots).Error; err != nil {
		log.Printf("❌ Error fetching existing static bots: %v", err)
		return
	}
	
	log.Printf("📊 Found %d existing static bots to update", len(existingStaticBots))
	
	// Update existing static bots
	updatedCount := 0
	for _, bot := range existingStaticBots {
		if updateBotWithSharedLogic(db, &bot, gameStats, "Static") {
			updatedCount++
		}
	}
	log.Printf("✅ Updated %d existing static bots", updatedCount)
	
	// Check and create missing static bots for each level tier
	totalCreated := 0
	log.Printf("🔍 Checking level tiers for missing bots...")
	
	for level := STATIC_BOT_LEVEL_TIER_SIZE; level <= STATIC_BOT_MAX_LEVEL; level += STATIC_BOT_LEVEL_TIER_SIZE {
		// Count how many bots we have for this level tier
		var botsInTier int64
		if err := db.Model(&models.User{}).Where("role = ? AND level BETWEEN ? AND ?", 
			constants.ROLE_STATIC_BOT, level-STATIC_BOT_LEVEL_TIER_SIZE+1, level).Count(&botsInTier).Error; err != nil {
			log.Printf("❌ Error counting static bots for level tier %d: %v", level, err)
			continue
		}
		
		botsToCreate := STATIC_BOTS_PER_LEVEL_TIER - int(botsInTier)
		if botsToCreate > 0 {
			log.Printf("🏗️  Level tier %d: Found %d/%d bots, creating %d more", 
				level, botsInTier, STATIC_BOTS_PER_LEVEL_TIER, botsToCreate)
			
			for i := 0; i < botsToCreate; i++ {
				if createStaticBot(db, gameStats, uint16(level)) {
					totalCreated++
				}
			}
		} else {
			log.Printf("✅ Level tier %d: Complete (%d/%d bots)", level, botsInTier, STATIC_BOTS_PER_LEVEL_TIER)
		}
	}
	
	log.Printf("🎯 Static bot management complete: Updated %d, Created %d new bots", updatedCount, totalCreated)
}

// manageDynamicBots handles the creation and updating of dynamic bots based on user count
func manageDynamicBots(db *gorm.DB, gameStats *models.GameStats, userCount int64) {
	log.Printf("⚡ Managing dynamic bots...")
	
	// Count existing dynamic bots (exclude those in group fights from cleanup consideration)
	var dynamicBotCount int64
	if err := db.Model(&models.User{}).Where("role = ? AND status != ?", constants.ROLE_DYNAMIC_BOT, constants.USER_STATUS_IN_GROUP_FIGHT).Count(&dynamicBotCount).Error; err != nil {
		log.Printf("❌ Error counting dynamic bots: %v", err)
		return
	}
	
	// Calculate target dynamic bots
	targetDynamicBots := userCount * DYNAMIC_BOTS_PER_USER_RATIO
	log.Printf("📊 Calculation: %d users × %d ratio = %d target dynamic bots", 
		userCount, DYNAMIC_BOTS_PER_USER_RATIO, targetDynamicBots)
	
	if targetDynamicBots > MAX_DYNAMIC_BOTS {
		log.Printf("⚠️  Calculated target (%d) exceeds MAX_DYNAMIC_BOTS (%d). Capping to %d.", 
			targetDynamicBots, MAX_DYNAMIC_BOTS, MAX_DYNAMIC_BOTS)
		targetDynamicBots = MAX_DYNAMIC_BOTS
	}
	
	log.Printf("🎯 Target: %d dynamic bots, Current (available): %d (Difference: %+d)", 
		targetDynamicBots, dynamicBotCount, targetDynamicBots-dynamicBotCount)
	
	// Update existing dynamic bots
	var existingDynamicBots []models.User
	if err := db.Where("role = ?", constants.ROLE_DYNAMIC_BOT).Find(&existingDynamicBots).Error; err != nil {
		log.Printf("❌ Error fetching existing dynamic bots: %v", err)
	} else {
		log.Printf("🔄 Updating %d existing dynamic bots...", len(existingDynamicBots))
		updatedCount := 0
		for _, bot := range existingDynamicBots {
			if updateBotWithSharedLogic(db, &bot, gameStats, "Dynamic") {
				updatedCount++
			}
		}
		log.Printf("✅ Updated %d/%d dynamic bots", updatedCount, len(existingDynamicBots))
	}
	
	// Create or delete dynamic bots as needed
	if dynamicBotCount < targetDynamicBots {
		botsToCreate := targetDynamicBots - dynamicBotCount
		log.Printf("🏗️  Creating %d new dynamic bots...", botsToCreate)
		
		createdCount := 0
		for i := int64(0); i < botsToCreate; i++ {
			if createDynamicBot(db, gameStats) {
				createdCount++
			}
		}
		log.Printf("✅ Successfully created %d/%d dynamic bots", createdCount, botsToCreate)
		
	} else if dynamicBotCount > targetDynamicBots {
		botsToDelete := dynamicBotCount - targetDynamicBots
		log.Printf("🗑️  Deleting %d excess dynamic bots...", botsToDelete)
		deleteDynamicBots(db, int(botsToDelete))
	} else {
		log.Printf("✅ Dynamic bot count is optimal (%d)", dynamicBotCount)
	}
	
	log.Printf("🎯 Dynamic bot management complete")
}

// updateBotWithSharedLogic updates a bot using shared logic for both static and dynamic bots
func updateBotWithSharedLogic(tx *gorm.DB, bot *models.User, gameStats *models.GameStats, botType string) bool {
	tx = tx.Begin()
	if tx.Error != nil {
		log.Printf("❌ Error starting transaction for %s bot %d: %v", botType, bot.ID, tx.Error)
		return false
	}

	// Update bot's stats, money, level, etc.
	if err := updateBotStats(tx, bot, gameStats); err != nil {
		log.Printf("❌ Error updating stats for %s bot %d: %v. Rolling back.", botType, bot.ID, err)
		tx.Rollback()
		return false
	}

	// Randomize bot location
	if len(constants.Streets) > 0 {
		randomIndex := rand.Intn(len(constants.Streets))
		randomStreet := constants.Streets[randomIndex]
		bot.LocationX = randomStreet.LocationX
		bot.LocationY = randomStreet.LocationY
	}

	// Process tribute for the bot
	var districtIDForTribute uint = 0
	for _, street := range constants.Streets {
		if street.LocationX == bot.LocationX && street.LocationY == bot.LocationY {
			districtIDForTribute = street.ID
			break
		}
	}

	if districtIDForTribute != 0 {
		processBotTribute(tx, bot, districtIDForTribute, botType)
	}

	// Redistribute bot to properties
	if err := redistributeBotToProperties(tx, bot.ID, bot.Name); err != nil {
		log.Printf("⚠️  Failed to redistribute %s bot %d to properties: %v. Rolling back.", botType, bot.ID, err)
		tx.Rollback()
		return false
	}

	// Save the updated bot
	if err := tx.Save(bot).Error; err != nil {
		log.Printf("❌ Error saving %s bot %d: %v. Rolling back.", botType, bot.ID, err)
		tx.Rollback()
		return false
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		log.Printf("❌ Error committing transaction for %s bot %d: %v", botType, bot.ID, err)
		return false
	}

	log.Printf("✅ Successfully updated %s bot %d (Name: %s, Level: %d)", botType, bot.ID, bot.Name, bot.Level)
	return true
}

// createStaticBot creates a new static bot at a specific level tier
func createStaticBot(db *gorm.DB, gameStats *models.GameStats, targetLevel uint16) bool {
	tx := db.Begin()
	if tx.Error != nil {
		log.Printf("❌ Error starting transaction for static bot creation: %v", tx.Error)
		return false
	}

	// Create the bot with static bot role
	botID, err := createNewBotWithRole(tx, gameStats, constants.ROLE_STATIC_BOT, int(targetLevel))
	if err != nil {
		log.Printf("❌ Error creating static bot: %v", err)
		tx.Rollback()
		return false
	}

	if err := tx.Commit().Error; err != nil {
		log.Printf("❌ Error committing static bot creation: %v", err)
		tx.Rollback()
		return false
	}

	log.Printf("✅ Successfully created static bot ID:%d at level %d", botID, targetLevel)
	return true
}

// createDynamicBot creates a new dynamic bot
func createDynamicBot(db *gorm.DB, gameStats *models.GameStats) bool {
	tx := db.Begin()
	if tx.Error != nil {
		log.Printf("❌ Error starting transaction for dynamic bot creation: %v", tx.Error)
		return false
	}

	// Create the bot with dynamic bot role and variable level
	botID, err := createNewBotWithRole(tx, gameStats, constants.ROLE_DYNAMIC_BOT, 0) // 0 means use variable level
	if err != nil {
		log.Printf("❌ Error creating dynamic bot: %v", err)
		tx.Rollback()
		return false
	}

	if err := tx.Commit().Error; err != nil {
		log.Printf("❌ Error committing dynamic bot creation: %v", err)
		tx.Rollback()
		return false
	}

	log.Printf("✅ Successfully created dynamic bot ID:%d", botID)
	return true
}

// deleteDynamicBots removes excess dynamic bots
func deleteDynamicBots(db *gorm.DB, count int) {
	log.Printf("Attempting to delete %d excess dynamic bots...", count)
	
	var botIDsToDelete []uint
	// Exclude bots that are currently in group fights to prevent breaking active fights
	if err := db.Model(&models.User{}).Where("role = ? AND status != ?", constants.ROLE_DYNAMIC_BOT, constants.USER_STATUS_IN_GROUP_FIGHT).
		Order("RAND()").Limit(count).Pluck("id", &botIDsToDelete).Error; err != nil {
		log.Printf("Error fetching dynamic bot IDs for deletion: %v", err)
		return
	}

	if len(botIDsToDelete) == 0 {
		log.Printf("No dynamic bots found to delete")
		return
	}

	tx := db.Begin()
	deleteResult := tx.Unscoped().Where("id IN ?", botIDsToDelete).Delete(&models.User{})
	if deleteResult.Error != nil {
		log.Printf("Error deleting dynamic bots: %v", deleteResult.Error)
		tx.Rollback()
		return
	}

	if err := tx.Commit().Error; err != nil {
		log.Printf("Error committing dynamic bot deletion: %v", err)
		tx.Rollback()
	} else {
		log.Printf("Successfully deleted %d dynamic bots", deleteResult.RowsAffected)
	}
}

// createNewBotWithRole creates a new bot with specified role and optional target level
func createNewBotWithRole(tx *gorm.DB, gameStats *models.GameStats, role uint8, targetLevel int) (uint, error) {
	// Find a similar player to copy stats from
	var similarPlayer models.User
	playerFound := false

	if targetLevel > 0 {
		// For static bots, find player near target level
		levelRange := 5
		if err := tx.Where("role = ? AND level BETWEEN ? AND ? AND last_activity >= ?", 
			constants.ROLE_USER, targetLevel-levelRange, targetLevel+levelRange, 
			time.Now().Add(-7*24*time.Hour)).First(&similarPlayer).Error; err == nil {
			playerFound = true
		}
	} else {
		// For dynamic bots, find any active player
		if err := tx.Where("role = ? AND last_activity >= ?", 
			constants.ROLE_USER, time.Now().Add(-7*24*time.Hour)).
			Order("RAND()").First(&similarPlayer).Error; err == nil {
			playerFound = true
		}
	}

	// Create the new bot
	newBot := models.User{
		Role:         role,
		Name:         helpers.GenerateRandomUsername(12),
		Class:        uint8(helpers.RandomBetween(1, 3.99)),
		LastActivity: time.Now(),
	}

	if playerFound {
		// Copy stats from similar player with variance and weakness multipliers
		if targetLevel > 0 {
			newBot.Level = uint16(math.Max(float64(MIN_BOT_LEVEL), float64(targetLevel) - BOT_LEVEL_WEAKNESS_PENALTY))
		} else {
			baseLevel := randomizeLevel(float64(similarPlayer.Level), LEVEL_VARIANCE, MIN_BOT_LEVEL)
			newBot.Level = uint16(math.Max(float64(MIN_BOT_LEVEL), float64(baseLevel) - BOT_LEVEL_WEAKNESS_PENALTY))
		}
		
		newBot.Class = similarPlayer.Class
		newBot.Strength = randomizeStat(float64(similarPlayer.Strength) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		newBot.Dexterity = randomizeStat(float64(similarPlayer.Dexterity) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		newBot.Intelligence = randomizeStat(float64(similarPlayer.Intelligence) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		newBot.Charisma = randomizeStat(float64(similarPlayer.Charisma) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		newBot.Money = math.Min(MAX_BOT_MONEY, math.Max(MIN_BOT_MONEY, randomizeStat(float64(similarPlayer.Money) * BOT_STAT_WEAKNESS_MULTIPLIER, 0.3, MIN_BOT_MONEY)))
	} else {
		// Use global averages with weakness multipliers
		if targetLevel > 0 {
			newBot.Level = uint16(math.Max(float64(MIN_BOT_LEVEL), float64(targetLevel) - BOT_LEVEL_WEAKNESS_PENALTY))
		} else {
			baseLevel := randomizeLevel(float64(gameStats.AverageLevel), LEVEL_VARIANCE, MIN_BOT_LEVEL)
			newBot.Level = uint16(math.Max(float64(MIN_BOT_LEVEL), float64(baseLevel) - BOT_LEVEL_WEAKNESS_PENALTY))
		}
		
		newBot.Strength = randomizeStat(float64(gameStats.AverageStrength) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		newBot.Dexterity = randomizeStat(float64(gameStats.AverageDexterity) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		newBot.Intelligence = randomizeStat(float64(gameStats.AverageIntelligence) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		newBot.Charisma = randomizeStat(float64(gameStats.AverageCharisma) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		newBot.Money = math.Min(MAX_BOT_MONEY, math.Max(MIN_BOT_MONEY, randomizeStat(float64(gameStats.AverageMoney) * BOT_STAT_WEAKNESS_MULTIPLIER, 0.3, MIN_BOT_MONEY)))
	}

	// Set random location
	if len(constants.Streets) > 0 {
		randomIndex := rand.Intn(len(constants.Streets))
		randomStreet := constants.Streets[randomIndex]
		newBot.LocationX = randomStreet.LocationX
		newBot.LocationY = randomStreet.LocationY
	}

	// Create the bot in database
	if err := tx.Create(&newBot).Error; err != nil {
		return 0, fmt.Errorf("failed to create bot: %w", err)
	}

	// Create timeout record for the bot to ensure attack functionality works
	botTimeout := models.UserTimeout{
		UserID: newBot.ID,
	}
	if err := tx.Create(&botTimeout).Error; err != nil {
		log.Printf("[WARNING] createNewBotWithRole: Failed to create timeout record for bot %d: %v", newBot.ID, err)
		// Don't fail the bot creation for this, but log it
	}

	// Copy items from the similar player if found
	if playerFound {
		copyPlayerItems(tx, &similarPlayer, &newBot)
	}

	// Process tribute and redistribute to properties
	var districtID uint = 0
	for _, street := range constants.Streets {
		if street.LocationX == newBot.LocationX && street.LocationY == newBot.LocationY {
			districtID = street.ID
			break
		}
	}

	if districtID != 0 {
		processBotTribute(tx, &newBot, districtID, "New")
	}

	if err := redistributeBotToProperties(tx, newBot.ID, newBot.Name); err != nil {
			log.Printf("Failed to redistribute new bot %d to properties: %v", newBot.ID, err)
	}

	// Save final bot state
	if err := tx.Save(&newBot).Error; err != nil {
		return 0, fmt.Errorf("failed to save final bot state: %w", err)
	}

	return newBot.ID, nil
}

// updateBotStats updates the bot by copying stats from a similar active player
func updateBotStats(tx *gorm.DB, bot *models.User, globalAvgStats *models.GameStats) error {
	// Find a comparable active player to copy from
	activeTimeWindow := time.Now().Add(-168 * time.Hour) // 7 days
	
	var similarPlayer models.User
	playerFound := false
	
	// Try to find a player close to bot's current level
	levelRange := 10 // Allow wider range for better matches
	minLevel := int(bot.Level) - levelRange
	if minLevel < 1 {
		minLevel = 1
	}
	maxLevel := int(bot.Level) + levelRange
	
	err := tx.Where("role = ? AND last_activity >= ? AND level BETWEEN ? AND ?", 
		constants.ROLE_USER, activeTimeWindow, minLevel, maxLevel).
		Order("RAND()").First(&similarPlayer).Error
		
	if err == nil {
		playerFound = true
		log.Printf("[BOT_UPDATE] Bot %d: Found similar player %d (Lvl %d) to copy from.", bot.ID, similarPlayer.ID, similarPlayer.Level)
	} else {
		// Fallback: find any active player
		err = tx.Where("role = ? AND last_activity >= ?", constants.ROLE_USER, activeTimeWindow).
			Order("RAND()").First(&similarPlayer).Error
		if err == nil {
			playerFound = true
			log.Printf("[BOT_UPDATE] Bot %d: Found fallback player %d (Lvl %d) to copy from.", bot.ID, similarPlayer.ID, similarPlayer.Level)
		} else {
			log.Printf("[BOT_UPDATE] Bot %d: No active players found. Using global averages.", bot.ID)
		}
	}
	
	if playerFound {
		// Update bot based on similar player with variance and weakness multipliers
		baseLevel := randomizeLevel(float64(similarPlayer.Level), LEVEL_VARIANCE/2, MIN_BOT_LEVEL) // Use smaller variance for copying
		bot.Level = uint16(math.Max(float64(MIN_BOT_LEVEL), float64(baseLevel) - BOT_LEVEL_WEAKNESS_PENALTY))
		bot.Class = similarPlayer.Class
		bot.Strength = randomizeStat(similarPlayer.Strength * BOT_STAT_WEAKNESS_MULTIPLIER, 0.2, MIN_BOT_STAT)
		bot.Dexterity = randomizeStat(similarPlayer.Dexterity * BOT_STAT_WEAKNESS_MULTIPLIER, 0.2, MIN_BOT_STAT)
		bot.Intelligence = randomizeStat(similarPlayer.Intelligence * BOT_STAT_WEAKNESS_MULTIPLIER, 0.2, MIN_BOT_STAT)
		bot.Charisma = randomizeStat(similarPlayer.Charisma * BOT_STAT_WEAKNESS_MULTIPLIER, 0.2, MIN_BOT_STAT)
		bot.Money = math.Min(MAX_BOT_MONEY, math.Max(MIN_BOT_MONEY, randomizeStat(similarPlayer.Money * BOT_STAT_WEAKNESS_MULTIPLIER, 0.3, MIN_BOT_MONEY)))
		
		// Copy items from similar player
		copyPlayerItems(tx, &similarPlayer, bot)
		
	} else {
		// Fallback to global averages with weakness multipliers
		baseLevel := randomizeLevel(float64(globalAvgStats.AverageLevel), LEVEL_VARIANCE, MIN_BOT_LEVEL)
		bot.Level = uint16(math.Max(float64(MIN_BOT_LEVEL), float64(baseLevel) - BOT_LEVEL_WEAKNESS_PENALTY))
		bot.Class = uint8(helpers.RandomBetween(1, 3.99))
		bot.Strength = randomizeStat(float64(globalAvgStats.AverageStrength) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		bot.Dexterity = randomizeStat(float64(globalAvgStats.AverageDexterity) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		bot.Intelligence = randomizeStat(float64(globalAvgStats.AverageIntelligence) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		bot.Charisma = randomizeStat(float64(globalAvgStats.AverageCharisma) * BOT_STAT_WEAKNESS_MULTIPLIER, STAT_VARIANCE_PERCENT, MIN_BOT_STAT)
		bot.Money = math.Min(MAX_BOT_MONEY, math.Max(MIN_BOT_MONEY, randomizeStat(float64(globalAvgStats.AverageMoney) * BOT_STAT_WEAKNESS_MULTIPLIER, 0.3, MIN_BOT_MONEY)))
	}
	
	// Set XP appropriately for new level
	bot.RequiredExperience = float64(bot.Level * bot.Level * 10)
	bot.Experience = helpers.RandomBetween(0, bot.RequiredExperience*0.8) // Random progress towards next level

	// Save the updated bot
	if err := tx.Save(bot).Error; err != nil {
		return fmt.Errorf("failed to save updated bot: %w", err)
	}

	// Recalculate bonuses based on new stats
	helpers.CalculateUserBonuses(tx, bot)

	log.Printf("[BOT_UPDATE_COMPLETE] Bot %d updated to Level %d. Money: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f", 
		bot.ID, bot.Level, bot.Money, bot.Strength, bot.Dexterity, bot.Intelligence, bot.Charisma)
	return nil
}

// copyPlayerItems copies equipped items from a player to a bot
func copyPlayerItems(tx *gorm.DB, fromPlayer *models.User, toBot *models.User) {
	// Remove bot's current equipped items first
	tx.Unscoped().Where("user_id = ? AND is_equipped = ?", toBot.ID, true).Delete(&models.UserWeaponItem{})
	tx.Unscoped().Where("user_id = ? AND is_equipped = ?", toBot.ID, true).Delete(&models.UserArmorItem{})
	tx.Unscoped().Where("user_id = ? AND is_equipped = ?", toBot.ID, true).Delete(&models.UserHelmetItem{})
	
	// Copy weapon
	var playerWeapon models.UserWeaponItem
	if err := tx.Where("user_id = ? AND is_equipped = ?", fromPlayer.ID, true).First(&playerWeapon).Error; err == nil {
		botWeapon := models.UserWeaponItem{
			UserID:         toBot.ID,
			ItemID:         playerWeapon.ItemID,
			Name:           playerWeapon.Name,
			Damage:         math.Max(1.0, playerWeapon.Damage * BOT_EQUIPMENT_WEAKNESS_MULTIPLIER * helpers.RandomBetween(0.8, 1.2)),
			IsEquipped:     true,
			Quality:        playerWeapon.Quality,
			Properties:     playerWeapon.Properties,
			RequiredLevel:  playerWeapon.RequiredLevel,
			BaseMainStats:  playerWeapon.BaseMainStats,
			BaseSubStats:   playerWeapon.BaseSubStats,
		}
		if createErr := tx.Create(&botWeapon).Error; createErr != nil {
			log.Printf("[COPY_ITEMS] Failed to copy weapon for bot %d: %v", toBot.ID, createErr)
		} else {
			log.Printf("[COPY_ITEMS] Copied weapon %s to bot %d", botWeapon.Name, toBot.ID)
		}
	}
	
	// Copy armor
	var playerArmor models.UserArmorItem
	if err := tx.Where("user_id = ? AND is_equipped = ?", fromPlayer.ID, true).First(&playerArmor).Error; err == nil {
		botArmor := models.UserArmorItem{
			UserID:         toBot.ID,
			ItemID:         playerArmor.ItemID,
			Name:           playerArmor.Name,
			Defence:        math.Max(0, playerArmor.Defence * BOT_EQUIPMENT_WEAKNESS_MULTIPLIER * helpers.RandomBetween(0.8, 1.2)),
			IsEquipped:     true,
			Quality:        playerArmor.Quality,
			Properties:     playerArmor.Properties,
			RequiredLevel:  playerArmor.RequiredLevel,
			BaseMainStats:  playerArmor.BaseMainStats,
			BaseSubStats:   playerArmor.BaseSubStats,
		}
		if createErr := tx.Create(&botArmor).Error; createErr != nil {
			log.Printf("[COPY_ITEMS] Failed to copy armor for bot %d: %v", toBot.ID, createErr)
		} else {
			log.Printf("[COPY_ITEMS] Copied armor %s to bot %d", botArmor.Name, toBot.ID)
		}
	}

	// Copy helmet
	var playerHelmet models.UserHelmetItem
	if err := tx.Where("user_id = ? AND is_equipped = ?", fromPlayer.ID, true).First(&playerHelmet).Error; err == nil {
		botHelmet := models.UserHelmetItem{
			UserID:         toBot.ID,
			ItemID:         playerHelmet.ItemID,
			Name:           playerHelmet.Name,
			Health:         math.Max(0, playerHelmet.Health * BOT_EQUIPMENT_WEAKNESS_MULTIPLIER * helpers.RandomBetween(0.8, 1.2)),
			IsEquipped:     true,
			Quality:        playerHelmet.Quality,
			Properties:     playerHelmet.Properties,
			RequiredLevel:  playerHelmet.RequiredLevel,
			BaseMainStats:  playerHelmet.BaseMainStats,
			BaseSubStats:   playerHelmet.BaseSubStats,
		}
		if createErr := tx.Create(&botHelmet).Error; createErr != nil {
			log.Printf("[COPY_ITEMS] Failed to copy helmet for bot %d: %v", toBot.ID, createErr)
		} else {
			log.Printf("[COPY_ITEMS] Copied helmet %s to bot %d", botHelmet.Name, toBot.ID)
		}
	}
}

func addBotToPropertyVisitors(tx *gorm.DB, botID uint, botName string) error {
	// Get bot's location to prefer properties in the same street
	var bot models.User
	if err := tx.Select("location_x, location_y").Where("id = ?", botID).First(&bot).Error; err != nil {
		// Continue with random selection if we can't get bot location
	}

	var allPropertyIDs []uint
	var localPropertyIDs []uint

	// --- 1. Get all Property IDs ---
	err := tx.Model(&models.UserProperty{}).Pluck("id", &allPropertyIDs).Error

	// --- 2. Handle Query Result ---
	if err != nil {
		if len(allPropertyIDs) == 0 {
			return fmt.Errorf("failed to fetch any property IDs: %w", err)
		}
	}

	totalFoundProperties := len(allPropertyIDs)
	if totalFoundProperties == 0 {
		return nil // Nothing to do
	}

	// --- 3. Get properties in bot's street (if bot location was found) ---
	if bot.LocationX != 0 || bot.LocationY != 0 { // Check if we got valid bot location
		var localProperties []models.UserProperty
		if err := tx.Select("id").Where("location_x = ? AND location_y = ?", bot.LocationX, bot.LocationY).Find(&localProperties).Error; err == nil {
			for _, prop := range localProperties {
				localPropertyIDs = append(localPropertyIDs, prop.ID)
			}
		}
	}

	// --- 4. Determine how many properties to visit (1-3) ---
	numPropertiesToVisit := 1 + rand.Intn(3) // Random number between 1 and 3
	if numPropertiesToVisit > totalFoundProperties {
		numPropertiesToVisit = totalFoundProperties
	}

	// --- 5. Select properties with preference for local ones ---
	var selectedPropertyIDs []uint
	
	for i := 0; i < numPropertiesToVisit; i++ {
		var propertyPool []uint
		
		// 70% chance to pick from local properties (if available), 30% from all properties
		if len(localPropertyIDs) > 0 && rand.Float64() < 0.7 {
			propertyPool = localPropertyIDs
		} else {
			propertyPool = allPropertyIDs
		}
		
		// Remove already selected properties from the pool
		var availableProperties []uint
		for _, propID := range propertyPool {
			alreadySelected := false
			for _, selectedID := range selectedPropertyIDs {
				if propID == selectedID {
					alreadySelected = true
					break
				}
			}
			if !alreadySelected {
				availableProperties = append(availableProperties, propID)
			}
		}
		
		// If no available properties in preferred pool, use the other pool
		if len(availableProperties) == 0 {
			if len(localPropertyIDs) > 0 && rand.Float64() < 0.7 {
				// Was trying local, now try all properties
				propertyPool = allPropertyIDs
			} else {
				// Was trying all, now try local
				propertyPool = localPropertyIDs
			}
			
			for _, propID := range propertyPool {
				alreadySelected := false
				for _, selectedID := range selectedPropertyIDs {
					if propID == selectedID {
						alreadySelected = true
						break
					}
				}
				if !alreadySelected {
					availableProperties = append(availableProperties, propID)
				}
			}
		}
		
		// If still no available properties, break
		if len(availableProperties) == 0 {
			break
		}
		
		// Select random property from available pool
		randomIndex := rand.Intn(len(availableProperties))
		selectedPropertyIDs = append(selectedPropertyIDs, availableProperties[randomIndex])
	}

	// --- 6. Add Bot as Visitor to selected properties ---
	for _, propertyID := range selectedPropertyIDs {
		visitor := models.PropertyVisitor{
			PropertyID:     propertyID,
			UserID:         botID,
			Name:           botName,
			Message:        generateBotMessage(),
			NumberOfVisits: 1,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}

		if errCreate := tx.Create(&visitor).Error; errCreate != nil {
		}	
	}

	return nil
}

// redistributeBotToProperties removes old property visitor records for a bot and adds it to new properties.
func redistributeBotToProperties(tx *gorm.DB, botID uint, botName string) error {
	// Remove existing property visitor records for this bot
	if err := tx.Where("user_id = ?", botID).Delete(&models.PropertyVisitor{}).Error; err != nil {
		// Continue anyway, as this is not critical
	}
	
	// Add bot to new properties
	return addBotToPropertyVisitors(tx, botID, botName)
}

// generateBotMessage returns a random message that a bot might leave on a property
func generateBotMessage() string {
	messages := []string{
		"Looking for trouble...",
		"I'm watching you.",
		"This place could use some new management.",
		"Just passing through. For now.",
		"Nice spot. Be a shame if something happened to it.",
		"I'll be back.",
		"This territory looks ripe for the taking.",
		"Always on the hunt.",
		"I've seen better.",
		"Your security is lacking.",
		"Marking my territory.",
		"Easy pickings here.",
		"Interesting place you've got.",
		"Shadow business awaits.",
		"Consider this a warning.",
	}

	msgIndex := int(math.Floor(helpers.RandomBetween(0, float64(len(messages)))))
	if msgIndex >= len(messages) {
		msgIndex = len(messages) - 1
	}

	return messages[msgIndex]
}

// Bot name lists
var (
	// Regular bot base names
	botBaseNames = []string{
		// Stealthy/Shadow themed
		"Shadow", "Ghost", "Phantom", "Wraith", "Shade", "Specter",
		
		// Animal themed
		"Wolf", "Raven", "Hawk", "Viper", "Fox", "Tiger",
		
		// Tech themed
		"Cyber", "Neon", "Pulse", "Data", "Code", "Byte",
		
		// Short and punchy
		"Zap", "Blitz", "Flux", "Jinx", "Vex", "Hex",
		"Zyx", "Qix", "Rix", "Nyx", "Pix", "Dex",
		
		// Funny/creative
		"MemeLord", "WiFiThief", "BugFixer", "NoobSlayer", "PizzaBot", "TacoError",
		"GlitchGod", "ByteMe", "HackerCat", "PixelPunk", "DataNinja", "CodeMonkey",
		
		// Tech references
		"NullPtr", "StackFlow", "GitCommit", "SyntaxErr", "ApiDown", "CacheHit",
		"MemLeak", "CompileErr", "DebugThis", "TestFail", "MergeFail", "BranchOut",
	}

	// Elite bot name components
	elitePrefixes = []string{
		// Authority titles
		"Lord", "King", "Queen", "Baron", "Duke", "Master",
		"Prime", "Alpha", "Omega", "Apex", "Elite", "Supreme",
		
		// Tech authority
		"Admin", "Root", "Sudo", "Chief", "Boss", "Leader",
		
		// Game references
		"Legend", "Mythic", "Epic", "Ultra", "Mega", "Hyper",
	}

	eliteBaseWords = []string{
		// Power themes
		"Shadow", "Void", "Blade", "Storm", "Flame", "Frost",
		
		// Tech themes
		"Code", "Cyber", "Data", "Pulse", "Core", "Grid",
		
		// Status themes
		"Elite", "Prime", "Royal", "Power", "Force", "Guard",
	}

	// Roman numerals for elite bot names
	romanNumerals = []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X"}
)

// generateBotName creates a name for a bot (max 12 characters)
func generateBotName() string {
	// Get a random base name
	nameIndex := int(math.Floor(helpers.RandomBetween(0, float64(len(botBaseNames)))))
	if nameIndex >= len(botBaseNames) {
		nameIndex = len(botBaseNames) - 1
	}
	baseName := botBaseNames[nameIndex]
	
	// Add a 3-digit numeric suffix to ensure better uniqueness
	suffix := fmt.Sprintf("%03d", int(helpers.RandomBetween(1, 999)))
	
	// If base name is too long, truncate it to ensure total length ≤ 12 with suffix
	maxBaseLength := 9 // 12 - 3 digits
	if len(baseName) > maxBaseLength {
		baseName = baseName[:maxBaseLength]
	}
	
	return baseName + suffix
}

// generateEliteBotName creates a name for an elite bot (max 12 characters)
func generateEliteBotName() string {
	// Get random prefix and base word
	prefixIndex := int(math.Floor(helpers.RandomBetween(0, float64(len(elitePrefixes)))))
	baseIndex := int(math.Floor(helpers.RandomBetween(0, float64(len(eliteBaseWords)))))
	romanIndex := int(math.Floor(helpers.RandomBetween(0, float64(len(romanNumerals)))))
	
	if prefixIndex >= len(elitePrefixes) {
		prefixIndex = len(elitePrefixes) - 1
	}
	if baseIndex >= len(eliteBaseWords) {
		baseIndex = len(eliteBaseWords) - 1
	}
	if romanIndex >= len(romanNumerals) {
		romanIndex = len(romanNumerals) - 1
	}
	
	prefix := elitePrefixes[prefixIndex]
	baseWord := eliteBaseWords[baseIndex]
	numeral := romanNumerals[romanIndex]
	
	// Combine parts with underscore and roman numeral
	name := prefix + "_" + baseWord + numeral
	
	// Ensure we don't exceed 12 characters
	if len(name) > 12 {
		// If too long, use shorter format: First letter of prefix + baseword + numeral
		name = string(prefix[0]) + "_" + baseWord + numeral
		if len(name) > 12 {
			// If still too long, truncate baseword
			maxBaseLength := 10 - len(numeral) // 12 - 2 (for prefix initial and underscore)
			name = string(prefix[0]) + "_" + baseWord[:maxBaseLength] + numeral
		}
	}
	
	return name
}

