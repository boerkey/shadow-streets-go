package helpers

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"

	"encoding/json"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var ErrInsufficientMaterials = errors.New("common.insufficientMaterials")

// checkAndDeductUpgradeMaterialsInternal handles fetching required materials, checking user inventory, and deducting if sufficient.
// baseItemDefinition should be *models.DbWeaponItem or *models.DbArmorItem
func checkAndDeductUpgradeMaterialsInternal(tx *gorm.DB, user *models.User, currentGrade int, baseItemDefinition interface{}) error {
	var requiredMaterialsForBase []models.DbMaterialToCraft
	var baseItemNameForErrorContext string

	switch baseItem := baseItemDefinition.(type) {
	case *models.DbWeaponItem:
		requiredMaterialsForBase = baseItem.RequiredMaterialsToUpgrade
		baseItemNameForErrorContext = baseItem.Name
	case *models.DbArmorItem:
		requiredMaterialsForBase = baseItem.RequiredMaterialsToUpgrade
		baseItemNameForErrorContext = baseItem.Name
	case *models.DbHelmetItem:
		requiredMaterialsForBase = baseItem.RequiredMaterialsToUpgrade
		baseItemNameForErrorContext = baseItem.Name
	default:
		return fmt.Errorf("checkAndDeductUpgradeMaterialsInternal: unexpected base item type %T", baseItemDefinition)
	}

	if len(requiredMaterialsForBase) == 0 {
		return nil // No materials required for this upgrade
	}

	// GetUpgradeRequiredMaterialsList is already in this file (upgrade_helpers.go)
	requiredItemsForUpgrade, err := GetUpgradeRequiredMaterialsList(requiredMaterialsForBase, int16(currentGrade), baseItemNameForErrorContext)
	if err != nil {
		return fmt.Errorf("failed to get upgrade material list for %s (Grade %d): %w", baseItemNameForErrorContext, currentGrade, err)
	}

	if len(requiredItemsForUpgrade) == 0 {
		return nil // No materials effectively required after considering grade etc.
	}

	// Use the centralized ProcessMaterialDeduction
	deductionErr := ProcessMaterialDeduction(tx, user.ID, requiredItemsForUpgrade)
	if deductionErr != nil {
		if errors.Is(deductionErr, ErrInsufficientMaterials) {
			return ErrInsufficientMaterials // Translate to the specific error for upgrades
		}
		// For other errors from ProcessMaterialDeduction (e.g., DB issues during deduction)
		return fmt.Errorf("material deduction failed for upgrading %s (Grade %d, UserID %d): %w", baseItemNameForErrorContext, currentGrade, user.ID, deductionErr)
	}

	return nil
}

// CalculateUpgradeCost determines the cost to upgrade an item based on its grade, quality, and sub-properties
func CalculateUpgradeCost(itemType uint8, itemID uint16, currentGrade int, quality uint8, subPropertiesCount int) float64 {
	var basePrice float64
	
	switch itemType {
	case constants.ITEM_TYPE_WEAPON:
		basePrice = constants.Weapons[itemID-1].Price
	case constants.ITEM_TYPE_ARMOR:
		basePrice = float64(constants.Armors[itemID-1].Price)
	case constants.ITEM_TYPE_HELMET:
		basePrice = float64(constants.Helmets[itemID-1].Price)
	default:
		return 0
	}

	// Quality multiplier based on item rarity
	var qualityMultiplier float64
	switch quality {
	case constants.ITEM_QUALITY_COMMON:
		qualityMultiplier = 1.0
	case constants.ITEM_QUALITY_RARE:
		qualityMultiplier = 1.5
	case constants.ITEM_QUALITY_EPIC:
		qualityMultiplier = 2.0
	case constants.ITEM_QUALITY_LEGENDARY:
		qualityMultiplier = 3.0
	default:
		qualityMultiplier = 1.0
	}

	// Sub-property multiplier: each additional property increases cost by 15%
	// Base assumes at least 1 property
	subPropertyMultiplier := 1.0
	if subPropertiesCount > 1 {
		subPropertyMultiplier += float64(subPropertiesCount-1) * 0.15
	}
	
	// Grade+1 because we're calculating for the next grade
	return math.Round(basePrice * float64(currentGrade+1) * constants.UPGRADE_COST_MULTIPLIER * qualityMultiplier * subPropertyMultiplier)
}

// CalculateSafetyCost determines additional cost to ensure item isn't destroyed on failure
func CalculateSafetyCost(upgradeCost float64) float64 {
	return math.Round(upgradeCost * constants.SAFETY_COST_MULTIPLIER)
}

// CalculateUpgradeSuccessChance determines the chance of success for an upgrade
func CalculateUpgradeSuccessChance(currentGrade int, boosts ...float64) float64 {
	var baseChance int
	
	if currentGrade >= len(constants.UPGRADE_SUCCESS_CHANCE) {
		// Use the last defined value (1% for +9 to +10) for any grades beyond the table
		baseChance = constants.UPGRADE_SUCCESS_CHANCE[len(constants.UPGRADE_SUCCESS_CHANCE)-1]
	} else {
		baseChance = constants.UPGRADE_SUCCESS_CHANCE[currentGrade]
	}
	
	// Apply any boosts from gang upgrades, events, etc.
	boostMultiplier := 1.0
	for _, boost := range boosts {
		boostMultiplier += boost
	}
	
	finalChance := (float64(baseChance) * boostMultiplier)

	// Note: This function doesn't have db access, so we can't log here.
	// The calling function should log these values if needed for debugging.
	
	// Cap at 100% maximum (no minimum cap needed since base chances go as low as 1%)
	if finalChance > 100 {
		return 100
	}
	
	return finalChance
}

// UpgradeItem attempts to upgrade a weapon or armor item
// Returns: success bool, destroyed bool, newMoney float64, error
func UpgradeItem(db *gorm.DB, user *models.User, itemType uint8, userItemID uint, useSafety bool, boosts ...float64) (success bool, destroyed bool, newMoney float64, err error) {
	if user == nil {
		return false, false, 0, fmt.Errorf("user object cannot be nil")
	}
	newMoney = user.Money

	tx := db.Begin()
	if tx.Error != nil {
		return false, false, newMoney, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			err = fmt.Errorf("panic recovered in UpgradeItem: %v", r)
		}
		// If an error occurred, we still want to return the potentially updated money
		// (Only if money was NOT updated before the error, or if newMoney reflects a pre-error state)
		if err != nil && newMoney == user.Money { // Check if money wasn't updated before error by a successful deduction
			// Attempt to fetch latest user money if possible, otherwise return initial
			// This is tricky because the transaction might have been rolled back.
			// For simplicity, if an error causes a rollback, newMoney should reflect money *before* any attempted changes *within this function*.
			// If money was successfully deducted for the upgrade, newMoney would have been updated before a potential commit failure.
			// Let's ensure newMoney reflects user.Money if we are returning an error that caused a rollback *before* money deduction.
			// The current newMoney = user.Money at the start handles this for early returns.
		}
	}()

	var currentGrade int
	var upgradeCost float64

	switch itemType {
	case constants.ITEM_TYPE_WEAPON:
		var weapon models.UserWeaponItem
		if err := tx.First(&weapon, userItemID).Error; err != nil {
			tx.Rollback()
			return false, false, newMoney, err // Return initial money on error
		}

		// Verify item belongs to user
		if weapon.UserID != user.ID {
			tx.Rollback()
			return false, false, newMoney, fmt.Errorf("item does not belong to user")
		}

		currentGrade = weapon.Grade

		// Check if already at max grade
		if currentGrade >= constants.MAX_UPGRADE_GRADE {
			tx.Rollback()
			return false, false, newMoney, fmt.Errorf("item is already at maximum upgrade level")
		}

		// --- Material Check and Deduction for WEAPON ---
		baseWeaponData, fetchBaseErr := GetItemByTypeAndID(itemType, weapon.ItemID)
		if fetchBaseErr != nil {
			tx.Rollback()
			return false, false, user.Money, fmt.Errorf("failed to get base weapon definition (ID: %d) for materials: %w", weapon.ItemID, fetchBaseErr)
		}
		
		materialErr := checkAndDeductUpgradeMaterialsInternal(tx, user, currentGrade, baseWeaponData)
		if materialErr != nil {
			tx.Rollback()
			if errors.Is(materialErr, ErrInsufficientMaterials) {
				return false, false, user.Money, ErrInsufficientMaterials
			}
			return false, false, user.Money, fmt.Errorf("weapon material processing failed for upgrade: %w", materialErr)
		}
		// --- End Material Check and Deduction ---

		// Calculate upgrade cost
		upgradeCost = CalculateUpgradeCost(itemType, weapon.ItemID, currentGrade, uint8(weapon.Quality), len(weapon.Properties))

		// If using safety on a grade that needs it, add safety cost
		if useSafety && currentGrade >= constants.SAFE_UPGRADE_THRESHOLD {
			upgradeCost += CalculateSafetyCost(upgradeCost)
		}

		// Check if user has enough money
		if user.Money < upgradeCost {
			tx.Rollback()
			return false, false, user.Money, fmt.Errorf("not enough money for upgrade") // Return current money
		}

		// Deduct money from user
		user.Money -= upgradeCost
		newMoney = user.Money // Update the value to be returned
		if err := tx.Save(&user).Error; err != nil {
			tx.Rollback()
			// Return the money value *before* the failed save attempt
			return false, false, newMoney, err
		}

		// Calculate success chance and roll for success
		successChance := CalculateUpgradeSuccessChance(currentGrade, boosts...)
		roll := GetRandomNumber(1, 100, false)

		if float64(roll) <= successChance {
			// Success! Upgrade the item

			// --- Base stats are assumed to be set during item creation ---
			// Check if the necessary base stats maps exist
			if weapon.BaseMainStats == nil || weapon.BaseSubStats == nil {
				LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "BaseMainStats or BaseSubStats missing for weapon upgrade", map[string]interface{}{
					"action": "UpgradeItem",
					"item_type": "weapon",
					"weapon_id": weapon.ID,
					"current_grade": currentGrade,
					"user_id": user.ID,
				})
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf("UpgradeItem ERROR: BaseMainStats or BaseSubStats missing for weapon item %d (Grade %d). Cannot calculate upgrade", weapon.ID, currentGrade)
			}

			// Update grade
			weapon.Grade++
			LogInfo(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Weapon successfully upgraded", map[string]interface{}{
				"action": "UpgradeItem",
				"item_type": "weapon",
				"weapon_id": weapon.ID,
				"new_grade": weapon.Grade,
				"user_id": user.ID,
			})

			// --- Calculate new stats using UPGRADE_INCREASE_PERCENT_BY_GRADE ---
			var increasePercentage float64
			newGradeIndex := weapon.Grade - 1
			if newGradeIndex >= 0 && newGradeIndex < len(constants.UPGRADE_INCREASE_PERCENT_BY_GRADE) { increasePercentage = constants.UPGRADE_INCREASE_PERCENT_BY_GRADE[newGradeIndex] } else { /* fallback */ increasePercentage = constants.UPGRADE_INCREASE_PERCENT_BY_GRADE[len(constants.UPGRADE_INCREASE_PERCENT_BY_GRADE)-1] }
			LogDebug(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Using grade increase percentage for weapon upgrade", map[string]interface{}{
				"action": "UpgradeItem",
				"item_type": "weapon",
				"weapon_id": weapon.ID,
				"grade": weapon.Grade,
				"increase_percentage": increasePercentage,
			})

			// Get base damage from BaseMainStats
			var baseDamage float64
			var foundBaseDamage bool
			if baseValRaw, ok := weapon.BaseMainStats[constants.ITEM_SUB_PROPERTY_DAMAGE]; ok {
				switch v := baseValRaw.(type) {
				case float64: baseDamage = v; foundBaseDamage = true
				case json.Number: if f, err := v.Float64(); err == nil { baseDamage = f; foundBaseDamage = true } else {}
				default: {}
				}
			}
			if !foundBaseDamage {
				LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Base damage key missing for weapon upgrade", map[string]interface{}{
					"action": "UpgradeItem",
					"item_type": "weapon",
					"weapon_id": weapon.ID,
					"missing_key": constants.ITEM_SUB_PROPERTY_DAMAGE,
					"user_id": user.ID,
				})
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf("UpgradeItem ERROR: Base damage key '%s' missing or invalid type in BaseMainStats for weapon item %d", constants.ITEM_SUB_PROPERTY_DAMAGE, weapon.ID)
			}

			// Get the CURRENT damage
			previousDamage := weapon.Damage
			// Calculate the bonus
			damageBonus := baseDamage * increasePercentage
			// Calculate new damage: Previous Damage + Bonus
			weapon.Damage = math.Round((previousDamage + damageBonus) * 100) / 100
			LogDebug(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Calculated new weapon damage", map[string]interface{}{
				"action": "UpgradeItem",
				"item_type": "weapon",
				"weapon_id": weapon.ID,
				"previous_damage": previousDamage,
				"base_damage": baseDamage,
				"increase_percentage": increasePercentage,
				"damage_bonus": damageBonus,
				"new_damage": weapon.Damage,
			})

			// Update sub-properties: New = Previous + (Base * Increase)
			baseSubStatsMap := weapon.BaseSubStats // Get the map containing base sub-stats
			for key := range weapon.Properties {
				var baseVal float64
				var foundSubBase bool
				// Look for the base value in the BaseSubStats map
				if baseValRaw, ok := baseSubStatsMap[key]; ok {
					switch v := baseValRaw.(type) {
					case float64: baseVal = v; foundSubBase = true
					case json.Number: if f, err := v.Float64(); err == nil { baseVal = f; foundSubBase = true } else {}
					default: {}
					}
				}
				if !foundSubBase {
					errMsg := fmt.Sprintf("UpgradeItem ERROR: Base value for property '%s' missing or invalid type in BaseSubStats for weapon item %d.", key, weapon.ID)
					tx.Rollback()
					return false, false, newMoney, fmt.Errorf(errMsg)
				}

				// Get the CURRENT sub-property value
				previousValueRaw := weapon.Properties[key]
				var previousValue float64
				var ok bool = true
				// Handle different types of numeric values that might be stored
				switch v := previousValueRaw.(type) {
				case float64:
					previousValue = v
				case json.Number:
					if f, err := v.Float64(); err == nil {
						previousValue = f
					} else {
						ok = false
					}
				case int:
					previousValue = float64(v)
				case int64:
					previousValue = float64(v)
				default:
					ok = false
				}
				
				if !ok {
					continue
				}
				
				// Calculate the bonus
				valueBonus := baseVal * increasePercentage
				// Calculate new value using smart rounding
				newValue := smartRoundProperty(key, previousValue + valueBonus)
				weapon.Properties[key] = newValue
			}

			// Marshal properties to JSON for save
			propertiesJson, errJson := json.Marshal(weapon.Properties)
			if errJson != nil {
				LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Failed to marshal weapon properties for save", map[string]interface{}{
					"action": "UpgradeItem",
					"item_type": "weapon",
					"weapon_id": weapon.ID,
					"user_id": user.ID,
					"error": errJson.Error(),
				})
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf("UpgradeItem ERROR: Failed to marshal weapon properties for save: %v", errJson)
			}
			// Explicitly update selected fields, using datatypes.JSON for properties
			updateData := map[string]interface{}{
				"damage":     weapon.Damage,
				"grade":      weapon.Grade,
				"properties": datatypes.JSON(propertiesJson),
			}
			result := tx.Model(&weapon).Updates(updateData)
			if result.Error != nil {
				LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Failed to update weapon via database Updates", map[string]interface{}{
					"action": "UpgradeItem",
					"item_type": "weapon",
					"weapon_id": weapon.ID,
					"user_id": user.ID,
					"error": result.Error.Error(),
				})
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf("UpgradeItem ERROR: Failed to update weapon via Updates: %v", result.Error)
			}

			// Trigger Quest Update for STATISTIC_ITEM_UPGRADE_AMOUNT and Story_Quest11_SharpenYourTools
			if errStat := AddToUserStatistic(tx, user.ID, constants.STATISTIC_ITEM_UPGRADE_AMOUNT); errStat == nil {
				if uErr := UpdateStoryQuest(tx, constants.Story_Quest11_SharpenYourTools, user.ID); uErr != nil {
					LogWarn(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Failed to update Story_Quest11_SharpenYourTools after weapon upgrade", map[string]interface{}{
						"action": "UpgradeItem",
						"item_type": "weapon",
						"user_id": user.ID,
						"weapon_id": weapon.ID,
						"new_grade": weapon.Grade,
						"error": uErr.Error(),
					})
				}
			} else {
				LogWarn(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Failed to update STATISTIC_ITEM_UPGRADE_AMOUNT after weapon upgrade", map[string]interface{}{
					"action": "UpgradeItem",
					"item_type": "weapon",
					"user_id": user.ID,
					"weapon_id": weapon.ID,
					"error": errStat.Error(),
				})
			}

			// Trigger Quest Update for Story_Quest19_MasterCraftsman if grade is +3 or higher
			if weapon.Grade >= 3 { 
				if errQuest19 := UpdateStoryQuest(tx, constants.Story_Quest19_MasterCraftsman, user.ID); errQuest19 != nil {
					LogWarn(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Failed to update Story_Quest19_MasterCraftsman after weapon upgrade", map[string]interface{}{
						"action": "UpgradeItem",
						"item_type": "weapon",
						"user_id": user.ID,
						"weapon_id": weapon.ID,
						"new_grade": weapon.Grade,
						"error": errQuest19.Error(),
					})
				}
			}

			// ---> Commit Transaction for successful weapon upgrade <---
			commitErr := tx.Commit().Error
			if commitErr != nil {
				return false, false, newMoney, fmt.Errorf("failed to commit transaction after weapon upgrade: %w", commitErr)
			}
			
			return true, false, newMoney, nil // Success

		} else { // FAILED WEAPON UPGRADE
			// Determine if item is destroyed - only possible at or above the safe threshold
			if !useSafety && currentGrade >= constants.SAFE_UPGRADE_THRESHOLD {
				// Apply the destruction chance
				if rand.Intn(100) < constants.UPGRADE_FAILURE_DESTRUCTION_CHANCE {
					// Item is destroyed
					if err := tx.Delete(&weapon).Error; err != nil {
						tx.Rollback()
						return false, false, newMoney, err
					}
					destroyed = true
				}
			}

			// Trigger Quest Update for STATISTIC_ITEM_UPGRADE_AMOUNT and Story_Quest11_SharpenYourTools (for the attempt)
			if errStat := AddToUserStatistic(tx, user.ID, constants.STATISTIC_ITEM_UPGRADE_AMOUNT); errStat == nil {
				UpdateStoryQuest(tx, constants.Story_Quest11_SharpenYourTools, user.ID)
			}

			// ---> Commit Transaction for failed weapon upgrade <---
			commitErr := tx.Commit().Error
			if commitErr != nil {
				// Return error if commit failed, money was already deducted
				return false, destroyed, newMoney, fmt.Errorf("failed to commit transaction after failed weapon upgrade: %w", commitErr)
			}

			return false, destroyed, newMoney, nil // Failure
		}

	case constants.ITEM_TYPE_ARMOR:
		var armor models.UserArmorItem
		if err := tx.First(&armor, userItemID).Error; err != nil {
			tx.Rollback()
			return false, false, newMoney, err // Return initial money on error
		}

		// Verify item belongs to user
		if armor.UserID != user.ID {
			tx.Rollback()
			return false, false, newMoney, fmt.Errorf("item does not belong to user")
		}

		currentGrade = armor.Grade

		// Check if already at max grade
		if currentGrade >= constants.MAX_UPGRADE_GRADE {
			tx.Rollback()
			return false, false, newMoney, fmt.Errorf("item is already at maximum upgrade level")
		}

		// --- Material Check and Deduction for ARMOR ---
		baseArmorData, fetchBaseErr := GetItemByTypeAndID(itemType, armor.ItemID)
		if fetchBaseErr != nil {
			tx.Rollback()
			return false, false, user.Money, fmt.Errorf("failed to get base armor definition (ID: %d) for materials: %w", armor.ItemID, fetchBaseErr)
		}

		materialErr := checkAndDeductUpgradeMaterialsInternal(tx, user, currentGrade, baseArmorData)
		if materialErr != nil {
			tx.Rollback()
			if errors.Is(materialErr, ErrInsufficientMaterials) {
				return false, false, user.Money, ErrInsufficientMaterials
			}
			return false, false, user.Money, fmt.Errorf("armor material processing failed for upgrade: %w", materialErr)
		}
		// --- End Material Check and Deduction ---

		// Calculate upgrade cost
		upgradeCost = CalculateUpgradeCost(itemType, armor.ItemID, currentGrade, uint8(armor.Quality), len(armor.Properties))

		// If using safety on a grade that needs it, add safety cost
		if useSafety && currentGrade >= constants.SAFE_UPGRADE_THRESHOLD {
			upgradeCost += CalculateSafetyCost(upgradeCost)
		}

		// Check if user has enough money
		if user.Money < upgradeCost {
			tx.Rollback()
			return false, false, user.Money, fmt.Errorf("not enough money for upgrade") // Return current money
		}

		// Deduct money from user
		user.Money -= upgradeCost
		newMoney = user.Money // Update the value to be returned
		if err := tx.Save(&user).Error; err != nil {
			tx.Rollback()
			// Return the money value *before* the failed save attempt
			return false, false, newMoney, err
		}

		// Calculate success chance and roll for success
		successChance := CalculateUpgradeSuccessChance(currentGrade, boosts...)
		roll := GetRandomNumber(1, 100, false)

		if float64(roll) <= successChance {
			// Success! Upgrade the item

			// Check if the necessary base stats maps exist
			if armor.BaseMainStats == nil || armor.BaseSubStats == nil {
				errMsg := fmt.Sprintf("UpgradeItem ERROR: BaseMainStats or BaseSubStats missing for armor item %d (Grade %d). Cannot calculate upgrade.", armor.ID, currentGrade)
				fmt.Println(errMsg)
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf(errMsg)
			}

			// Update grade
			armor.Grade++

			// --- Calculate new stats using UPGRADE_INCREASE_PERCENT_BY_GRADE ---
			var increasePercentage float64
			newGradeIndex := armor.Grade - 1
			if newGradeIndex >= 0 && newGradeIndex < len(constants.UPGRADE_INCREASE_PERCENT_BY_GRADE) { increasePercentage = constants.UPGRADE_INCREASE_PERCENT_BY_GRADE[newGradeIndex] } else { /* fallback */ increasePercentage = constants.UPGRADE_INCREASE_PERCENT_BY_GRADE[len(constants.UPGRADE_INCREASE_PERCENT_BY_GRADE)-1] }

			// Get base defence from BaseMainStats
			var baseDefence float64
			var foundBaseDefence bool
			if baseValRaw, ok := armor.BaseMainStats[constants.ITEM_SUB_PROPERTY_DEFENCE]; ok {
				switch v := baseValRaw.(type) {
				case float64: baseDefence = v; foundBaseDefence = true
				case json.Number: if f, err := v.Float64(); err == nil { baseDefence = f; foundBaseDefence = true } else {}
				default: {}
				}
			}
			if !foundBaseDefence {
				errMsg := fmt.Sprintf("UpgradeItem ERROR: Base defence key '%s' missing or invalid type in BaseMainStats for armor item %d.", constants.ITEM_SUB_PROPERTY_DEFENCE, armor.ID)
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf(errMsg)
			}

			// Get the CURRENT defence
			previousDefence := armor.Defence
			// Calculate the bonus
			defenceBonus := baseDefence * increasePercentage
			// Calculate new defence: Previous Defence + Bonus
			armor.Defence = math.Round((previousDefence + defenceBonus) * 100) / 100

			// Update sub-properties: New = Previous + (Base * Increase)
			baseSubStatsMap := armor.BaseSubStats // Get the map containing base sub-stats
			for key := range armor.Properties {
				var baseVal float64
				var foundSubBase bool
				// Look for the base value in the BaseSubStats map
				if baseValRaw, ok := baseSubStatsMap[key]; ok {
					switch v := baseValRaw.(type) {
					case float64: baseVal = v; foundSubBase = true
					case json.Number: if f, err := v.Float64(); err == nil { baseVal = f; foundSubBase = true } else {}
					default: {}
					}
				}
				if !foundSubBase {
					errMsg := fmt.Sprintf("UpgradeItem ERROR: Base value for property '%s' missing or invalid type in BaseSubStats for armor item %d.", key, armor.ID)
					fmt.Println(errMsg)
					tx.Rollback()
					return false, false, newMoney, fmt.Errorf(errMsg)
				}

				// Get the CURRENT sub-property value
				previousValueRaw := armor.Properties[key]
				var previousValue float64
				var ok bool = true
				// Handle different types of numeric values that might be stored
				switch v := previousValueRaw.(type) {
				case float64:
					previousValue = v
				case json.Number:
					if f, err := v.Float64(); err == nil {
						previousValue = f
					} else {
						ok = false
					}
				case int:
					previousValue = float64(v)
				case int64:
					previousValue = float64(v)
				default:
					ok = false
				}
				
				if !ok {
					continue
				}
				
				// Calculate the bonus
				valueBonus := baseVal * increasePercentage
				// Calculate new value using smart rounding
				newValue := smartRoundProperty(key, previousValue + valueBonus)
				armor.Properties[key] = newValue
			}

			// Marshal properties to JSON for save
			propertiesJson, errJson := json.Marshal(armor.Properties)
			if errJson != nil {
				errMsg := fmt.Sprintf("UpgradeItem ERROR: Failed to marshal armor properties for save: %v", errJson)
				fmt.Println(errMsg)
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf(errMsg)
			}
			// Explicitly update selected fields, using datatypes.JSON for properties
			updateData := map[string]interface{}{
				"defence":    armor.Defence,
				"grade":      armor.Grade,
				"properties": datatypes.JSON(propertiesJson),
			}
			result := tx.Model(&armor).Updates(updateData)
			if result.Error != nil {
				errMsg := fmt.Sprintf("UpgradeItem ERROR: Failed to update armor via Updates: %v", result.Error)
				fmt.Println(errMsg)
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf(errMsg)
			}

			// Trigger Quest Update for STATISTIC_ITEM_UPGRADE_AMOUNT and Story_Quest11_SharpenYourTools
			if errStat := AddToUserStatistic(tx, user.ID, constants.STATISTIC_ITEM_UPGRADE_AMOUNT); errStat == nil {
				if uErr := UpdateStoryQuest(tx, constants.Story_Quest11_SharpenYourTools, user.ID); uErr != nil {
					fmt.Printf("[WARN] Failed to update Story_Quest11_SharpenYourTools for user %d: %v\n", user.ID, uErr)
				}
			} else {
				fmt.Printf("[WARN] Failed to update STATISTIC_ITEM_UPGRADE_AMOUNT for user %d: %v\n", user.ID, errStat)
			}

			// Trigger Quest Update for Story_Quest19_MasterCraftsman if grade is +3 or higher
			if armor.Grade >= 3 { 
				if errQuest19 := UpdateStoryQuest(tx, constants.Story_Quest19_MasterCraftsman, user.ID); errQuest19 != nil {
					fmt.Printf("[WARN] Failed to update Story_Quest19_MasterCraftsman for user %d (armor): %v\n", user.ID, errQuest19)
				}
			}

			// ---> Commit Transaction for successful armor upgrade <---
			commitErr := tx.Commit().Error
			fmt.Printf("[DEBUG] UpgradeItem: tx.Commit() attempted for armor upgrade. Error: %v\n", commitErr)
			if commitErr != nil {
				return false, false, newMoney, fmt.Errorf("failed to commit transaction after armor upgrade: %w", commitErr)
			}

			return true, false, newMoney, nil // Success

		} else { // FAILED ARMOR UPGRADE
			// Determine if item is destroyed
			if !useSafety && currentGrade >= constants.SAFE_UPGRADE_THRESHOLD {
				if rand.Intn(100) < constants.UPGRADE_FAILURE_DESTRUCTION_CHANCE {
					if err := tx.Delete(&armor).Error; err != nil {
						tx.Rollback()
						return false, false, newMoney, err
					}
					destroyed = true
				}
			}

			// Trigger Quest Update for STATISTIC_ITEM_UPGRADE_AMOUNT and Story_Quest11_SharpenYourTools (for the attempt)
			if errStat := AddToUserStatistic(tx, user.ID, constants.STATISTIC_ITEM_UPGRADE_AMOUNT); errStat == nil {
				if uErr := UpdateStoryQuest(tx, constants.Story_Quest11_SharpenYourTools, user.ID); uErr != nil {
					fmt.Printf("[WARN] Failed to update Story_Quest11_SharpenYourTools for user %d on failed attempt: %v\n", user.ID, uErr)
				}
			} else {
				fmt.Printf("[WARN] Failed to update STATISTIC_ITEM_UPGRADE_AMOUNT for user %d on failed attempt: %v\n", user.ID, errStat)
			}

			// ---> Commit Transaction for failed armor upgrade <---
			commitErr := tx.Commit().Error
			fmt.Printf("[DEBUG] UpgradeItem: tx.Commit() attempted for FAILED armor upgrade. Error: %v\n", commitErr)
			if commitErr != nil {
				// Return error if commit failed, money was already deducted
				return false, destroyed, newMoney, fmt.Errorf("failed to commit transaction after failed armor upgrade: %w", commitErr)
			}

			return false, destroyed, newMoney, nil // Failure
		}

	case constants.ITEM_TYPE_HELMET:
		var helmet models.UserHelmetItem
		if err := tx.First(&helmet, userItemID).Error; err != nil {
			tx.Rollback()
			return false, false, newMoney, err // Return initial money on error
		}

		// Verify item belongs to user
		if helmet.UserID != user.ID {
			tx.Rollback()
			return false, false, newMoney, fmt.Errorf("item does not belong to user")
		}

		currentGrade = helmet.Grade

		// Check if already at max grade
		if currentGrade >= constants.MAX_UPGRADE_GRADE {
			tx.Rollback()
			return false, false, newMoney, fmt.Errorf("item is already at maximum upgrade level")
		}

		// --- Material Check and Deduction for HELMET ---
		baseHelmetData, fetchBaseErr := GetItemByTypeAndID(itemType, helmet.ItemID)
		if fetchBaseErr != nil {
			tx.Rollback()
			return false, false, user.Money, fmt.Errorf("failed to get base helmet definition (ID: %d) for materials: %w", helmet.ItemID, fetchBaseErr)
		}

		materialErr := checkAndDeductUpgradeMaterialsInternal(tx, user, currentGrade, baseHelmetData)
		if materialErr != nil {
			tx.Rollback()
			if errors.Is(materialErr, ErrInsufficientMaterials) {
				return false, false, user.Money, ErrInsufficientMaterials
			}
			return false, false, user.Money, fmt.Errorf("helmet material processing failed for upgrade: %w", materialErr)
		}
		// --- End Material Check and Deduction ---

		// Calculate upgrade cost
		upgradeCost = CalculateUpgradeCost(itemType, helmet.ItemID, currentGrade, uint8(helmet.Quality), len(helmet.Properties))

		// If using safety on a grade that needs it, add safety cost
		if useSafety && currentGrade >= constants.SAFE_UPGRADE_THRESHOLD {
			upgradeCost += CalculateSafetyCost(upgradeCost)
		}

		// Check if user has enough money
		if user.Money < upgradeCost {
			tx.Rollback()
			return false, false, user.Money, fmt.Errorf("not enough money for upgrade") // Return current money
		}

		// Deduct money from user
		user.Money -= upgradeCost
		newMoney = user.Money // Update the value to be returned

		// Save the user with updated money
		if err := tx.Save(user).Error; err != nil {
			tx.Rollback()
			return false, false, newMoney, err
		}

		// Calculate upgrade success chance
		successChance := CalculateUpgradeSuccessChance(currentGrade, boosts...)

		// Attempt upgrade
		roll := GetRandomNumber(1, 100, false)
		if float64(roll) <= successChance { // SUCCESS HELMET UPGRADE
			// Success! Upgrade the item

			// Check if the necessary base stats maps exist
			if helmet.BaseMainStats == nil || helmet.BaseSubStats == nil {
				errMsg := fmt.Sprintf("UpgradeItem ERROR: BaseMainStats or BaseSubStats missing for helmet item %d (Grade %d). Cannot calculate upgrade.", helmet.ID, currentGrade)
				fmt.Println(errMsg)
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf(errMsg)
			}

			// Update grade
			helmet.Grade++
			fmt.Printf("[DEBUG] UpgradeItem (Helmet ID: %d): Upgraded to Grade %d\n", helmet.ID, helmet.Grade)

			// --- Calculate new stats using UPGRADE_INCREASE_PERCENT_BY_GRADE ---
			var increasePercentage float64
			newGradeIndex := helmet.Grade - 1
			if newGradeIndex >= 0 && newGradeIndex < len(constants.UPGRADE_INCREASE_PERCENT_BY_GRADE) { increasePercentage = constants.UPGRADE_INCREASE_PERCENT_BY_GRADE[newGradeIndex] } else { /* fallback */ increasePercentage = constants.UPGRADE_INCREASE_PERCENT_BY_GRADE[len(constants.UPGRADE_INCREASE_PERCENT_BY_GRADE)-1] }
			fmt.Printf("[DEBUG]   - Using Grade %d Increase Percentage: %.4f\n", helmet.Grade, increasePercentage)

			// Get base health from BaseMainStats
			var baseHealth float64
			var foundBaseHealth bool
			if baseValRaw, ok := helmet.BaseMainStats[constants.ITEM_SUB_PROPERTY_MAX_HEALTH]; ok {
				switch v := baseValRaw.(type) {
				case float64: baseHealth = v; foundBaseHealth = true
				case json.Number: if f, err := v.Float64(); err == nil { baseHealth = f; foundBaseHealth = true } else {}
				default: {}
				}
			}
			if !foundBaseHealth {
				errMsg := fmt.Sprintf("UpgradeItem ERROR: Base health key '%s' missing or invalid type in BaseMainStats for helmet item %d.", constants.ITEM_SUB_PROPERTY_MAX_HEALTH, helmet.ID)
				fmt.Println(errMsg)
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf(errMsg)
			}

			// Get the CURRENT health
			previousHealth := helmet.Health
			// Calculate the bonus
			healthBonus := baseHealth * increasePercentage
			// Calculate new health: Previous Health + Bonus
			helmet.Health = math.Round((previousHealth + healthBonus) * 100) / 100
			fmt.Printf("[DEBUG]   - Calculated New Health: Prev=%.2f + Bonus=(Base=%.2f * Inc=%.4f = %.4f) = %.2f\n", previousHealth, baseHealth, increasePercentage, healthBonus, helmet.Health)

			// Update sub-properties: New = Previous + (Base * Increase)
			baseSubStatsMap := helmet.BaseSubStats // Get the map containing base sub-stats

			// Process each sub-property
			for key := range helmet.Properties {
				var baseVal float64
				var foundSubBase bool
				// Look for the base value in the BaseSubStats map
				if baseValRaw, ok := baseSubStatsMap[key]; ok {
					switch v := baseValRaw.(type) {
					case float64: baseVal = v; foundSubBase = true
					case json.Number: if f, err := v.Float64(); err == nil { baseVal = f; foundSubBase = true } else {}
					default: {}
					}
				}
				if !foundSubBase {
					errMsg := fmt.Sprintf("UpgradeItem ERROR: Base value for property '%s' missing or invalid type in BaseSubStats for helmet item %d.", key, helmet.ID)
					fmt.Println(errMsg)
					tx.Rollback()
					return false, false, newMoney, fmt.Errorf(errMsg)
				}

				// Get the CURRENT sub-property value
				previousValueRaw := helmet.Properties[key]
				var previousValue float64
				var ok bool = true
				// Handle different types of numeric values that might be stored
				switch v := previousValueRaw.(type) {
				case float64:
					previousValue = v
				case json.Number:
					if f, err := v.Float64(); err == nil {
						previousValue = f
					} else {
						ok = false
					}
				case int:
					previousValue = float64(v)
				case int64:
					previousValue = float64(v)
				default:
					ok = false
				}
				
				if !ok {
					continue
				}
				
				// Calculate the bonus
				valueBonus := baseVal * increasePercentage
				// Calculate new value using smart rounding
				newValue := smartRoundProperty(key, previousValue + valueBonus)
				helmet.Properties[key] = newValue
			}

			// Marshal properties to JSON for save
			propertiesJson, errJson := json.Marshal(helmet.Properties)
			if errJson != nil {
				errMsg := fmt.Sprintf("UpgradeItem ERROR: Failed to marshal helmet properties for save: %v", errJson)
				fmt.Println(errMsg)
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf(errMsg)
			}
			// Explicitly update selected fields, using datatypes.JSON for properties
			updateData := map[string]interface{}{
				"health":     helmet.Health,
				"grade":      helmet.Grade,
				"properties": datatypes.JSON(propertiesJson),
			}
			result := tx.Model(&helmet).Updates(updateData)
			if result.Error != nil {
				errMsg := fmt.Sprintf("UpgradeItem ERROR: Failed to update helmet via Updates: %v", result.Error)
				fmt.Println(errMsg)
				tx.Rollback()
				return false, false, newMoney, fmt.Errorf(errMsg)
			}

			// Trigger Quest Update for STATISTIC_ITEM_UPGRADE_AMOUNT and Story_Quest11_SharpenYourTools
			if errStat := AddToUserStatistic(tx, user.ID, constants.STATISTIC_ITEM_UPGRADE_AMOUNT); errStat == nil {
				if uErr := UpdateStoryQuest(tx, constants.Story_Quest11_SharpenYourTools, user.ID); uErr != nil {
					fmt.Printf("[WARN] Failed to update Story_Quest11_SharpenYourTools for user %d: %v\n", user.ID, uErr)
				}
			} else {
				fmt.Printf("[WARN] Failed to update STATISTIC_ITEM_UPGRADE_AMOUNT for user %d: %v\n", user.ID, errStat)
			}

			// Trigger Quest Update for Story_Quest19_MasterCraftsman if grade is +3 or higher
			if helmet.Grade >= 3 { 
				if errQuest19 := UpdateStoryQuest(tx, constants.Story_Quest19_MasterCraftsman, user.ID); errQuest19 != nil {
					fmt.Printf("[WARN] Failed to update Story_Quest19_MasterCraftsman for user %d (helmet): %v\n", user.ID, errQuest19)
				}
			}

			// ---> Commit Transaction for successful helmet upgrade <---
			commitErr := tx.Commit().Error
			fmt.Printf("[DEBUG] UpgradeItem: tx.Commit() attempted for helmet upgrade. Error: %v\n", commitErr)
			if commitErr != nil {
				return false, false, newMoney, fmt.Errorf("failed to commit transaction after helmet upgrade: %w", commitErr)
			}

			return true, false, newMoney, nil // Success

		} else { // FAILED HELMET UPGRADE
			// Determine if item is destroyed
			if !useSafety && currentGrade >= constants.SAFE_UPGRADE_THRESHOLD {
				if rand.Intn(100) < constants.UPGRADE_FAILURE_DESTRUCTION_CHANCE {
					if err := tx.Delete(&helmet).Error; err != nil {
						tx.Rollback()
						return false, false, newMoney, err
					}
					destroyed = true
				}
			}

			// Trigger Quest Update for STATISTIC_ITEM_UPGRADE_AMOUNT and Story_Quest11_SharpenYourTools (for the attempt)
			if errStat := AddToUserStatistic(tx, user.ID, constants.STATISTIC_ITEM_UPGRADE_AMOUNT); errStat == nil {
				if uErr := UpdateStoryQuest(tx, constants.Story_Quest11_SharpenYourTools, user.ID); uErr != nil {
					fmt.Printf("[WARN] Failed to update Story_Quest11_SharpenYourTools for user %d on failed attempt: %v\n", user.ID, uErr)
				}
			} else {
				fmt.Printf("[WARN] Failed to update STATISTIC_ITEM_UPGRADE_AMOUNT for user %d on failed attempt: %v\n", user.ID, errStat)
			}

			// ---> Commit Transaction for failed helmet upgrade <---
			commitErr := tx.Commit().Error
			fmt.Printf("[DEBUG] UpgradeItem: tx.Commit() attempted for FAILED helmet upgrade. Error: %v\n", commitErr)
			if commitErr != nil {
				// Return error if commit failed, money was already deducted
				return false, destroyed, newMoney, fmt.Errorf("failed to commit transaction after failed helmet upgrade: %w", commitErr)
			}

			return false, destroyed, newMoney, nil // Failure
		}

	default:
		tx.Rollback()
		return false, false, newMoney, fmt.Errorf("invalid item type for upgrade: %d", itemType)
	}
}

// UpgradeRequiredMaterialInfo holds structured details about materials needed for an item upgrade.
type UpgradeRequiredMaterialInfo struct {
	ItemID     uint16 `json:"item_id"`
	Amount uint   `json:"amount"`
}

// GetUpgradeRequiredMaterialsList calculates the list of materials needed for an upgrade,
// considering the base materials and the current grade of the item.
func GetUpgradeRequiredMaterialsList(requiredMaterialsForBase []models.DbMaterialToCraft, currentGrade int16, baseItemNameForErrorContext string) ([]UpgradeRequiredMaterialInfo, error) {
	upgradeMaterialsList := []UpgradeRequiredMaterialInfo{}
	if len(requiredMaterialsForBase) == 0 {
		return upgradeMaterialsList, nil // No base materials means no materials for upgrade
	}

	for _, reqMat := range requiredMaterialsForBase {
		// Ensure reqMat.Amount is positive before multiplying
		if reqMat.Amount <= 0 {
			// Or handle as an error, depending on expected behavior
			fmt.Printf("[WARN] GetUpgradeRequiredMaterialsList: Invalid amount %d for material ID %d (for upgrading %s). Skipping.\\n", reqMat.Amount, reqMat.ItemID, baseItemNameForErrorContext)
			continue
		}
		// Ensure currentGrade is non-negative before adding 1
		if currentGrade < 0 {
			return nil, fmt.Errorf("invalid current grade %d for %s: grade cannot be negative", currentGrade, baseItemNameForErrorContext)
		}

		// Calculate effective grade multiplier: increases every 2 levels.
		effectiveGradeMultiplier := uint((currentGrade / 2) + 1)
		multipliedAmount := uint(reqMat.Amount) * effectiveGradeMultiplier

		// It seems GetItemByTypeAndID is used here mainly for validation or to get more details.
		// If it's just for validation that the material exists, this check remains relevant.
		// If more details from matItem are needed, ensure they are used or this call might be simplified.
		_, matErr := GetItemByTypeAndID(constants.ITEM_TYPE_MATERIAL, reqMat.ItemID)
		if matErr != nil {
			// Log the warning but also consider if this should be a critical error.
			// If a required material definition is missing, the upgrade might be impossible.
			fmt.Printf("[WARN] GetUpgradeRequiredMaterialsList: Failed to get details for required material ID %d (for upgrading %s): %v. Continuing, but this may lead to issues.\\n", reqMat.ItemID, baseItemNameForErrorContext, matErr)
			// Depending on strictness, you might return an error here:
			// return nil, fmt.Errorf("failed to get details for required material ID %d for %s: %w", reqMat.ItemID, baseItemNameForErrorContext, matErr)
			continue // Or return error if critical
		}

		upgradeMaterialsList = append(upgradeMaterialsList, UpgradeRequiredMaterialInfo{
			ItemID:     reqMat.ItemID,
			Amount:     multipliedAmount,
			// Consider adding Type here if it's always ITEM_TYPE_MATERIAL, for consistency
		})
	}
	return upgradeMaterialsList, nil
}

// GetUpgradeInfo returns information about upgrading an item
func GetUpgradeInfo(db *gorm.DB, itemType uint8, userItemID uint, boosts ...float64) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	var currentGrade int
	var nextGrade int
	var baseMainStatsMap map[string]interface{}
	var baseSubStatsMap map[string]interface{}
	var currentDamage, currentDefence float64
	var currentProperties map[string]interface{} // Use interface{} to handle potential json.Number
	var itemQuality uint8
	var itemID uint16 // For cost calculation

	switch itemType {
	case constants.ITEM_TYPE_WEAPON:
		var weapon models.UserWeaponItem
		if err := db.First(&weapon, userItemID).Error; err != nil {
			return nil, err
		}
		currentGrade = weapon.Grade
		itemID = weapon.ItemID
		baseMainStatsMap = weapon.BaseMainStats // This is map[string]interface{}
		baseSubStatsMap = weapon.BaseSubStats   // This is map[string]interface{}
		currentDamage = weapon.Damage
		currentProperties = make(map[string]interface{}, len(weapon.Properties))
		for k, v := range weapon.Properties { // weapon.Properties is map[string]float64
			currentProperties[k] = v
		}
		fmt.Printf("[DEBUG] GetUpgradeInfo - Loaded Weapon ID %d - Properties from DB: %+v\n", weapon.ID, weapon.Properties)
		fmt.Printf("[DEBUG] GetUpgradeInfo - Copied to currentProperties: %+v\n", currentProperties)
		itemQuality = uint8(weapon.Quality)

	case constants.ITEM_TYPE_ARMOR:
		var armor models.UserArmorItem
		if err := db.First(&armor, userItemID).Error; err != nil {
			return nil, err
		}
		currentGrade = armor.Grade
		itemID = armor.ItemID
		baseMainStatsMap = armor.BaseMainStats // This is map[string]interface{}
		baseSubStatsMap = armor.BaseSubStats   // This is map[string]interface{}
		currentDefence = armor.Defence
		currentProperties = make(map[string]interface{}, len(armor.Properties))
		for k, v := range armor.Properties { // armor.Properties is map[string]float64
			currentProperties[k] = v
		}
		fmt.Printf("[DEBUG] GetUpgradeInfo - Loaded Armor ID %d - Properties from DB: %+v\n", armor.ID, armor.Properties)
		fmt.Printf("[DEBUG] GetUpgradeInfo - Copied to currentProperties: %+v\n", currentProperties)
		itemQuality = uint8(armor.Quality)

	case constants.ITEM_TYPE_HELMET:
		var helmet models.UserHelmetItem
		if err := db.First(&helmet, userItemID).Error; err != nil {
			return nil, err
		}
		currentGrade = helmet.Grade
		itemID = helmet.ItemID
		baseMainStatsMap = helmet.BaseMainStats // This is map[string]interface{}
		baseSubStatsMap = helmet.BaseSubStats   // This is map[string]interface{}
		// For helmets, we use Health instead of Defence or Damage
		currentDefence = helmet.Health // Store helmet health in currentDefence for consistency
		currentProperties = make(map[string]interface{}, len(helmet.Properties))
		for k, v := range helmet.Properties { // helmet.Properties is map[string]float64
			currentProperties[k] = v
		}
		fmt.Printf("[DEBUG] GetUpgradeInfo - Loaded Helmet ID %d - Properties from DB: %+v\n", helmet.ID, helmet.Properties)
		fmt.Printf("[DEBUG] GetUpgradeInfo - Copied to currentProperties: %+v\n", currentProperties)
		itemQuality = uint8(helmet.Quality)

	default:
		return nil, fmt.Errorf("invalid item type: %d", itemType)
	}

	// --- Calculate Required Materials for Upgrade ---
	baseItemData, err := GetItemByTypeAndID(itemType, itemID) // itemID is the global ID
	if err != nil {
		return nil, fmt.Errorf("GetUpgradeInfo: failed to get base item definition (Type: %d, ID: %d) for required materials: %w", itemType, itemID, err)
	}

	var requiredMaterialsForBase []models.DbMaterialToCraft
	var baseItemNameForErrorContext string

	switch baseItem := baseItemData.(type) {
	case *models.DbWeaponItem:
		requiredMaterialsForBase = baseItem.RequiredMaterialsToUpgrade
		baseItemNameForErrorContext = baseItem.Name
	case *models.DbArmorItem:
		requiredMaterialsForBase = baseItem.RequiredMaterialsToUpgrade
		baseItemNameForErrorContext = baseItem.Name
	case *models.DbHelmetItem:
		requiredMaterialsForBase = baseItem.RequiredMaterialsToUpgrade
		baseItemNameForErrorContext = baseItem.Name
	default:
		return nil, fmt.Errorf("GetUpgradeInfo: unexpected base item type %T received for item ID %d when fetching upgrade materials", baseItemData, itemID)
	}

	upgradeMaterialsList, err := GetUpgradeRequiredMaterialsList(requiredMaterialsForBase, int16(currentGrade), baseItemNameForErrorContext)
	if err != nil {
		// Handle error, perhaps return it or log and return empty/default
		return nil, fmt.Errorf("failed to calculate upgrade materials for %s: %w", baseItemNameForErrorContext, err)
	}
	result["required_upgrade_materials"] = upgradeMaterialsList
	// --- End Calculate Required Materials for Upgrade ---

	nextGrade = currentGrade + 1
	result["current_grade"] = currentGrade
	result["next_grade"] = nextGrade

	if currentGrade >= constants.MAX_UPGRADE_GRADE {
		result["message"] = "Item is already at maximum upgrade level."
		result["max_level"] = true
		return result, nil
	}

	successChance := CalculateUpgradeSuccessChance(currentGrade, boosts...)
	upgradeCost := CalculateUpgradeCost(itemType, itemID, currentGrade, itemQuality, len(currentProperties))
	safetyCost := CalculateSafetyCost(upgradeCost)
	needsSafety := currentGrade >= constants.SAFE_UPGRADE_THRESHOLD

	result["success_chance"] = successChance
	result["upgrade_cost"] = upgradeCost
	result["safety_cost"] = safetyCost
	result["total_safety_cost"] = upgradeCost + safetyCost
	result["needs_safety"] = needsSafety

	// --- Calculate projected stats using UPGRADE_INCREASE_PERCENT_BY_GRADE ---
	projectedStats := make(map[string]interface{})
	var nextGradeIncreasePercentage float64
	nextGradeIndex := nextGrade - 1 // nextGrade is currentGrade + 1

	if nextGradeIndex >= 0 && nextGradeIndex < len(constants.UPGRADE_INCREASE_PERCENT_BY_GRADE) {
		nextGradeIncreasePercentage = constants.UPGRADE_INCREASE_PERCENT_BY_GRADE[nextGradeIndex]
	} else {
		fmt.Printf("[WARN] GetUpgradeInfo: Next grade %d is outside defined increase percentages range. Using last percentage.\\n", nextGrade)
		nextGradeIncreasePercentage = constants.UPGRADE_INCREASE_PERCENT_BY_GRADE[len(constants.UPGRADE_INCREASE_PERCENT_BY_GRADE)-1]
	}
	fmt.Printf("[DEBUG] GetUpgradeInfo: Projecting stats for Grade %d using Increase Percentage: %.4f\\n", nextGrade, nextGradeIncreasePercentage)

	// --- Determine Base Stat Source --- 
	// Always use the BaseMainStats and BaseSubStats from the loaded item.
	if baseMainStatsMap == nil || baseSubStatsMap == nil {
		// If Base stats are missing, it's an error in item creation/loading.
		return nil, fmt.Errorf("GetUpgradeInfo ERROR: BaseMainStats or BaseSubStats missing for item %d. Cannot calculate projection.", userItemID)
	}
	fmt.Printf("[DEBUG] GetUpgradeInfo: Projecting from BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStatsMap, baseSubStatsMap)

	// Extract base damage/defence/health safely from BaseMainStats map
	var baseDamage, baseDefence, baseHealth float64
	if itemType == constants.ITEM_TYPE_WEAPON {
		var foundBase bool
		if baseValRaw, ok := baseMainStatsMap[constants.ITEM_SUB_PROPERTY_DAMAGE]; ok {
			switch v := baseValRaw.(type) {
			case float64: baseDamage = v; foundBase = true
			case json.Number: if f, err := v.Float64(); err == nil { baseDamage = f; foundBase = true }
			}
		}
		if !foundBase {
			return nil, fmt.Errorf("GetUpgradeInfo ERROR: Base damage key '%s' missing/invalid in BaseMainStats for item %d.", constants.ITEM_SUB_PROPERTY_DAMAGE, userItemID)
		}
	} else if itemType == constants.ITEM_TYPE_ARMOR {
		var foundBase bool
		if baseValRaw, ok := baseMainStatsMap[constants.ITEM_SUB_PROPERTY_DEFENCE]; ok {
			switch v := baseValRaw.(type) {
			case float64: baseDefence = v; foundBase = true
			case json.Number: if f, err := v.Float64(); err == nil { baseDefence = f; foundBase = true }
			}
		}
		if !foundBase {
			return nil, fmt.Errorf("GetUpgradeInfo ERROR: Base defence key '%s' missing/invalid in BaseMainStats for item %d.", constants.ITEM_SUB_PROPERTY_DEFENCE, userItemID)
		}
	} else if itemType == constants.ITEM_TYPE_HELMET {
		var foundBase bool
		if baseValRaw, ok := baseMainStatsMap[constants.ITEM_SUB_PROPERTY_MAX_HEALTH]; ok {
			switch v := baseValRaw.(type) {
			case float64: baseHealth = v; foundBase = true
			case json.Number: if f, err := v.Float64(); err == nil { baseHealth = f; foundBase = true }
			}
		}
		if !foundBase {
			return nil, fmt.Errorf("GetUpgradeInfo ERROR: Base health key '%s' missing/invalid in BaseMainStats for item %d.", constants.ITEM_SUB_PROPERTY_MAX_HEALTH, userItemID)
		}
	}

	// Project Main Stat (Damage, Defence, or Health): Projected = Current + (Base * NextGradeIncrease)
	if itemType == constants.ITEM_TYPE_WEAPON {
		damageBonus := baseDamage * nextGradeIncreasePercentage
		projectedDamage := math.Round((currentDamage + damageBonus) * 100) / 100
		projectedStats["damage"] = projectedDamage
		fmt.Printf("[DEBUG] GetUpgradeInfo: Projected Damage: Current=%.2f + Bonus=(Base=%.2f * Inc=%.4f = %.4f) = %.2f\n", currentDamage, baseDamage, nextGradeIncreasePercentage, damageBonus, projectedDamage)
	} else if itemType == constants.ITEM_TYPE_ARMOR {
		defenceBonus := baseDefence * nextGradeIncreasePercentage
		projectedDefence := math.Round((currentDefence + defenceBonus) * 100) / 100
		projectedStats["defence"] = projectedDefence
		fmt.Printf("[DEBUG] GetUpgradeInfo: Projected Defence: Current=%.2f + Bonus=(Base=%.2f * Inc=%.4f = %.4f) = %.2f\n", currentDefence, baseDefence, nextGradeIncreasePercentage, defenceBonus, projectedDefence)
	} else if itemType == constants.ITEM_TYPE_HELMET {
		healthBonus := baseHealth * nextGradeIncreasePercentage
		projectedHealth := math.Round((currentDefence + healthBonus) * 100) / 100 // currentDefence stores helmet health
		projectedStats["health"] = projectedHealth
		fmt.Printf("[DEBUG] GetUpgradeInfo: Projected Health: Current=%.2f + Bonus=(Base=%.2f * Inc=%.4f = %.4f) = %.2f\n", currentDefence, baseHealth, nextGradeIncreasePercentage, healthBonus, projectedHealth)
	}

	// Project Sub-properties: Projected = Current + (Base * NextGradeIncrease)
	projectedSubProps := make(map[string]interface{})
	// Use the actual BaseSubStats map from the item
	actualBaseSubStats := baseSubStatsMap 
	for key := range currentProperties { // Iterate over keys known to be sub-properties
		var baseVal float64
		var foundBase bool
		// Get base value from actualBaseSubStats map
		if baseValRaw, ok := actualBaseSubStats[key]; ok {
			switch v := baseValRaw.(type) {
			case float64: baseVal = v; foundBase = true
			case json.Number: if f, err := v.Float64(); err == nil { baseVal = f; foundBase = true } else {}
			case int: baseVal = float64(v); foundBase = true // Handle case where it might be int?
			default: {}
			}
		}

		if !foundBase {
			fmt.Printf("[WARN] GetUpgradeInfo: Base value for property '%s' not found/invalid in BaseSubStats map. Skipping projection.\n", key)
			continue
		}

		// Get current value (safely from interface{})
		var currentVal float64
		var foundCurrent bool
		if currentValRaw, ok := currentProperties[key]; ok {
			// Re-insert the switch logic for currentValRaw
			switch v := currentValRaw.(type) {
			case float64:
				currentVal = v
				foundCurrent = true
			case int:
				currentVal = float64(v)
				foundCurrent = true
			case json.Number:
				if f, err := v.Float64(); err == nil {
					currentVal = f
					foundCurrent = true
				} else {}
			default:
				fmt.Printf("[WARN] GetUpgradeInfo: Unexpected type for current value of key '%s': %T\n", key, currentValRaw)
			}
		}
		if !foundCurrent {
			// If current value not found or type is wrong, skip projection for this property
			fmt.Printf("[WARN] GetUpgradeInfo: Current value for property '%s' not found/invalid type. Skipping projection.\n", key)
			continue
		}

		// Calculate Bonus and Projected Value using smart rounding
		valueBonus := baseVal * nextGradeIncreasePercentage
		projectedValue := smartRoundProperty(key, currentVal + valueBonus)
		projectedSubProps[key] = projectedValue
		fmt.Printf("[DEBUG] GetUpgradeInfo: Projected Property '%s': Current=%.2f + Bonus=(Base=%.2f * Inc=%.4f = %.4f) = %.2f\n", key, currentVal, baseVal, nextGradeIncreasePercentage, valueBonus, projectedValue)
	}
	projectedStats["properties"] = projectedSubProps

	result["projected_stats"] = projectedStats
	// The old "stat_increase" field is removed as it's not directly applicable now.

	return result, nil
}

// ProcessMaterialDeduction checks if a user has enough of specified materials and deducts them if they do.
// materialsToDeduct uses UpgradeRequiredMaterialInfo as its common structure (ItemID uint16, Amount uint).
func ProcessMaterialDeduction(tx *gorm.DB, userID uint, materialsToDeduct []UpgradeRequiredMaterialInfo) error {
	if len(materialsToDeduct) == 0 {
		return nil // No materials to process
	}

	// Check and then Deduct each material sequentially to ensure atomicity of check-then-deduct per material
	for _, reqMat := range materialsToDeduct {
		if reqMat.Amount == 0 { // Skip if amount is zero
			continue
		}

		var userOwnedMaterial models.UserMaterialItem
		// Check for the material first
		err := tx.Where("user_id = ? AND item_id = ? AND type = ?", userID, reqMat.ItemID, constants.ITEM_TYPE_MATERIAL).First(&userOwnedMaterial).Error
		
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Material record doesn't exist, but user needs some.
				if reqMat.Amount > 0 {
					 fmt.Printf("ProcessMaterialDeduction: User %d does not have material record for ItemID %d, but needs %d.\n", userID, reqMat.ItemID, reqMat.Amount)
					return ErrInsufficientMaterials
				}
				// Needs 0, has 0 (no record). This is fine.
				continue 
			}
			// Other DB error during check
			return fmt.Errorf("error checking material ID %d for user %d: %w", reqMat.ItemID, userID, err)
		}

		// Record found, now check amount
		if userOwnedMaterial.Amount < uint32(reqMat.Amount) {
			 fmt.Printf("ProcessMaterialDeduction: User %d has insufficient material ID %d (has %d, needs %d).\n", userID, reqMat.ItemID, userOwnedMaterial.Amount, reqMat.Amount)
			return ErrInsufficientMaterials
		}

		// Sufficient material found, now deduct
		// SubtractUserItemAmount is in item_helpers.go (same package helpers)
		// Assuming SubtractUserItemAmount operates on UserMaterialItem.ID (primary key of the user_material_items table)
		deductionErr := SubtractUserItemAmount(tx, constants.ITEM_TYPE_MATERIAL, userOwnedMaterial.ID, uint32(reqMat.Amount))
		if deductionErr != nil {
			return fmt.Errorf("failed to deduct material ID %d (UserMaterialItem PK %d) for user %d: %w", reqMat.ItemID, userOwnedMaterial.ID, userID, deductionErr)
		}
	}

	return nil
}

// checkAndDeductRepairMaterials handles fetching required materials for repair, checking user inventory, and deducting if sufficient.
func CheckAndDeductRepairMaterials(tx *gorm.DB, user *models.User, itemType uint8, baseItemID uint16, itemGrade int, baseItemDefinition interface{}) error {
	var baseMaterialsForRepair []models.DbMaterialToCraft
	var baseItemNameForContext string

	switch baseItem := baseItemDefinition.(type) {
	case *models.DbWeaponItem:
		baseMaterialsForRepair = baseItem.RequiredMaterialsToRepair
		baseItemNameForContext = baseItem.Name
	case *models.DbArmorItem:
		baseMaterialsForRepair = baseItem.RequiredMaterialsToRepair
		baseItemNameForContext = baseItem.Name
	case *models.DbHelmetItem:
		baseMaterialsForRepair = baseItem.RequiredMaterialsToRepair
		baseItemNameForContext = baseItem.Name
	default:
		return fmt.Errorf("CheckAndDeductRepairMaterials: unexpected base item type %T", baseItemDefinition)
	}

	if len(baseMaterialsForRepair) == 0 {
		return nil // No materials required for this repair
	}

	// Calculate adjusted amounts based on grade
	// This list will be of type []UpgradeRequiredMaterialInfo
	adjustedRequiredMaterials := make([]UpgradeRequiredMaterialInfo, 0, len(baseMaterialsForRepair))
	for _, baseMat := range baseMaterialsForRepair {
		multiplier := uint(1)
		if itemGrade >= 0 {
			// Calculate effective grade multiplier: increases every 2 levels.
			multiplier = uint((itemGrade / 2) + 1)
		}
		adjustedAmount := uint(baseMat.Amount) * multiplier
		adjustedRequiredMaterials = append(adjustedRequiredMaterials, UpgradeRequiredMaterialInfo{
			ItemID: baseMat.ItemID,
			Amount: adjustedAmount,
		})
	}

	if len(adjustedRequiredMaterials) == 0 {
		// This could happen if all baseMat.Amount were zero, or multiplier made them zero.
		return nil
	}

	// Use the centralized ProcessMaterialDeduction
	deductionErr := ProcessMaterialDeduction(tx, user.ID, adjustedRequiredMaterials)
	if deductionErr != nil {
		if errors.Is(deductionErr, ErrInsufficientMaterials) {
			return ErrInsufficientMaterials // Translate to the specific error for repairs
		}
		// For other errors from ProcessMaterialDeduction
		return fmt.Errorf("material deduction failed for repairing %s (Grade %d, UserID %d): %w", baseItemNameForContext, itemGrade, user.ID, deductionErr)
	}

	return nil
} 
