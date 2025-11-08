package helpers

import (
	"errors"
	"fmt"
	"log"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// CalculateGuardSalary calculates the total salary for a guard based on base salary and upgrade levels
func CalculateGuardSalary(guard *models.UserGuard) float64 {
	// Determine base salary and upgrade bonus based on guard type
	var baseSalary int
	var salaryPerUpgradeLevel int
	
	switch guard.Type {
	case 1:
		baseSalary = constants.GUARD_TYPE_1_BASE_SALARY
		salaryPerUpgradeLevel = constants.GUARD_TYPE_1_SALARY_PER_UPGRADE_LEVEL
	case 2:
		baseSalary = constants.GUARD_TYPE_2_BASE_SALARY
		salaryPerUpgradeLevel = constants.GUARD_TYPE_2_SALARY_PER_UPGRADE_LEVEL
	default:
		// Default to type 1 if unknown type
		baseSalary = constants.GUARD_TYPE_1_BASE_SALARY
		salaryPerUpgradeLevel = constants.GUARD_TYPE_1_SALARY_PER_UPGRADE_LEVEL
	}
	
	totalSalary := float64(baseSalary)
	
	log.Printf("[DEBUG] CalculateGuardSalary: GuardID: %d, Type: %d - Starting calculation", guard.ID, guard.Type)
	log.Printf("[DEBUG] CalculateGuardSalary: GuardID: %d - Base salary constant: %d", guard.ID, baseSalary)
	log.Printf("[DEBUG] CalculateGuardSalary: GuardID: %d - Base salary as float: %.2f", guard.ID, totalSalary)
	log.Printf("[DEBUG] CalculateGuardSalary: GuardID: %d - Number of upgrades loaded: %d", guard.ID, len(guard.Upgrades))
	
	// Add bonus for each upgrade level
	totalUpgradeLevels := 0
	for i, upgrade := range guard.Upgrades {
		log.Printf("[DEBUG] CalculateGuardSalary: GuardID: %d - Upgrade %d: ID=%d, Level=%d", guard.ID, i, upgrade.UpgradeID, upgrade.Level)
		totalUpgradeLevels += int(upgrade.Level)
	}
	
	// Each upgrade level adds the appropriate salary per upgrade level to the salary
	upgradeBonus := float64(totalUpgradeLevels * salaryPerUpgradeLevel)
	totalSalary += upgradeBonus
	
	log.Printf("[DEBUG] CalculateGuardSalary: GuardID: %d, Type: %d - Base: %d, Upgrade levels: %d, Bonus per level: %d, Total bonus: %.2f, Total salary: %.2f", 
		guard.ID, guard.Type, baseSalary, totalUpgradeLevels, salaryPerUpgradeLevel, upgradeBonus, totalSalary)
	
	return totalSalary
}

// CalculateAndUpdateGuardSalary calculates and updates a guard's salary based on their current upgrades
func CalculateAndUpdateGuardSalary(db *gorm.DB, guard *models.UserGuard) float64 {
	// Ensure we have the latest upgrade data loaded
	if err := db.Preload("Upgrades").Where("id = ?", guard.ID).First(guard).Error; err != nil {
		log.Printf("[ERROR] CalculateAndUpdateGuardSalary: Failed to load guard %d with upgrades: %v", guard.ID, err)
		return guard.Salary // Return existing salary if we can't load fresh data
	}
	
	// Calculate the new salary
	newSalary := CalculateGuardSalary(guard)
	
	// Update the guard's salary if it changed
	if guard.Salary != newSalary {
		oldSalary := guard.Salary
		guard.Salary = newSalary
		
		// Save the updated salary
		if err := db.Model(guard).Update("salary", newSalary).Error; err != nil {
			log.Printf("[ERROR] CalculateAndUpdateGuardSalary: Failed to update salary for guard %d: %v", guard.ID, err)
			return oldSalary // Return old salary if save fails
		}
		
		log.Printf("[INFO] CalculateAndUpdateGuardSalary: GuardID: %d - Salary updated from %.2f to %.2f", 
			guard.ID, oldSalary, newSalary)
	} else {
		log.Printf("[DEBUG] CalculateAndUpdateGuardSalary: GuardID: %d - Salary unchanged at %.2f", guard.ID, newSalary)
	}
	
	return newSalary
}

// UpdateGuardStatistics creates or updates guard statistics record
// jobsCompleted: number of solo jobs completed by guard (1 for each job)
// partyJobsTriggered: number of party jobs triggered by guard (1 for each party job)
// moneyGain: money gained from guard's solo jobs
// experienceGain: experience gained by guard from solo jobs
// energySpent: energy spent by guard on jobs
func UpdateGuardStatistics(db *gorm.DB, guardID uint, jobsCompleted, partyJobsTriggered, moneyGain, experienceGain, energySpent, managedPropertyAmount float64) error {
	// Find existing statistics record or create new one
	var stats models.UserGuardStatistic
	err := db.Where("guard_id = ?", guardID).First(&stats).Error
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new statistics record
			stats = models.UserGuardStatistic{
				GuardID:        guardID,
				Jobs:           jobsCompleted,
				PartyJobs:      partyJobsTriggered,
				MoneyGain:      moneyGain,
				ExperienceGain: experienceGain,
				EnergySpent:    energySpent,
				ManagedPropertyAmount: managedPropertyAmount,
			}
			return db.Create(&stats).Error
		}
		return err
	}
	
	// Update existing statistics
	stats.Jobs += jobsCompleted
	stats.PartyJobs += partyJobsTriggered
	stats.MoneyGain += moneyGain
	stats.ExperienceGain += experienceGain
	stats.EnergySpent += energySpent
	stats.ManagedPropertyAmount += managedPropertyAmount
	return db.Save(&stats).Error
}

// AutoEatFoodForGuard handles automatic food consumption for guards when their energy is low
func AutoEatFoodForGuard(db *gorm.DB, guard *models.UserGuard, user *models.User) error {
	// First check if guard's auto_eat is enabled
	if !guard.AutoEat {
		log.Printf("[DEBUG] AutoEatFoodForGuard: GuardID: %d - Auto-eat is disabled, skipping", guard.ID)
		return nil
	}

	// Get user's auto_eat settings
	var settings models.UserSetting
	if err := db.Where("user_id = ?", user.ID).First(&settings).Error; err != nil {
		// If settings don't exist, default auto_eat to 50%
		log.Printf("[DEBUG] AutoEatFoodForGuard: Could not find settings for user %d: %v. Defaulting AutoEat to 50%%.", user.ID, err)
		settings.AutoEat = 50 // Default to 50% if settings are missing
	}

	// If auto_eat is 0, default to 50%
	if settings.AutoEat == 0 {
		settings.AutoEat = 50
	}

	// Calculate the energy threshold based on user's auto_eat setting
	energyThreshold := guard.MaxEnergy * (float64(settings.AutoEat) / 100.0)
	
	if guard.Energy >= energyThreshold {
		return nil // No need to eat
	}

	// Fetch consumable items that give energy, ordered by LOWEST energy first
	var consumableItems []models.UserConsumableItem
	if err := db.Where("user_id = ? AND amount > 0 AND energy > 0", user.ID).Order("energy ASC").Find(&consumableItems).Error; err != nil {
		return fmt.Errorf("failed to query consumable items: %w", err)
	}

	if len(consumableItems) == 0 {
		return fmt.Errorf("no suitable consumable items found")
	}

	log.Printf("[INFO] AutoEatFoodForGuard: GuardID: %d starting auto-eat. Energy: %.2f, Threshold: %.2f (AutoEat: %d%%)", guard.ID, guard.Energy, energyThreshold, settings.AutoEat)

OuterLoop: // Label for breaking out of nested loops
	// Loop through item types (lowest energy first)
	for _, itemTypeInfo := range consumableItems {
		itemToUseID := itemTypeInfo.ID
		
		// Inner loop: Keep using this item type until threshold is met or item runs out
		for {
			// Check if energy threshold is already met
			if guard.Energy >= energyThreshold {
				log.Printf("[INFO] AutoEatFoodForGuard: GuardID: %d reached energy threshold %.2f", guard.ID, energyThreshold)
				break OuterLoop // Exit both loops
			}

			// Check if the item is still available
			var currentItemState models.UserConsumableItem
			err := db.Where("id = ? AND amount > 0", itemToUseID).First(&currentItemState).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					log.Printf("[DEBUG] AutoEatFoodForGuard: GuardID: %d ran out of item ID %d", guard.ID, itemToUseID)
					break // Exit inner loop, try next item type
				} else {
					return fmt.Errorf("error checking item %d state: %w", itemToUseID, err)
				}
			}

			// Store energy gain before consuming item
			energyGain := currentItemState.Energy
			
			// Manually consume the item (similar to UseItem but without user energy update)
			// Since we want the guard to get the energy, not the user
			log.Printf("[DEBUG] AutoEatFoodForGuard: GuardID: %d consuming item ID %d", guard.ID, itemToUseID)
			
			// Consume one unit from inventory
			if currentItemState.Amount <= 1 {
				if err := db.Delete(&currentItemState).Error; err != nil {
					return fmt.Errorf("failed to delete item %d: %w", itemToUseID, err)
				}
			} else {
				currentItemState.Amount--
				if err := db.Save(&currentItemState).Error; err != nil {
					return fmt.Errorf("failed to update item %d amount: %w", itemToUseID, err)
				}
			}
			
			// Add energy to guard only (not user)
			guard.Energy += energyGain
			
			// Cap energy at max
			if guard.Energy > guard.MaxEnergy {
				guard.Energy = guard.MaxEnergy
			}
			
			log.Printf("[DEBUG] AutoEatFoodForGuard: GuardID: %d gained %.2f energy, now at %.2f", guard.ID, energyGain, guard.Energy)
			
			// Save guard state
			if err := db.Save(guard).Error; err != nil {
				return fmt.Errorf("failed to save guard energy: %w", err)
			}
		}
	}

	return nil
}

// SpendGuardEnergy deducts energy from a guard and updates their last activity
func SpendGuardEnergy(db *gorm.DB, guard *models.UserGuard, energyAmount float64) error {
	guard.Energy -= energyAmount
	guard.LastActivity = time.Now()
	return db.Save(guard).Error
}

// AddExperienceToGuard adds experience to a guard and handles level-ups
func AddExperienceToGuard(db *gorm.DB, guard *models.UserGuard, experienceGain ...float64) error {
	if guard.Level < 1 || guard.Level >= 99 { // MAX_GUARD_LEVEL
		return errors.New("invalid guard level")
	}

	// Use custom experience gain if provided, otherwise use default
	var expToAdd float64
	if len(experienceGain) > 0 {
		expToAdd = experienceGain[0]
	} else {
		expToAdd = 15.0 // Default base experience for type 2 guards
	}

	guard.Experience += expToAdd // Add gained experience
	guard.LastActivity = time.Now()

	log.Printf("[DEBUG] AddExperienceToGuard: GuardID: %d - Adding %.2f experience. Current: %.2f, Required: %.2f", 
		guard.ID, expToAdd, guard.Experience, guard.RequiredExperience)

	// Level-up logic - handle multiple level ups if experience is very high
	levelIncreased := false
	
	for guard.Experience >= guard.RequiredExperience && guard.Level < 99 {
		guard.Experience -= guard.RequiredExperience // Subtract the required experience for current level
		guard.Level++ // Increase level
		guard.RequiredExperience = CalculateNextLevelExperience(guard.Level) // Update next level requirement
		levelIncreased = true
		
		log.Printf("[INFO] AddExperienceToGuard: GuardID: %d leveled up to %d! Remaining exp: %.2f, Required for next: %.2f", 
			guard.ID, guard.Level, guard.Experience, guard.RequiredExperience)
	}

	// If level increased, update max health and energy
	if levelIncreased {
		// Update max health: base health + (level * health per level)
		guard.MaxHealth = constants.DEFAULT_HEALTH + (float64(guard.Level) * constants.HEALTH_PER_LEVEL)
		
		// Update max energy: base energy + (level * energy per level)  
		guard.MaxEnergy = constants.DEFAULT_ENERGY + (float64(guard.Level) * constants.ENERGY_PER_LEVEL)
		
		log.Printf("[INFO] AddExperienceToGuard: GuardID: %d final stats - Level: %d, MaxHealth: %.2f, MaxEnergy: %.2f", 
			guard.ID, guard.Level, guard.MaxHealth, guard.MaxEnergy)
	}

	// Save updated guard data
	if err := db.Save(guard).Error; err != nil {
		return err
	}

	return nil
}

// HasGuardUpgrade checks if a guard has a specific upgrade at any level
func HasGuardUpgrade(guard *models.UserGuard, upgradeID uint8) (bool, uint8) {
	for _, upgrade := range guard.Upgrades {
		if upgrade.UpgradeID == upgradeID && upgrade.Level > 0 {
			return true, upgrade.Level
		}
	}
	return false, 0
}

// GetEquippedItemsBelowDurabilityThreshold finds all equipped items below the specified durability threshold
func GetEquippedItemsBelowDurabilityThreshold(db *gorm.DB, userID uint, thresholdPercent float64) ([]interface{}, error) {
	var lowDurabilityItems []interface{}
	
	// Check equipped weapons
	var weapons []models.UserWeaponItem
	if err := db.Where("user_id = ? AND is_equipped = ? AND durability < ?", userID, true, thresholdPercent).Find(&weapons).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch equipped weapons: %w", err)
	}
	for i := range weapons {
		lowDurabilityItems = append(lowDurabilityItems, &weapons[i])
	}
	
	// Check equipped armor
	var armors []models.UserArmorItem
	if err := db.Where("user_id = ? AND is_equipped = ? AND durability < ?", userID, true, thresholdPercent).Find(&armors).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch equipped armor: %w", err)
	}
	for i := range armors {
		lowDurabilityItems = append(lowDurabilityItems, &armors[i])
	}
	
	// Check equipped helmets
	var helmets []models.UserHelmetItem
	if err := db.Where("user_id = ? AND is_equipped = ? AND durability < ?", userID, true, thresholdPercent).Find(&helmets).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch equipped helmets: %w", err)
	}
	for i := range helmets {
		lowDurabilityItems = append(lowDurabilityItems, &helmets[i])
	}
	
	return lowDurabilityItems, nil
}

// AutoRepairEquippedItem attempts to repair a single equipped item automatically
// Returns true if repair was successful, false if materials were insufficient
func AutoRepairEquippedItem(db *gorm.DB, user *models.User, equippedItem interface{}) (bool, error) {
	var itemType uint8
	var baseItemID uint16
	var itemGrade int
	var userItemInstance interface{}
	
	// Determine item type and extract relevant data
	switch item := equippedItem.(type) {
	case *models.UserWeaponItem:
		itemType = constants.ITEM_TYPE_WEAPON
		baseItemID = item.ItemID
		itemGrade = item.Grade
		userItemInstance = item
	case *models.UserArmorItem:
		itemType = constants.ITEM_TYPE_ARMOR
		baseItemID = item.ItemID
		itemGrade = item.Grade
		userItemInstance = item
	case *models.UserHelmetItem:
		itemType = constants.ITEM_TYPE_HELMET
		baseItemID = item.ItemID
		itemGrade = item.Grade
		userItemInstance = item
	default:
		return false, fmt.Errorf("unsupported item type for auto-repair: %T", equippedItem)
	}
	
	// Start transaction for atomic repair operation
	tx := db.Begin()
	if tx.Error != nil {
		return false, fmt.Errorf("failed to start repair transaction: %w", tx.Error)
	}
	defer tx.Rollback()
	
	// Get base item definition
	baseItemDefinition, err := GetItemByTypeAndID(itemType, baseItemID)
	if err != nil {
		return false, fmt.Errorf("failed to get base item definition: %w", err)
	}
	
	// Check and deduct repair materials
	err = CheckAndDeductRepairMaterials(tx, user, itemType, baseItemID, itemGrade, baseItemDefinition)
	if err != nil {
		if errors.Is(err, ErrInsufficientMaterials) {
			return false, nil // Not enough materials, but not an error
		}
		return false, fmt.Errorf("failed to check/deduct repair materials: %w", err)
	}
	
	// Repair the item (set durability to 100)
	switch item := userItemInstance.(type) {
	case *models.UserWeaponItem:
		item.Durability = 100
		if err := tx.Save(item).Error; err != nil {
			return false, fmt.Errorf("failed to save repaired weapon: %w", err)
		}
	case *models.UserArmorItem:
		item.Durability = 100
		if err := tx.Save(item).Error; err != nil {
			return false, fmt.Errorf("failed to save repaired armor: %w", err)
		}
	case *models.UserHelmetItem:
		item.Durability = 100
		if err := tx.Save(item).Error; err != nil {
			return false, fmt.Errorf("failed to save repaired helmet: %w", err)
		}
	}
	
	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return false, fmt.Errorf("failed to commit repair transaction: %w", err)
	}
	
	return true, nil
}

// RunItemManagementForGuard handles automatic item repair for guards with Item Management upgrade
func RunItemManagementForGuard(db *gorm.DB, guard *models.UserGuard, user *models.User) error {
	// Check if guard has Item Management upgrade (ID 2)
	hasUpgrade, _ := HasGuardUpgrade(guard, 2)
	if !hasUpgrade {
		return nil // Guard doesn't have Item Management upgrade
	}
	
	// Find equipped items below 20% durability threshold
	lowDurabilityItems, err := GetEquippedItemsBelowDurabilityThreshold(db, user.ID, 20.0)
	if err != nil {
		return err
	}
	
	if len(lowDurabilityItems) == 0 {
		return nil
	}
	
	// Attempt to repair each item
	for _, item := range lowDurabilityItems {
		repaired, err := AutoRepairEquippedItem(db, user, item)
		if err != nil {
			continue // Continue with other items even if one fails
		}
		
		if repaired {
			// Item successfully repaired - no logging needed
		} else {
			// Insufficient materials for repair - no logging needed
		}
	}
	
	return nil
}