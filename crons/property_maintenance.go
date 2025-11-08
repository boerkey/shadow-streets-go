package crons

import (
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// RunPropertyMaintenance applies maintenance costs to all properties
func RunPropertyMaintenance(db *gorm.DB) {
	now := time.Now()
	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		if timeout.PropertyMaintenancesResetAt != nil && now.Before(*timeout.PropertyMaintenancesResetAt) {
			return
		}
	}	
	
	// Clean up old visitors (older than 48 hours)
	helpers.CleanupOldVisitors(db)
	
	// Get all properties with upgrades
	var properties []models.UserProperty
	if err := db.Preload("Upgrades").Find(&properties).Error; err != nil {
		return
	}
	
	
	successCount := 0
	failedCount := 0
	
	// Process each property
	for i := range properties {
		prop := &properties[i]
		
		// *** Add Health Validation Start ***
		if prop.Health > 100 {
			prop.Health = 100          // Clamp health to 100
			
			// Log the error and notify Bugsnag
		
			// Note: We clamp the health and continue with the calculation using 100.
			// This prevents negative maintenance costs but allows maintenance to still run.
		}
		// *** Add Health Validation End ***
		
		// Default damage value
		damagePercent := 0
		
		// Apply random damage to property only if health is 50% or higher
		if prop.Health >= 50 {
			damagePercent = rand.Intn(helpers.MAX_DAMAGE_PERCENT-helpers.MIN_DAMAGE_PERCENT+1) + helpers.MIN_DAMAGE_PERCENT
			
			// Calculate new health, ensuring it doesn't go below 0
			newHealth := int(prop.Health) - damagePercent
			if newHealth < 0 {
				newHealth = 0
			}
			prop.Health = uint8(newHealth)
			
			// Log damage application
		} else {
			// Skip damage for severely damaged properties
		}
		
		// Calculate maintenance cost (includes repair cost)
		maintenanceCost := helpers.CalculatePropertyMaintenanceCost(*prop, db)
		
		// Count recent visitors for logging
		var visitorCount int64
		db.Model(&models.PropertyVisitor{}).
			Where("property_id = ? AND updated_at > DATE_SUB(NOW(), INTERVAL 24 HOUR)", prop.ID).
			Count(&visitorCount)
		
		// Check if property has enough money
		if float64(prop.Money) >= maintenanceCost {
			// Store previous status for logging
			prevStatus := prop.Status
			
			// Deduct maintenance cost - ensure calculation handles uint64 correctly
			costToDeduct := uint32(math.Max(0, math.Round(maintenanceCost))) // Ensure cost is non-negative and convert to uint64
			if prop.Money >= costToDeduct {
				prop.Money -= costToDeduct
			} else {
				prop.Money = 0 // Prevent underflow if somehow cost > money after check
			}
			prop.MaintenanceCost = uint32(math.Max(0, math.Round(maintenanceCost))) // Store as uint32 for DB compatibility if needed, ensure non-negative
			
			// Repair property health by REPAIR_PERCENT_PER_CYCLE
			prevHealth := prop.Health
			newHealth := float64(prop.Health) + helpers.REPAIR_PERCENT_PER_CYCLE
			if newHealth > 100 {
				newHealth = 100
			}
			prop.Health = uint8(newHealth)
			
			// Update property in database and set status to 1 (well-maintained)
			if err := db.Model(prop).Updates(map[string]interface{}{ // Ensure map keys match model fields
				"money":            prop.Money,
				"maintenance_cost": prop.MaintenanceCost,
				"status":           constants.PROPERTY_STATUS_ACTIVE,
				"health":           prop.Health,
			}).Error; err != nil {
				failedCount++
				continue
			}
			
			// Log status change if needed
			if prevStatus != constants.PROPERTY_STATUS_ACTIVE {
			}
			
			// Log health changes
			if prevHealth != prop.Health {
			}
			
			
			successCount++
		} else {
			// Store previous status for logging
			prevStatus := prop.Status
			prevHealth := prop.Health
			
			// Update property health and status in database
			updates := map[string]interface{}{
				"status": constants.PROPERTY_STATUS_PASSIVE,
				"health": prop.Health,
			}
			
			// Reset money to 0 if there isn't enough for maintenance
			// This safeguards against any potential race conditions where maintenance cost
			// might have changed between the check and the database update
			if prop.Money > 0 {
				prop.Money = 0
				updates["money"] = 0
			}
			
			// Update property in database
			if err := db.Model(prop).Updates(updates).Error; err != nil {
			} else {
				// Log status change if needed
				if prevStatus != constants.PROPERTY_STATUS_PASSIVE {
				}
				
				// Log health changes
				if prevHealth != prop.Health {
				}
			}
		
			
			// Property cannot afford maintenance
			failedCount++
		}
	}
	
		
	nextReset := now.Add(time.Hour * 1)
	timeout.PropertyMaintenancesResetAt = &nextReset
	db.Save(&timeout)
} 