package helpers

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GeneratedItemInfo holds structured details about a randomly generated item
type GeneratedItemInfo struct {
	ItemID   uint16
	ItemType uint8
	Item     interface{} // The actual item object (e.g., models.DbConsumableItem)
}

// AddDefaultItemToUser adds an item to the user's inventory, adds default items in case of weapon and armor.
func AddDefaultItemToUser(tx *gorm.DB, userID uint, userLang string, itemType uint8, itemID uint16, amount uint16) error {
	// Construct the key used in the language files, e.g., "items.0.1"
	langKey := fmt.Sprintf("items.%d.%d", itemType, itemID)

	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		var item models.UserConsumableItem
		err := tx.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error

		if err == nil {
			// Increase amount if item exists
			item.Amount += uint32(amount)
			return tx.Save(&item).Error
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new entry with the localized name
			item = models.UserConsumableItem{
				UserID: userID,
				ItemID: itemID,
				Type:   uint8(itemType),
				Name:   GetLocalizedMessageFromUser(userLang, langKey),
				Energy: float64(constants.Consumables[itemID-1].Energy),
				Health: constants.Consumables[itemID-1].Health,
				Amount: uint32(amount),
			}
			return tx.Create(&item).Error
		}
		return err

	case constants.ITEM_TYPE_GOODS:
		var item models.UserGoodsItem
		err := tx.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error

		if err == nil {
			// Increase amount if item exists
			item.Amount += uint32(amount)
			return tx.Save(&item).Error
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new entry with the localized name
			item = models.UserGoodsItem{
				UserID: userID,
				ItemID: itemID,
				Type:   uint8(itemType),
				Name:   GetLocalizedMessageFromUser(userLang, langKey),
				Amount: uint32(amount),
			}
			return tx.Create(&item).Error
		}
		return err
	
	case constants.ITEM_TYPE_MATERIAL:
		var item models.UserMaterialItem
		err := tx.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error
		if err == nil {
			item.Amount += uint32(amount)
			return tx.Save(&item).Error
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			item = models.UserMaterialItem{
				UserID: userID,
				ItemID: itemID,
				Type:   uint8(itemType),
				Name:   GetLocalizedMessageFromUser(userLang, langKey),
				Amount: uint32(amount),
			}
			return tx.Create(&item).Error
		}
		return err

	case constants.ITEM_TYPE_WEAPON:
		// Initialize BaseMainStats and BaseSubStats for default weapon
		initialDamage := float64(constants.Weapons[itemID-1].Damage)
		props := datatypes.JSONMap{} // Default items have no random props
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_DAMAGE: initialDamage,
		}
		baseSubStats := map[string]interface{}{} // Empty map for sub-properties
		fmt.Printf("[DEBUG] AddDefaultItemToUser (Weapon): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		item := models.UserWeaponItem{
			UserID:        userID,
			ItemID:        itemID,
			Type:          uint8(itemType),
			Name:          GetLocalizedMessageFromUser(userLang, langKey),
			Damage:        initialDamage,
			Properties:    props,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
			Grade:         0,
			Quality:       constants.ITEM_QUALITY_COMMON,
		}
		return tx.Create(&item).Error

	case constants.ITEM_TYPE_ARMOR:
		// Initialize BaseMainStats and BaseSubStats for default armor
		initialDefence := float64(constants.Armors[itemID-1].Defence)
		props := datatypes.JSONMap{} // Default items have no random props
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_DEFENCE: initialDefence,
		}
		baseSubStats := map[string]interface{}{} // Empty map for sub-properties
		fmt.Printf("[DEBUG] AddDefaultItemToUser (Armor): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		item := models.UserArmorItem{
			UserID:        userID,
			ItemID:        itemID,
			Type:          uint8(itemType),
			Name:          GetLocalizedMessageFromUser(userLang, langKey),
			Defence:       initialDefence,
			Properties:    props,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
			Grade:         0,
			Quality:       constants.ITEM_QUALITY_COMMON,
		}
		return tx.Create(&item).Error

	case constants.ITEM_TYPE_HELMET:
		// Initialize BaseMainStats and BaseSubStats for default helmet
		initialHealth := float64(constants.Helmets[itemID-1].Health)
		props := datatypes.JSONMap{} // Default items have no random props
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_MAX_HEALTH: initialHealth,
		}
		baseSubStats := map[string]interface{}{} // Empty map for sub-properties
		fmt.Printf("[DEBUG] AddDefaultItemToUser (Helmet): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		item := models.UserHelmetItem{
			UserID:        userID,
			ItemID:        itemID,
			Type:          uint8(itemType),
			Name:          GetLocalizedMessageFromUser(userLang, langKey),
			Health:        initialHealth,
			Properties:    props,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
			Grade:         0,
			Quality:       constants.ITEM_QUALITY_COMMON,
		}
		return tx.Create(&item).Error

	default:
		return nil
	}
}

func DecideAndAddItemToUser(tx *gorm.DB, user *models.User, activityLevel uint16, item interface{}) error {
	switch i := item.(type) {
	case models.DbConsumableItem:
		amount := GetItemYieldDropAmount(activityLevel)
		return AddDefaultItemToUser(tx, user.ID, user.Lang, constants.ITEM_TYPE_CONSUMABLE, i.ID, amount)
	case models.DbGoodsItem:
		amount := GetItemYieldDropAmount(activityLevel)
		return AddDefaultItemToUser(tx, user.ID, user.Lang, constants.ITEM_TYPE_GOODS, i.ID, amount)
	case models.DbMaterialItem:
		amount := GetItemYieldDropAmount(activityLevel)
		return AddDefaultItemToUser(tx, user.ID, user.Lang, constants.ITEM_TYPE_MATERIAL, i.ID, amount)
	case *models.DbWeaponItem, models.DbWeaponItem, *models.DbArmorItem, models.DbArmorItem, *models.DbHelmetItem, models.DbHelmetItem:
		// Handle all weapon/armor/helmet cases with a common approach
		uniqueGeneratedItem, err := GenerateUserItemFromDb(item, user.ID)
		if err != nil {
			return err
		}
		// Insert the new item into the database
		if err := tx.Create(uniqueGeneratedItem).Error; err != nil {
			return err
		}
		return nil
	default:
		return errors.New("unsupported item type")
	}
}

func UseItem(c *gin.Context, tx *gorm.DB, userItemID uint, itemType uint, amount ...uint) (string, string, error) {
	// Set default amount to 1 if not provided
	var actualAmount uint = 1
	if len(amount) > 0 && amount[0] > 0 {
		actualAmount = amount[0]
	}

	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		var consumable models.UserConsumableItem
		if err := tx.First(&consumable, userItemID).Error; err != nil {
			return "", "", err
		}

		// Check if user has enough items
		if consumable.Amount < uint32(actualAmount) {
			return "", GetLocalizedMessage(c, "item.insufficientAmount"), nil
		}

		// Retrieve the user with pessimistic locking to prevent race conditions during group fights
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, consumable.UserID).Error; err != nil {
			return "", "", err
		}

		// Calculate total effects by multiplying single item effects by amount
		totalHealthIncrease := consumable.Health * float64(actualAmount)
		totalEnergyIncrease := consumable.Energy * float64(actualAmount)

		// Apply effects to the user
		user.Health += totalHealthIncrease
		user.Energy += totalEnergyIncrease

		// Ensure values don't exceed maximum limits
		maxHealth := float64(GetMaxHealth(tx, &user))
		maxEnergy := float64(GetMaxEnergy(tx, &user))
		if user.Health > maxHealth {
			user.Health = maxHealth
		}
		if user.Energy > maxEnergy {
			user.Energy = maxEnergy
		}

		// Save the updated user
		if err := tx.Save(&user).Error; err != nil {
			return "", "", err
		}

		// Decrease the consumable amount
		consumable.Amount -= uint32(actualAmount)

		// If the amount reaches 0, delete the record
		if consumable.Amount == 0 {
			if err := tx.Delete(&consumable).Error; err != nil {
				return "", "", err
			}
		} else {
			// Otherwise, update the record
			if err := tx.Save(&consumable).Error; err != nil {
				return "", "", err
			}
		}

		// Update quests
		UpdateStoryQuest(tx, constants.Story_Quest4_EatSomeFood, user.ID)
		UpdateDailyQuest(tx, constants.DAILY_QUEST_TYPE_USE_ENERGY_ITEM, user.ID)

		// Return success message with amount used
		if actualAmount == 1 {
			return GetLocalizedMessage(c, "item.consumable.used"), "", nil
		} else {
			return fmt.Sprintf(GetLocalizedMessage(c, "item.consumable.usedMultiple"), actualAmount), "", nil
		}

	case constants.ITEM_TYPE_WEAPON:
		var weapon models.UserWeaponItem
		// Retrieve the user weapon item.
		if err := tx.First(&weapon, userItemID).Error; err != nil {
			return "", "", err
		}

		// Retrieve the user.
		var user models.User
		if err := tx.First(&user, weapon.UserID).Error; err != nil {
			return "", "", err
		}

		// Retrieve the corresponding weapon from the constants.
		var foundWeapon *models.DbWeaponItem
		for i := range constants.Weapons {
			if constants.Weapons[i].ID == weapon.ItemID {
				foundWeapon = &constants.Weapons[i]
				break
			}
		}
		if foundWeapon == nil {
			return "", "", errors.New("weapon not found in item list")
		}

		// Check if the user's level is sufficient.
		if uint(user.Level) < uint(foundWeapon.RequiredLevel) {
			return "", GetLocalizedMessage(c, "item.levelIsTooLowToUse"), nil
		}

		// Toggle the equipped state.
		if weapon.IsEquipped {
			// It is currently equipped, so unequip it.
			if err := tx.Model(&models.UserWeaponItem{}).
				Where("id = ?", userItemID).
				Update("is_equipped", false).Error; err != nil {
				return "", "", err
			}
			CalculateUserBonuses(tx, &user)
			return GetLocalizedMessage(c, "item.weaponUnequipped"), "", nil
		} else {
			if weapon.Durability < constants.MIN_DURABILITY_FOR_EQUIPMENT {
				return "", GetLocalizedMessage(c, "item.durabilityTooLowToUse"), nil
			}
			// Equip the selected weapon.
			if err := tx.Model(&models.UserWeaponItem{}).
				Where("id = ?", userItemID).
				Update("is_equipped", true).Error; err != nil {
				fmt.Printf("[ERROR] Failed to equip weapon: %s\n", err.Error())
				return "", "", err
			}
			// Unequip all other weapons for the user.
			result := tx.Model(&models.UserWeaponItem{}).
				Where("user_id = ? AND id != ?", user.ID, userItemID). // Use user.ID
				Update("is_equipped", false)
			if result.Error != nil {
				fmt.Printf("[ERROR] Failed to unequip other weapons: %s\n", result.Error.Error())
				return "", "", result.Error
			}
			fmt.Printf("[DEBUG] Unequipped %d other weapons for user ID=%d\n", result.RowsAffected, user.ID)

			// Update Quest 8: Gear Up
			if err := UpdateStoryQuest(tx, constants.Story_Quest9_GearUp, user.ID); err != nil {
				// Log error but don't block equipping if quest update fails
				fmt.Printf("[WARN] Failed to update Story_Quest9_GearUp for user %d: %v\n", user.ID, err)
			}

			CalculateUserBonuses(tx, &user)
			return GetLocalizedMessage(c, "item.weaponEquipped"), "", nil
		}

	case constants.ITEM_TYPE_ARMOR:
		var armor models.UserArmorItem
		// Retrieve the user armor item.
		if err := tx.First(&armor, userItemID).Error; err != nil {
			return "", "", err
		}

		// Retrieve the user.
		var user models.User
		if err := tx.First(&user, armor.UserID).Error; err != nil {
			return "", "", err
		}

		// Retrieve the corresponding armor from the constants.
		var foundArmor *models.DbArmorItem
		for i := range constants.Armors {
			if constants.Armors[i].ID == armor.ItemID {
				foundArmor = &constants.Armors[i]
				break
			}
		}
		if foundArmor == nil {
			return "", "", errors.New("armor not found in item list")
		}

		// Check if the user's level is sufficient.
		if uint(user.Level) < uint(foundArmor.RequiredLevel) {
			return "", GetLocalizedMessage(c, "item.levelIsTooLowToUse"), nil
		}

		// Toggle the equipped state.
		if armor.IsEquipped {
			if err := tx.Model(&models.UserArmorItem{}).
				Where("id = ?", userItemID).
				Update("is_equipped", false).Error; err != nil {
				return "", "", err
			}
			CalculateUserBonuses(tx, &user)
			return GetLocalizedMessage(c, "item.armorUnequipped"), "", nil
		} else {
			if armor.Durability < constants.MIN_DURABILITY_FOR_EQUIPMENT {
				return "", GetLocalizedMessage(c, "item.durabilityTooLowToUse"), nil
			}
			if err := tx.Model(&models.UserArmorItem{}).
				Where("id = ?", userItemID).
				Update("is_equipped", true).Error; err != nil {
				fmt.Printf("[ERROR] Failed to equip armor: %s\n", err.Error())
				return "", "", err
			}
			// Unequip all other armors for the user.
			result := tx.Model(&models.UserArmorItem{}).
				Where("user_id = ? AND id != ?", user.ID, userItemID). // Use user.ID
				Update("is_equipped", false)
			if result.Error != nil {
				fmt.Printf("[ERROR] Failed to unequip other armors: %s\n", result.Error.Error())
				return "", "", result.Error
			}
			fmt.Printf("[DEBUG] Unequipped %d other armors for user ID=%d\n", result.RowsAffected, user.ID)

			// Update Quest 8: Gear Up
			if err := UpdateStoryQuest(tx, constants.Story_Quest9_GearUp, user.ID); err != nil {
				// Log error but don't block equipping if quest update fails
				fmt.Printf("[WARN] Failed to update Story_Quest9_GearUp for user %d: %v\n", user.ID, err)
			}

			CalculateUserBonuses(tx, &user)
			return GetLocalizedMessage(c, "item.armorEquipped"), "", nil
		}

	case constants.ITEM_TYPE_HELMET:
		var helmet models.UserHelmetItem
		// Retrieve the user helmet item.
		if err := tx.First(&helmet, userItemID).Error; err != nil {
			return "", "", err
		}

		// Retrieve the user.
		var user models.User
		if err := tx.First(&user, helmet.UserID).Error; err != nil {
			return "", "", err
		}

		// Retrieve the corresponding helmet from the constants.
		var foundHelmet *models.DbHelmetItem
		for i := range constants.Helmets {
			if constants.Helmets[i].ID == helmet.ItemID {
				foundHelmet = &constants.Helmets[i]
				break
			}
		}
		if foundHelmet == nil {
			return "", "", errors.New("helmet not found in item list")
		}

		// Check if the user's level is sufficient.
		if uint(user.Level) < uint(foundHelmet.RequiredLevel) {
			return "", GetLocalizedMessage(c, "item.levelIsTooLowToUse"), nil
		}

		// Toggle the equipped state.
		if helmet.IsEquipped {
			if err := tx.Model(&models.UserHelmetItem{}).
				Where("id = ?", userItemID).
				Update("is_equipped", false).Error; err != nil {
				return "", "", err
			}
			CalculateUserBonuses(tx, &user)
			return GetLocalizedMessage(c, "item.helmetUnequipped"), "", nil
		} else {
			if helmet.Durability < constants.MIN_DURABILITY_FOR_EQUIPMENT {
				return "", GetLocalizedMessage(c, "item.durabilityTooLowToUse"), nil
			}
			if err := tx.Model(&models.UserHelmetItem{}).
				Where("id = ?", userItemID).
				Update("is_equipped", true).Error; err != nil {
				fmt.Printf("[ERROR] Failed to equip helmet: %s\n", err.Error())
				return "", "", err
			}
			// Unequip all other helmets for the user.
			result := tx.Model(&models.UserHelmetItem{}).
				Where("user_id = ? AND id != ?", user.ID, userItemID). // Use user.ID
				Update("is_equipped", false)
			if result.Error != nil {
				fmt.Printf("[ERROR] Failed to unequip other helmets: %s\n", result.Error.Error())
				return "", "", result.Error
			}
			fmt.Printf("[DEBUG] Unequipped %d other helmets for user ID=%d\n", result.RowsAffected, user.ID)

			// Update Quest 8: Gear Up
			if err := UpdateStoryQuest(tx, constants.Story_Quest9_GearUp, user.ID); err != nil {
				// Log error but don't block equipping if quest update fails
				fmt.Printf("[WARN] Failed to update Story_Quest9_GearUp for user %d: %v\n", user.ID, err)
			}

			CalculateUserBonuses(tx, &user)
			return GetLocalizedMessage(c, "item.helmetEquipped"), "", nil
		}

	default:
		return "", "", fmt.Errorf("unsupported item type: %d", itemType)
	}
}

// generateQuality returns quality as follows:
//
//	1: Common (75%) with multipliers: base 1.0, sub 1.0
//	2: Rare    (20%) with multipliers: base 1.4, sub 1.2
//	3: Epic    (4%)  with multipliers: base 1.8, sub 1.4
//	4: Legendary (1%) with multipliers: base 2.5, sub 1.7
func generateQuality() (quality int, baseMult, subMult float64) {
	r := rand.Float64()
	if r < constants.QUALITY_CHANCE_COMMON {
		return constants.ITEM_QUALITY_COMMON, constants.QUALITY_BASE_MULT_COMMON, constants.QUALITY_SUB_MULT_COMMON
	} else if r < constants.QUALITY_CHANCE_COMMON+constants.QUALITY_CHANCE_RARE {
		return constants.ITEM_QUALITY_RARE, constants.QUALITY_BASE_MULT_RARE, constants.QUALITY_SUB_MULT_RARE
	} else if r < constants.QUALITY_CHANCE_COMMON+constants.QUALITY_CHANCE_RARE+constants.QUALITY_CHANCE_EPIC {
		return constants.ITEM_QUALITY_EPIC, constants.QUALITY_BASE_MULT_EPIC, constants.QUALITY_SUB_MULT_EPIC
	} else {
		return constants.ITEM_QUALITY_LEGENDARY, constants.QUALITY_BASE_MULT_LEGENDARY, constants.QUALITY_SUB_MULT_LEGENDARY
	}
}

// smartRoundProperty applies appropriate rounding based on property type
func smartRoundProperty(propertyKey string, value float64) float64 {
	switch propertyKey {
	case constants.USER_BONUS_ITEM_DROP_CHANCE, constants.USER_BONUS_TYPE_MONEY_GAIN, constants.USER_BONUS_TYPE_UPGRADE_CHANCE:
		// For percentage-based properties, use 3 decimal places (0.001 precision)
		return math.Round(value*1000) / 1000
	case constants.USER_BONUS_TYPE_HEALTH_REGEN, constants.USER_BONUS_TYPE_ENERGY_REGEN:
		// For regen properties, use 2 decimal places but allow smaller increments
		return math.Round(value*100) / 100
	default:
		// For other properties (damage, defence, max_health, max_energy), use 2 decimal places
		return math.Round(value*100) / 100
	}
}

// generateSubProperties makes exactly maxProps attempts to add a sub-property.
// In each attempt, it randomly selects one key from defaultSubProps; if the roll
// (based on subPropChance) succeeds, it computes a randomized value using a multiplier
// (between subMultMin and subMultMax) and scales it by qualitySubMult.
// The final value is rounded appropriately based on property type and stored in a datatypes.JSONMap.
func generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult float64, excludedKey string, itemLevel uint16) datatypes.JSONMap {
	maxProps := constants.MAX_SUB_PROPERTIES
	levelScalingFactor := 0.05 // Example: 5% increase to base value per item level

	// Gather all possible keys, excluding the specified key.
	keys := make([]string, 0, len(constants.DefaultItemSubProps))
	for key := range constants.DefaultItemSubProps {
		if key != excludedKey { // Exclude the main attribute key
			keys = append(keys, key)
		}
	}

	// If no keys are left after exclusion (unlikely but possible), return empty map
	if len(keys) == 0 {
		fmt.Printf("[DEBUG] generateSubProperties: No keys left after excluding '%s'\n", excludedKey)
		return datatypes.JSONMap{}
	}

	props := datatypes.JSONMap{} // map[string]interface{}

	// Ensure at least one property is always added
	guaranteedKey := keys[rand.Intn(len(keys))] // Pick from filtered keys

	// Scale base value by item level
	baseValueGuaranteed := constants.DefaultItemSubProps[guaranteedKey]
	scaledBaseValueGuaranteed := baseValueGuaranteed * (1.0 + float64(itemLevel)*levelScalingFactor)

	multiplier := subMultMin + rand.Float64()*(subMultMax-subMultMin)
	value := scaledBaseValueGuaranteed * multiplier * qualitySubMult // Use scaled base value
	roundedValue := smartRoundProperty(guaranteedKey, value)
	props[guaranteedKey] = roundedValue
	fmt.Printf("[DEBUG] generateSubProperties (Lvl %d): Guaranteed key '%s' (Base: %.2f, ScaledBase: %.2f) added with value %.2f\n",
		itemLevel, guaranteedKey, baseValueGuaranteed, scaledBaseValueGuaranteed, roundedValue)

	// Keep track of added keys to avoid duplicates overwriting
	addedKeys := map[string]bool{guaranteedKey: true}
	propsAddedCount := 1

	// Try to add additional properties up to maxProps
	// Use attempts instead of loop count to handle cases where keys are rejected
	maxAttempts := maxProps * 2 // Give more attempts than max properties needed
	for attempt := 0; attempt < maxAttempts && propsAddedCount < maxProps; attempt++ {
		// Randomly select one key from the filtered keys.
		key := keys[rand.Intn(len(keys))]

		// Skip if this key was already added
		if addedKeys[key] {
			continue
		}

		// Roll for success.
		if rand.Float64() < subPropChance {
			// Scale base value by item level
			baseValueAdditional := constants.DefaultItemSubProps[key]
			scaledBaseValueAdditional := baseValueAdditional * (1.0 + float64(itemLevel)*levelScalingFactor)

			multiplier := subMultMin + rand.Float64()*(subMultMax-subMultMin)
			value := scaledBaseValueAdditional * multiplier * qualitySubMult // Use scaled base value
			roundedValue := smartRoundProperty(key, value)
			props[key] = roundedValue
			addedKeys[key] = true // Mark as added
			propsAddedCount++
			fmt.Printf("[DEBUG] generateSubProperties (Lvl %d): Added additional key '%s' (Base: %.2f, ScaledBase: %.2f) with value %.2f\n",
				itemLevel, key, baseValueAdditional, scaledBaseValueAdditional, roundedValue)
		}
	}
	fmt.Printf("[DEBUG] generateSubProperties (Lvl %d): Finished, added %d properties total\n", itemLevel, propsAddedCount)
	return props
}


// GenerateUserItemFromDb accepts a database item (weapon or armor) and a userID,
// then returns a new RNG-modified user item that factors in quality.
// For a weapon, the base stat is Damage; for an armor, it is Defence.
// The base stat is randomized using a random multiplier and then scaled by the quality multiplier.
// Sub-properties are generated with up to 4 attempts.
func GenerateUserItemFromDb(dbItem interface{}, userID uint) (interface{}, error) {
	// Use constants for RNG parameters
	const (
		baseMultMin   = constants.ITEM_BASE_MULT_MIN
		baseMultMax   = constants.ITEM_BASE_MULT_MAX
		subPropChance = constants.ITEM_SUB_PROP_CHANCE
		subMultMin    = constants.ITEM_SUB_PROP_MULT_MIN
		subMultMax    = constants.ITEM_SUB_PROP_MULT_MAX
	)

	// Determine quality and corresponding multipliers.
	quality, qualityBaseMult, qualitySubMult := generateQuality()

	switch item := dbItem.(type) {
	case *models.DbWeaponItem:
		// Randomize the base damage.
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newDamage := float64(item.Damage) * randomBase * qualityBaseMult
		newDamage = math.Round(newDamage*100) / 100
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Weapon Pointer): BaseDamage=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewDamage=%.2f\n", float64(item.Damage), randomBase, qualityBaseMult, newDamage)

		// Generate sub-properties, excluding the main damage property, scaling by level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_DAMAGE, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_DAMAGE: newDamage,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Weapon Pointer): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		newWeapon := models.UserWeaponItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_WEAPON,
			Name:          item.Name,
			Damage:        newDamage,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality,
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return &newWeapon, nil

	case models.DbWeaponItem:
		// Randomize the base damage.
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newDamage := float64(item.Damage) * randomBase * qualityBaseMult
		newDamage = math.Round(newDamage*100) / 100
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Weapon Value Lvl %d): BaseDamage=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewDamage=%.2f\n", item.RequiredLevel, float64(item.Damage), randomBase, qualityBaseMult, newDamage)

		// Generate sub-properties, excluding the main damage property, scaling by level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_DAMAGE, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_DAMAGE: newDamage,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Weapon Value): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		newWeapon := models.UserWeaponItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_WEAPON,
			Name:          item.Name,
			Damage:        newDamage,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality,
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return &newWeapon, nil

	case *models.DbArmorItem:
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newDefence := float64(item.Defence) * randomBase * qualityBaseMult
		newDefence = math.Round(newDefence*100) / 100
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Armor Pointer Lvl %d): BaseDefence=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewDefence=%.2f\n", item.RequiredLevel, float64(item.Defence), randomBase, qualityBaseMult, newDefence)

		// Generate sub-properties, excluding the main defence property, scaling by level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_DEFENCE, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_DEFENCE: newDefence,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Armor Pointer): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		newArmor := models.UserArmorItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_ARMOR,
			Name:          item.Name,
			Defence:       newDefence,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality,
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return &newArmor, nil

	case models.DbArmorItem:
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newDefence := float64(item.Defence) * randomBase * qualityBaseMult
		newDefence = math.Round(newDefence*100) / 100
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Armor Value Lvl %d): BaseDefence=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewDefence=%.2f\n", item.RequiredLevel, float64(item.Defence), randomBase, qualityBaseMult, newDefence)

		// Generate sub-properties, excluding the main defence property, scaling by level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_DEFENCE, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_DEFENCE: newDefence,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Armor Value): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		newArmor := models.UserArmorItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_ARMOR,
			Name:          item.Name,
			Defence:       newDefence,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality,
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return &newArmor, nil

	case *models.DbHelmetItem:
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newHealth := float64(item.Health) * randomBase * qualityBaseMult
		newHealth = math.Round(newHealth*100) / 100
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Helmet Pointer Lvl %d): BaseHealth=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewHealth=%.2f\n", item.RequiredLevel, float64(item.Health), randomBase, qualityBaseMult, newHealth)

		// Generate sub-properties, excluding the main health property, scaling by level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_MAX_HEALTH, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_MAX_HEALTH: newHealth,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Helmet Pointer): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		newHelmet := models.UserHelmetItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_HELMET,
			Name:          item.Name,
			Health:        newHealth,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality,
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return &newHelmet, nil

	case models.DbHelmetItem:
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newHealth := float64(item.Health) * randomBase * qualityBaseMult
		newHealth = math.Round(newHealth*100) / 100
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Helmet Value Lvl %d): BaseHealth=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewHealth=%.2f\n", item.RequiredLevel, float64(item.Health), randomBase, qualityBaseMult, newHealth)

		// Generate sub-properties, excluding the main health property, scaling by level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_MAX_HEALTH, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_MAX_HEALTH: newHealth,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateUserItemFromDb (Helmet Value): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", baseMainStats, baseSubStats)

		newHelmet := models.UserHelmetItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_HELMET,
			Name:          item.Name,
			Health:        newHealth,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality,
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return &newHelmet, nil

	default:
		// Log the actual type received for debugging
		fmt.Printf("[ERROR] GenerateUserItemFromDb received unsupported type: %T\n", dbItem)
		return nil, errors.New("unsupported item type")
	}
}

func GetRandomItemByType(level uint16, itemType uint8) (interface{}, error) {
	var pool []interface{}

	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		for _, item := range constants.Consumables {
			if item.RequiredLevel <= level {
				pool = append(pool, item)
			}
		}
	case constants.ITEM_TYPE_GOODS:
		for _, item := range constants.Goods {
			if item.RequiredLevel <= level {
				pool = append(pool, item)
			}
		}
	case constants.ITEM_TYPE_WEAPON:
		for _, item := range constants.Weapons {
			if item.RequiredLevel <= level {
				pool = append(pool, item)
			}
		}
	case constants.ITEM_TYPE_ARMOR:
		for _, item := range constants.Armors {
			if item.RequiredLevel <= level {
				pool = append(pool, item)
			}
		}
	case constants.ITEM_TYPE_HELMET:
		for _, item := range constants.Helmets {
			if item.RequiredLevel <= level {
				pool = append(pool, item)
			}
		}
	case constants.ITEM_TYPE_MATERIAL:
		for _, item := range constants.Materials {
			if item.RequiredLevel <= level {
				pool = append(pool, item)
			}
		}
	default:
		return nil, errors.New("unsupported item type")
	}

	if len(pool) == 0 {
		return nil, errors.New("no item found for given level and type")
	}

	randomIndex := rand.Intn(len(pool))
	return pool[randomIndex], nil
}

// GetRandomItemWithRandomType tries to generate a random item of a random type based on level.
// It returns the item details and a boolean indicating success.
func GetRandomItemWithRandomType(level uint16) (GeneratedItemInfo, bool) {
	itemTypes := []uint8{
		constants.ITEM_TYPE_CONSUMABLE,
		constants.ITEM_TYPE_CONSUMABLE,
		constants.ITEM_TYPE_CONSUMABLE,
		constants.ITEM_TYPE_CONSUMABLE,
		constants.ITEM_TYPE_CONSUMABLE,
		constants.ITEM_TYPE_MATERIAL,
		constants.ITEM_TYPE_MATERIAL,
		constants.ITEM_TYPE_MATERIAL,
		constants.ITEM_TYPE_MATERIAL,
		constants.ITEM_TYPE_MATERIAL,
		constants.ITEM_TYPE_GOODS,
		constants.ITEM_TYPE_GOODS,
		constants.ITEM_TYPE_GOODS,
		constants.ITEM_TYPE_WEAPON,
		constants.ITEM_TYPE_ARMOR,
		constants.ITEM_TYPE_HELMET,
	}

	// Shuffle the itemTypes slice
	rand.Shuffle(len(itemTypes), func(i, j int) {
		itemTypes[i], itemTypes[j] = itemTypes[j], itemTypes[i]
	})

	// Try to get a random item from the shuffled types
	for _, itemTypeConst := range itemTypes {
		item, err := GetRandomItemByType(level, itemTypeConst)
		if err == nil && item != nil { // Check for non-nil item
			info := GeneratedItemInfo{Item: item}
			found := false
			// Determine ID and Type based on the actual item returned
			switch i := item.(type) {
			case models.DbConsumableItem:
				info.ItemID = i.ID
				info.ItemType = constants.ITEM_TYPE_CONSUMABLE
				found = true
			case models.DbGoodsItem:
				info.ItemID = i.ID
				info.ItemType = constants.ITEM_TYPE_GOODS
				found = true
			case models.DbWeaponItem:
				info.ItemID = i.ID
				info.ItemType = constants.ITEM_TYPE_WEAPON
				found = true
			case models.DbArmorItem:
				info.ItemID = i.ID
				info.ItemType = constants.ITEM_TYPE_ARMOR
				found = true
			case models.DbHelmetItem:
				info.ItemID = i.ID
				info.ItemType = constants.ITEM_TYPE_HELMET
				found = true
			case models.DbMaterialItem:
				info.ItemID = i.ID
				info.ItemType = constants.ITEM_TYPE_MATERIAL
				found = true
			}
			if found {
				return info, true // Return the structured info and success
			}
		}
	}

	// If no item could be found or identified, return empty info and false
	return GeneratedItemInfo{}, false
}

// CanYieldItemDrop calculates the chance for item drops based on level and user bonuses,
// then performs multiple rolls to determine how many items drop.
// High drop rates are broken into multiple 10% rolls plus a remainder roll for fairness.
func CanYieldItemDrop(activityRequiredLevel uint16, itemDropBonus float64, optionalMultiplier ...float64) int {
	// 1. Calculate base chance from level
	baseChance := constants.BASE_ITEM_DROP_CHANCE
	levelBonus := float64(activityRequiredLevel) / 4
	calculatedChance := baseChance + levelBonus

	// Apply optional multiplier if provided
	mult := 1.0
	if len(optionalMultiplier) > 0 {
		mult = optionalMultiplier[0]
	}
	calculatedChance *= mult

	// 2. Apply the bonus as a multiplier (not flat addition)
	// itemDropBonus is stored as decimal (e.g., 0.61 for 61% bonus)
	// So we multiply by (1 + bonus) to get the correct percentage increase
	finalChance := calculatedChance * (1 + itemDropBonus)

	// 3. Ensure non-negative chance
	if finalChance < 0 {
		finalChance = 0
	}

	// 4. Multi-roll system: Break high rates into multiple 10% rolls
	const rollCap = constants.ITEM_DROP_ROLL_CAP // Each roll is capped at 10%
	
	fullRolls := int(finalChance / rollCap)     // Number of 10% rolls
	remainderChance := finalChance - (float64(fullRolls) * rollCap) // Leftover percentage
	
	totalDrops := 0
	
	fmt.Printf("[DEBUG] CanYieldItemDrop: Level=%d, BaseChance=%.1f%%, LevelBonus=%.1f%%, Multiplier=%.2f, ItemDropBonus=%.1f%%, FinalChance=%.2f%%, FullRolls=%d (%.0f%% each), RemainderRoll=%.2f%%\n",
		activityRequiredLevel, baseChance, levelBonus, mult, itemDropBonus*100, finalChance, fullRolls, rollCap, remainderChance)

	// 5. Perform full 10% rolls
	for i := 0; i < fullRolls; i++ {
		randomRoll := GetRandomNumber(1, 100, false)
		if rollCap >= randomRoll {
			totalDrops++
			fmt.Printf("[DEBUG] CanYieldItemDrop: Roll %d (%.0f%%): %.2f - SUCCESS!\n", i+1, rollCap, randomRoll)
		} else {
			fmt.Printf("[DEBUG] CanYieldItemDrop: Roll %d (%.0f%%): %.2f - Failed\n", i+1, rollCap, randomRoll)
		}
	}

	// 6. Perform remainder roll if there's leftover chance
	if remainderChance > 0 {
		randomRoll := GetRandomNumber(1, 100, false)
		if remainderChance >= randomRoll {
			totalDrops++
			fmt.Printf("[DEBUG] CanYieldItemDrop: Remainder roll (%.2f%%): %.2f - SUCCESS!\n", remainderChance, randomRoll)
		} else {
			fmt.Printf("[DEBUG] CanYieldItemDrop: Remainder roll (%.2f%%): %.2f - Failed\n", remainderChance, randomRoll)
		}
	}

	fmt.Printf("[DEBUG] CanYieldItemDrop: FINAL RESULT - %d items dropped\n", totalDrops)
	return totalDrops
}

func GetItemYieldDropAmount(activityRequiredLevel uint16) uint16 {
	amount := GetRandomNumber(1, int(activityRequiredLevel/4), false)
	return uint16(amount)
}

func GetUserItemByItemID(db *gorm.DB, userID uint, itemType uint8, itemID uint16) (interface{}, error) {
	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		var item models.UserConsumableItem
		if err := db.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error; err != nil {
			return nil, err
		}
		return &item, nil

	case constants.ITEM_TYPE_GOODS:
		var item models.UserGoodsItem
		if err := db.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error; err != nil {
			return nil, err
		}
		return &item, nil

	case constants.ITEM_TYPE_WEAPON:
		var item models.UserWeaponItem
		if err := db.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error; err != nil {
			return nil, err
		}
		return &item, nil

	case constants.ITEM_TYPE_ARMOR:
		var item models.UserArmorItem
		if err := db.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error; err != nil {
			return nil, err
		}
		return &item, nil

	case constants.ITEM_TYPE_HELMET:
		var item models.UserHelmetItem
		if err := db.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error; err != nil {
			return nil, err
		}
		return &item, nil

	case constants.ITEM_TYPE_MATERIAL:
		var item models.UserMaterialItem
		if err := db.Where("user_id = ? AND item_id = ?", userID, itemID).First(&item).Error; err != nil {
			return nil, err
		}
		return &item, nil

	default:
		return nil, errors.New("unsupported item type")
	}
}

// GetUserItemByID retrieves a user's item by its ID and type
func GetUserItemByID(db *gorm.DB, userID uint, itemType uint8, userItemID uint) (interface{}, error) {
	var item interface{}
	
	switch itemType {
	case constants.ITEM_TYPE_WEAPON:
		item = &models.UserWeaponItem{}
	case constants.ITEM_TYPE_ARMOR:
		item = &models.UserArmorItem{}
	case constants.ITEM_TYPE_HELMET:
		item = &models.UserHelmetItem{}
	case constants.ITEM_TYPE_CONSUMABLE:
		item = &models.UserConsumableItem{}
	case constants.ITEM_TYPE_GOODS:
		item = &models.UserGoodsItem{}
	case constants.ITEM_TYPE_MATERIAL:
		item = &models.UserMaterialItem{}
	default:
		return nil, fmt.Errorf("invalid item type: %d", itemType)
	}

	if err := db.Where("user_id = ? AND id = ?", userID, userItemID).First(item).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return item, nil
}

func SubtractUserItemAmount(db *gorm.DB, itemType uint8, userItemID uint, subtractAmount uint32) error {
	if subtractAmount == 0 {
		return nil
	}

	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		var item models.UserConsumableItem
		if err := db.First(&item, userItemID).Error; err != nil {
			return err
		}
		if item.Amount < subtractAmount {
			return errors.New("not enough item amount to subtract")
		}
		item.Amount -= subtractAmount
		if item.Amount == 0 {
			return DeleteUserItem(db, itemType, userItemID)
		}
		return db.Save(&item).Error

	case constants.ITEM_TYPE_MATERIAL:
		var item models.UserMaterialItem
		if err := db.First(&item, userItemID).Error; err != nil {
			return err
		}
		if item.Amount < subtractAmount {	
			return errors.New("not enough item amount to subtract")
		}
		item.Amount -= subtractAmount
		if item.Amount == 0 {
			return DeleteUserItem(db, itemType, userItemID)
		}
		return db.Save(&item).Error

	case constants.ITEM_TYPE_GOODS:
		var item models.UserGoodsItem
		if err := db.First(&item, userItemID).Error; err != nil {
			fmt.Printf("[ERROR] SubtractUserItemAmount (Goods): %v\n", err)
			return err
		}
		if item.Amount < subtractAmount {
			return errors.New("not enough item amount to subtract")
		}
		item.Amount -= subtractAmount
		if item.Amount == 0 {
			return DeleteUserItem(db, itemType, userItemID)
		}
		return db.Save(&item).Error

		
	default:
		return errors.New("unsupported item type for subtraction")
	}
}

func DeleteUserItem(db *gorm.DB, itemType uint8, userItemID uint) error {
	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		return db.Delete(&models.UserConsumableItem{}, userItemID).Error

	case constants.ITEM_TYPE_GOODS:
		return db.Delete(&models.UserGoodsItem{}, userItemID).Error

	case constants.ITEM_TYPE_WEAPON:
		return db.Delete(&models.UserWeaponItem{}, userItemID).Error

	case constants.ITEM_TYPE_ARMOR:
		return db.Delete(&models.UserArmorItem{}, userItemID).Error

	case constants.ITEM_TYPE_HELMET:
		return db.Delete(&models.UserHelmetItem{}, userItemID).Error

	case constants.ITEM_TYPE_MATERIAL:
		return db.Delete(&models.UserMaterialItem{}, userItemID).Error

	default:
		return errors.New("unsupported item type")
	}
}

// AddOrUpgradeItemProperty adds a new property or upgrades an existing one on a user's item
// Parameters:
// - db: Database connection
// - itemType: Type of item (weapon or armor)
// - itemID: ID of the user's item
// - propertyKey: Key of the property to add/upgrade (e.g. "damage", "defence", "max_health")
// - propertyValue: Value to add to the property (will be added to existing value if property exists)
// Returns:
// - The updated property value
// - An error if the operation failed
func AddOrUpgradeItemProperty(db *gorm.DB, itemType uint8, itemID uint, propertyKey string, propertyValue float64) (float64, error) {
	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var finalValue float64
	var err error

	// Get the item based on type
	switch itemType {
	case constants.ITEM_TYPE_WEAPON:
		var weapon models.UserWeaponItem
		if err := tx.First(&weapon, itemID).Error; err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("weapon not found: %w", err)
		}

		// Initialize properties if nil
		if weapon.Properties == nil {
			weapon.Properties = make(datatypes.JSONMap)
		}

		// Get current property value if it exists
		currentValue := 0.0
		if val, exists := weapon.Properties[propertyKey]; exists {
			switch v := val.(type) {
			case float64:
				currentValue = v
			case int:
				currentValue = float64(v)
			case string:
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					currentValue = f
				}
			}
		}

		// Calculate new value and update the property
		finalValue = currentValue + propertyValue
		weapon.Properties[propertyKey] = finalValue

		// Save the updated weapon
		if err := tx.Save(&weapon).Error; err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("failed to save weapon: %w", err)
		}

	case constants.ITEM_TYPE_ARMOR:
		var armor models.UserArmorItem
		if err := tx.First(&armor, itemID).Error; err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("armor not found: %w", err)
		}

		// Initialize properties if nil
		if armor.Properties == nil {
			armor.Properties = make(datatypes.JSONMap)
		}

		// Get current property value if it exists
		currentValue := 0.0
		if val, exists := armor.Properties[propertyKey]; exists {
			switch v := val.(type) {
			case float64:
				currentValue = v
			case int:
				currentValue = float64(v)
			case string:
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					currentValue = f
				}
			}
		}

		// Calculate new value and update the property
		finalValue = currentValue + propertyValue
		armor.Properties[propertyKey] = finalValue

		// Save the updated armor
		if err := tx.Save(&armor).Error; err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("failed to save armor: %w", err)
		}

	default:
		tx.Rollback()
		return 0, fmt.Errorf("unsupported item type: %d", itemType)
	}

	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("failed to get item owner: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return finalValue, nil
}

// CalculateRerollCost calculates the shadow coin cost for rerolling item properties
// Cost is based on item quality, grade, and number of existing properties
func CalculateRerollCost(quality int, grade int, propertyCount int) float64 {
	baseCost := constants.REROLL_BASE_COST
	
	// Quality multiplier
	var qualityMultiplier float64
	switch quality {
	case constants.ITEM_QUALITY_COMMON:
		qualityMultiplier = 1.00
	case constants.ITEM_QUALITY_RARE:
		qualityMultiplier = 1.20
	case constants.ITEM_QUALITY_EPIC:
		qualityMultiplier = 1.35
	case constants.ITEM_QUALITY_LEGENDARY:
		qualityMultiplier = 1.60
	default:
		qualityMultiplier = 1.0
	}
	
	// Grade multiplier (higher grade = more expensive)
	gradeMultiplier := 1.0 + (float64(grade) * 0.2)
	
	// Property count multiplier (more properties = more expensive)
	propertyMultiplier := 1.0 + (float64(propertyCount-1) * 0.3)
	
	return math.Round(baseCost * qualityMultiplier * gradeMultiplier * propertyMultiplier)
}

// GetRerollCostForItem calculates the reroll cost for a specific user item without performing the reroll
// Returns the cost in shadow coins and any error
func GetRerollCostForItem(db *gorm.DB, user *models.User, userItemID uint, itemType uint8) (float64, error) {
	var quality int
	var grade int
	var existingPropertyCount int
	
	// Get the item and validate ownership
	switch itemType {
	case constants.ITEM_TYPE_WEAPON:
		var weapon models.UserWeaponItem
		if err := db.Where("id = ? AND user_id = ?", userItemID, user.ID).First(&weapon).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return 0, fmt.Errorf(constants.ERROR_ITEM_NOT_FOUND)
			}
			return 0, err
		}
		
		quality = weapon.Quality
		grade = weapon.Grade
		if weapon.Properties != nil {
			existingPropertyCount = len(weapon.Properties)
		}
		
	case constants.ITEM_TYPE_ARMOR:
		var armor models.UserArmorItem
		if err := db.Where("id = ? AND user_id = ?", userItemID, user.ID).First(&armor).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return 0, fmt.Errorf(constants.ERROR_ITEM_NOT_FOUND)
			}
			return 0, err
		}
		
		quality = armor.Quality
		grade = armor.Grade
		if armor.Properties != nil {
			existingPropertyCount = len(armor.Properties)
		}
		
	case constants.ITEM_TYPE_HELMET:
		var helmet models.UserHelmetItem
		if err := db.Where("id = ? AND user_id = ?", userItemID, user.ID).First(&helmet).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return 0, fmt.Errorf(constants.ERROR_ITEM_NOT_FOUND)
			}
			return 0, err
		}
		
		quality = helmet.Quality
		grade = helmet.Grade
		if helmet.Properties != nil {
			existingPropertyCount = len(helmet.Properties)
		}
		
	default:
		return 0, fmt.Errorf(constants.ERROR_UNSUPPORTED_ITEM_TYPE)
	}
	
	// If no properties exist, cannot reroll
	if existingPropertyCount == 0 {
		return 0, fmt.Errorf(constants.ERROR_NO_PROPERTIES_TO_REROLL)
	}
	
	// Calculate and return reroll cost
	shadowCoinCost := CalculateRerollCost(quality, grade, existingPropertyCount)
	return shadowCoinCost, nil
}

// RerollItemProperties rerolls the properties of a user item, maintaining the same count
// Returns the new properties, shadow coin cost, and any error
func RerollItemProperties(db *gorm.DB, user *models.User, userItemID uint, itemType uint8) (datatypes.JSONMap, float64, error) {
	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var quality int
	var grade int
	var requiredLevel uint16
	var existingProperties datatypes.JSONMap
	var existingPropertyCount int
	var excludedKey string // Main stat property to exclude from sub-properties
	
	// Get the item and validate ownership
	switch itemType {
	case constants.ITEM_TYPE_WEAPON:
		var weapon models.UserWeaponItem
		if err := tx.Where("id = ? AND user_id = ?", userItemID, user.ID).First(&weapon).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, 0, fmt.Errorf(constants.ERROR_ITEM_NOT_FOUND)
			}
			return nil, 0, err
		}
		
		quality = weapon.Quality
		grade = weapon.Grade
		requiredLevel = weapon.RequiredLevel
		existingProperties = weapon.Properties
		excludedKey = constants.ITEM_SUB_PROPERTY_DAMAGE
		
	case constants.ITEM_TYPE_ARMOR:
		var armor models.UserArmorItem
		if err := tx.Where("id = ? AND user_id = ?", userItemID, user.ID).First(&armor).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, 0, fmt.Errorf(constants.ERROR_ITEM_NOT_FOUND)
			}
			return nil, 0, err
		}
		
		quality = armor.Quality
		grade = armor.Grade
		requiredLevel = armor.RequiredLevel
		existingProperties = armor.Properties
		excludedKey = constants.ITEM_SUB_PROPERTY_DEFENCE
		
	case constants.ITEM_TYPE_HELMET:
		var helmet models.UserHelmetItem
		if err := tx.Where("id = ? AND user_id = ?", userItemID, user.ID).First(&helmet).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, 0, fmt.Errorf(constants.ERROR_ITEM_NOT_FOUND)
			}
			return nil, 0, err
		}
		
		quality = helmet.Quality
		grade = helmet.Grade
		requiredLevel = helmet.RequiredLevel
		existingProperties = helmet.Properties
		excludedKey = constants.ITEM_SUB_PROPERTY_DEFENCE
		
	default:
		tx.Rollback()
		return nil, 0, fmt.Errorf(constants.ERROR_UNSUPPORTED_ITEM_TYPE)
	}
	
	// Count existing properties
	if existingProperties != nil {
		existingPropertyCount = len(existingProperties)
	}
	
	// If no properties exist, cannot reroll
	if existingPropertyCount == 0 {
		tx.Rollback()
		return nil, 0, fmt.Errorf(constants.ERROR_NO_PROPERTIES_TO_REROLL)
	}
	
	// Calculate reroll cost
	shadowCoinCost := CalculateRerollCost(quality, grade, existingPropertyCount)
	
	// Check if user has enough shadow coins
	if user.ShadowCoin < shadowCoinCost {
		tx.Rollback()
		return nil, 0, fmt.Errorf(constants.ERROR_INSUFFICIENT_SHADOW_COINS)
	}
	
	// Generate quality multipliers
	var qualitySubMult float64
	switch quality {
	case constants.ITEM_QUALITY_COMMON:
		qualitySubMult = constants.QUALITY_SUB_MULT_COMMON
	case constants.ITEM_QUALITY_RARE:
		qualitySubMult = constants.QUALITY_SUB_MULT_RARE
	case constants.ITEM_QUALITY_EPIC:
		qualitySubMult = constants.QUALITY_SUB_MULT_EPIC
	case constants.ITEM_QUALITY_LEGENDARY:
		qualitySubMult = constants.QUALITY_SUB_MULT_LEGENDARY
	default:
		qualitySubMult = constants.QUALITY_SUB_MULT_COMMON
	}
	
	// Apply grade scaling to quality multiplier (grades increase property values)
	gradeBonus := 1.0 + (float64(grade) * constants.REROLL_GRADE_BONUS_PER_LEVEL)
	finalQualityMult := qualitySubMult * gradeBonus
	
	// Generate new properties with the same count as existing
	newProperties := generateFixedCountSubProperties(
		constants.ITEM_SUB_PROP_MULT_MIN,
		constants.ITEM_SUB_PROP_MULT_MAX,
		finalQualityMult,
		excludedKey,
		int(requiredLevel),
		existingPropertyCount,
	)
	
	// Deduct shadow coins
	user.ShadowCoin -= shadowCoinCost
	if err := tx.Save(user).Error; err != nil {
		tx.Rollback()
		return nil, 0, fmt.Errorf("failed to deduct shadow coins: %w", err)
	}
	
	// Update the item with new properties and base sub stats
	switch itemType {
	case constants.ITEM_TYPE_WEAPON:
		var weapon models.UserWeaponItem
		if err := tx.First(&weapon, userItemID).Error; err != nil {
			tx.Rollback()
			return nil, 0, err
		}
		
		weapon.Properties = newProperties
		// Update base sub stats for upgrade calculations
		weapon.BaseSubStats = make(datatypes.JSONMap)
		for key, val := range newProperties {
			weapon.BaseSubStats[key] = val
		}
		
		if err := tx.Save(&weapon).Error; err != nil {
			tx.Rollback()
			return nil, 0, fmt.Errorf("failed to save weapon: %w", err)
		}
		
	case constants.ITEM_TYPE_ARMOR:
		var armor models.UserArmorItem
		if err := tx.First(&armor, userItemID).Error; err != nil {
			tx.Rollback()
			return nil, 0, err
		}
		
		armor.Properties = newProperties
		// Update base sub stats for upgrade calculations
		armor.BaseSubStats = make(datatypes.JSONMap)
		for key, val := range newProperties {
			armor.BaseSubStats[key] = val
		}
		
		if err := tx.Save(&armor).Error; err != nil {
			tx.Rollback()
			return nil, 0, fmt.Errorf("failed to save armor: %w", err)
		}
		
	case constants.ITEM_TYPE_HELMET:
		var helmet models.UserHelmetItem
		if err := tx.First(&helmet, userItemID).Error; err != nil {
			tx.Rollback()
			return nil, 0, err
		}
		
		helmet.Properties = newProperties
		// Update base sub stats for upgrade calculations
		helmet.BaseSubStats = make(datatypes.JSONMap)
		for key, val := range newProperties {
			helmet.BaseSubStats[key] = val
		}
		
		if err := tx.Save(&helmet).Error; err != nil {
			tx.Rollback()
			return nil, 0, fmt.Errorf("failed to save helmet: %w", err)
		}
	}
	
	// Update user bonuses to reflect new properties
	CalculateUserBonuses(tx, user)
	// Note: CalculateUserBonuses doesn't return an error, so no error handling needed
	
	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, 0, fmt.Errorf("failed to commit transaction: %w", err)
	}
	
	return newProperties, shadowCoinCost, nil
}

// generateFixedCountSubProperties generates exactly the specified number of sub-properties
// This ensures rerolled items maintain their original property count
func generateFixedCountSubProperties(subMultMin, subMultMax, qualitySubMult float64, excludedKey string, itemLevel, targetCount int) datatypes.JSONMap {
	levelScalingFactor := constants.REROLL_LEVEL_SCALING_FACTOR
	
	// Gather all possible keys, excluding the main stat key
	keys := make([]string, 0, len(constants.DefaultItemSubProps))
	for key := range constants.DefaultItemSubProps {
		if key != excludedKey {
			keys = append(keys, key)
		}
	}
	
	if len(keys) == 0 || targetCount <= 0 {
		return datatypes.JSONMap{}
	}
	
	props := datatypes.JSONMap{}
	usedKeys := make(map[string]bool)
	
	// Generate exactly targetCount properties
	for i := 0; i < targetCount; i++ {
		// Find an unused key
		var selectedKey string
		attempts := 0
		for attempts < len(keys)*2 { // Prevent infinite loop
			candidateKey := keys[rand.Intn(len(keys))]
			if !usedKeys[candidateKey] {
				selectedKey = candidateKey
				break
			}
			attempts++
		}
		
		// If we couldn't find an unused key, we've reached the limit of available properties
		if selectedKey == "" {
			break
		}
		
		// Scale base value by item level
		baseValue := constants.DefaultItemSubProps[selectedKey]
		scaledBaseValue := baseValue * (1.0 + float64(itemLevel)*levelScalingFactor)
		
		// Apply random multiplier and quality scaling
		multiplier := subMultMin + rand.Float64()*(subMultMax-subMultMin)
		value := scaledBaseValue * multiplier * qualitySubMult
		roundedValue := smartRoundProperty(selectedKey, value)
		
		props[selectedKey] = roundedValue
		usedKeys[selectedKey] = true
	}
	
	return props
}

// getQualityMultipliers returns the base and sub-property multipliers for a given quality level.
func getQualityMultipliers(quality int) (baseMult, subMult float64) {
	switch quality {
	case constants.ITEM_QUALITY_COMMON:
		return constants.QUALITY_BASE_MULT_COMMON, constants.QUALITY_SUB_MULT_COMMON
	case constants.ITEM_QUALITY_RARE:
		return constants.QUALITY_BASE_MULT_RARE, constants.QUALITY_SUB_MULT_RARE
	case constants.ITEM_QUALITY_EPIC:
		return constants.QUALITY_BASE_MULT_EPIC, constants.QUALITY_SUB_MULT_EPIC
	case constants.ITEM_QUALITY_LEGENDARY:
		return constants.QUALITY_BASE_MULT_LEGENDARY, constants.QUALITY_SUB_MULT_LEGENDARY
	default: // Fallback to common if quality is invalid
		fmt.Printf("[WARN] getQualityMultipliers: Invalid quality %d, defaulting to Common.\n", quality)
		return constants.QUALITY_BASE_MULT_COMMON, constants.QUALITY_SUB_MULT_COMMON
	}
}

// GenerateRandomItemWithQuality creates a new random Weapon or Armor item instance
// with a specifically assigned quality and appropriate level.
func GenerateRandomItemWithQuality(db *gorm.DB, userID uint, level uint16, quality int) (interface{}, error) {
	// Randomly decide item type (Weapon or Armor)
	var itemType uint8
	itemType = constants.ITEM_TYPE_WEAPON
	if rand.Float64() > 0.5 {
		itemType = constants.ITEM_TYPE_ARMOR
	}

	return GenerateItemWithQualityAndType(db, userID, level, quality, itemType)
}

// GenerateItemWithQualityAndType creates a new Weapon or Armor item instance
// with a specifically assigned quality, level, and item type.
func GenerateItemWithQualityAndType(db *gorm.DB, userID uint, level uint16, quality int, itemType uint8) (interface{}, error) {
	// Use constants for RNG parameters (same as GenerateUserItemFromDb)
	const (
		baseMultMin   = constants.ITEM_BASE_MULT_MIN
		baseMultMax   = constants.ITEM_BASE_MULT_MAX
		subPropChance = constants.ITEM_SUB_PROP_CHANCE
		subMultMin    = constants.ITEM_SUB_PROP_MULT_MIN
		subMultMax    = constants.ITEM_SUB_PROP_MULT_MAX
	)

	// 1. Get the multipliers for the *specified* quality
	qualityBaseMult, qualitySubMult := getQualityMultipliers(quality)

	// 3. Get a random item template of the chosen type and level
	dbItemTemplate, err := GetRandomItemByType(level, itemType)
	if err != nil {
		return nil, fmt.Errorf("failed to get random item template (type: %d, level: %d): %w", itemType, level, err)
	}

	// 4. Generate the item based on the template and specified quality
	switch item := dbItemTemplate.(type) {
	case models.DbWeaponItem:
		// Randomize the base damage using template damage and quality multiplier
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newDamage := float64(item.Damage) * randomBase * qualityBaseMult
		newDamage = math.Round(newDamage*100) / 100
		fmt.Printf("[DEBUG] GenerateRandomItemWithQuality (Weapon Lvl %d): Quality=%d, BaseDamage=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewDamage=%.2f\n",
			item.RequiredLevel, quality, float64(item.Damage), randomBase, qualityBaseMult, newDamage)

		// Generate sub-properties, excluding damage, using quality multiplier and item level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_DAMAGE, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_DAMAGE: newDamage,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateRandomItemWithQuality (Weapon Lvl %d): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", item.RequiredLevel, baseMainStats, baseSubStats)

		newWeapon := &models.UserWeaponItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_WEAPON,
			Name:          item.Name,
			Damage:        newDamage,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality, // Assign the specified quality
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return newWeapon, nil

	case models.DbArmorItem:
		// Randomize base defence using template defence and quality multiplier
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newDefence := float64(item.Defence) * randomBase * qualityBaseMult
		newDefence = math.Round(newDefence*100) / 100
		fmt.Printf("[DEBUG] GenerateRandomItemWithQuality (Armor Lvl %d): Quality=%d, BaseDefence=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewDefence=%.2f\n",
			item.RequiredLevel, quality, float64(item.Defence), randomBase, qualityBaseMult, newDefence)

		// Generate sub-properties, excluding defence, using quality multiplier and item level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_DEFENCE, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_DEFENCE: newDefence,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateRandomItemWithQuality (Armor Lvl %d): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", item.RequiredLevel, baseMainStats, baseSubStats)

		newArmor := &models.UserArmorItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_ARMOR,
			Name:          item.Name,
			Defence:       newDefence,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality, // Assign the specified quality
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return newArmor, nil

	case models.DbHelmetItem:
		// Randomize base health using template health and quality multiplier
		randomBase := baseMultMin + rand.Float64()*(baseMultMax-baseMultMin)
		newHealth := float64(item.Health) * randomBase * qualityBaseMult
		newHealth = math.Round(newHealth*100) / 100
		fmt.Printf("[DEBUG] GenerateItemWithQualityAndType (Helmet Lvl %d): Quality=%d, BaseHealth=%.2f, RandomBase=%.2f, QualityBaseMult=%.2f -> NewHealth=%.2f\n",
			item.RequiredLevel, quality, float64(item.Health), randomBase, qualityBaseMult, newHealth)

		// Generate sub-properties, excluding health, using quality multiplier and item level
		props := generateSubProperties(subPropChance, subMultMin, subMultMax, qualitySubMult, constants.ITEM_SUB_PROPERTY_MAX_HEALTH, item.RequiredLevel)
		if props == nil {
			props = make(datatypes.JSONMap)
		}

		// ---> Initialize BaseMainStats and BaseSubStats <---
		baseMainStats := map[string]interface{}{
			constants.ITEM_SUB_PROPERTY_MAX_HEALTH: newHealth,
		}
		baseSubStats := make(map[string]interface{})
		for key, val := range props {
			baseSubStats[key] = val
		}
		fmt.Printf("[DEBUG] GenerateItemWithQualityAndType (Helmet Lvl %d): Initialized BaseMainStats: %+v, BaseSubStats: %+v\n", item.RequiredLevel, baseMainStats, baseSubStats)

		newHelmet := &models.UserHelmetItem{
			UserID:        userID,
			ItemID:        item.ID,
			Type:          constants.ITEM_TYPE_HELMET,
			Name:          item.Name,
			Health:        newHealth,
			IsEquipped:    false,
			Properties:    props,
			Quality:       quality, // Assign the specified quality
			RequiredLevel: item.RequiredLevel,
			BaseMainStats: baseMainStats, // Assign the new maps
			BaseSubStats:  baseSubStats,
		}
		return newHelmet, nil

	default:
		return nil, fmt.Errorf("unsupported item template type received from GetRandomItemByType: %T", dbItemTemplate)
	}
}

// CalculateSellingPrice calculates the money and shadow coin values when selling a weapon, armor, or helmet
func CalculateSellingPrice(db *gorm.DB, userItem interface{}) (float64, float64) {
	var basePrice float64
	var quality int
	var itemProperties datatypes.JSONMap
	var baseSubStats datatypes.JSONMap
	
	// Determine item type and extract base price and quality
	switch item := userItem.(type) {
	case *models.UserWeaponItem:
		// Get base price from weapon list
		for _, weapon := range constants.Weapons {
			if weapon.ID == item.ItemID {
				basePrice = float64(weapon.Price)
				break
			}
		}
		quality = item.Quality
		itemProperties = item.Properties
		baseSubStats = item.BaseSubStats
		
	case *models.UserArmorItem:
		// Get base price from armor list
		for _, armor := range constants.Armors {
			if armor.ID == item.ItemID {
				basePrice = float64(armor.Price)
				break
			}
		}
		quality = item.Quality
		itemProperties = item.Properties
		baseSubStats = item.BaseSubStats
		
	case *models.UserHelmetItem:
		// Get base price from helmet list
		for _, helmet := range constants.Helmets {
			if helmet.ID == item.ItemID {
				basePrice = float64(helmet.Price)
				break
			}
		}
		quality = item.Quality
		itemProperties = item.Properties
		baseSubStats = item.BaseSubStats
		
	default:
		return 0, 0
	}
	
	// Base sell price is 50% of the original price
	moneyValue := basePrice * 0.5
	shadowCoinsQualityMultiplier := 1.0
	
	// Apply quality multiplier
	switch quality {
	case constants.ITEM_QUALITY_COMMON: // Common
		// No bonus, base 50%
	case constants.ITEM_QUALITY_RARE: // Rare
		moneyValue *= 1.5 // 75% of original price
	case constants.ITEM_QUALITY_EPIC: // Epic
		moneyValue *= 2.25 // 112.5% of original price
		shadowCoinsQualityMultiplier = 2
	case constants.ITEM_QUALITY_LEGENDARY: // Legendary
		moneyValue *= 5.0 // 250% of original price
		shadowCoinsQualityMultiplier = 3
	}
	
	// Calculate shadow coins based on quality and properties
	var shadowCoins float64 = 0
	
	// Rare or better quality items give shadow coins based on number of sub-properties
	if quality >= constants.ITEM_QUALITY_RARE && baseSubStats != nil {
		// Count sub-properties directly from BaseSubStats
		shadowCoins = float64(len(baseSubStats)) * shadowCoinsQualityMultiplier
	}

	fmt.Printf("[DEBUG] CalculateSellingPrice: MoneyValue=%.2f, ShadowCoins=%.2f\n", moneyValue, shadowCoins)
	fmt.Printf("[DEBUG] Properties: %+v\n", itemProperties)
	fmt.Printf("[DEBUG] BaseSubStats: %+v\n", baseSubStats)
	
	return moneyValue, shadowCoins
}

// GetItemByTypeAndID returns an item by type and ID, which is a base item in the itemlist
func GetItemByTypeAndID(itemType uint8, itemID uint16) (interface{}, error) {
	switch itemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		for _, item := range constants.Consumables {
			if item.ID == itemID {
				return &item, nil
			}
		}
		return nil, fmt.Errorf("consumable item with ID %d not found in constants", itemID)
	case constants.ITEM_TYPE_GOODS:
		for _, item := range constants.Goods {
			if item.ID == itemID {
				return &item, nil
			}
		}
		return nil, fmt.Errorf("goods item with ID %d not found in constants", itemID)
	case constants.ITEM_TYPE_WEAPON:
		for _, item := range constants.Weapons {
			if item.ID == itemID {
				return &item, nil
			}
		}
		return nil, fmt.Errorf("weapon item with ID %d not found in constants", itemID)
	case constants.ITEM_TYPE_ARMOR:
		for _, item := range constants.Armors {
			if item.ID == itemID {
				return &item, nil
			}
		}
		return nil, fmt.Errorf("armor item with ID %d not found in constants", itemID)
	case constants.ITEM_TYPE_HELMET:
		for _, item := range constants.Helmets {
			if item.ID == itemID {
				return &item, nil
			}
		}
		return nil, fmt.Errorf("helmet item with ID %d not found in constants", itemID)
	case constants.ITEM_TYPE_MATERIAL:
		for _, item := range constants.Materials {
			if item.ID == itemID {
				return &item, nil
			}
		}
		return nil, fmt.Errorf("material item with ID %d not found in constants", itemID)
	default:
		return nil, fmt.Errorf("unsupported item type: %d", itemType)
	}
}

// DecayEquippedItemsForUser fetches all equipped weapons, armor, and helmets for a user and decays their durability.
func DecayEquippedItemsForUser(db *gorm.DB, userID uint, userLang string, decayRate float64) error {
	// Define a decay rate. This could also be a parameter or fetched from game settings.
	// For now, using a placeholder constant. Ensure constants.EQUIPPED_ITEM_DECAY_RATE is defined.

	tx := db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to start transaction for decaying items for user %d: %w", userID, tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			// Consider logging the panic, e.g., fmt.Printf("Panic recovered in DecayEquippedItemsForUser: %v\n", r)
		}
	}()

	// Decay equipped weapons
	var equippedWeapons []models.UserWeaponItem
	if err := tx.Where("user_id = ? AND is_equipped = ?", userID, true).Find(&equippedWeapons).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to fetch equipped weapons for user %d: %w", userID, err)
	}

	for i := range equippedWeapons {
		weapon := &equippedWeapons[i] // Get a pointer to modify the item in the slice
		if weapon.Durability > 0 {
			weapon.Durability -= decayRate
			if weapon.Durability < constants.MIN_DURABILITY_FOR_EQUIPMENT {
				weapon.Durability = constants.MIN_DURABILITY_FOR_EQUIPMENT
				weapon.IsEquipped = false
				title := GetLocalizedMessageFromUser(userLang, "item.weaponUnequipped")
				message := GetLocalizedMessageFromUser(userLang, "item.unequippedBecauseOfLowDurability")
				SendMessageToUserWithNotification(db, userID, title, message)
			}
			if err := tx.Save(weapon).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to save decayed weapon (ID: %d, UserID: %d): %w", weapon.ID, userID, err)
			}
		}
	}

	// Decay equipped armor
	var equippedArmor []models.UserArmorItem
	if err := tx.Where("user_id = ? AND is_equipped = ?", userID, true).Find(&equippedArmor).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to fetch equipped armor for user %d: %w", userID, err)
	}

	for i := range equippedArmor {
		armor := &equippedArmor[i] // Get a pointer to modify the item in the slice
		if armor.Durability > 0 {
			armor.Durability -= decayRate
			if armor.Durability < constants.MIN_DURABILITY_FOR_EQUIPMENT {
				armor.Durability = constants.MIN_DURABILITY_FOR_EQUIPMENT
				armor.IsEquipped = false
				title := GetLocalizedMessageFromUser(userLang, "item.armorUnequipped")
				message := GetLocalizedMessageFromUser(userLang, "item.unequippedBecauseOfLowDurability")
				SendMessageToUserWithNotification(db, userID, title, message)
			}
			if err := tx.Save(armor).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to save decayed armor (ID: %d, UserID: %d): %w", armor.ID, userID, err)
			}
		}
	}

	// Decay equipped helmets
	var equippedHelmets []models.UserHelmetItem
	if err := tx.Where("user_id = ? AND is_equipped = ?", userID, true).Find(&equippedHelmets).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to fetch equipped helmets for user %d: %w", userID, err)
	}

	for i := range equippedHelmets {
		helmet := &equippedHelmets[i] // Get a pointer to modify the item in the slice
		if helmet.Durability > 0 {
			helmet.Durability -= decayRate
			if helmet.Durability < constants.MIN_DURABILITY_FOR_EQUIPMENT {
				helmet.Durability = constants.MIN_DURABILITY_FOR_EQUIPMENT
				helmet.IsEquipped = false
				title := GetLocalizedMessageFromUser(userLang, "item.helmetUnequipped")
				message := GetLocalizedMessageFromUser(userLang, "item.unequippedBecauseOfLowDurability")
				SendMessageToUserWithNotification(db, userID, title, message)
			}
			if err := tx.Save(helmet).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to save decayed helmet (ID: %d, UserID: %d): %w", helmet.ID, userID, err)
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction for decaying items for user %d: %w", userID, err)
	}

	return nil
}
