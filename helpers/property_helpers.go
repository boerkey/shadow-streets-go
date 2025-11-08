package helpers

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"log"

	"gorm.io/gorm"
)

func AddUserToPropertyVisitors(dbOrTx *gorm.DB, userID uint, propertyID uint) error {
	var visitor models.PropertyVisitor
	err := dbOrTx.Where("property_id = ? AND user_id = ?", propertyID, userID).First(&visitor).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Fetch user details
			user, err2 := GetUserByID(userID, dbOrTx)
			if err2 != nil {
				return err2
			}

			// Create new visitor record if not found
			visitor = models.PropertyVisitor{
				PropertyID:     propertyID,
				UserID:         userID,
				Message:        "",
				Name:           user.Name,
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
				NumberOfVisits: 1,
			}
			if err := dbOrTx.Create(&visitor).Error; err != nil {
				return err
			}
		} else {
			return err
		}
	} else {
		// Update existing visitor record
		visitor.UpdatedAt = time.Now()
		visitor.NumberOfVisits++
		if err := dbOrTx.Save(&visitor).Error; err != nil {
			return err
		}
	}
	return nil
}

func GenerateUserSpecificItemsForVisitor(db *gorm.DB, user *models.User, propertyID uint) {
	// Check if items were already generated for this user at this property within the last 2 hours
	var lastGeneration models.PropertyUserSpecificItemGeneration
	err := db.Where("property_id = ? AND user_id = ?", propertyID, user.ID).
		Order("generated_at DESC").
		First(&lastGeneration).Error
	
	if err == nil {
		// Check if last generation was within 2 hours
		twoHoursAgo := time.Now().Add(-2 * time.Hour)
		if lastGeneration.GeneratedAt.After(twoHoursAgo) {
			// Items were generated within the last 2 hours, skip generation
			LogDebug(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Skipping item generation - recently generated", map[string]interface{}{
				"action": "GenerateUserSpecificItemsForVisitor",
				"user_id": user.ID,
				"property_id": propertyID,
				"last_generated": lastGeneration.GeneratedAt.Format("2006-01-02 15:04:05"),
			})
			return
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// If there was a database error (not just "not found"), log it and skip generation
		LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Failed to check last generation for user", map[string]interface{}{
			"action": "GenerateUserSpecificItemsForVisitor",
			"user_id": user.ID,
			"property_id": propertyID,
			"error": err.Error(),
		})
		return
	}

	// Get property to determine location for bias calculations
	var property models.UserProperty
	if err := db.First(&property, propertyID).Error; err != nil {
		return
	}

	efficiency, err := CalculateFinalEconomicEfficiencyForUser(db, *user, constants.ECONOMIC_EFFICIENCY_TRADE)
	if err != nil {
		return
	}

	// Get street biases based on property location
	streetID := GetStreetIDFromCoordinates(property.LocationX, property.LocationY)
	goodsBias := GetStreetPriceBias(streetID, constants.ITEM_TYPE_GOODS)
	consumablesBias := GetStreetPriceBias(streetID, constants.ITEM_TYPE_CONSUMABLE)
	materialsBias := GetStreetPriceBias(streetID, constants.ITEM_TYPE_MATERIAL)

	err = db.Transaction(func(tx *gorm.DB) error {
		// Clear any existing user-specific items for this user at this property
		if err := tx.Where("property_id = ? AND user_id = ?", propertyID, user.ID).
			Delete(&models.PropertyUserSpecificItem{}).Error; err != nil {
			return fmt.Errorf("failed to clear existing user-specific items: %w", err)
		}

		// Generate goods item
		randomGoodsItem, err := GetRandomItemByType(user.Level, constants.ITEM_TYPE_GOODS)
		if err != nil {
			return err
		}

		goodItem, ok := randomGoodsItem.(models.DbGoodsItem)
		if !ok {
			return errors.New("failed to assert goods item")
		}

		amount := GetRandomItemAmountForTrade(user.Level, efficiency)
		
		// Calculate adjusted base price with level factor and street bias
		levelFactor := 1.0 + (float64(goodItem.RequiredLevel) * 0.02) // 2% increase per level
		adjustedBasePrice := goodItem.Price * levelFactor * goodsBias
		modifiedPrice := GenerateRandomPriceVariation(adjustedBasePrice)
		isBuyItem := rand.Float64() < 0.5 // 50% chance for shop to buy vs. shop to sell
		
		log.Printf("[DEBUG] GenerateUserSpecificItemsForVisitor: %s (Goods ItemID %d) - User %d, Property %d", goodItem.Name, goodItem.ID, user.ID, propertyID)
		log.Printf("[DEBUG] OriginalPrice %.2f, AdjustedBasePrice %.2f, ModifiedPrice %.2f, IsBuyItem %t", goodItem.Price, adjustedBasePrice, modifiedPrice, isBuyItem)
		
		// Calculate price modifier against ORIGINAL base price (what users expect to see)
		originalBasePrice := goodItem.Price
		
		var priceModifier float64
		newItem := models.PropertyUserSpecificItem{
			PropertyID: propertyID,
			UserID:     user.ID,
			Name:       goodItem.Name,
			Amount:     int(amount),
			Type:       constants.ITEM_TYPE_GOODS,
			ItemID:     uint16(goodItem.ID),
		}
		
		if isBuyItem {
			// Shop buys this item from player
			log.Printf("[DEBUG] Shop BUYING from user - using CalculatePriceModifierForBuying")
			priceModifier = CalculatePriceModifierForBuying(originalBasePrice, modifiedPrice)
			newItem.BuyPrice = modifiedPrice
			newItem.Price = 0
		} else {
			// Shop sells this item to player
			log.Printf("[DEBUG] Shop SELLING to user - using CalculatePriceModifierForSelling")
			priceModifier = CalculatePriceModifierForSelling(originalBasePrice, modifiedPrice)
			newItem.Price = modifiedPrice
			newItem.BuyPrice = 0
		}
		
		log.Printf("[DEBUG] Goods final price modifier: %.3f", priceModifier)
		newItem.PriceModifier = priceModifier
		
		if err := tx.Create(&newItem).Error; err != nil {
			return err
		}

		// Generate consumable item
		randomConsumableItem, err := GetRandomItemByType(user.Level, constants.ITEM_TYPE_CONSUMABLE)
		if err != nil {
			return err
		}

		consumableItem, ok := randomConsumableItem.(models.DbConsumableItem)
		if !ok {
			return errors.New("failed to assert consumable item")
		}

		consumableAmount := GetRandomItemAmountForTrade(user.Level, efficiency)
		
		// Calculate adjusted base price with grade multiplier and street bias
		gradeMultiplier := 1.0 + (float64(consumableItem.Grade) * 0.05) // 5% increase per grade
		adjustedBasePrice2 := consumableItem.Price * gradeMultiplier * consumablesBias
		modifiedPrice2 := GenerateRandomPriceVariation(adjustedBasePrice2)
		isBuyItem2 := rand.Float64() < 0.5 // 50% chance for shop to buy vs. shop to sell
		
		log.Printf("[DEBUG] GenerateUserSpecificItemsForVisitor: %s (Consumable ItemID %d) - User %d, Property %d", consumableItem.Name, consumableItem.ID, user.ID, propertyID)
		log.Printf("[DEBUG] OriginalPrice %.2f, AdjustedBasePrice %.2f, ModifiedPrice %.2f, IsBuyItem %t", consumableItem.Price, adjustedBasePrice2, modifiedPrice2, isBuyItem2)
		
		// Calculate price modifier against ORIGINAL base price (what users expect to see)
		originalBasePrice2 := consumableItem.Price
		
		var priceModifier2 float64
		newConsumable := models.PropertyUserSpecificItem{
			PropertyID: propertyID,
			UserID:     user.ID,
			Name:       consumableItem.Name,
			Amount:     int(consumableAmount),
			Type:       constants.ITEM_TYPE_CONSUMABLE,
			ItemID:     uint16(consumableItem.ID),
		}
		
		if isBuyItem2 {
			// Shop buys this item from player
			log.Printf("[DEBUG] Shop BUYING from user - using CalculatePriceModifierForBuying")
			priceModifier2 = CalculatePriceModifierForBuying(originalBasePrice2, modifiedPrice2)
			newConsumable.BuyPrice = modifiedPrice2
			newConsumable.Price = 0
		} else {
			// Shop sells this item to player
			log.Printf("[DEBUG] Shop SELLING to user - using CalculatePriceModifierForSelling")
			priceModifier2 = CalculatePriceModifierForSelling(originalBasePrice2, modifiedPrice2)
			newConsumable.Price = modifiedPrice2 
			newConsumable.BuyPrice = 0
		}
		
		log.Printf("[DEBUG] Consumable final price modifier: %.3f", priceModifier2)
		newConsumable.PriceModifier = priceModifier2
		
		if err := tx.Create(&newConsumable).Error; err != nil {
			return err
		}

		// Generate material item
		randomMaterialItem, err := GetRandomItemByType(user.Level, constants.ITEM_TYPE_MATERIAL)
		if err != nil {
			return err
		}

		materialItem, ok := randomMaterialItem.(models.DbMaterialItem)
		if !ok {
			return errors.New("failed to assert material item")
		}

		amount3 := GetRandomItemAmountForTrade(user.Level, efficiency)
		
		// Calculate adjusted base price with grade and level factors and street bias
		gradeFactor := 1.0 + (float64(materialItem.Grade) * 0.05) // 5% increase per grade  
		levelFactor3 := 1.0 + (float64(materialItem.RequiredLevel) * 0.01) // 1% increase per level for materials
		adjustedBasePrice3 := materialItem.Price * gradeFactor * levelFactor3 * materialsBias
		modifiedPrice3 := GenerateRandomPriceVariation(adjustedBasePrice3)
		isBuyItem3 := rand.Float64() < 0.5 // 50% chance for shop to buy vs. shop to sell
		
		log.Printf("[DEBUG] GenerateUserSpecificItemsForVisitor: %s (Material ItemID %d) - User %d, Property %d", materialItem.Name, materialItem.ID, user.ID, propertyID)
		log.Printf("[DEBUG] OriginalPrice %.2f, AdjustedBasePrice %.2f, ModifiedPrice %.2f, IsBuyItem %t", materialItem.Price, adjustedBasePrice3, modifiedPrice3, isBuyItem3)
		
		// Calculate price modifier against ORIGINAL base price (what users expect to see)
		originalBasePrice3 := materialItem.Price
		
		var priceModifier3 float64
		newMaterial := models.PropertyUserSpecificItem{
			PropertyID: propertyID,
			UserID:     user.ID,
			Name:       materialItem.Name,
			Amount:     int(amount3),
			Type:       constants.ITEM_TYPE_MATERIAL,
			ItemID:     uint16(materialItem.ID),
		}
		
		if isBuyItem3 {
			// Shop buys this item from player
			log.Printf("[DEBUG] Shop BUYING from user - using CalculatePriceModifierForBuying")
			priceModifier3 = CalculatePriceModifierForBuying(originalBasePrice3, modifiedPrice3)
			newMaterial.BuyPrice = modifiedPrice3
			newMaterial.Price = 0
		} else {
			// Shop sells this item to player
			log.Printf("[DEBUG] Shop SELLING to user - using CalculatePriceModifierForSelling")
			priceModifier3 = CalculatePriceModifierForSelling(originalBasePrice3, modifiedPrice3)
			newMaterial.Price = modifiedPrice3
			newMaterial.BuyPrice = 0
		}
		
		log.Printf("[DEBUG] Material final price modifier: %.3f", priceModifier3)
		newMaterial.PriceModifier = priceModifier3
		
		if err := tx.Create(&newMaterial).Error; err != nil {
			return err
		}

		// Create or update the generation tracking record
		now := time.Now()
		var generation models.PropertyUserSpecificItemGeneration
		err = tx.Where("property_id = ? AND user_id = ?", propertyID, user.ID).First(&generation).Error
		
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new generation record
			generation = models.PropertyUserSpecificItemGeneration{
				PropertyID:  propertyID,
				UserID:      user.ID,
				GeneratedAt: now,
			}
			if err := tx.Create(&generation).Error; err != nil {
				return fmt.Errorf("failed to create generation tracking record: %w", err)
			}
		} else if err == nil {
			// Update existing generation record
			generation.GeneratedAt = now
			generation.UpdatedAt = now
			if err := tx.Save(&generation).Error; err != nil {
				return fmt.Errorf("failed to update generation tracking record: %w", err)
			}
		} else {
			// Database error
			return fmt.Errorf("failed to check existing generation record: %w", err)
		}

		LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Generated new user-specific items", map[string]interface{}{
			"action": "GenerateUserSpecificItemsForVisitor",
			"user_id": user.ID,
			"property_id": propertyID,
		})
		return nil
	})
}

func GetShopCurrentStockAmount(db *gorm.DB, propertyID uint) uint8 {
	var count int64
	err := db.Model(&models.PropertyPublicItem{}).Where("property_id = ?", propertyID).Count(&count).Error
	if err != nil {
		// If not found or error, return 0
		return 0
	}
	return uint8(count)
}

func GetShopMaxStockAmount(db *gorm.DB, propertyID uint) uint8 {
	const MaxSaleUpgradeID = 6
	baseStock := constants.PROPERTY_SHOP_DEFAULT_ITEM_STOCK_AMOUNT

	var upgrade models.PropertyUpgrade
	err := db.Where("property_id = ? AND upgrade_id = ?", propertyID, MaxSaleUpgradeID).First(&upgrade).Error
	if err != nil {
		// If not found or error, return base stock
		return uint8(baseStock)
	}

	// Fetch master upgrade definition
	for _, u := range constants.PropertyUpgrades {
		if u.ID == MaxSaleUpgradeID {
			fmt.Println(uint8(u.Bonus[upgrade.Level-1]))
			return uint8(baseStock) + uint8(u.Bonus[upgrade.Level-1])
		}
	}

	return uint8(baseStock)
}

func GetMaxMoneyDepositAmountForProperty(db *gorm.DB, propertyID uint) uint32 {
	var property models.UserProperty
	if err := db.Where("id = ?", propertyID).First(&property).Error; err != nil {
		fmt.Println(err)
		return 0
	}

	switch property.Type {
	case constants.PROPERTY_TYPE_FLAT:
		var upgrade models.PropertyUpgrade
		err := db.Where("property_id = ? AND upgrade_id = ?", propertyID, constants.FlatUpgrade3.ID).First(&upgrade).Error
		if err == nil {
			return uint32(constants.DEFAULT_MAX_DEPOSIT_AMOUNT_FOR_FLAT + int(constants.FlatUpgrade3.Bonus[upgrade.Level-1]))
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Println(err)
		}
		return uint32(constants.DEFAULT_MAX_DEPOSIT_AMOUNT_FOR_FLAT)

	case constants.PROPERTY_TYPE_SHOP:
		return uint32(constants.MAX_DEPOSIT_AMOUNT_FOR_SHOP)

	case constants.PROPERTY_TYPE_CASINO:
		return uint32(constants.MAX_DEPOSIT_AMOUNT_FOR_CASINO)

	case constants.PROPERTY_TYPE_PRODUCTION:
		return uint32(constants.MAX_DEPOSIT_AMOUNT_FOR_PRODUCTION_SITE)

	case constants.PROPERTY_TYPE_GARAGE:
		return uint32(constants.MAX_DEPOSIT_AMOUNT_FOR_GARAGE)

	default:
		return 0
	}
}

func GetProductionSiteMaxProductionLimitPerItem(db *gorm.DB, propertyID uint) uint16 {
	var baseAmount uint16 = constants.PRODUCTION_SITE_DEFAULT_STOCK_AMOUNT

	var upgrade models.PropertyUpgrade
	err := db.Where("property_id = ? AND upgrade_id = ?", propertyID, constants.ProductionUpgrade3.ID).First(&upgrade).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Println(err)
		}
	} else {
		baseAmount += uint16(constants.ProductionUpgrade3.Bonus[upgrade.Level-1])
	}

	return baseAmount
}

func GetProductionSiteMaxAllowedItemAmount(db *gorm.DB, propertyID uint) uint16 {
	var maxAllowedItem uint16 = constants.PRODUCTION_SITE_DEFAULT_MAX_ALLOWED_ITEM

	var upgrade models.PropertyUpgrade
	err := db.Where("property_id = ? AND upgrade_id = ?", propertyID, constants.ProductionUpgrade4.ID).First(&upgrade).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Println(err)
		}
	} else {
		maxAllowedItem += uint16(constants.ProductionUpgrade4.Bonus[upgrade.Level-1])
	}

	return maxAllowedItem
}

// Renamed back from GetPropertyUpgradeCostReductionBonus
// Calculates TOTAL reduction multiplier including base eff, gang, boost (from UserBonuses) + property upgrade
func GetFinalProductionCostReductionMultiplier(db *gorm.DB, propertyID uint, userID uint) float64 {
	// Fetch the pre-calculated efficiency (Base + Gang + Boost)
	userBonuses := GetUserBonuses(db, userID)
	totalProductionEfficiency := userBonuses.ProductionEfficiency

	// Fetch and add the specific property upgrade bonus (ProductionUpgrade2)
	var upgrade models.PropertyUpgrade
	// Add the JOIN back for safety, ensuring the upgrade is for the correct user's property
	err := db.Where("property_id = ? AND upgrade_id = ?", propertyID, constants.ProductionUpgrade2.ID).
		Joins("JOIN user_properties ON user_properties.id = property_upgrades.property_id AND user_properties.user_id = ?", userID).
		First(&upgrade).Error
	if err == nil {
		if upgrade.Level > 0 && int(upgrade.Level) <= len(constants.ProductionUpgrade2.Bonus) {
			totalProductionEfficiency += constants.ProductionUpgrade2.Bonus[upgrade.Level-1]
		} else {
			fmt.Printf("[WARN] Invalid upgrade level %d found for ProductionUpgrade2 on property %d\n", upgrade.Level, propertyID)
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
        fmt.Printf("[ERROR] Error fetching property upgrade for cost reduction: %v\n", err)
    }

	// Cap the total multiplier at 80%
	return math.Min(totalProductionEfficiency, 0.80)
}

func GetFinalProductionCost(db *gorm.DB, propertyID uint, userID uint, productionCost float64) float64 {
	// Fetch the total combined production efficiency (base + gang + boost + upgrade bonus)
	totalProductionEfficiency := GetFinalProductionCostReductionMultiplier(db, propertyID, userID)

	// Apply the total reduction: cost * (1 - total_eff)
	// Ensure total efficiency is capped at 0.80 (80%) to prevent >80% reduction
	finalCost := productionCost * (1 - math.Min(totalProductionEfficiency, 0.80))

	// Ensure final cost is not negative
	if finalCost < 0 {
		finalCost = 0
	}

	return finalCost
}

func CheckAndUpdateProductionItemTimer(db *gorm.DB, production *models.PropertyItemProduction) (bool, error) {
	if production.Status != constants.PRODUCTION_STATUS_ACTIVE {
		return false, nil
	}

	now := time.Now()
	// Check if production end time has been reached (accounting for 5-second buffer)
	if !now.After(production.ProductionEndAt.Add(-time.Second * 5)) {
		return false, nil
	}

	// Get property money balance
	var property models.UserProperty
	if err := db.Where("id = ?", production.PropertyID).First(&property).Error; err != nil {
		return false, fmt.Errorf("error fetching property %d: %v", production.PropertyID, err)
	}

	// Get item production cost
	var productionCost float64
	itemData, err := GetItemByTypeAndID(production.ItemType, production.ItemID)
	if err != nil {
		return false, fmt.Errorf("error finding item data for ID %d, Type %d: %v", production.ItemID, production.ItemType, err)
	}

	switch item := itemData.(type) {
	case *models.DbConsumableItem:
		productionCost = item.ProductionCost
	default:
		return false, fmt.Errorf("unsupported item type: %T", item)
	}

	// Calculate final production cost with efficiency
	finalProductionCost := GetFinalProductionCost(db, production.PropertyID, property.UserID, productionCost)

	// Check if property has enough money
	if float64(property.Money) < finalProductionCost {
		// Not enough money, stop production
		production.Status = constants.PRODUCTION_STATUS_PASSIVE
		if err := db.Save(production).Error; err != nil {
			return false, fmt.Errorf("error stopping production %d: %v", production.ID, err)
		}

		// Indicate that a notification should be sent by the caller
		return true, nil
	}

	// Check if max production limit is reached
	maxProductionLimit := GetProductionSiteMaxProductionLimitPerItem(db, production.PropertyID)
	if production.ProducedAmount >= maxProductionLimit {
		// Max limit reached, stop production
		production.Status = constants.PRODUCTION_STATUS_PASSIVE
		if err := db.Save(production).Error; err != nil {
			return false, fmt.Errorf("error stopping production %d: %v", production.ID, err)
		}
		return false, nil
	}

	// Deduct money from property
	property.Money -= uint32(finalProductionCost)
	if err := db.Save(&property).Error; err != nil {
		return false, fmt.Errorf("error deducting money from property %d: %v", property.ID, err)
	}

	// Increment produced amount
	production.ProducedAmount++

	// Calculate the duration for the next production cycle, applying speed boosts
	effectiveProductionCycleDuration := constants.PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER

	var productionSpeedBonus float64 // Declare here to ensure correct scope

	// Fetch the owner of the property to get their bonuses
	var propertyOwner models.User
	if err := db.First(&propertyOwner, property.UserID).Error; err != nil {
		// If owner can't be fetched, log an error and proceed without speed bonus
		fmt.Printf("[Warning] CheckAndUpdateProductionItemTimer: Could not fetch property owner (ID: %d) for speed bonus: %v. Proceeding without bonus.\n", property.UserID, err)
		productionSpeedBonus = 0.0 // Ensure it defaults to no bonus
	} else {
		productionSpeedBonus = GetEffectiveProductionSpeed(db, &propertyOwner)
	}

	effectiveProductionCycleDuration, productionSpeedBonus = CalculateEffectiveProductionCycleDuration(constants.PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER, productionSpeedBonus)

	// Calculate next production time based on the current production end time
	// This ensures each production maintains its own independent cycle.
	// The 5-second buffer is a fixed addition after the (potentially shortened) cycle.
	nextProductionTime := production.ProductionEndAt.Add(effectiveProductionCycleDuration).Add(time.Second * 5)

	// Safety check: if next production time is not in the future, use current time as base
	// This also uses the adjusted duration if recalculating from 'now'.
	if !nextProductionTime.After(now) {
		nextProductionTime = now.Add(effectiveProductionCycleDuration).Add(time.Second * 5)
	}

	fmt.Printf("[DEBUG] UserID: %d, PropertyID: %d, ProductionItemID: %d, Fetched productionSpeedBonus: %f\n", property.UserID, production.PropertyID, production.ID, productionSpeedBonus)
	fmt.Printf("[DEBUG] UserID: %d, PropertyID: %d, ProductionItemID: %d, Base PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER: %s\n", property.UserID, production.PropertyID, production.ID, constants.PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER.String())
	fmt.Printf("[DEBUG] UserID: %d, PropertyID: %d, ProductionItemID: %d, Calculated effectiveProductionCycleDuration: %s\n", property.UserID, production.PropertyID, production.ID, effectiveProductionCycleDuration.String())
	fmt.Printf("[DEBUG] UserID: %d, PropertyID: %d, ProductionItemID: %d, Old ProductionEndAt: %s, New nextProductionTime: %s\n", property.UserID, production.PropertyID, production.ID, production.ProductionEndAt.String(), nextProductionTime.String())

	production.ProductionEndAt = nextProductionTime

	if err := db.Save(production).Error; err != nil {
		return false, fmt.Errorf("error saving production %d: %v", production.ID, err)
	}

	return false, nil
}

func CheckAndUpdateAllProductionItemTimers(db *gorm.DB, propertyID uint, showNotification bool) error {
	var productions []models.PropertyItemProduction
	if err := db.Where("property_id = ?", propertyID).Find(&productions).Error; err != nil {
		return fmt.Errorf("error fetching productions for property %d: %w", propertyID, err)
	}

	if len(productions) == 0 {
		return nil // No productions to check
	}

	needsStopNotification := false
	var lastErr error // Keep track of the last error encountered

	// Fetch property details once before the loop for notification purposes
	var property models.UserProperty
	if err := db.Select("user_id", "type").Where("id = ?", propertyID).First(&property).Error; err != nil {
		// If we can't get property details, we can't send a notification, but we should still try to update timers
		fmt.Printf("[ERROR] Failed to fetch property %d details for notification: %v\n", propertyID, err)
		// Continue processing timers even if property fetch fails
	}

	for i := range productions {
		stoppedDueToFunds, err := CheckAndUpdateProductionItemTimer(db, &productions[i])
		if err != nil {
			// Log the error but continue with other productions
			fmt.Printf("Error updating production timer for item %d: %v\n", productions[i].ID, err)
			lastErr = err // Store the last error
		}
		if stoppedDueToFunds {
			needsStopNotification = true
		}
	}

	// Send a single notification if any production stopped due to lack of funds
	if needsStopNotification && property.UserID != 0 && showNotification { // Check if property details were fetched successfully
		go func(db *gorm.DB, propertyUserID uint, propertyType uint8) {
			// Fetch user to get their language preference
			var user models.User
			if err := db.Select("lang").First(&user, propertyUserID).Error; err != nil {
				fmt.Printf("[ERROR] Failed to fetch user %d for production notification: %v\n", propertyUserID, err)
				return
			}

			// Get localized property type name and notification text
			propertyTypeKey := fmt.Sprintf("property.%d.name", propertyType)
			localizedPropertyName := GetLocalizedMessageFromUser(user.Lang, propertyTypeKey)
			title := GetLocalizedMessageFromUser(user.Lang, "production.stoppedTitle")
			messageFormat := GetLocalizedMessageFromUser(user.Lang, "production.stoppedMessage")
			message := fmt.Sprintf(messageFormat, localizedPropertyName)

			// Send the message
			if err := SendMessageToUser(db, propertyUserID, title, message); err != nil {
				fmt.Printf("[ERROR] Failed to send production stopped message to user %d: %v\n", propertyUserID, err)
			}
		}(db, property.UserID, property.Type) // Pass necessary variables to goroutine
	}

	return lastErr // Return the last error encountered, if any
}

// CalculateEffectiveProductionCycleDuration applies a bonus to a base duration,
// ensuring the bonus is capped between 0% and 90%.
// It returns the effective duration and the capped bonus percentage.
func CalculateEffectiveProductionCycleDuration(baseDuration time.Duration, productionSpeedBonus float64) (time.Duration, float64) {
	cappedBonus := productionSpeedBonus
	if cappedBonus > 0.9 {
		cappedBonus = 0.9
	}
	if cappedBonus < 0 {
		cappedBonus = 0
	}

	// If original bonus was <=0, cappedBonus becomes 0, resulting in (1.0 - 0) = 1.0, so effectiveDuration = baseDuration.
	effectiveDuration := time.Duration(float64(baseDuration) * (1.0 - cappedBonus))
	return effectiveDuration, cappedBonus
}

// AddPropertyItemAmount adds or updates the amount of an item in a property's public inventory
func AddPropertyItemAmount(tx *gorm.DB, propertyID uint, itemID uint16, itemType uint8, amount uint32) error {
	// First check if the item already exists in the property's public inventory
	var existingItem models.PropertyPublicItem
	err := tx.Where("property_id = ? AND item_id = ? AND type = ?", propertyID, itemID, itemType).First(&existingItem).Error
	if err == nil {
		// If exists, increase amount
		existingItem.Amount += int(amount)
		return tx.Save(&existingItem).Error
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// If not exists, get item details and create new entry
	dbItem, err := GetItemByTypeAndID(itemType, itemID)
	if err != nil {
		return err
	}

	var name string
	switch v := dbItem.(type) {
	case *models.DbConsumableItem:
		name = v.Name
	case *models.DbGoodsItem:
		name = v.Name
	case *models.DbWeaponItem:
		name = v.Name
	case *models.DbArmorItem:
		name = v.Name
	default:
		return fmt.Errorf("unsupported item type: %T", v)
	}

	// Create new public item entry
	publicItem := models.PropertyPublicItem{
		PropertyID: propertyID,
		ItemID:     itemID,
		Type:       itemType,
		Amount:     int(amount),
		Name:       name,
	}

	return tx.Create(&publicItem).Error
}

// CheckPropertyAcceptsItem checks if a property accepts an item for purchase and returns price data
func CheckPropertyAcceptsItem(db *gorm.DB, propertyID uint, itemID uint16, itemType uint8, userID uint, itemTarget uint8) (bool, float64, int, error) {
	var buyPrice float64
	var itemInProperty bool
	var propertyItemAmount int

	if itemTarget == 0 {
		// Check public inventory
		var publicItem models.PropertyPublicItem
		if err := db.Where("property_id = ? AND item_id = ? AND type = ?", 
						 propertyID, itemID, itemType).First(&publicItem).Error; err != nil {
			itemInProperty = false
		} else {
			itemInProperty = true
			propertyItemAmount = publicItem.Amount
			if publicItem.BuyPrice == 0 {
				return false, 0, 0, errors.New("property not buying this item")
			}
			buyPrice = publicItem.BuyPrice
		}
	} else {
		// Check user-specific inventory
		var userSpecificItem models.PropertyUserSpecificItem
		if err := db.Where("property_id = ? AND item_id = ? AND type = ? AND user_id = ?", 
						 propertyID, itemID, itemType, userID).First(&userSpecificItem).Error; err != nil {
			itemInProperty = false
		} else {
			itemInProperty = true
			propertyItemAmount = userSpecificItem.Amount
			if userSpecificItem.BuyPrice == 0 {
				return false, 0, 0, errors.New("property not buying this item")
			}
			buyPrice = userSpecificItem.BuyPrice
		}
	}

	if !itemInProperty {
		return false, 0, 0, errors.New("item not available for selling to this property")
	}

	return true, buyPrice, propertyItemAmount, nil
}

// SubtractItemFromPropertyInventory subtracts an item amount from a property's inventory
func SubtractItemFromPropertyInventory(tx *gorm.DB, propertyID uint, itemID uint16, itemType uint8, amount uint32, userID uint, inventoryTarget uint8) error {
	if inventoryTarget == 0 {
		// Update public inventory
		var publicItem models.PropertyPublicItem
		if err := tx.Where("property_id = ? AND item_id = ? AND type = ?", 
						propertyID, itemID, itemType).First(&publicItem).Error; err != nil {
			return errors.New("failed to find item in public inventory")
		}

		publicItem.Amount -= int(amount)
		if publicItem.Amount > 0 {
			if err := tx.Save(&publicItem).Error; err != nil {
				return errors.New("failed to update public inventory")
			}
		} else {
			// Delete the item from public inventory if amount reaches 0
			if err := tx.Delete(&publicItem).Error; err != nil {
				return errors.New("failed to delete item from public inventory")
			}
		}
	} else {
		// Update user-specific inventory
		var userSpecificItem models.PropertyUserSpecificItem
		if err := tx.Where("property_id = ? AND item_id = ? AND type = ? AND user_id = ?", 
						propertyID, itemID, itemType, userID).First(&userSpecificItem).Error; err != nil {
			return errors.New("failed to find item in user-specific inventory")
		}

		userSpecificItem.Amount -= int(amount)
		if userSpecificItem.Amount > 0 {
			if err := tx.Save(&userSpecificItem).Error; err != nil {
				return errors.New("failed to update user-specific inventory")
			}
		} else {
			// Delete the item from user-specific inventory if amount reaches 0
			if err := tx.Delete(&userSpecificItem).Error; err != nil {
				return errors.New("failed to delete item from user-specific inventory")
			}
		}
	}

	return nil
}

// AddItemToPropertyPrivateInventory adds an item to a property's private inventory
func AddItemToPropertyPrivateInventory(tx *gorm.DB, propertyID uint, itemID uint16, itemType uint8, amount int) error {
	var existingPrivateItem models.PropertyPrivateItem
	if err := tx.Where("property_id = ? AND item_id = ? AND type = ?", 
					propertyID, itemID, itemType).First(&existingPrivateItem).Error; err == nil {
		// If exists, increase amount
		existingPrivateItem.Amount += amount
		if err := tx.Save(&existingPrivateItem).Error; err != nil {
			return errors.New("failed to update private inventory")
		}
	} else {
		// If not exists, create new private item
		dbItem, err := GetItemByTypeAndID(itemType, itemID)
		if err != nil {
			return errors.New("failed to find database item")
		}

		var name string
		switch v := dbItem.(type) {
		case *models.DbConsumableItem:
			name = v.Name
		case *models.DbGoodsItem:
			name = v.Name
		case *models.DbWeaponItem:
			name = v.Name
		case *models.DbArmorItem:
			name = v.Name
		default:
			return fmt.Errorf("invalid item type: %T", v)
		}

		privateItem := models.PropertyPrivateItem{
			PropertyID: propertyID,
			ItemID:     itemID,
			Type:       itemType,
			Amount:     amount,
			Name:       name,
		}
		if err := tx.Create(&privateItem).Error; err != nil {
			return errors.New("failed to add item to private inventory")
		}
	}

	return nil
}

func AddMoneyToProperty(tx *gorm.DB, property *models.UserProperty, amount float64) error {
	property.Money += uint32(amount)
	return tx.Save(&property).Error
}

func SubtractMoneyFromProperty(tx *gorm.DB, property *models.UserProperty, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid subtraction amount: must be positive")
	}
	if property.Money < uint32(amount) {
		return fmt.Errorf("property has insufficient funds: has %.2f, needs %.2f", property.Money, amount)
	}

	property.Money -= uint32(amount)
	return tx.Save(&property).Error
}