package helpers

import (
	"shadow-streets/constants"
	"shadow-streets/models"

	"gorm.io/gorm"
)

// GetEffectiveUserBonuses returns the current bonuses for a user, calculating if needed
func GetEffectiveUserBonuses(db *gorm.DB, user *models.User) models.UserBonuses {
	// Get current bonuses
	var bonuses models.UserBonuses
	if err := db.Where("user_id = ?", user.ID).First(&bonuses).Error; err != nil {
		// If no record exists, create a new one
		bonuses = models.UserBonuses{UserID: user.ID}
	}

	return bonuses
}

// GetBonusValue retrieves a specific bonus value for a user
func GetBonusValue(db *gorm.DB, user *models.User, bonusType string) float64 {
	bonuses := GetEffectiveUserBonuses(db, user)
	
	switch bonusType {
	case constants.USER_BONUS_TYPE_TRADE_EFFICIENCY:
		return bonuses.TradeEfficiency
	case constants.USER_BONUS_TYPE_PRODUCTION_EFFICIENCY:
		return bonuses.ProductionEfficiency
	case constants.USER_BONUS_TYPE_MAX_HEALTH:
		return bonuses.MaxHealth
	case constants.USER_BONUS_TYPE_MAX_ENERGY:
		return bonuses.MaxEnergy
	case constants.USER_BONUS_TYPE_HEALTH_REGEN:
		return bonuses.HealthRegen
	case constants.USER_BONUS_TYPE_ENERGY_REGEN:
		return bonuses.EnergyRegen
	case constants.USER_BONUS_TYPE_MONEY_GAIN:
		return bonuses.MoneyGain
	case constants.USER_BONUS_TYPE_STAT_GAIN:
		return bonuses.StatGain
	case constants.USER_BONUS_TYPE_PRODUCTION_SPEED:
		return bonuses.ProductionSpeed
	case constants.USER_BONUS_TYPE_PRISON_AVOID_CHANCE:
		return bonuses.PrisonAvoidChance
	case constants.USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE:
		return bonuses.HospitalAvoidChance
	default:
		return 0
	}
}

// GetEffectiveMaxHealth returns the effective max health for a user
func GetEffectiveMaxHealth(db *gorm.DB, user *models.User) float64 {
	// Get the max health from user bonuses, which now includes base health + bonuses
	bonusHealth := GetBonusValue(db, user, constants.USER_BONUS_TYPE_MAX_HEALTH)
	
	// Safety check: if bonusHealth is 0 or invalid, calculate a default based on level
	if bonusHealth <= 0 {
		// Default calculation: base health + level scaling
		bonusHealth = 100 + (float64(user.Level-1) * 10) // 100 base + 10 per level
	}
	
	// We can add any temporary booster effects here in the future
	
	return bonusHealth
}

// GetEffectiveMaxEnergy returns the effective max energy for a user
func GetEffectiveMaxEnergy(db *gorm.DB, user *models.User) float64 {
	// Get the max energy from user bonuses, which now includes base energy + bonuses
	bonusEnergy := GetBonusValue(db, user, constants.USER_BONUS_TYPE_MAX_ENERGY)
	
	// We can add any temporary booster effects here in the future
	
	return bonusEnergy
}

// GetEffectiveHealthRegen calculates the total effective health regeneration for a user
func GetEffectiveHealthRegen(db *gorm.DB, user *models.User) float64 {
	healthMultiplier := 0.1; // to make players use health potions
	baseRegen := float64(constants.HEALTH_PER_MINUTE) + float64(user.Level - 1) * constants.REGEN_BONUS_PER_LEVEL_FACTOR * healthMultiplier
	bonusRegen := GetBonusValue(db, user, constants.USER_BONUS_TYPE_HEALTH_REGEN)
	
	// Here you could add any temporary booster effects in the future
	
	return baseRegen + bonusRegen * healthMultiplier
}

// GetEffectiveEnergyReg calculates the total effective energy regeneration for a user
func GetEffectiveEnergyRegen(db *gorm.DB, user *models.User) float64 {
	baseRegen := float64(constants.ENERGY_PER_MINUTE) + float64(user.Level - 1) * constants.REGEN_BONUS_PER_LEVEL_FACTOR
	bonusRegen := GetBonusValue(db, user, constants.USER_BONUS_TYPE_ENERGY_REGEN)
	
	// We can add any temporary booster effects here in the future
	
	return baseRegen + bonusRegen
} 

func GetEffectiveProductionSpeed(db *gorm.DB, user *models.User) float64 {
	productionSpeed := GetBonusValue(db, user, constants.USER_BONUS_TYPE_PRODUCTION_SPEED)
	
	return productionSpeed
}
