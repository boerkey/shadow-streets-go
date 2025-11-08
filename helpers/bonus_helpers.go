package helpers

import (
	"encoding/json"
	"shadow-streets/constants"
	"shadow-streets/models"

	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CalculateUserBonuses(db *gorm.DB, user *models.User) {
	// CRITICAL FIX: Skip bonus recalculation during group fights to prevent health restoration
	isInGroupFight, err := IsUserInActiveGroupFight(db, user.ID)
	if err != nil {
		// Log error but continue - assume not in group fight to avoid blocking progression
		LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to check group fight status during bonus calculation", map[string]interface{}{
			"user_id": user.ID,
			"error": err.Error(),
		})
		isInGroupFight = false
	}
	
	if isInGroupFight {
		// Log that bonus recalculation was skipped during group fight
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Skipped bonus recalculation due to active group fight", map[string]interface{}{
			"user_id": user.ID,
		})
		return // Early return - skip all bonus calculations during group fights
	}
	
	// --- Logging specific to UserID 6 ---
	isTargetUser := user.ID == 6
	if isTargetUser {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "--- Calculating bonuses for UserID 6 ---", map[string]interface{}{
			"user_id": user.ID,
		})
	}
	// --- End Logging ---

	// Initialize bonus details map to track sources of bonuses
	bonusDetails := make(map[string]interface{})

	// 1. Calculate flat property bonuses
	var flats []models.UserProperty
	err = db.Preload("Upgrades").Where("user_id = ? AND type = ?", user.ID, constants.PROPERTY_TYPE_FLAT).Find(&flats).Error
	if err != nil {
		// Don't return immediately, allow calculation to proceed with defaults
		// return // Removed return
		if isTargetUser {
			LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "Error fetching flats during bonus calculation", map[string]interface{}{
				"user_id": user.ID,
				"error": err.Error(),
			})
		}
	} else if isTargetUser {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Found flats for user", map[string]interface{}{
			"user_id": user.ID,
			"flat_count": len(flats),
		})
	}

	var BASE_MAX_HEALTH = constants.DEFAULT_HEALTH + (float64(user.Level - 1) * constants.HEALTH_PER_LEVEL)
	var BASE_MAX_ENERGY = constants.DEFAULT_ENERGY + (float64(user.Level - 1) * constants.ENERGY_PER_LEVEL)

	MAX_HP_ENERGY_UPGRADE := constants.FlatUpgrade1
	HP_ENERGY_REGEN_UPGRADE := constants.FlatUpgrade2

	var MAX_HP_ENERGY_BONUS = 0
	var HP_REGEN_BONUS float64 = 0
	var ENERGY_REGEN_BONUS float64 = 0

	// Track property bonuses in detail
	flatBonuses := make(map[string]float64)
	activeFlats := 0
	inactiveFlats := 0
	
	for _, flat := range flats {
		// --- DEBUGGING INACTIVE PROPERTY TEST --- 
		// fmt.Printf("[DEBUG] Checking Flat ID: %d, Status: %d (Type: %T)\n", flat.ID, flat.Status, flat.Status)
		// fmt.Printf("[DEBUG] Comparing against Active Status: %d (Type: %T)\n", constants.PROPERTY_STATUS_ACTIVE, constants.PROPERTY_STATUS_ACTIVE)
		// comparisonResult := flat.Status != constants.PROPERTY_STATUS_ACTIVE
		// fmt.Printf("[DEBUG] Result of (flat.Status != ACTIVE): %t\n", comparisonResult)
		// --- END DEBUGGING --- 
		
		// Skip inactive/poorly maintained flats
		if flat.Status != constants.PROPERTY_STATUS_ACTIVE { // 1 = ACTIVE/WELL_MAINTAINED
			// fmt.Println("[DEBUG] Status is NOT active, incrementing inactiveFlats and continuing...") // DEBUG
			inactiveFlats++
			if isTargetUser { LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Flat inactive, skipping property bonuses", map[string]interface{}{
				"user_id": user.ID,
				"flat_id": flat.ID,
			}) }
			continue
		}
		
		// fmt.Println("[DEBUG] Status IS active, incrementing activeFlats...") // DEBUG
		activeFlats++
		if isTargetUser { LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Processing active Flat", map[string]interface{}{
			"user_id": user.ID,
			"flat_id": flat.ID,
		}) }
		for _, upgrade := range flat.Upgrades {
			upgradeLevel := upgrade.Level
			if upgrade.UpgradeID == MAX_HP_ENERGY_UPGRADE.ID {
				bonus := MAX_HP_ENERGY_UPGRADE.Bonus[upgradeLevel-1]
				MAX_HP_ENERGY_BONUS += int(bonus)
				flatBonuses[constants.USER_BONUS_TYPE_MAX_HEALTH] += bonus
				flatBonuses[constants.USER_BONUS_TYPE_MAX_ENERGY] += bonus
			}

			if upgrade.UpgradeID == HP_ENERGY_REGEN_UPGRADE.ID {
				bonuses := HP_ENERGY_REGEN_UPGRADE.Bonuses[upgradeLevel-1]
				if val, ok := bonuses[constants.ITEM_SUB_PROPERTY_HEALTH_REGEN]; ok {
					HP_REGEN_BONUS += val
					flatBonuses[constants.USER_BONUS_TYPE_HEALTH_REGEN] += val
				}
				if val, ok := bonuses[constants.ITEM_SUB_PROPERTY_ENERGY_REGEN]; ok {
					ENERGY_REGEN_BONUS += val
					flatBonuses[constants.USER_BONUS_TYPE_ENERGY_REGEN] += val
				}
			}
		}
	}
	
	if len(flats) > 0 {
		// Add flat statistics to bonus details
		flatBonuses["active_flats"] = float64(activeFlats)
		flatBonuses["inactive_flats"] = float64(inactiveFlats)
		flatBonuses["total_flats"] = float64(len(flats))
	}
	
	bonusDetails["property_bonuses"] = flatBonuses

	// 2. Calculate equipment bonuses
	equipmentBonuses := make(map[string]float64)
	var maxHealthBonus float64 = 0
	var maxEnergyBonus float64 = 0
	var itemDropChanceBonus float64 = 0
	var upgradeChanceBonus float64 = 0
	var moneyGain float64 = 0
	var prisonEscapeChance float64 = 0
	var hospitalEscapeChance float64 = 0
	var criticalChanceBonus float64 = 0
	var experienceGainBonus float64 = 0

	
	// Load user's items if not already loaded
	var userWithItems models.User
	if len(user.WeaponItem) == 0 || len(user.ArmorItem) == 0 || len(user.HelmetItem) == 0 {
		// OPTIMIZATION: Load only equipped items instead of all items
		if err := db.Preload("WeaponItem", "is_equipped = ?", true).
			Preload("ArmorItem", "is_equipped = ?", true).
			Preload("HelmetItem", "is_equipped = ?", true).
			First(&userWithItems, user.ID).Error; err == nil {
			// Debug to check if we're properly loading the items
			// fmt.Printf("[DEBUG] Loading items for user %d: %d weapons, %d armors, %d helmets\n", 
			// 	userWithItems.ID, len(userWithItems.WeaponItem), len(userWithItems.ArmorItem), len(userWithItems.HelmetItem))
			
			// Weapon bonuses (preloaded path) - only equipped items loaded
			for _, weapon := range userWithItems.WeaponItem {
				// No need to check IsEquipped since we only loaded equipped items
				// fmt.Printf("[DEBUG] Processing equipped weapon: %s (ID: %d)\n", weapon.Name, weapon.ID)
				// fmt.Printf("[DEBUG] Weapon properties: %+v\n", weapon.Properties)
				
				// Use the helper function to process all properties
				itemBonuses := ProcessItemProperties(weapon.Properties)
				// fmt.Printf("[DEBUG] Processed weapon bonuses: %+v\n", itemBonuses)
				
				// Add bonuses to overall equipment bonuses
				for bonusType, value := range itemBonuses {
					equipmentBonuses[bonusType] += value
					// fmt.Printf("[DEBUG] Added weapon bonus: %s = %f\n", bonusType, value)
					
					// Also update specific tracked bonuses
					switch bonusType {
					case constants.USER_BONUS_TYPE_MAX_HEALTH:
						maxHealthBonus += value
						// fmt.Printf("[DEBUG] Added to maxHealthBonus: +%f (total: %f)\n", value, maxHealthBonus)
					case constants.USER_BONUS_TYPE_MAX_ENERGY:
						maxEnergyBonus += value
						// fmt.Printf("[DEBUG] Added to maxEnergyBonus: +%f (total: %f)\n", value, maxEnergyBonus)
					case constants.USER_BONUS_TYPE_HEALTH_REGEN:
						HP_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to HP_REGEN_BONUS: +%f (total: %f)\n", value, HP_REGEN_BONUS)
					case constants.USER_BONUS_TYPE_ENERGY_REGEN:
						ENERGY_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to ENERGY_REGEN_BONUS: +%f (total: %f)\n", value, ENERGY_REGEN_BONUS)
					case constants.USER_BONUS_ITEM_DROP_CHANCE:
						itemDropChanceBonus += value
						// fmt.Printf("[DEBUG] Added to itemDropChanceBonus: +%f (total: %f)\n", value, itemDropChanceBonus)
					case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
						upgradeChanceBonus += value
						// fmt.Printf("[DEBUG] Added to upgradeChanceBonus: +%f (total: %f)\n", value, upgradeChanceBonus)
					case constants.USER_BONUS_TYPE_MONEY_GAIN:
						moneyGain += value
						// fmt.Printf("[DEBUG] Added to moneyGain: +%f (total: %f)\n", value, moneyGain)
					case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
						prisonEscapeChance += value
						// fmt.Printf("[DEBUG] Added to prisonEscapeChance: +%f (total: %f)\n", value, prisonEscapeChance)
					case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
						hospitalEscapeChance += value
						// fmt.Printf("[DEBUG] Added to hospitalEscapeChance: +%f (total: %f)\n", value, hospitalEscapeChance)
					case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
						criticalChanceBonus += value
						// fmt.Printf("[DEBUG] Added to criticalChanceBonus: +%f (total: %f)\n", value, criticalChanceBonus)
					case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
						experienceGainBonus += value
						// fmt.Printf("[DEBUG] Added to experienceGainBonus: +%f (total: %f)\n", value, experienceGainBonus)
					}
				}
			}
			
			// Armor bonuses (preloaded path) - only equipped items loaded
			for _, armor := range userWithItems.ArmorItem {
				// No need to check IsEquipped since we only loaded equipped items
				// fmt.Printf("[DEBUG] Processing equipped armor: %s (ID: %d)\n", armor.Name, armor.ID)
				// fmt.Printf("[DEBUG] Armor properties: %+v\n", armor.Properties)
				
				// Use the helper function to process all properties
				itemBonuses := ProcessItemProperties(armor.Properties)
				// fmt.Printf("[DEBUG] Processed armor bonuses: %+v\n", itemBonuses)
				
				// Add bonuses to overall equipment bonuses
				for bonusType, value := range itemBonuses {
					equipmentBonuses[bonusType] += value
					// fmt.Printf("[DEBUG] Added armor bonus: %s = %f\n", bonusType, value)
					
					// Also update specific tracked bonuses
					switch bonusType {
					case constants.USER_BONUS_TYPE_MAX_HEALTH:
						maxHealthBonus += value
						// fmt.Printf("[DEBUG] Added to maxHealthBonus: +%f (total: %f)\n", value, maxHealthBonus)
					case constants.USER_BONUS_TYPE_MAX_ENERGY:
						maxEnergyBonus += value
						// fmt.Printf("[DEBUG] Added to maxEnergyBonus: +%f (total: %f)\n", value, maxEnergyBonus)
					case constants.USER_BONUS_TYPE_HEALTH_REGEN:
						HP_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to HP_REGEN_BONUS: +%f (total: %f)\n", value, HP_REGEN_BONUS)
					case constants.USER_BONUS_TYPE_ENERGY_REGEN:
						ENERGY_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to ENERGY_REGEN_BONUS: +%f (total: %f)\n", value, ENERGY_REGEN_BONUS)
					case constants.USER_BONUS_ITEM_DROP_CHANCE:
						itemDropChanceBonus += value
						// fmt.Printf("[DEBUG] Added to itemDropChanceBonus: +%f (total: %f)\n", value, itemDropChanceBonus)
					case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
						upgradeChanceBonus += value
						// fmt.Printf("[DEBUG] Added to upgradeChanceBonus: +%f (total: %f)\n", value, upgradeChanceBonus)
					case constants.USER_BONUS_TYPE_MONEY_GAIN:
						moneyGain += value
						// fmt.Printf("[DEBUG] Added to moneyGain: +%f (total: %f)\n", value, moneyGain)
					case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
						prisonEscapeChance += value
						// fmt.Printf("[DEBUG] Added to prisonEscapeChance: +%f (total: %f)\n", value, prisonEscapeChance)
					case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
						hospitalEscapeChance += value
						// fmt.Printf("[DEBUG] Added to hospitalEscapeChance: +%f (total: %f)\n", value, hospitalEscapeChance)
					case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
						criticalChanceBonus += value
						// fmt.Printf("[DEBUG] Added to criticalChanceBonus: +%f (total: %f)\n", value, criticalChanceBonus)
					case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
						experienceGainBonus += value
						// fmt.Printf("[DEBUG] Added to experienceGainBonus: +%f (total: %f)\n", value, experienceGainBonus)
					}
				}
			}
			
			// Helmet bonuses (preloaded path) - only equipped items loaded
			for _, helmet := range userWithItems.HelmetItem {
				// No need to check IsEquipped since we only loaded equipped items
				// fmt.Printf("[DEBUG] Processing equipped helmet: %s (ID: %d)\n", helmet.Name, helmet.ID)
				// fmt.Printf("[DEBUG] Helmet health: %f\n", helmet.Health)
				// fmt.Printf("[DEBUG] Helmet properties: %+v\n", helmet.Properties)
				
				// Add helmet health as max health bonus
				maxHealthBonus += helmet.Health
				equipmentBonuses[constants.USER_BONUS_TYPE_MAX_HEALTH] += helmet.Health
				// fmt.Printf("[DEBUG] Added helmet health bonus: +%f (total maxHealthBonus: %f)\n", helmet.Health, maxHealthBonus)
				
				// Also process any additional properties from the Properties map
				itemBonuses := ProcessItemProperties(helmet.Properties)
				// fmt.Printf("[DEBUG] Processed helmet additional bonuses: %+v\n", itemBonuses)
				
				// Add additional bonuses to overall equipment bonuses
				for bonusType, value := range itemBonuses {
					equipmentBonuses[bonusType] += value
					// fmt.Printf("[DEBUG] Added helmet additional bonus: %s = %f\n", bonusType, value)
					
					// Also update specific tracked bonuses
					switch bonusType {
					case constants.USER_BONUS_TYPE_MAX_HEALTH:
						maxHealthBonus += value
						// fmt.Printf("[DEBUG] Added to maxHealthBonus: +%f (total: %f)\n", value, maxHealthBonus)
					case constants.USER_BONUS_TYPE_MAX_ENERGY:
						maxEnergyBonus += value
						// fmt.Printf("[DEBUG] Added to maxEnergyBonus: +%f (total: %f)\n", value, maxEnergyBonus)
					case constants.USER_BONUS_TYPE_HEALTH_REGEN:
						HP_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to HP_REGEN_BONUS: +%f (total: %f)\n", value, HP_REGEN_BONUS)
					case constants.USER_BONUS_TYPE_ENERGY_REGEN:
						ENERGY_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to ENERGY_REGEN_BONUS: +%f (total: %f)\n", value, ENERGY_REGEN_BONUS)
					case constants.USER_BONUS_ITEM_DROP_CHANCE:
						itemDropChanceBonus += value
						// fmt.Printf("[DEBUG] Added to itemDropChanceBonus: +%f (total: %f)\n", value, itemDropChanceBonus)
					case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
						upgradeChanceBonus += value
						// fmt.Printf("[DEBUG] Added to upgradeChanceBonus: +%f (total: %f)\n", value, upgradeChanceBonus)
					case constants.USER_BONUS_TYPE_MONEY_GAIN:
						moneyGain += value
						// fmt.Printf("[DEBUG] Added to moneyGain: +%f (total: %f)\n", value, moneyGain)
					case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
						prisonEscapeChance += value
						// fmt.Printf("[DEBUG] Added to prisonEscapeChance: +%f (total: %f)\n", value, prisonEscapeChance)
					case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
						hospitalEscapeChance += value
						// fmt.Printf("[DEBUG] Added to hospitalEscapeChance: +%f (total: %f)\n", value, hospitalEscapeChance)
					case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
						criticalChanceBonus += value
						// fmt.Printf("[DEBUG] Added to criticalChanceBonus: +%f (total: %f)\n", value, criticalChanceBonus)
					case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
						experienceGainBonus += value
						// fmt.Printf("[DEBUG] Added to experienceGainBonus: +%f (total: %f)\n", value, experienceGainBonus)
					}
				}
			}
		} else {
			// If loading items failed, log it for the target user
			if isTargetUser {
				LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "Error preloading items during bonus calculation", map[string]interface{}{
					"user_id": user.ID,
					"error": err.Error(),
				})
			}
		}
	} else {
		// Debug to check if we're using the provided user items
		// fmt.Printf("[DEBUG] Using provided items for user %d: %d weapons, %d armors\n", 
		// 	user.ID, len(user.WeaponItem), len(user.ArmorItem))
		
		// Use the provided user with items
		for _, weapon := range user.WeaponItem {
			if weapon.IsEquipped {
				// fmt.Printf("[DEBUG] Processing equipped weapon: %s (ID: %d)\n", weapon.Name, weapon.ID)
				// fmt.Printf("[DEBUG] Weapon properties: %+v\n", weapon.Properties)
				
				// Use the helper function to process all properties
				itemBonuses := ProcessItemProperties(weapon.Properties)
				// fmt.Printf("[DEBUG] Processed weapon bonuses: %+v\n", itemBonuses)
				
				// Add bonuses to overall equipment bonuses
				for bonusType, value := range itemBonuses {
					equipmentBonuses[bonusType] += value
					// fmt.Printf("[DEBUG] Added weapon bonus: %s = %f\n", bonusType, value)
					
					// Also update specific tracked bonuses
					switch bonusType {
					case constants.USER_BONUS_TYPE_MAX_HEALTH:
						maxHealthBonus += value
						// fmt.Printf("[DEBUG] Added to maxHealthBonus: +%f (total: %f)\n", value, maxHealthBonus)
					case constants.USER_BONUS_TYPE_MAX_ENERGY:
						maxEnergyBonus += value
						// fmt.Printf("[DEBUG] Added to maxEnergyBonus: +%f (total: %f)\n", value, maxEnergyBonus)
					case constants.USER_BONUS_TYPE_HEALTH_REGEN:
						HP_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to HP_REGEN_BONUS: +%f (total: %f)\n", value, HP_REGEN_BONUS)
					case constants.USER_BONUS_TYPE_ENERGY_REGEN:
						ENERGY_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to ENERGY_REGEN_BONUS: +%f (total: %f)\n", value, ENERGY_REGEN_BONUS)
					case constants.USER_BONUS_ITEM_DROP_CHANCE:
						itemDropChanceBonus += value
						// fmt.Printf("[DEBUG] Added to itemDropChanceBonus: +%f (total: %f)\n", value, itemDropChanceBonus)
					case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
						upgradeChanceBonus += value
						// fmt.Printf("[DEBUG] Added to upgradeChanceBonus: +%f (total: %f)\n", value, upgradeChanceBonus)
					case constants.USER_BONUS_TYPE_MONEY_GAIN:
						moneyGain += value
						// fmt.Printf("[DEBUG] Added to moneyGain: +%f (total: %f)\n", value, moneyGain)
					case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
						prisonEscapeChance += value
						// fmt.Printf("[DEBUG] Added to prisonEscapeChance: +%f (total: %f)\n", value, prisonEscapeChance)
					case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
						hospitalEscapeChance += value
						// fmt.Printf("[DEBUG] Added to hospitalEscapeChance: +%f (total: %f)\n", value, hospitalEscapeChance)
					case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
						criticalChanceBonus += value
						// fmt.Printf("[DEBUG] Added to criticalChanceBonus: +%f (total: %f)\n", value, criticalChanceBonus)
					case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
						experienceGainBonus += value
						// fmt.Printf("[DEBUG] Added to experienceGainBonus: +%f (total: %f)\n", value, experienceGainBonus)
					}
				}
			}
		}
		
		for _, armor := range user.ArmorItem {
			if armor.IsEquipped {
				// fmt.Printf("[DEBUG] Processing equipped armor: %s (ID: %d)\n", armor.Name, armor.ID)
				// fmt.Printf("[DEBUG] Armor properties: %+v\n", armor.Properties)
				
				// Use the helper function to process all properties
				itemBonuses := ProcessItemProperties(armor.Properties)
				// fmt.Printf("[DEBUG] Processed armor bonuses: %+v\n", itemBonuses)
				
				// Add bonuses to overall equipment bonuses
				for bonusType, value := range itemBonuses {
					equipmentBonuses[bonusType] += value
					// fmt.Printf("[DEBUG] Added armor bonus: %s = %f\n", bonusType, value)
					
					// Also update specific tracked bonuses
					switch bonusType {
					case constants.USER_BONUS_TYPE_MAX_HEALTH:
						maxHealthBonus += value
						// fmt.Printf("[DEBUG] Added to maxHealthBonus: +%f (total: %f)\n", value, maxHealthBonus)
					case constants.USER_BONUS_TYPE_MAX_ENERGY:
						maxEnergyBonus += value
						// fmt.Printf("[DEBUG] Added to maxEnergyBonus: +%f (total: %f)\n", value, maxEnergyBonus)
					case constants.USER_BONUS_TYPE_HEALTH_REGEN:
						HP_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to HP_REGEN_BONUS: +%f (total: %f)\n", value, HP_REGEN_BONUS)
					case constants.USER_BONUS_TYPE_ENERGY_REGEN:
						ENERGY_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to ENERGY_REGEN_BONUS: +%f (total: %f)\n", value, ENERGY_REGEN_BONUS)
					case constants.USER_BONUS_ITEM_DROP_CHANCE:
						itemDropChanceBonus += value
						// fmt.Printf("[DEBUG] Added to itemDropChanceBonus: +%f (total: %f)\n", value, itemDropChanceBonus)
					case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
						upgradeChanceBonus += value
						// fmt.Printf("[DEBUG] Added to upgradeChanceBonus: +%f (total: %f)\n", value, upgradeChanceBonus)
					case constants.USER_BONUS_TYPE_MONEY_GAIN:
						moneyGain += value
						// fmt.Printf("[DEBUG] Added to moneyGain: +%f (total: %f)\n", value, moneyGain)
					case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
						prisonEscapeChance += value
						// fmt.Printf("[DEBUG] Added to prisonEscapeChance: +%f (total: %f)\n", value, prisonEscapeChance)
					case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
						hospitalEscapeChance += value
						// fmt.Printf("[DEBUG] Added to hospitalEscapeChance: +%f (total: %f)\n", value, hospitalEscapeChance)
					case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
						criticalChanceBonus += value
						// fmt.Printf("[DEBUG] Added to criticalChanceBonus: +%f (total: %f)\n", value, criticalChanceBonus)
					case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
						experienceGainBonus += value
						// fmt.Printf("[DEBUG] Added to experienceGainBonus: +%f (total: %f)\n", value, experienceGainBonus)
					}
				}
			}
		}
		
		// Helmet bonuses (moved outside armor loop)
		for _, helmet := range user.HelmetItem {
			if helmet.IsEquipped {
				// fmt.Printf("[DEBUG] Processing equipped helmet: %s (ID: %d)\n", helmet.Name, helmet.ID)
				// fmt.Printf("[DEBUG] Helmet health: %f\n", helmet.Health)
				// fmt.Printf("[DEBUG] Helmet properties: %+v\n", helmet.Properties)
				
				// Add helmet health as max health bonus
				maxHealthBonus += helmet.Health
				equipmentBonuses[constants.USER_BONUS_TYPE_MAX_HEALTH] += helmet.Health
				// fmt.Printf("[DEBUG] Added helmet health bonus: +%f (total maxHealthBonus: %f)\n", helmet.Health, maxHealthBonus)
				
				// Also process any additional properties from the Properties map
				itemBonuses := ProcessItemProperties(helmet.Properties)
				// fmt.Printf("[DEBUG] Processed helmet additional bonuses: %+v\n", itemBonuses)
				
				// Add additional bonuses to overall equipment bonuses
				for bonusType, value := range itemBonuses {
					equipmentBonuses[bonusType] += value
					// fmt.Printf("[DEBUG] Added helmet additional bonus: %s = %f\n", bonusType, value)
					
					// Also update specific tracked bonuses
					switch bonusType {
					case constants.USER_BONUS_TYPE_MAX_HEALTH:
						maxHealthBonus += value
						// fmt.Printf("[DEBUG] Added to maxHealthBonus: +%f (total: %f)\n", value, maxHealthBonus)
					case constants.USER_BONUS_TYPE_MAX_ENERGY:
						maxEnergyBonus += value
						// fmt.Printf("[DEBUG] Added to maxEnergyBonus: +%f (total: %f)\n", value, maxEnergyBonus)
					case constants.USER_BONUS_TYPE_HEALTH_REGEN:
						HP_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to HP_REGEN_BONUS: +%f (total: %f)\n", value, HP_REGEN_BONUS)
					case constants.USER_BONUS_TYPE_ENERGY_REGEN:
						ENERGY_REGEN_BONUS += value
						// fmt.Printf("[DEBUG] Added to ENERGY_REGEN_BONUS: +%f (total: %f)\n", value, ENERGY_REGEN_BONUS)
					case constants.USER_BONUS_ITEM_DROP_CHANCE:
						itemDropChanceBonus += value
						// fmt.Printf("[DEBUG] Added to itemDropChanceBonus: +%f (total: %f)\n", value, itemDropChanceBonus)
					case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
						upgradeChanceBonus += value
						// fmt.Printf("[DEBUG] Added to upgradeChanceBonus: +%f (total: %f)\n", value, upgradeChanceBonus)
					case constants.USER_BONUS_TYPE_MONEY_GAIN:
						moneyGain += value
						// fmt.Printf("[DEBUG] Added to moneyGain: +%f (total: %f)\n", value, moneyGain)
					case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
						prisonEscapeChance += value
						// fmt.Printf("[DEBUG] Added to prisonEscapeChance: +%f (total: %f)\n", value, prisonEscapeChance)
					case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
						hospitalEscapeChance += value
						// fmt.Printf("[DEBUG] Added to hospitalEscapeChance: +%f (total: %f)\n", value, hospitalEscapeChance)
					case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
						criticalChanceBonus += value
						// fmt.Printf("[DEBUG] Added to criticalChanceBonus: +%f (total: %f)\n", value, criticalChanceBonus)
					case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
						experienceGainBonus += value
						// fmt.Printf("[DEBUG] Added to experienceGainBonus: +%f (total: %f)\n", value, experienceGainBonus)
					}
				}
			}
		}
	}
	
	// Add final calculated totals for health and energy bonuses
	equipmentBonuses[constants.USER_BONUS_ITEM_DROP_CHANCE] = itemDropChanceBonus
	
	bonusDetails["equipment_bonuses"] = equipmentBonuses
	
	// Debug final values before update
	// fmt.Printf("[DEBUG] Final MAX_HP_ENERGY_BONUS: %d\n", MAX_HP_ENERGY_BONUS)
	// fmt.Printf("[DEBUG] Final MaxHealth: %f\n", BASE_MAX_HEALTH + float64(MAX_HP_ENERGY_BONUS))
	// fmt.Printf("[DEBUG] Final MaxEnergy: %f\n", BASE_MAX_ENERGY + float64(MAX_HP_ENERGY_BONUS) + maxEnergyBonus)
	// fmt.Printf("[DEBUG] Final HealthRegen: %f\n", HP_REGEN_BONUS)
	// fmt.Printf("[DEBUG] Final EnergyRegen: %f\n", ENERGY_REGEN_BONUS)

	// 3. Calculate gang bonuses
	var statGain float64 = 0
	gangBonuses := make(map[string]float64)
	var gangProductionBonus float64 = 0 // Specific tracker for logging
	
	if user.GangID != 0 {
		var gang models.Gang
		if err := db.First(&gang, user.GangID).Error; err == nil {
			// Get gang upgrades
			var gangUpgrades []models.GangUpgrade
			if err := db.Where("gang_id = ?", gang.ID).Find(&gangUpgrades).Error; err == nil {
				// Fix: Use constants directly instead of context-dependent helper
				upgradeData := constants.GangUpgrades // Use raw data
				
				// Process each gang upgrade to accumulate bonuses
				for _, upgrade := range gangUpgrades {
					for _, data := range upgradeData {
						if data.ID == upgrade.UpgradeID && upgrade.Level > 0 && int(upgrade.Level) <= len(data.Bonus) {
							bonus := data.Bonus[upgrade.Level-1]
							
							// Use the BonusType slice to determine which bonuses to apply
							for _, bonusType := range data.BonusType {
								// Apply bonuses based on type
								switch bonusType {
								case constants.USER_BONUS_TYPE_TRADE_EFFICIENCY:
									gangBonuses[constants.USER_BONUS_TYPE_TRADE_EFFICIENCY] += bonus
								case constants.USER_BONUS_TYPE_PRODUCTION_EFFICIENCY:
									gangBonuses[constants.USER_BONUS_TYPE_PRODUCTION_EFFICIENCY] += bonus
									gangProductionBonus += bonus // Track specifically
								case constants.USER_BONUS_TYPE_MONEY_GAIN:
									gangBonuses[constants.USER_BONUS_TYPE_MONEY_GAIN] += bonus
									moneyGain += bonus
								case constants.USER_BONUS_TYPE_STAT_GAIN:
									gangBonuses[constants.USER_BONUS_TYPE_STAT_GAIN] += bonus
									statGain += bonus
								case constants.USER_BONUS_ITEM_DROP_CHANCE:
									gangBonuses[constants.USER_BONUS_ITEM_DROP_CHANCE] += bonus
								case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
									gangBonuses[constants.USER_BONUS_TYPE_UPGRADE_CHANCE] += bonus
								case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
									gangBonuses[constants.USER_BONUS_TYPE_CRITICAL_CHANCE] += bonus
									criticalChanceBonus += bonus
								case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
									gangBonuses[constants.USER_BONUS_TYPE_EXPERIENCE_GAIN] += bonus
									experienceGainBonus += bonus
								default:
									// For any other bonus types, record them in gangBonuses
									gangBonuses[bonusType] += bonus
								}
							}
						}
					}
				}
			}
			// Add gang's base bonuses - commented out as these fields don't exist
			// gangBonuses["trade_efficiency"] += gang.TradeEfficiency
			// gangBonuses["production_efficiency"] += gang.ProductionEfficiency
		}
	}
	bonusDetails["gang_bonuses"] = gangBonuses
	if isTargetUser {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Gang production bonus contribution", map[string]interface{}{
			"user_id": user.ID,
			"contribution": gangProductionBonus,
		})
	}

	// 4. Calculate street bonuses
	streetBonuses := make(map[string]float64)
	var streetProductionBonus float64 = 0 // Specific tracker for logging
	
	// Find the user's current street based on location
	for _, street := range constants.Streets {
		if street.LocationX == user.LocationX && street.LocationY == user.LocationY {
			// Apply street-specific bonuses
			if street.EconomicBonus > 0 {
				streetBonuses[constants.USER_BONUS_TYPE_TRADE_EFFICIENCY] += float64(street.EconomicBonus)
				streetBonuses[constants.USER_BONUS_TYPE_PRODUCTION_EFFICIENCY] += float64(street.EconomicBonus)
				streetProductionBonus += float64(street.EconomicBonus) // Track specifically
			}
			
			if street.MoneyGainBonus > 0 {
				streetBonuses[constants.USER_BONUS_TYPE_MONEY_GAIN] += float64(street.MoneyGainBonus)
				moneyGain += float64(street.MoneyGainBonus)
			}
			
			if street.StatGainBonus > 0 {
				streetBonuses[constants.USER_BONUS_TYPE_STAT_GAIN] += float64(street.StatGainBonus)
				statGain += float64(street.StatGainBonus)
			}
			
			break
		}
	}
	bonusDetails["street_bonuses"] = streetBonuses
	if isTargetUser {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Street production bonus contribution", map[string]interface{}{
			"user_id": user.ID,
			"contribution": streetProductionBonus,
		})
	}


	// 5. Calculate active boosts bonuses
	boostBonuses := make(map[string]float64)
	var boostProductionBonus float64 = 0 // Specific tracker for logging
	
	var productionSpeed float64 = 0
	
	// Get user's active boosts
	var userBoosts []models.UserBoost
	if err := db.Where("user_id = ? AND ends_at > ?", user.ID, time.Now()).Find(&userBoosts).Error; err == nil {
		for _, userBoost := range userBoosts {
			// Find boost details from BoostList
			for _, boost := range constants.BoostList {
				if boost.ID == userBoost.BoostID {
					// Process boost bonuses
					for i, bonusKey := range boost.BonusKeys {
						if i < len(boost.BonusValues) {
							bonusValue := boost.BonusValues[i]
							
							// Apply boost bonuses based on type
							switch bonusKey {
							case constants.USER_BONUS_TYPE_MONEY_GAIN:
								boostBonuses[constants.USER_BONUS_TYPE_MONEY_GAIN] += bonusValue
								moneyGain += bonusValue
							case constants.USER_BONUS_TYPE_STAT_GAIN:
								boostBonuses[constants.USER_BONUS_TYPE_STAT_GAIN] += bonusValue
								statGain += bonusValue
							case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
								boostBonuses[constants.USER_BONUS_TYPE_UPGRADE_CHANCE] += bonusValue
								upgradeChanceBonus += bonusValue
							case constants.USER_BONUS_ITEM_DROP_CHANCE:
								boostBonuses[constants.USER_BONUS_ITEM_DROP_CHANCE] += bonusValue
								itemDropChanceBonus += bonusValue
							case constants.USER_BONUS_TYPE_PRODUCTION_EFFICIENCY: // Check for production efficiency boosts
								boostBonuses[constants.USER_BONUS_TYPE_PRODUCTION_EFFICIENCY] += bonusValue
								boostProductionBonus += bonusValue // Track specifically
							case constants.USER_BONUS_TYPE_PRODUCTION_SPEED:
								boostBonuses[constants.USER_BONUS_TYPE_PRODUCTION_SPEED] += bonusValue
								productionSpeed += bonusValue
							case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
								boostBonuses[constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE] += bonusValue
								prisonEscapeChance += bonusValue
							case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
								boostBonuses[constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE] += bonusValue
								hospitalEscapeChance += bonusValue
							case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
								boostBonuses[constants.USER_BONUS_TYPE_CRITICAL_CHANCE] += bonusValue
								criticalChanceBonus += bonusValue
							case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
								boostBonuses[constants.USER_BONUS_TYPE_EXPERIENCE_GAIN] += bonusValue
								experienceGainBonus += bonusValue
							default:
								// For any other bonus types, record them
								boostBonuses[bonusKey] += bonusValue
							}
						}
					}
					break
				}
			}
		}
	}
	bonusDetails["boost_bonuses"] = boostBonuses
	if isTargetUser {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Boost production bonus contribution", map[string]interface{}{
			"user_id": user.ID,
			"contribution": boostProductionBonus,
		})
	}

	// 6. Calculate class-specific bonuses
	classBonuses := make(map[string]float64)
	
	// Apply class-specific bonuses based on user's class
	switch user.Class {
	case constants.GANGSTER:
		// Gangster class gets +20% item drop chance for all activities
		classBonuses[constants.USER_BONUS_ITEM_DROP_CHANCE] += 0.1
		itemDropChanceBonus += 0.1
		if isTargetUser {
			LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Gangster class item drop bonus", map[string]interface{}{
				"user_id": user.ID,
				"bonus": 0.1,
			})
		}
	case constants.DETECTIVE:
		// Detective bonuses are applied per-activity in character_helpers.go
		// No persistent bonuses to add here
	case constants.BUSINESSMAN:
		// Businessman bonuses are applied per-activity or property-specific
		// No persistent bonuses to add here
	}
	bonusDetails["class_bonuses"] = classBonuses

	// 7. Calculate final bonuses
	tradeEfficiency, _ := CalculateFinalEconomicEfficiencyForUser(db, *user, constants.ECONOMIC_EFFICIENCY_TRADE)
	// Calculate base production efficiency 
	productionEfficiency, _ := CalculateFinalEconomicEfficiencyForUser(db, *user, constants.ECONOMIC_EFFICIENCY_PRODUCTION)
	if isTargetUser {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Base production efficiency", map[string]interface{}{
			"user_id": user.ID,
			"efficiency": productionEfficiency,
		})
	}

	// --- Add gang bonuses to trade efficiency ---
	if gangTradeEfficiencyBonus, exists := gangBonuses[constants.USER_BONUS_TYPE_TRADE_EFFICIENCY]; exists {
		tradeEfficiency += gangTradeEfficiencyBonus
		if isTargetUser {
			LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Gang trade efficiency bonus contribution", map[string]interface{}{
				"user_id": user.ID,
				"contribution": gangTradeEfficiencyBonus,
			})
		}
	}
	// --------------------------------------------------------

	// --- Add other bonuses back to the base production efficiency before saving ---
	productionEfficiency += gangProductionBonus
	// productionEfficiency += streetProductionBonus // Street bonus remains excluded as per previous decision
	productionEfficiency += boostProductionBonus
	// --------------------------------------------------------

	// --- Add gang bonus to upgrade chance ---
	if gangUpgradeChanceBonus, exists := gangBonuses[constants.USER_BONUS_TYPE_UPGRADE_CHANCE]; exists {
		upgradeChanceBonus += gangUpgradeChanceBonus
		if isTargetUser {
			LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Gang upgrade chance bonus contribution", map[string]interface{}{
				"user_id": user.ID,
				"contribution": gangUpgradeChanceBonus,
			})
		}
	}
	// --------------------------------------------------------

	// Calculate current time for the LastCalculated field
	currentTime := time.Now()

	// Debug final upgrade chance bonus
	// fmt.Printf("[DEBUG] Final UpgradeChanceBonus: %f\n", upgradeChanceBonus)

	// --- Log final value before saving ---
	if isTargetUser {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Final TradeEfficiency value to be saved", map[string]interface{}{
			"user_id": user.ID,
			"value": tradeEfficiency,
		})
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Final ProductionEfficiency value to be saved", map[string]interface{}{
			"user_id": user.ID,
			"value": productionEfficiency,
		})
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Final UpgradeChance value to be saved", map[string]interface{}{
			"user_id": user.ID,
			"value": upgradeChanceBonus,
		})
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "--- End calculation for UserID 6 ---", map[string]interface{}{
			"user_id": user.ID,
		})
	}
	// --- End Logging ---

	// Upsert into user_bonuses with all calculated values
	db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		// Restore AssignmentColumns to use original field name
		DoUpdates: clause.AssignmentColumns([]string{
			"trade_efficiency", "production_efficiency", // Original field
			// "base_production_efficiency", "gang_production_bonus", "boost_production_bonus", // Removed new fields
			"max_health", "max_energy", "health_regen", "energy_regen",
			"money_gain", "stat_gain", "upgrade_chance", "item_drop_chance", 
			"prison_avoid_chance", "hospital_avoid_chance", // Added prison and hospital avoid chance
			"critical_chance", "experience_gain", // Added new bonus types
			"bonus_details", "last_calculated", "production_speed", // Added "production_speed"
		}),
	}).Create(&models.UserBonuses{
		UserID:               user.ID,
		TradeEfficiency:      tradeEfficiency,
		ProductionEfficiency: productionEfficiency,
		MaxHealth:            BASE_MAX_HEALTH + float64(MAX_HP_ENERGY_BONUS) + maxHealthBonus, 
		MaxEnergy:            BASE_MAX_ENERGY + float64(MAX_HP_ENERGY_BONUS) + maxEnergyBonus,
		HealthRegen:          HP_REGEN_BONUS,
		EnergyRegen:          ENERGY_REGEN_BONUS,
		MoneyGain:            moneyGain,
		StatGain:             statGain,
		UpgradeChance:        upgradeChanceBonus,
		ItemDropChance:       itemDropChanceBonus,
		PrisonAvoidChance:    prisonEscapeChance,
		HospitalAvoidChance:  hospitalEscapeChance,
		CriticalChance:       criticalChanceBonus,
		ExperienceGain:       experienceGainBonus,
		BonusDetails:         bonusDetails,
		LastCalculated:       currentTime,
		ProductionSpeed:      productionSpeed,
	})
}

func ApplyBonusToValue(db *gorm.DB, value float64, user *models.User, bonusType string) float64 {
	// If user is nil, return original value
	if user == nil || db == nil {
		return value
	}

	// Get bonus from UserBonuses
	var userBonuses models.UserBonuses
	dbResponse := db.Where("user_id = ?", user.ID).First(&userBonuses)
	if dbResponse.Error != nil {
		return value // Return original if bonuses not found
	}

	var bonus float64
	switch bonusType {
	case constants.USER_BONUS_TYPE_TRADE_EFFICIENCY:
		bonus = userBonuses.TradeEfficiency
	case constants.USER_BONUS_TYPE_PRODUCTION_EFFICIENCY:
		bonus = userBonuses.ProductionEfficiency
	case constants.USER_BONUS_TYPE_MAX_HEALTH:
		bonus = userBonuses.MaxHealth
	case constants.USER_BONUS_TYPE_MAX_ENERGY:
		bonus = userBonuses.MaxEnergy
	case constants.USER_BONUS_TYPE_HEALTH_REGEN:
		bonus = userBonuses.HealthRegen
	case constants.USER_BONUS_TYPE_ENERGY_REGEN:
		bonus = userBonuses.EnergyRegen
	case constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
		bonus = userBonuses.UpgradeChance
	case constants.USER_BONUS_TYPE_MONEY_GAIN:
		bonus = userBonuses.MoneyGain
	case constants.USER_BONUS_TYPE_STAT_GAIN:
		bonus = userBonuses.StatGain
	case constants.USER_BONUS_ITEM_DROP_CHANCE:
		bonus = userBonuses.ItemDropChance
	case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
		bonus = userBonuses.PrisonAvoidChance
	case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
		bonus = userBonuses.HospitalAvoidChance
	case constants.USER_BONUS_TYPE_CRITICAL_CHANCE:
		bonus = userBonuses.CriticalChance
	case constants.USER_BONUS_TYPE_EXPERIENCE_GAIN:
		bonus = userBonuses.ExperienceGain
			
	default:
		return value // Return original if bonus type not recognized	
	}

	// Apply bonus as a percentage increase
	// Example: If bonus is 0.2 (20%), then value becomes value + (value * 0.2) = value * 1.2
	return value * (1 + bonus)
}

// GetBonusTypeForProperty maps property-specific keys to standard bonus types
// This creates a uniform way to handle bonuses from different sources
func GetBonusTypeForProperty(propertyKey string) string {
	switch propertyKey {
	case constants.ITEM_SUB_PROPERTY_MAX_HEALTH:
		return constants.USER_BONUS_TYPE_MAX_HEALTH
	case constants.ITEM_SUB_PROPERTY_MAX_ENERGY:
		return constants.USER_BONUS_TYPE_MAX_ENERGY
	case constants.ITEM_SUB_PROPERTY_HEALTH_REGEN:
		return constants.USER_BONUS_TYPE_HEALTH_REGEN
	case constants.ITEM_SUB_PROPERTY_ENERGY_REGEN:
		return constants.USER_BONUS_TYPE_ENERGY_REGEN
	case constants.ITEM_SUB_PROPERTY_DAMAGE:
		return constants.USER_BONUS_TYPE_DAMAGE
	case constants.ITEM_SUB_PROPERTY_DEFENCE:
		return constants.USER_BONUS_TYPE_DEFENCE
	case constants.ITEM_SUB_PROPERTY_UPGRADE_CHANCE:
		return constants.USER_BONUS_TYPE_UPGRADE_CHANCE
	case constants.ITEM_SUB_PROPERTY_MONEY_GAIN:
		return constants.USER_BONUS_TYPE_MONEY_GAIN
	case constants.ITEM_SUB_PROPERTY_ITEM_DROP_CHANCE:
		return constants.USER_BONUS_ITEM_DROP_CHANCE
	case constants.ITEM_SUB_PROPERTY_CRITICAL_CHANCE:
		return constants.USER_BONUS_TYPE_CRITICAL_CHANCE
	case constants.ITEM_SUB_PROPERTY_EXPERIENCE_GAIN:
		return constants.USER_BONUS_TYPE_EXPERIENCE_GAIN
	default:
		return propertyKey
	}
}

// ProcessItemProperties extracts all bonus-related properties from an item's Properties map
// and converts them to standard bonus types for consistent handling
func ProcessItemProperties(properties map[string]interface{}) map[string]float64 {
	result := make(map[string]float64)
	
	if properties == nil {
		return result
	}
	
	// Debug full properties map
	// fmt.Printf("[DEBUG] Raw properties map: %+v\n", properties)
	
	// Directly process each property from the map
	for key, value := range properties {
		// Extract value as float64
		var floatVal float64
		switch v := value.(type) {
		case float64:
			floatVal = v
		case int:
			floatVal = float64(v)
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				floatVal = f
			} else {
				continue
			}
		case json.Number:
			if f, err := v.Float64(); err == nil {
				floatVal = f
			} else {
				continue
			}
		default:
			continue
		}
		
		// Skip zero values
		if floatVal <= 0 {
			continue
		}
		
		// Add to result with the appropriate bonus type
		bonusType := GetBonusTypeForProperty(key)
		result[bonusType] = floatVal
		// fmt.Printf("[DEBUG] Found property: %s = %f\n", key, floatVal)
	}
	
	// Debug final result map
	// fmt.Printf("[DEBUG] Final processed bonus map: %+v\n", result)
	
	return result
}
