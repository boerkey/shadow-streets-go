package helpers

import (
	"fmt"
	"math"
	"shadow-streets/constants"
	"shadow-streets/models"

	"gorm.io/gorm"
)

// Constants for base maintenance costs
const (
	BASE_FLAT_MAINTENANCE       = 10.0
	BASE_SHOP_MAINTENANCE       = 20.0
	BASE_PRODUCTION_MAINTENANCE = 30.0
	BASE_CASINO_MAINTENANCE     = 30.0
	BASE_GARAGE_MAINTENANCE     = 45.0
	UPGRADE_COST_MULTIPLIER     = 0.5  // 50% increase per upgrade level (refactored from 0.1)
	BUSINESSMAN_DISCOUNT        = 0.8  // 20% discount for businessmen
	VISITOR_IMPACT_FACTOR       = 0.01 // 1% increase per visitor
	REPAIR_COST_MULTIPLIER      = 0.5  // 50% of base cost per 1% HP repair
	MIN_DAMAGE_PERCENT          = 1    // Minimum damage percent per cycle
	MAX_DAMAGE_PERCENT          = 4    // Maximum damage percent per cycle
	REPAIR_PERCENT_PER_CYCLE    = 0.5  // HP repair percent per successful maintenance cycle
)

// CalculatePropertyMaintenanceCost calculates the total maintenance cost for a property
func CalculatePropertyMaintenanceCost(property models.UserProperty, db *gorm.DB) float64 {
	// Get base maintenance cost by property type
	baseCost := GetBaseMaintenanceCost(property.Type)
	
	// Calculate upgrade cost
	upgradeCost := calculateUpgradeMaintenanceCost(property)
	
	// Get visitor count for active maintenance calculation
	visitorCost := calculateVisitorMaintenanceCost(property, db)
	
	// Calculate repair cost based on property damage
	repairCost := calculateRepairCost(property, baseCost)
	
	// Total maintenance cost (base + upgrades + visitor impact + repair)
	totalCost := baseCost + upgradeCost + visitorCost + repairCost
	
	// Apply any owner bonuses or penalties
	var owner models.User
	if err := db.First(&owner, property.UserID).Error; err == nil {
		if owner.Class == constants.BUSINESSMAN { // Businessman class
			totalCost *= BUSINESSMAN_DISCOUNT // Discount for businessmen
		}
	}
	
	return math.Round(totalCost*100) / 100 // Round to 2 decimal places
}

// GetBaseMaintenanceCost returns the base maintenance cost based on property type
func GetBaseMaintenanceCost(propertyType uint8) float64 {
	switch propertyType {
	case constants.PROPERTY_TYPE_FLAT: // Flat
		return BASE_FLAT_MAINTENANCE
	case constants.PROPERTY_TYPE_SHOP: // Shop
		return BASE_SHOP_MAINTENANCE
	case constants.PROPERTY_TYPE_PRODUCTION: // Production
		return BASE_PRODUCTION_MAINTENANCE
	case constants.PROPERTY_TYPE_CASINO: // Casino
		return BASE_CASINO_MAINTENANCE
	case constants.PROPERTY_TYPE_GARAGE: // Garage
		return BASE_GARAGE_MAINTENANCE
	default:
		return 0.0
	}
}

// calculateUpgradeMaintenanceCost calculates the additional maintenance cost from upgrades
func calculateUpgradeMaintenanceCost(property models.UserProperty) float64 {
	upgradeCost := 0.0
	baseCost := GetBaseMaintenanceCost(property.Type)
	
	// Calculate for each upgrade
	for _, upgrade := range property.Upgrades {
		// Each upgrade level adds a percentage to maintenance
		upgradeCost += baseCost * float64(upgrade.Level) * UPGRADE_COST_MULTIPLIER
	}
	
	return upgradeCost
}

// calculateVisitorMaintenanceCost calculates additional maintenance cost based on visitor traffic
func calculateVisitorMaintenanceCost(property models.UserProperty, db *gorm.DB) float64 {
	// Skip visitor calculations for FLAT type properties (user homes)
	if property.Type == 1 { // FLAT type
		return 0.0
	}
	
	baseCost := GetBaseMaintenanceCost(property.Type)
	
	// Count visitors in the last 24 hours for this property
	var visitorCount int64
	db.Model(&models.PropertyVisitor{}).
		Where("property_id = ? AND updated_at > DATE_SUB(NOW(), INTERVAL 24 HOUR)", property.ID).
		Count(&visitorCount)
	
	// Calculate visitor-based wear and tear cost
	// Formula: baseCost * visitorCount * VISITOR_IMPACT_FACTOR
	return baseCost * float64(visitorCount) * VISITOR_IMPACT_FACTOR
}

// calculateRepairCost calculates the cost to repair property damage
func calculateRepairCost(property models.UserProperty, baseCost float64) float64 {
	if property.Health >= 100 {
		return 0.0 // No repair needed for full health
	}
	
	// Calculate damage percentage (100 - current health)
	damagePercent := 100 - float64(property.Health)
	
	// Calculate repair cost (percent of base cost per 1% damage)
	return damagePercent * baseCost * REPAIR_COST_MULTIPLIER / 100
}

// GetPropertyMaintenanceBreakdown returns the detailed breakdown of property maintenance costs
func GetPropertyMaintenanceBreakdown(property models.UserProperty, db *gorm.DB) map[string]interface{} {
	// Calculate each component
	baseCost := GetBaseMaintenanceCost(property.Type)
	upgradeCost := calculateUpgradeMaintenanceCost(property)
	
	// Skip visitor calculations for FLAT type properties
	var visitorCount int64 = 0
	var visitorCost float64 = 0
	
	if property.Type != 1 { // Not a FLAT
		// Count recent visitors
		db.Model(&models.PropertyVisitor{}).
			Where("property_id = ? AND updated_at > DATE_SUB(NOW(), INTERVAL 24 HOUR)", property.ID).
			Count(&visitorCount)
		
		visitorCost = baseCost * float64(visitorCount) * VISITOR_IMPACT_FACTOR
	}
	
	// Calculate repair cost
	repairCost := calculateRepairCost(property, baseCost)
	
	// Calculate total and apply any owner discount
	totalCost := baseCost + upgradeCost + visitorCost + repairCost
	
	var ownerDiscount float64 = 0
	var owner models.User
	if err := db.First(&owner, property.UserID).Error; err == nil {
		if owner.Class == 2 { // Businessman class
			ownerDiscount = totalCost * (1 - BUSINESSMAN_DISCOUNT)
			totalCost *= BUSINESSMAN_DISCOUNT
		}
	}
	
	// Round all values to 2 decimal places
	return map[string]interface{}{
		"base_cost": math.Round(baseCost*100) / 100,
		"upgrade_cost": math.Round(upgradeCost*100) / 100,
		"visitor_cost": math.Round(visitorCost*100) / 100,
		"repair_cost": math.Round(repairCost*100) / 100,
		"health": property.Health,
		"visitor_count": visitorCount,
		"owner_discount": math.Round(ownerDiscount*100) / 100,
		"total": math.Round(totalCost*100) / 100,
	}
}

// CleanupOldVisitors removes visitor records that are older than 48 hours
// This function should be called periodically to prevent visitor accumulation
func CleanupOldVisitors(db *gorm.DB) int64 {
	// Delete visitors with updated_at older than 48 hours
	result := db.Where("updated_at < DATE_SUB(NOW(), INTERVAL 48 HOUR)").Delete(&models.PropertyVisitor{})
	
	if result.Error != nil {
		fmt.Printf("[Error] Failed to cleanup old visitors: %v\n", result.Error)
		return 0
	}
	
	return result.RowsAffected
}

// UpdatePropertyMaintenanceStatus determines and updates a property's maintenance status
// based on its available money and maintenance cost
func UpdatePropertyMaintenanceStatus(db *gorm.DB, property *models.UserProperty) error {
	maintenanceCost := CalculatePropertyMaintenanceCost(*property, db)
	
	var newStatus uint8
	if float64(property.Money) >= maintenanceCost {
		newStatus = constants.PROPERTY_STATUS_ACTIVE
	} else {
		newStatus = constants.PROPERTY_STATUS_PASSIVE
	}
	
	// Only update if status actually changed
	if property.Status != newStatus {
		if err := db.Model(property).Update("status", newStatus).Error; err != nil {
			return err
		}
		property.Status = newStatus
	}
	
	return nil
}

// ShouldPropertyBeActive determines if a property should be active based on money and maintenance cost
func ShouldPropertyBeActive(db *gorm.DB, property models.UserProperty) bool {
	maintenanceCost := CalculatePropertyMaintenanceCost(property, db)
	return float64(property.Money) >= maintenanceCost
}
