package helpers

import (
	"fmt"
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// Define constants for casino money logic
const (
	CASINO_MONEY_CAP_MULTIPLIER     uint32  = 10000 // Max money per active player
	SYSTEM_CASINO_REDUCTION_FACTOR float64 = 0.3   // Reduce money added by 70% if player owns a casino

	// Item Restocking General
	ACTIVE_USER_COUNT_MIN_THRESHOLD = 5
	DEFAULT_AVG_PLAYER_LEVEL_FALLBACK = 1
	USER_SPECIFIC_ITEM_EXPIRY_HOURS = 4
	ITEM_RESTOCK_CHANCE = 0.7 // General chance to stock an item type if it meets level/grade criteria

	// Shop Item Counts
	SHOP_BASE_ITEM_COUNT_MIN         = 5
	SHOP_ITEM_COUNT_USER_DIVISOR   = 10
	SHOP_ITEM_COUNT_MAX_CAP          = 100
	TRADE_DISTRICT_ITEM_COUNT_MULT   = 2.5
	TRADE_DISTRICT_ITEM_COUNT_MAX_CAP = 150
	
	// Material Restocking Specific
	MAX_MATERIAL_GRADE_FOR_SALE = 2

	// Default ShopInventoryConfig values (can be overridden by street type)
	DEFAULT_PRICE_MULTIPLIER       = 1.0
	DEFAULT_BUYBACK_CHANCE         = 0.2
	DEFAULT_BUYBACK_RATE           = 0.5
	DEFAULT_MIN_GRADE_FILTER       = 0
	DEFAULT_MIN_LEVEL_FILTER       = 0
	DEFAULT_ADD_AMOUNT             = 3
	DEFAULT_AMOUNT_DIVISOR         = 1
	DEFAULT_GRADE_PRICE_MULTIPLIER = 0.05 // 5% price increase per grade
	DEFAULT_LEVEL_PRICE_MULTIPLIER = 0.02 // 2% price increase per level
	DEFAULT_GOODS_BUYBACK_CHANCE   = DEFAULT_BUYBACK_CHANCE // fallback to general if not specified

	// Price Bias Scaling
	PRICE_BIAS_LOW_BUYBACK_SCALE_FACTOR = 0.5 // Scales from 0.4x to 1.0x of normal buyback chance when price is low
	PRICE_BIAS_HIGH_BUYBACK_SCALE_FACTOR = 0.1 // Scales from 1.0x to 1.1x of normal buyback chance when price is high
	PRICE_BIAS_HIGH_BUYBACK_RATE_BONUS = 0.1 // Up to 10% better buyback rate in expensive districts
	PRICE_BIAS_BASE_VARIATION_MIN = 0.8
	PRICE_BIAS_BASE_VARIATION_RANGE = 0.4
	VEIL_BAZAAR_GOODS_BIAS_MIN = 0.75
	VEIL_BAZAAR_GOODS_BIAS_RANGE = 0.15
	VEIL_BAZAAR_CONSUMABLES_BIAS_MIN = 1.1
	VEIL_BAZAAR_CONSUMABLES_BIAS_RANGE = 0.15
	SMOKEHAVEN_CONSUMABLES_BIAS_MIN = 0.75
	SMOKEHAVEN_CONSUMABLES_BIAS_RANGE = 0.15
	SMOKEHAVEN_GOODS_BIAS_MIN = 1.1
	SMOKEHAVEN_GOODS_BIAS_RANGE = 0.15
	THE_SHALLOWS_BIAS_MIN = 0.85
	THE_SHALLOWS_BIAS_RANGE = 0.2
	NOIR_PASSAGE_BIAS_MIN = 1.1
	NOIR_PASSAGE_BIAS_RANGE = 0.15
)

// RestockSystemProperties is the main cron job function to restock all system-owned properties
// This should be run at a regular interval (e.g., once every 2 hours)
func RestockSystemProperties(db *gorm.DB) error {
	// Get count of active users (those who logged in within the last 7 days)
	var activeUserCount int64
	oneWeekAgo := time.Now().Add(-7 * 24 * time.Hour)
	if err := db.Model(&models.User{}).Where("last_activity > ?", oneWeekAgo).Count(&activeUserCount).Error; err != nil {
		return fmt.Errorf("failed to count active users: %v", err)
	}

	// Ensure we have at least a minimum count to prevent empty shops or zero caps
	if activeUserCount < ACTIVE_USER_COUNT_MIN_THRESHOLD {
		activeUserCount = ACTIVE_USER_COUNT_MIN_THRESHOLD
	}

	// Get average player level for item grade calculation
	var gameStats models.GameStats
	if err := db.First(&gameStats).Error; err != nil {
		// If no stats exist yet, assume level 1
		gameStats.AverageLevel = DEFAULT_AVG_PLAYER_LEVEL_FALLBACK
		if err != gorm.ErrRecordNotFound {
			fmt.Printf("Warning: Failed to get game stats: %v. Assuming average level 1.\n", err)
		}
	}

	// Check if any player owns a casino
	var playerCasinoCount int64
	err := db.Model(&models.UserProperty{}).
		Where("user_id != ? AND type = ?", constants.SYSTEM_USER_ID, constants.PROPERTY_TYPE_CASINO).
		Count(&playerCasinoCount).Error
	if err != nil {
		return fmt.Errorf("failed to check for player-owned casinos: %v", err)
	}
	playerOwnsCasino := playerCasinoCount > 0

	// Get all system properties
	var systemProperties []models.UserProperty
	if err := db.Where("user_id = ?", constants.SYSTEM_USER_ID).Find(&systemProperties).Error; err != nil {
		return fmt.Errorf("failed to fetch system properties: %v", err)
	}

	// Process each property
	for i := range systemProperties {
		property := &systemProperties[i] // Use pointer to modify the slice element directly

		// Skip non-shop, non-casino properties
		if property.Type != constants.PROPERTY_TYPE_SHOP && property.Type != constants.PROPERTY_TYPE_CASINO {
			continue
		}

		// --- Money Calculation ---
		baseMoneyToAdd := calculateMoneyToAdd(property, int(activeUserCount))
		finalMoneyToAdd := baseMoneyToAdd

		if property.Type == constants.PROPERTY_TYPE_CASINO {
			// Reduce money added if a player owns a casino
			if playerOwnsCasino {
				finalMoneyToAdd = uint32(float64(baseMoneyToAdd) * SYSTEM_CASINO_REDUCTION_FACTOR)
			}

			// Apply maximum money cap
			maxCasinoMoney := uint32(activeUserCount) * CASINO_MONEY_CAP_MULTIPLIER
			potentialTotalMoney := property.Money + finalMoneyToAdd

			if potentialTotalMoney > maxCasinoMoney {
				if property.Money >= maxCasinoMoney {
					finalMoneyToAdd = 0 // Already at or above cap
				} else {
					finalMoneyToAdd = maxCasinoMoney - property.Money // Add just enough to reach cap
				}
			}
		}

		property.Money += finalMoneyToAdd
		if err := db.Save(property).Error; err != nil {
			continue // Skip inventory restock if save failed
		}
		// --- End Money Calculation ---


		// --- Item Management ---
		// Clear existing user-specific items that haven't been bought (older than 4 hours)
		if err := db.Where("property_id = ? AND created_at < ?", property.ID, time.Now().Add(-time.Duration(USER_SPECIFIC_ITEM_EXPIRY_HOURS)*time.Hour)).
			Delete(&models.PropertyUserSpecificItem{}).Error; err != nil {
		}

		// Restock public inventory for shops
		if property.Type == constants.PROPERTY_TYPE_SHOP {
			if err := restockShopInventory(db, property, int(activeUserCount), gameStats.AverageLevel); err != nil {
			}
		}
		// --- End Item Management ---
	}

	return nil
}

// calculateMoneyToAdd determines how much money to add to a property based on type and user count
// Formula: baseMoney + (baseMoney * locationMultiplier * userScaleFactor)
// - baseMoney: 1000 units (base amount for all properties)
// - locationMultiplier: 1.0 + any bonuses from the street (economic or money gain)
// - userScaleFactor: sqrt(activeUserCount) / 2 (diminishing returns with more users)
func calculateMoneyToAdd(property *models.UserProperty, activeUserCount int) uint32 {
	baseMoney := uint32(1000) // Base amount
	var locationMultiplier float64 = 1.0
	
	// Determine base multiplier based on location
	// Money gain district gets more money in casinos
	// Economic districts get more money in shops
	for _, street := range constants.Streets {
		if property.LocationX == street.LocationX && property.LocationY == street.LocationY {
			if street.MoneyGainBonus > 0 && property.Type == constants.PROPERTY_TYPE_CASINO {
				locationMultiplier += float64(street.MoneyGainBonus)
			} else if street.EconomicBonus > 0 && property.Type == constants.PROPERTY_TYPE_SHOP {
				locationMultiplier += float64(street.EconomicBonus)
			}
			break
		}
	}
	
	// Scale with active user count, but with diminishing returns
	// Square root function ensures that doubling players doesn't double money
	userScaleFactor := math.Sqrt(float64(activeUserCount)) / 2
	
	// Apply all multipliers
	return baseMoney + uint32(float64(baseMoney)*locationMultiplier*userScaleFactor)
}

// restockShopInventory adds items to a shop's public inventory based on its location
func restockShopInventory(db *gorm.DB, property *models.UserProperty, activeUserCount int, averageLevel float32) error {
	// Get property location to determine specialization
	var streetType string
	var veilBazaar bool
	var smokehaven bool
	
	for _, street := range constants.Streets {
		if property.LocationX == street.LocationX && property.LocationY == street.LocationY {
			if street.EconomicBonus > 0 {
				// Economic bonus streets - both have goods and consumables but in different ratios
				if street.Name == "Veil Bazaar" {
					veilBazaar = true
					streetType = "trade" // 70% goods, 30% consumables
				} else if street.Name == "Smokehaven" {
					smokehaven = true
					streetType = "trade" // 30% goods, 70% consumables
				}
			} else if street.StatGainBonus > 0 {
				streetType = "stat" // Stat gain street
			} else if street.MoneyGainBonus > 0 {
				streetType = "premium" // Money gain street
			}
			break
		}
	}

	// Calculate base amount of items to stock based on active users
	// Formula: 5 + (activeUserCount / 10), capped at 50
	// This ensures shops have more variety as the player population grows
	baseItemCountLocal := SHOP_BASE_ITEM_COUNT_MIN + (int(activeUserCount) / SHOP_ITEM_COUNT_USER_DIVISOR)
	if baseItemCountLocal > SHOP_ITEM_COUNT_MAX_CAP {
		baseItemCountLocal = SHOP_ITEM_COUNT_MAX_CAP 
	}
	
	// Give trade districts (Smokehaven and Veil Bazaar) more items
	// These are trading hubs and should have more diverse and plentiful inventory
	if veilBazaar || smokehaven {
		// 2.5x more items in trade districts
		baseItemCountLocal = int(float64(baseItemCountLocal) * TRADE_DISTRICT_ITEM_COUNT_MULT)
		
		// Ensure we don't exceed reasonable limits
		if baseItemCountLocal > TRADE_DISTRICT_ITEM_COUNT_MAX_CAP {
			baseItemCountLocal = TRADE_DISTRICT_ITEM_COUNT_MAX_CAP
		}
	}

	// Clear existing public items
	if err := db.Where("property_id = ?", property.ID).Delete(&models.PropertyPublicItem{}).Error; err != nil {
		return fmt.Errorf("failed to clear existing public items: %v", err)
	}

	// Configure shop inventory based on street type
	var config ShopInventoryConfig
	
	switch streetType {
	case "trade":
		if veilBazaar {
			// Veil Bazaar: 70% goods, 20% consumables, 10% materials
			config = ShopInventoryConfig{
				GoodsRatio:            0.6,
				ConsumablesRatio:      0.2,
				MaterialsRatio:        0.2,
				GoodsLevelRange:       5,  
				ConsumablesLevelRange: 5,  
				MaterialsLevelRange:   3, // Lower level range for materials here
				PriceMultiplier:       DEFAULT_PRICE_MULTIPLIER, 
				BuybackChance:         DEFAULT_BUYBACK_CHANCE + 0.2, // Higher buyback for trade hub
				BuybackRate:           DEFAULT_BUYBACK_RATE + 0.1,   // Better rate
				MinGradeFilter:        DEFAULT_MIN_GRADE_FILTER,   
				MinMaterialGradeFilter: 0,
				MaxMaterialGradeFilter: MAX_MATERIAL_GRADE_FOR_SALE,
				MinLevelFilter:        DEFAULT_MIN_LEVEL_FILTER,   
				AddAmount:             DEFAULT_ADD_AMOUNT + 2,   
				AmountDivisor:         DEFAULT_AMOUNT_DIVISOR,         
				GoodsBuybackChance:    DEFAULT_GOODS_BUYBACK_CHANCE + 0.2,
				MaterialBuybackChance: DEFAULT_BUYBACK_CHANCE, // Standard for materials
			}
		} else if smokehaven {
			// Smokehaven: 30% goods, 50% consumables, 20% materials
			config = ShopInventoryConfig{
				GoodsRatio:            0.1,
				ConsumablesRatio:      0.2,
				MaterialsRatio:        0.7, 
				GoodsLevelRange:       5,
				ConsumablesLevelRange: 5,
				MaterialsLevelRange:   5, // Broader range here
				PriceMultiplier:       DEFAULT_PRICE_MULTIPLIER,
				BuybackChance:         DEFAULT_BUYBACK_CHANCE + 0.2, 
				BuybackRate:           DEFAULT_BUYBACK_RATE + 0.1,
				MinGradeFilter:        DEFAULT_MIN_GRADE_FILTER,
				MinMaterialGradeFilter: 0,
				MaxMaterialGradeFilter: MAX_MATERIAL_GRADE_FOR_SALE,
				MinLevelFilter:        DEFAULT_MIN_LEVEL_FILTER,
				AddAmount:             DEFAULT_ADD_AMOUNT + 2,
				AmountDivisor:         DEFAULT_AMOUNT_DIVISOR,
				GoodsBuybackChance:    DEFAULT_GOODS_BUYBACK_CHANCE + 0.2,
				MaterialBuybackChance: DEFAULT_BUYBACK_CHANCE + 0.1, // Slightly better for materials
			}
		}
	case "stat":
		// Stat gain street - focuses on higher-tier consumables, few basic materials
		config = ShopInventoryConfig{
			GoodsRatio:            0.2, 
			ConsumablesRatio:      0.7, 
			MaterialsRatio:        0.1, // Small amount of basic materials
			GoodsLevelRange:       5,
			ConsumablesLevelRange: 7,   
			MaterialsLevelRange:   2,   // Only very low-level materials
			PriceMultiplier:       DEFAULT_PRICE_MULTIPLIER * 0.9, 
			BuybackChance:         DEFAULT_BUYBACK_CHANCE + 0.2, 
			BuybackRate:           DEFAULT_BUYBACK_RATE + 0.15, 
			MinGradeFilter:        DEFAULT_MIN_GRADE_FILTER + 2,   
			MinMaterialGradeFilter: 0,
			MaxMaterialGradeFilter: 1, // Only grade 1 materials
			MinLevelFilter:        DEFAULT_MIN_LEVEL_FILTER,
			AddAmount:             DEFAULT_ADD_AMOUNT,   
			AmountDivisor:         DEFAULT_AMOUNT_DIVISOR,   
			GradeMultiplier:       DEFAULT_GRADE_PRICE_MULTIPLIER, 
			GoodsBuybackChance:    DEFAULT_GOODS_BUYBACK_CHANCE + 0.1,
			MaterialBuybackChance: DEFAULT_BUYBACK_CHANCE - 0.1, // Less likely to buy materials
		}
	case "premium":
		// Money gain street - focuses on high-tier, expensive items, some rarer materials
		config = ShopInventoryConfig{
			GoodsRatio:            0.4, 
			ConsumablesRatio:      0.4,
			MaterialsRatio:        0.2, // Decent chance for materials
			GoodsLevelRange:       10,  
			ConsumablesLevelRange: 10,
			MaterialsLevelRange:   7,   // Can stock higher level (but still grade capped) materials
			PriceMultiplier:       DEFAULT_PRICE_MULTIPLIER * 1.3, 
			BuybackChance:         DEFAULT_BUYBACK_CHANCE - 0.1, // Less general buyback
			BuybackRate:           DEFAULT_BUYBACK_RATE + 0.2, 
			MinGradeFilter:        DEFAULT_MIN_GRADE_FILTER + 3,   
			MinMaterialGradeFilter: 1, // At least grade 1 materials
			MaxMaterialGradeFilter: MAX_MATERIAL_GRADE_FOR_SALE,
			MinLevelFilter:        DEFAULT_MIN_LEVEL_FILTER + 10,  
			AddAmount:             DEFAULT_ADD_AMOUNT -1,   
			AmountDivisor:         DEFAULT_AMOUNT_DIVISOR + 1,   
			GradeMultiplier:       DEFAULT_GRADE_PRICE_MULTIPLIER + 0.03, 
			GoodsBuybackChance:    DEFAULT_GOODS_BUYBACK_CHANCE + 0.3,  
			MaterialBuybackChance: DEFAULT_BUYBACK_CHANCE + 0.2, // Good chance to buy materials
		}
	default:
		// Mixed inventory for other streets
		config = ShopInventoryConfig{
			GoodsRatio:            0.4,
			ConsumablesRatio:      0.4,
			MaterialsRatio:        0.2,
			GoodsLevelRange:       5,
			ConsumablesLevelRange: 5,
			MaterialsLevelRange:   3,
			PriceMultiplier:       DEFAULT_PRICE_MULTIPLIER,
			BuybackChance:         DEFAULT_BUYBACK_CHANCE, 
			BuybackRate:           DEFAULT_BUYBACK_RATE, 
			MinGradeFilter:        DEFAULT_MIN_GRADE_FILTER,
			MinMaterialGradeFilter: 0,
			MaxMaterialGradeFilter: MAX_MATERIAL_GRADE_FOR_SALE,
			MinLevelFilter:        DEFAULT_MIN_LEVEL_FILTER,
			AddAmount:             DEFAULT_ADD_AMOUNT,
			AmountDivisor:         DEFAULT_AMOUNT_DIVISOR,
			GoodsBuybackChance:    DEFAULT_GOODS_BUYBACK_CHANCE,
			MaterialBuybackChance: DEFAULT_BUYBACK_CHANCE,
		}
	}
	
	return addItemsToShop(db, property, baseItemCountLocal, averageLevel, config)
}

// ShopInventoryConfig holds configuration for shop inventory generation
type ShopInventoryConfig struct {
	GoodsRatio            float64 // Ratio of goods to stock (0.0-1.0)
	ConsumablesRatio      float64 // Ratio of consumables to stock (0.0-1.0)
	MaterialsRatio        float64 // Ratio of materials to stock (0.0-1.0)
	GoodsLevelRange       int     // Max level range above average player level for goods
	ConsumablesLevelRange int     // Max level range above average player level for consumables
	MaterialsLevelRange   int     // Max level range above average player level for materials
	PriceMultiplier       float64 // Base price multiplier (1.0 = normal, <1.0 = discount, >1.0 = premium)
	BuybackChance         float64 // Chance shop buys items (0.0-1.0)
	BuybackRate           float64 // Percentage of sell price for buyback (0.0-1.0)
	MinGradeFilter        int     // Minimum grade for consumables (0-5)
	MinMaterialGradeFilter int    // Minimum grade for materials
	MaxMaterialGradeFilter int    // Maximum grade for materials (e.g. 2 for shops)
	MinLevelFilter        int     // Minimum required level for goods
	AddAmount             int     // Base amount to add to random roll
	AmountDivisor         int     // Divisor for random amount calculation
	GradeMultiplier       float64 // Price multiplier per grade level (default 0.05)
	GoodsBuybackChance    float64 // Separate buyback chance for goods (if needed)
	MaterialBuybackChance float64 // Separate buyback chance for materials
}

// addItemsToShop adds items to a shop based on the provided configuration
func addItemsToShop(db *gorm.DB, property *models.UserProperty, baseItemCount int, averageLevel float32, config ShopInventoryConfig) error {
	// Set defaults for optional config values
	if config.GradeMultiplier == 0 {
		config.GradeMultiplier = DEFAULT_GRADE_PRICE_MULTIPLIER 
	}
	
	if config.GoodsBuybackChance == 0 {
		config.GoodsBuybackChance = config.BuybackChance 
	}

	if config.MaterialBuybackChance == 0 {
		config.MaterialBuybackChance = config.BuybackChance // Default to general buyback if not specified
	}
	
	// Ensure we don't have a division by zero
	if config.AmountDivisor == 0 {
		config.AmountDivisor = DEFAULT_AMOUNT_DIVISOR
	}
	
	// Get a deterministic price bias for this street (distinct for each item type)
	var streetID uint = 0
	// Find the street this property is located on
	for _, street := range constants.Streets {
		if property.LocationX == street.LocationX && property.LocationY == street.LocationY {
			streetID = street.ID
			break
		}
	}
	
	// If no street found, use a fallback ID
	if streetID == 0 {
		streetID = uint(property.LocationX) + uint(property.LocationY) + 5
	}
	
	goodsBias := GetStreetPriceBias(streetID, constants.ITEM_TYPE_GOODS)
	consumablesBias := GetStreetPriceBias(streetID, constants.ITEM_TYPE_CONSUMABLE)
	materialsBias := GetStreetPriceBias(streetID, constants.ITEM_TYPE_MATERIAL)

	// Add goods items
	var goodsItemsAdded int
	goodsToStock := int(float64(baseItemCount) * config.GoodsRatio)
	for _, goodsItem := range constants.Goods {
		// Stop once we've added enough items of this type
		if goodsItemsAdded >= goodsToStock {
			break
		}
		
		// Apply filters
		if int(goodsItem.RequiredLevel) < config.MinLevelFilter {
			continue
		}
		
		// Filter by required level - only add items that match the average player level (with some tolerance)
		if float32(goodsItem.RequiredLevel) <= averageLevel+float32(config.GoodsLevelRange) {
			if rand.Float64() < 0.7 {
				// Calculate amount with randomization based on config
				amount := rand.Intn(baseItemCount/config.AmountDivisor) + config.AddAmount
				
				// Calculate base price with level factor for system property generation
				levelFactor := 1.0 + (float64(goodsItem.RequiredLevel) * DEFAULT_LEVEL_PRICE_MULTIPLIER) // 2% increase per level
				adjustedBasePrice := goodsItem.Price * config.PriceMultiplier * levelFactor * goodsBias
				
				// Generate random price variation
				modifiedPrice := GenerateRandomPriceVariation(adjustedBasePrice)
				
				// Calculate price modifier against ORIGINAL base price (what users expect to see)
				originalBasePrice := goodsItem.Price
				
				// Adjust buyback chance based on price bias - higher prices = higher buyback chance
				// Lower prices = lower buyback chance
				// This creates a natural trade flow between streets
				adjustedBuybackChance := config.GoodsBuybackChance
				if goodsBias < 1.0 {
					// If goods are cheap here, reduce chance to buy them back
					adjustedBuybackChance *= (PRICE_BIAS_LOW_BUYBACK_SCALE_FACTOR + goodsBias/2)
				} else if goodsBias > 1.0 {
					// If goods are expensive here, increase chance to buy them back
					adjustedBuybackChance *= ( (1.0 - PRICE_BIAS_HIGH_BUYBACK_SCALE_FACTOR) + goodsBias/10)
				}
				
				// Determine if shop buys this item and calculate appropriate price modifier
				var buyPrice float64 = 0
				var priceModifier float64
				
				if rand.Float64() < adjustedBuybackChance {
					// Streets with higher price bias also offer better buyback rates
					adjustedBuybackRate := config.BuybackRate
					if goodsBias > 1.0 {
						adjustedBuybackRate += PRICE_BIAS_HIGH_BUYBACK_RATE_BONUS
					}
					buyPrice = modifiedPrice * adjustedBuybackRate
					// Shop is buying - calculate modifier based on how much shop pays vs ORIGINAL base price
					priceModifier = CalculatePriceModifierForBuying(originalBasePrice, buyPrice)
				} else {
					// Shop is selling - calculate modifier based on selling price vs ORIGINAL base price
					priceModifier = CalculatePriceModifierForSelling(originalBasePrice, modifiedPrice)
				}
				
				publicItem := models.PropertyPublicItem{
					PropertyID:    property.ID,
					ItemID:        goodsItem.ID,
					Type:          constants.ITEM_TYPE_GOODS,
					Amount:        amount,
					Name:          goodsItem.Name,
					Price:         modifiedPrice,
					BuyPrice:      buyPrice,
					PriceModifier: priceModifier,
				}
				
				if err := db.Create(&publicItem).Error; err != nil {
					continue
				}
			
				goodsItemsAdded++
			}
		}
	}
	
	// Add consumable items
	var consumablesAdded int
	consumablesToStock := int(float64(baseItemCount) * config.ConsumablesRatio)
	for _, consumableItem := range constants.Consumables {
		// Stop once we've added enough items of this type
		if consumablesAdded >= consumablesToStock {
			break
		}
		
		// Apply filters
		if int(consumableItem.Grade) < config.MinGradeFilter {
			continue
		}
		
		// Filter by required level
		if float32(consumableItem.RequiredLevel) <= averageLevel+float32(config.ConsumablesLevelRange) {
			if rand.Float64() < 0.7 {
				// Calculate amount with randomization based on config
				amount := rand.Intn(baseItemCount/config.AmountDivisor) + config.AddAmount
				
				// Calculate base price with grade multiplier
				gradeMultiplier := 1.0 + (float64(consumableItem.Grade) * config.GradeMultiplier)
				adjustedBasePrice := consumableItem.Price * config.PriceMultiplier * gradeMultiplier * consumablesBias
				
				// Generate random price variation
				modifiedPrice := GenerateRandomPriceVariation(adjustedBasePrice)
				
				// Calculate price modifier against ORIGINAL base price (what users expect to see)
				originalBasePrice := consumableItem.Price
				
				// Adjust buyback chance based on price bias - higher prices = higher buyback chance
				// Lower prices = lower buyback chance
				// This creates a natural trade flow between streets
				adjustedBuybackChance := config.BuybackChance
				if consumablesBias < 1.0 {
					// If consumables are cheap here, reduce chance to buy them back
					adjustedBuybackChance *= (PRICE_BIAS_LOW_BUYBACK_SCALE_FACTOR + consumablesBias/2)
				} else if consumablesBias > 1.0 {
					// If consumables are expensive here, increase chance to buy them back
					adjustedBuybackChance *= ( (1.0 - PRICE_BIAS_HIGH_BUYBACK_SCALE_FACTOR) + consumablesBias/10)
				}
				
				// Determine if shop buys this item and calculate appropriate price modifier
				var buyPrice float64 = 0
				var priceModifier float64
				
				if rand.Float64() < adjustedBuybackChance {
					// Streets with higher price bias also offer better buyback rates
					adjustedBuybackRate := config.BuybackRate
					if consumablesBias > 1.0 {
						adjustedBuybackRate += PRICE_BIAS_HIGH_BUYBACK_RATE_BONUS
					}
					buyPrice = modifiedPrice * adjustedBuybackRate
					// Shop is buying - calculate modifier based on how much shop pays vs ORIGINAL base price
					priceModifier = CalculatePriceModifierForBuying(originalBasePrice, buyPrice)
				} else {
					// Shop is selling - calculate modifier based on selling price vs ORIGINAL base price
					priceModifier = CalculatePriceModifierForSelling(originalBasePrice, modifiedPrice)
				}
				
				publicItem := models.PropertyPublicItem{
					PropertyID:    property.ID,
					ItemID:        consumableItem.ID,
					Type:          constants.ITEM_TYPE_CONSUMABLE,
					Amount:        amount,
					Name:          consumableItem.Name,
					Price:         modifiedPrice,
					BuyPrice:      buyPrice,
					PriceModifier: priceModifier,
					Energy:        uint8(consumableItem.Energy),
					Health:        consumableItem.Health,
				}
				
				if err := db.Create(&publicItem).Error; err != nil {
					continue
				}
				
				consumablesAdded++
			}
		}
	}
	
	// Add material items
	var materialsAdded int
	materialsToStock := int(float64(baseItemCount) * config.MaterialsRatio)
	for _, materialItem := range constants.Materials {
		// Stop once we've added enough items of this type
		if materialsAdded >= materialsToStock {
			break
		}

		// Apply filters
		if int(materialItem.Grade) < config.MinMaterialGradeFilter || int(materialItem.Grade) > config.MaxMaterialGradeFilter {
			continue
		}

		// Filter by required level - only add items that match the average player level (with some tolerance)
		if float32(materialItem.RequiredLevel) <= averageLevel+float32(config.MaterialsLevelRange) {
			if rand.Float64() < ITEM_RESTOCK_CHANCE { // General chance to stock any item meeting criteria
				// Calculate amount with randomization based on config
				amount := rand.Intn(baseItemCount/config.AmountDivisor) + config.AddAmount
				
				// Calculate base price with grade and level factor
				gradeFactor := 1.0 + (float64(materialItem.Grade) * config.GradeMultiplier) 
				levelFactor := 1.0 + (float64(materialItem.RequiredLevel) * DEFAULT_LEVEL_PRICE_MULTIPLIER) 
				adjustedBasePrice := materialItem.Price * config.PriceMultiplier * gradeFactor * levelFactor * materialsBias
				
				// Generate random price variation
				modifiedPrice := GenerateRandomPriceVariation(adjustedBasePrice)
				
				// Calculate price modifier against ORIGINAL base price (what users expect to see)
				originalBasePrice := materialItem.Price
				
				// Adjust buyback chance based on price bias
				adjustedBuybackChance := config.MaterialBuybackChance
				if materialsBias < 1.0 {
					adjustedBuybackChance *= (PRICE_BIAS_LOW_BUYBACK_SCALE_FACTOR + materialsBias/2) 
				} else if materialsBias > 1.0 {
					adjustedBuybackChance *= ( (1.0 - PRICE_BIAS_HIGH_BUYBACK_SCALE_FACTOR) + materialsBias/10) 
				}

				// Determine if shop buys this item and calculate appropriate price modifier
				var buyPrice float64 = 0
				var priceModifier float64
				
				if rand.Float64() < adjustedBuybackChance {
					adjustedBuybackRate := config.BuybackRate
					if materialsBias > 1.0 {
						adjustedBuybackRate += PRICE_BIAS_HIGH_BUYBACK_RATE_BONUS
					}
					buyPrice = modifiedPrice * adjustedBuybackRate
					// Shop is buying - calculate modifier based on how much shop pays vs ORIGINAL base price
					priceModifier = CalculatePriceModifierForBuying(originalBasePrice, buyPrice)
				} else {
					// Shop is selling - calculate modifier based on selling price vs ORIGINAL base price
					priceModifier = CalculatePriceModifierForSelling(originalBasePrice, modifiedPrice)
				}
				
				publicItem := models.PropertyPublicItem{
					PropertyID:    property.ID,
					ItemID:        materialItem.ID,
					Type:          constants.ITEM_TYPE_MATERIAL,
					Amount:        amount,
					Name:          materialItem.Name,
					Price:         modifiedPrice,
					BuyPrice:      buyPrice,
					PriceModifier: priceModifier,
				}
				
				if err := db.Create(&publicItem).Error; err != nil {
					fmt.Printf("Warning: Failed to add material item %s: %v\n", materialItem.Name, err)
					continue
				}
				
				materialsAdded++
			}
		}
	}
	
	return nil
}

// GetStreetIDFromCoordinates maps location coordinates to street ID
func GetStreetIDFromCoordinates(locationX, locationY int8) uint {
	switch {
	case locationX == -1 && locationY == 1:
		return constants.STREET_ID_SMOKEHAVEN
	case locationX == 1 && locationY == 1:
		return constants.STREET_ID_VEIL_BAZAAR
	case locationX == -1 && locationY == -1:
		return constants.STREET_ID_THE_SHALLOWS
	case locationX == 1 && locationY == -1:
		return constants.STREET_ID_NOIR_PASSAGE
	default:
		// Default to Smokehaven if coordinates don't match
		return constants.STREET_ID_SMOKEHAVEN
	}
}

// GetStreetPriceBias creates a deterministic price bias per street and item type
// This ensures each street has a consistent economic profile that encourages trade between streets
func GetStreetPriceBias(streetID uint, itemType uint8) float64 {
	// Use hash-based approach instead of outdated rand.New with seed
	// Create a simple hash from streetID and itemType for deterministic bias
	hash := (streetID*100 + uint(itemType)*10) % 1000
	
	// Convert hash to a float between 0 and 1
	hashFloat := float64(hash) / 1000.0
	
	// Base variation is between 0.8 and 1.2 (±20% from normal price)
	bias := PRICE_BIAS_BASE_VARIATION_MIN + (hashFloat * PRICE_BIAS_BASE_VARIATION_RANGE)
	
	// For certain streets, make consumables cheaper but goods more expensive (or vice versa)
	// Streets 1-2 are economic districts (Smokehaven and Veil Bazaar)
	if streetID <= 2 { // Assuming Smokehaven is 1, Veil Bazaar is 2
		if streetID == constants.STREET_ID_VEIL_BAZAAR && itemType == constants.ITEM_TYPE_GOODS {
			// Reduce price for goods 
			bias = VEIL_BAZAAR_GOODS_BIAS_MIN + (hashFloat * VEIL_BAZAAR_GOODS_BIAS_RANGE)
		} else if streetID == constants.STREET_ID_VEIL_BAZAAR && itemType == constants.ITEM_TYPE_CONSUMABLE {
			// Increase price for consumables
			bias = VEIL_BAZAAR_CONSUMABLES_BIAS_MIN + (hashFloat * VEIL_BAZAAR_CONSUMABLES_BIAS_RANGE)
		} else if streetID == constants.STREET_ID_VEIL_BAZAAR && itemType == constants.ITEM_TYPE_MATERIAL {
			// Veil Bazaar: Materials slightly more expensive to encourage crafting or finding elsewhere
			bias = 1.05 + (hashFloat * 0.1) // 1.05 to 1.15
		}
		
		// Smokehaven (ID 1) - makes consumables cheaper, goods expensive
		if streetID == constants.STREET_ID_SMOKEHAVEN && itemType == constants.ITEM_TYPE_CONSUMABLE {
			// Reduce price for consumables
			bias = SMOKEHAVEN_CONSUMABLES_BIAS_MIN + (hashFloat * SMOKEHAVEN_CONSUMABLES_BIAS_RANGE)
		} else if streetID == constants.STREET_ID_SMOKEHAVEN && itemType == constants.ITEM_TYPE_GOODS {
			// Increase price for goods 
			bias = SMOKEHAVEN_GOODS_BIAS_MIN + (hashFloat * SMOKEHAVEN_GOODS_BIAS_RANGE)
		} else if streetID == constants.STREET_ID_SMOKEHAVEN && itemType == constants.ITEM_TYPE_MATERIAL {
			// Smokehaven: Materials slightly cheaper to support local crafting
			bias = 0.9 + (hashFloat * 0.1) // 0.9 to 1.0
		}
	}
	
	// The Shallows (ID 3) and Noir Passage (ID 4) have their own economic profiles
	if streetID == constants.STREET_ID_THE_SHALLOWS { // The Shallows
		bias = THE_SHALLOWS_BIAS_MIN + (hashFloat * THE_SHALLOWS_BIAS_RANGE)
		if itemType == constants.ITEM_TYPE_MATERIAL {
			// Shallows: Materials are very cheap, but low grade
			bias *= 0.8 // further reduce by 20%
		}
	}
	
	if streetID == constants.STREET_ID_NOIR_PASSAGE { // Noir Passage
		bias = NOIR_PASSAGE_BIAS_MIN + (hashFloat * NOIR_PASSAGE_BIAS_RANGE)
		if itemType == constants.ITEM_TYPE_MATERIAL {
			// Noir Passage: Higher grade materials might appear, but at a premium
			bias *= 1.15 // further increase by 15%
		}
	}
	
	return bias
} 