package crons

import (
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)
const (
	// Guard Type 2 (Property Management) constants
	GUARD_TYPE_2_PROPERTY_CHECK_ENERGY_COST = 5.0  // Base energy cost for property checking
	GUARD_TYPE_2_PROPERTY_MANAGE_ENERGY_COST = 2.0 // Energy cost per property managed
	GUARD_TYPE_2_BASE_EXPERIENCE_GAIN = 15.0       // Base experience gain per run
	GUARD_TYPE_2_EXPERIENCE_PER_PROPERTY = 5.0     // Additional experience per active property
	GUARD_TYPE_2_ENERGY_THRESHOLD = 20.0
)
	
func RunGuardsType2(db *gorm.DB) {
	// Start a transaction to ensure we get the latest guard status
	tx := db.Begin()
	if tx.Error != nil {
		return
	}
	defer tx.Rollback() // Will be a no-op if already committed

	// Fetch all guards with their tasks and upgrades (only type 2)
	var guards []models.UserGuard
	if err := tx.Preload("Tasks").Preload("Upgrades").Where("type = ?", 2).Find(&guards).Error; err != nil {
		return
	}

	// Commit transaction after fetching guards to release locks
	if err := tx.Commit().Error; err != nil {
		return
	}

	for _, guard := range guards {
		// Check if guard owner was online in the last 12 hours before processing
		var user models.User
		if err := db.First(&user, guard.UserID).Error; err != nil {
			continue
		}

		// Check if user was active in the last 12 hours
		twelveHoursAgo := time.Now().Add(-12 * time.Hour)
		if user.LastActivity.IsZero() || user.LastActivity.Before(twelveHoursAgo) {
			continue
		}

		// Start a new transaction for each guard to verify current status
		tx := db.Begin()
		if tx.Error != nil {
			continue
		}

		// Verify guard's current status
		var currentGuard models.UserGuard
		if err := tx.Where("id = ?", guard.ID).First(&currentGuard).Error; err != nil {
			tx.Rollback()
			continue
		}

		// Skip if status is not FREE
		if currentGuard.Status != constants.USER_STATUS_FREE {
			tx.Rollback()
			continue
		}
		tx.Rollback()

		// Always give base experience for being active (regardless of tasks)
		baseExperienceGain := GUARD_TYPE_2_BASE_EXPERIENCE_GAIN
		helpers.AddExperienceToGuard(db, &guard, baseExperienceGain)

		// Process property management for this guard if it has tasks (this may give additional experience)
		if len(guard.Tasks) > 0 {
			runPropertyManagementForGuard(db, &guard, &user)
		}
		
		// Process item management (auto-repair) for this guard if it has the upgrade
		helpers.RunItemManagementForGuard(db, &guard, &user)
	}
}

func runPropertyManagementForGuard(db *gorm.DB, guard *models.UserGuard, user *models.User) error {
	// Try to auto-eat first if guard needs energy
	if guard.Energy < GUARD_TYPE_2_ENERGY_THRESHOLD {
		helpers.AutoEatFoodForGuard(db, guard, user)
	}
	

	// Count active properties and calculate total energy needed
	activeProperties := 0
	totalEnergyNeeded := GUARD_TYPE_2_PROPERTY_CHECK_ENERGY_COST

	// Get all user properties to check which ones have tasks configured
	var userProperties []models.UserProperty
	if err := db.Where("user_id = ?", user.ID).Find(&userProperties).Error; err != nil {
		return err
	}

	// Create a map of property IDs for quick lookup
	propertyMap := make(map[uint]models.UserProperty)
	for _, prop := range userProperties {
		propertyMap[prop.ID] = prop
	}

	// Check each task to see if it refers to a valid property
	for _, task := range guard.Tasks {
		// task.TaskID represents property_id for type 2 guards
		// task.TaskValue represents deposit_amount for that property
		if _, exists := propertyMap[uint(task.TaskID)]; exists && task.TaskValue > 0 {
			activeProperties++
			totalEnergyNeeded += GUARD_TYPE_2_PROPERTY_MANAGE_ENERGY_COST
		}
	}

	// Check if guard has enough energy
	if guard.Energy < totalEnergyNeeded {
		// Try to auto-eat to restore energy
		if err := helpers.AutoEatFoodForGuard(db, guard, user); err != nil {
			return err
		}
		
		// Check again after eating
		if guard.Energy < totalEnergyNeeded {
			return nil // Don't return error, just skip this run
		}
	}

	// Process each property task
	propertiesManaged := 0
	for _, task := range guard.Tasks {
		if property, exists := propertyMap[uint(task.TaskID)]; exists && task.TaskValue > 0 {
			// Check if property already has the target amount
			targetAmount := uint32(task.TaskValue)
			
			if property.Money >= targetAmount {
				continue
			}

			// Calculate how much to deposit to reach target amount
			amountNeeded := targetAmount - property.Money
			depositAmount := amountNeeded
			
			// Ensure we don't exceed the property's deposit limit
			maxDepositAmount := helpers.GetMaxMoneyDepositAmountForProperty(db, property.ID)
			if property.Money + depositAmount > maxDepositAmount {
				depositAmount = maxDepositAmount - property.Money
			}

			// Skip if no deposit is needed
			if depositAmount == 0 {
				continue
			}

			// Check if user has enough money
			if user.Money < float64(depositAmount) {
				continue
			}

			// Perform the deposit
			if err := depositMoneyToProperty(db, &property, user, depositAmount); err != nil {
				continue
			}

			propertiesManaged++
		}
	}

	// Calculate actual energy used based on work performed
	actualEnergyUsed := GUARD_TYPE_2_PROPERTY_CHECK_ENERGY_COST + 
		(float64(propertiesManaged) * GUARD_TYPE_2_PROPERTY_MANAGE_ENERGY_COST)

	// Deduct actual energy used from guard
	helpers.SpendGuardEnergy(db, guard, actualEnergyUsed)

	// Calculate and add additional experience for property management work (5 per property managed)
	// Note: Base experience is already given in RunGuardsType2, so we only add property-specific bonus here
	additionalExperienceGain := float64(propertiesManaged) * GUARD_TYPE_2_EXPERIENCE_PER_PROPERTY

	if additionalExperienceGain > 0 {
		helpers.AddExperienceToGuard(db, guard, additionalExperienceGain)
	}

	// Update guard statistics
	totalExperienceGain := GUARD_TYPE_2_BASE_EXPERIENCE_GAIN + additionalExperienceGain
	helpers.UpdateGuardStatistics(db, guard.ID, float64(propertiesManaged), 0, 0, totalExperienceGain, totalEnergyNeeded, float64(propertiesManaged))

	return nil
}

func depositMoneyToProperty(db *gorm.DB, property *models.UserProperty, user *models.User, amount uint32) error {
	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback()

	// Deduct money from user
	if err := helpers.SubtractMoneyFromUser(user, float64(amount), tx); err != nil {
		return err
	}

	// Add money to property
	property.Money += amount

	// Update property maintenance status based on new money amount
	if err := helpers.UpdatePropertyMaintenanceStatus(tx, property); err != nil {
		return err
	}

	// Set property fields to update
	updateFields := map[string]interface{}{
		"money":  property.Money,
		"status": property.Status,
	}

	// Save property
	if err := tx.Model(property).Updates(updateFields).Error; err != nil {
		return err
	}

	// If it's a production property, reactivate any stopped item productions
	if property.Type == constants.PROPERTY_TYPE_PRODUCTION {
		var passiveProductions []models.PropertyItemProduction
		if err := tx.Where("property_id = ? AND status = ?", property.ID, constants.PRODUCTION_STATUS_PASSIVE).Find(&passiveProductions).Error; err != nil {
			return err
		}

		if len(passiveProductions) > 0 {
			productionSpeedBonus := helpers.GetEffectiveProductionSpeed(tx, user)
			effectiveInitialCycleDuration, _ := helpers.CalculateEffectiveProductionCycleDuration(constants.PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER, productionSpeedBonus)

			for i := range passiveProductions {
				passiveProductions[i].Status = constants.PRODUCTION_STATUS_ACTIVE
				passiveProductions[i].ProductionEndAt = time.Now().Add(effectiveInitialCycleDuration).Add(time.Second * 5)
				if err := tx.Save(&passiveProductions[i]).Error; err != nil {
					return err
				}
			}
		}
	}

	if err := tx.Save(user).Error; err != nil {
		return err
	}

	return tx.Commit().Error
}
