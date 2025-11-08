package crons

import (
	// Use log package for cron job output
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// RegenCharacterStats increases the health and energy for active users and all bots.
func RegenCharacterStats(db *gorm.DB) {
	// --- 2. Fetch Target Users & Bots ---
	var targets []models.User
	// Fetch all users except the system user and those currently in a mission, preloading their active boosts
	// Also exclude users in active group fights to prevent interference with combat damage
	err := db.Preload("Boosts", "ends_at > ?", time.Now()).
		Where("users.id != ?", constants.SYSTEM_USER_ID).
		Where("users.status != ?", constants.USER_STATUS_IN_MISSION). // Exclude users in missions
		Where("users.last_activity > ?", time.Now().Add(-4*time.Hour)). // Only include users active in the last 4 hours
		Joins("LEFT JOIN group_fight_users ON users.id = group_fight_users.user_id AND group_fight_users.status = ?", constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).
		Where("group_fight_users.user_id IS NULL"). // Exclude users in group fights
		Find(&targets).Error

	if err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to fetch targets for regeneration", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	if len(targets) == 0 {
		return
	}

	// Log if user 7 is included/excluded from regeneration
	var user7Found bool
	for _, user := range targets {
		if user.ID == 7 {
			user7Found = true
			helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 found in regeneration targets", map[string]interface{}{
				"user_id": 7,
				"current_health": user.Health,
				"status": user.Status,
				"last_activity": user.LastActivity,
			})
			break
		}
	}
	
	if !user7Found {
		// Check why user 7 was excluded
		var user7 models.User
		if err := db.First(&user7, 7).Error; err == nil {
			// Check if user 7 is in an active group fight
			var groupFightUser models.GroupFightUser
			inGroupFight := db.Where("user_id = ? AND status = ?", 7, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).First(&groupFightUser).Error == nil
			
			helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 excluded from regeneration", map[string]interface{}{
				"user_id": 7,
				"current_health": user7.Health,
				"status": user7.Status,
				"last_activity": user7.LastActivity,
				"in_group_fight": inGroupFight,
				"hours_since_activity": time.Since(user7.LastActivity).Hours(),
			})
		}
	}
	
	// --- 3. Process Regeneration in Transaction ---
	tx := db.Begin()
	if tx.Error != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to start regeneration transaction", map[string]interface{}{
			"error": tx.Error.Error(),
		})
		return
	}

	updatedCount := 0
	skippedCount := 0

	for i := range targets {
		user := &targets[i] // Use pointer to modify in place if needed, though GORM handles updates by ID

		// Calculate current max values and regen rates within the transaction
		maxHealth := helpers.GetMaxHealth(tx, user)
		maxEnergy := helpers.GetMaxEnergy(tx, user)
		healthRegen := helpers.GetHealthRegen(tx, user)
		energyRegen := helpers.GetEnergyRegen(tx, user)
		
		// Check for active Energy Regen Boost
		for _, boost := range user.Boosts {
			for _, boostData := range constants.BoostList {
				if boost.BoostID == boostData.ID {
					for j, key := range boostData.BonusKeys {
						if key == constants.USER_BONUS_TYPE_ENERGY_REGEN && j < len(boostData.BonusValues) {
							energyRegen += boostData.BonusValues[j] * boostData.BonusMultiplier
						}
					}
				}
			}
		}

		// Determine if regeneration is needed
		updates := make(map[string]interface{})
		needsUpdate := false
		
		originalHealth := user.Health
		originalEnergy := user.Energy

		// --- ADDED: Check if current health exceeds max and reset if needed ---
		if user.Health > float64(maxHealth)*1.5 { // Only reset if 150% above max (indicating bugs)
			updates["health"] = float64(maxHealth)
			needsUpdate = true
			
			if user.ID == 7 {
				helpers.LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 health reset due to exceeding threshold", map[string]interface{}{
					"user_id": 7,
					"current_health": user.Health,
					"max_health": maxHealth,
					"threshold": float64(maxHealth)*1.5,
					"reset_to": float64(maxHealth),
				})
			}
		} else if user.Health < float64(maxHealth) { // Only regen if below max and not reset
			// Calculate new health if needed
			newHealth := user.Health + healthRegen
			if newHealth > float64(maxHealth) {
				newHealth = float64(maxHealth) // Cap at max
			}
			if newHealth != user.Health {
				updates["health"] = newHealth
				needsUpdate = true
				
				if user.ID == 7 {
					helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 health regeneration applied", map[string]interface{}{
						"user_id": 7,
						"previous_health": user.Health,
						"health_regen": healthRegen,
						"new_health": newHealth,
						"max_health": maxHealth,
					})
				}
			}
		}

		// --- ADDED: Check if current energy exceeds max and reset if needed ---
		if user.Energy > float64(maxEnergy)*1.5 { // Only reset if 150% above max (indicating bugs)
			updates["energy"] = float64(maxEnergy)
			needsUpdate = true
		} else if user.Energy < float64(maxEnergy) { // Only regen if below max and not reset
			// Calculate new energy if needed
			newEnergy := user.Energy + energyRegen
			if newEnergy > float64(maxEnergy) {
				newEnergy = float64(maxEnergy) // Cap at max
			}
			if newEnergy != user.Energy {
				updates["energy"] = newEnergy
				needsUpdate = true
			}
		}

		// Apply updates if needed
		if needsUpdate {
			if err := tx.Model(user).Updates(updates).Error; err != nil {
				helpers.LogError(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to update user during regeneration", map[string]interface{}{
					"user_id": user.ID,
					"updates": updates,
					"error": err.Error(),
				})
				skippedCount++
				continue
			}
			updatedCount++
			
			// Log user 7 updates specifically
			if user.ID == 7 {
				helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "User 7 regeneration completed", map[string]interface{}{
					"user_id": 7,
					"original_health": originalHealth,
					"original_energy": originalEnergy,
					"final_updates": updates,
					"health_change": updates["health"] != nil,
					"energy_change": updates["energy"] != nil,
				})
			}
		} else {
			skippedCount++
		}
	}

	// --- 4. Commit Transaction ---
	if err := tx.Commit().Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to commit regeneration transaction", map[string]interface{}{
			"updated_count": updatedCount,
			"skipped_count": skippedCount,
			"error": err.Error(),
		})
		return
	}

	// Log completion summary
	if updatedCount > 0 || user7Found {
		helpers.LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "RegenCharacterStats completed", map[string]interface{}{
			"total_targets": len(targets),
			"updated_count": updatedCount,
			"skipped_count": skippedCount,
			"user_7_processed": user7Found,
		})
	}
}

// GetGuardMaxHealth calculates the maximum health for a guard based on level (without bonuses)
func GetGuardMaxHealth(guard *models.UserGuard) float64 {
	return float64(constants.DEFAULT_HEALTH) + (float64(guard.Level) * constants.HEALTH_PER_LEVEL)
}

// GetGuardMaxEnergy calculates the maximum energy for a guard based on level (without bonuses)
func GetGuardMaxEnergy(guard *models.UserGuard) float64 {
	return float64(constants.DEFAULT_ENERGY) + (float64(guard.Level) * constants.ENERGY_PER_LEVEL)
}

// GetGuardHealthRegen calculates the health regeneration for a guard based on level (without bonuses)
func GetGuardHealthRegen(guard *models.UserGuard) float64 {
	baseRegen := float64(constants.HEALTH_PER_MINUTE) + float64(guard.Level-1)*constants.REGEN_BONUS_PER_LEVEL_FACTOR*constants.HEALTH_PER_MINUTE
	return baseRegen
}

// GetGuardEnergyRegen calculates the energy regeneration for a guard based on level (without bonuses)
func GetGuardEnergyRegen(guard *models.UserGuard) float64 {
	baseRegen := float64(constants.ENERGY_PER_MINUTE) + float64(guard.Level-1)*constants.REGEN_BONUS_PER_LEVEL_FACTOR
	return baseRegen
}

func RegenGuards(db *gorm.DB) {
	// log.Println("Starting RegenGuards cron job...")
	
	// Fetch all guards except those currently in prison or with salary not paid
	var guards []models.UserGuard
	err := db.Where("status = ?", constants.USER_STATUS_FREE).Find(&guards).Error

	if err != nil {
		// log.Printf("Error fetching guards for regeneration: %v\n", err)
		return
	}

	if len(guards) == 0 {
		// log.Println("No FREE guards found needing potential regeneration.")
		return
	}

	// log.Printf("Found %d FREE guards for regeneration.", len(guards))

	// Process regeneration in transaction
	tx := db.Begin()
	if tx.Error != nil {
		// log.Printf("Error starting transaction for guard regeneration: %v\n", tx.Error)
		return
	}

	updatedCount := 0

	for i := range guards {
		guard := &guards[i]

		// Calculate current max values and regen rates
		maxHealth := GetGuardMaxHealth(guard)
		maxEnergy := GetGuardMaxEnergy(guard)
		healthRegen := GetGuardHealthRegen(guard)
		energyRegen := GetGuardEnergyRegen(guard)

		// log.Printf("Guard %d stats: MaxHealth=%.2f, MaxEnergy=%.2f, HealthRegen=%.2f, EnergyRegen=%.2f", 
		// 	guard.ID, maxHealth, maxEnergy, healthRegen, energyRegen)

		// Calculate new health
		newHealth := guard.Health + healthRegen
		if newHealth > maxHealth {
			newHealth = maxHealth // Cap at max
		}
		// Reset if exceeds max
		if guard.Health > maxHealth {
			newHealth = maxHealth
		}

		// Calculate new energy
		newEnergy := guard.Energy + energyRegen
		if newEnergy > maxEnergy {
			newEnergy = maxEnergy // Cap at max
		}
		// Reset if exceeds max
		if guard.Energy > maxEnergy {
			newEnergy = maxEnergy
		}

		// Update the guard with new values
		if err := tx.Model(&models.UserGuard{}).Where("id = ?", guard.ID).Updates(map[string]interface{}{
			"health": newHealth,
			"energy": newEnergy,
		}).Error; err != nil {
			// log.Printf("Error updating stats for guard %d: %v. Rolling back transaction.", guard.ID, err)
			tx.Rollback()
			return // Stop processing on error
		}
		updatedCount++
	}

	// Commit Transaction
	if err := tx.Commit().Error; err != nil {
		// log.Printf("Error committing guard regeneration transaction: %v\n", err)
	} else {
		// log.Printf("RegenGuards finished. Updated: %d guards.", updatedCount)
	}
}