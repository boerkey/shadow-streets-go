package helpers

import (
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"

	"log"

	"gorm.io/gorm"
)

// CalculateBaseEconomicEfficiencyLimits returns the minimum and maximum values to calculate trade efficiency, which is 40% of the total
// for a given player level using the formula:
// Min = 3L + 0.3L²
// Max = 12L + 3L²
func CalculateBaseEconomicEfficiencyLimits(level uint16) (float64, float64) {
	l := float64(level)
	min := 0.5 * (3*l + 0.3*l*l)
	max := 0.5 * (12*l + 3*l*l)
	return min, max
}

// CalculateRelativeEconomicEfficiencyLimits calculates relative trade efficiency
// based on the average charisma in the GameStats table.
func CalculateRelativeEconomicEfficiencyLimits(db *gorm.DB) (float64, float64, error) {
	var stats models.GameStats
	err := db.First(&stats, 1).Error
	if err != nil {
		return 0, 0, err
	}

	min := float64(stats.AverageCharisma) * 0.5
	max := float64(stats.AverageCharisma) * 3.0

	return min, max, nil
}

func CalculateFinalEconomicEfficiencyForUser(db *gorm.DB, user models.User, calculationType uint8) (float64, error) {
	userCharisma := user.Charisma
	userLevel := user.Level
	classModifier := 1.00

	// Get base limits
	baseMin, baseMax := CalculateBaseEconomicEfficiencyLimits(userLevel)

	// Get relative limits from DB
	relativeMin, relativeMax, err := CalculateRelativeEconomicEfficiencyLimits(db)
	if err != nil {
		return 0, err
	}

	// Clamp helper
	clamp := func(val, min, max float64) float64 {
		if val < min {
			return min
		}
		if val > max {
			return max
		}
		return val
	}

	// Calculate normalized values in range [0, 1]
	baseScore := (clamp(userCharisma, baseMin, baseMax) - baseMin) / (baseMax - baseMin)
	relativeScore := (clamp(userCharisma, relativeMin, relativeMax) - relativeMin) / (relativeMax - relativeMin)

	// Final efficiency weighted: baseScore 50% and relativeScore 50%
	finalEfficiency := (baseScore * 0.5) + (relativeScore * 0.5)

	var maxEfficiency float64
	switch calculationType {
	case constants.ECONOMIC_EFFICIENCY_TRADE:
		maxEfficiency = GetMaxTradeEfficiency(float64(user.Level))
		break
	case constants.ECONOMIC_EFFICIENCY_PRODUCTION:
		maxEfficiency = GetMaxProductionEfficiency(float64(user.Level))
		break
	}

	if user.Class != constants.BUSINESSMAN {
		classModifier = 0.5
	}

	return finalEfficiency * maxEfficiency * classModifier, nil
}

func GetMaxTradeEfficiency(level float64) float64 {
	return level * 0.02 // 60% nerf applied (0.05 * 0.4 = 0.02)
}

func GetMaxProductionEfficiency(level float64) float64 {
	return level * 0.02
}

func GetRandomItemAmountForTrade(level uint16, ecoEfficiency float64) float64 {
	limit := level * 10
	minLimit := float64(limit/3) * ecoEfficiency
	maxLimit := float64(limit) * ecoEfficiency
	amount := GetRandomNumber(int(minLimit), int(maxLimit), false)
	if amount < 1 {
		return 1
	}
	return amount
}

func ModifyItemPrice(price float64) (modifiedPrice float64, priceChangeRatio float64) {
	// Use the same conservative multipliers as GetItemMinAndMaxSalePrice for consistency
	minMultiplier := 0.7 // 35% cheaper (more conservative than 0.7)
	maxMultiplier := 1.5 // 35% more expensive (more conservative than 1.5)

	// Generate a random multiplier within the range
	multiplier := minMultiplier + rand.Float64()*(maxMultiplier-minMultiplier)

	// Apply the multiplier to the price
	modifiedPrice = price * multiplier

	// Calculate the ratio of price change (this is the OLD way, kept for backward compatibility)
	priceChangeRatio = 1 - (modifiedPrice / price) // negative if more expensive, positive if cheaper

	// Round modifiedPrice to two decimal places
	modifiedPrice = math.Round(modifiedPrice*100) / 100

	return modifiedPrice, priceChangeRatio
}

// CalculatePriceModifierForSelling calculates price modifier when shop is SELLING to user
// Positive modifier = good for user (cheaper than base price)
// Negative modifier = bad for user (more expensive than base price)
func CalculatePriceModifierForSelling(basePrice, modifiedPrice float64) float64 {
	if basePrice == 0 {
		return 0
	}
	// For selling: modifier = (base_price - modified_price) / base_price
	// If modified_price > base_price (expensive), modifier will be negative (bad for user)
	// If modified_price < base_price (cheap), modifier will be positive (good for user)
	modifier := (basePrice - modifiedPrice) / basePrice
	return math.Round(modifier*1000) / 1000 // rounded to 3 decimal places
}

// CalculatePriceModifierForBuying calculates price modifier when shop is BUYING from user
// Positive modifier = good for user (shop pays more than base price)
// Negative modifier = bad for user (shop pays less than base price)
func CalculatePriceModifierForBuying(basePrice, modifiedPrice float64) float64 {
	if basePrice == 0 {
		return 0
	}
	// For buying: modifier = (modified_price - base_price) / base_price
	// If modified_price > base_price (shop pays more), modifier will be positive (good for user)
	// If modified_price < base_price (shop pays less), modifier will be negative (bad for user)
	modifier := (modifiedPrice - basePrice) / basePrice
	return math.Round(modifier*1000) / 1000 // rounded to 3 decimal places
}

// GenerateRandomPriceVariation generates a random price variation from base price
func GenerateRandomPriceVariation(basePrice float64) float64 {
	// Use the same conservative multipliers as GetItemMinAndMaxSalePrice
	minMultiplier := 0.7 // 35% cheaper (more conservative than 0.7)
	maxMultiplier := 1.5 // 35% more expensive (more conservative than 1.5)

	// Generate a random multiplier within the range
	multiplier := minMultiplier + rand.Float64()*(maxMultiplier-minMultiplier)

	// Apply the multiplier to the price and round
	modifiedPrice := basePrice * multiplier
	return math.Round(modifiedPrice*100) / 100
}

func GetItemBasePrice(itemType uint8, itemID uint16) float64 {
	var price float64
	var itemName string
	
	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		for _, item := range constants.Consumables {
			if item.ID == (itemID) {
				price = item.Price
				itemName = item.Name
				break
			}
		}
	case constants.ITEM_TYPE_GOODS:
		for _, item := range constants.Goods {
			if item.ID == (itemID) {
				price = item.Price
				itemName = item.Name
				break
			}
		}
	case constants.ITEM_TYPE_WEAPON:
		for _, item := range constants.Weapons {
			if item.ID == (itemID) {
				price = item.Price
				itemName = item.Name
				break
			}
		}
	case constants.ITEM_TYPE_ARMOR:
		for _, item := range constants.Armors {
			if item.ID == (itemID) {
				price = float64(item.Price)
				itemName = item.Name
				break
			}
		}
	case constants.ITEM_TYPE_MATERIAL:
		for _, item := range constants.Materials {
			if item.ID == (itemID) {
				price = float64(item.Price)
				itemName = item.Name
				break
			}
		}
	}
	
	log.Printf("[DEBUG] GetItemBasePrice: %s (Type:%d, ID:%d) = %.2f", itemName, itemType, itemID, price)
	return price
}

func GetItemMinAndMaxSalePrice(itemType uint8, itemId uint16) (float64, float64) {
	var dbPrice float64

	minMultiplier := 0.65
	maxMultiplier := 1.35
	
	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		for _, item := range constants.Consumables {
			if item.ID == (itemId) {
				dbPrice = item.Price
				break
			}
		}
	case constants.ITEM_TYPE_GOODS:
		for _, item := range constants.Goods {
			if item.ID == (itemId) {
				dbPrice = item.Price
				break
			}
		}
	case constants.ITEM_TYPE_WEAPON:
		for _, item := range constants.Weapons {
			if item.ID == (itemId) {
				maxMultiplier = 100
				dbPrice = item.Price
				break
			}
		}
	case constants.ITEM_TYPE_ARMOR:
		for _, item := range constants.Armors {
			if item.ID == (itemId) {
				maxMultiplier = 100
				dbPrice = float64(item.Price)
				break
			}
		}
	case constants.ITEM_TYPE_MATERIAL:
		for _, item := range constants.Materials {
			if item.ID == (itemId) {
				dbPrice = float64(item.Price)
				break
			}
		}
	default:
		return 0, 0
	}

	minPrice := dbPrice * minMultiplier // 30% cheaper
	maxPrice := dbPrice * maxMultiplier // 30% more expensive

	return minPrice, maxPrice
}

func ApplyTradeEfficiencyToPrice(price float64, efficiency float64) float64 {
	return price * (1 + efficiency)
}