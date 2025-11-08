// use_item.go (in your controllers package)
package controllers

import (
	"fmt"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"strings"

	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UseItemRequest represents the expected JSON payload.
type UseItemRequest struct {
	// UserItemID is the primary key of the user's inventory record.
	UserItemID uint `json:"user_item_id" binding:"required"`
	// ItemType represents the type of the item (e.g. consumable, weapon, or armor).
	// Note: 0 is a valid value for consumables.
	ItemType uint `json:"item_type"`
	Amount uint `json:"amount"`
}

// UseItem handles the API request to use an item.
// It calls the helpers.UseItem function (which now returns a localized message),
// and then returns the updated user information along with that message.
func UseItem(c *gin.Context, db *gorm.DB) {
	var req UseItemRequest
	
	// Bind the JSON payload.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": helpers.GetLocalizedMessage(c, "invalidRequest"),
		})
		return
	}

	// Get user from context to check their status
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check if user is in an active group fight for healing sync
	isInGroupFight, _ := helpers.IsUserInActiveGroupFight(db, user.ID)

	// Note: We now allow item usage during group fights
	// Healing sync will be handled after item usage
		
	var successMsg string
	var errMessage = ""
	// Store original health for logging  
	originalHealth := user.Health
	
	// Process the item usage inside a transaction.
	if err := db.Transaction(func(tx *gorm.DB) error {
		var err error
		successMsg, errMessage, err = helpers.UseItem(c, tx, req.UserItemID, req.ItemType, req.Amount)
		if err != nil {
			return err
		}
		
		// CRITICAL FIX: Move healing sync INSIDE transaction for consistent data
		// For consumable items (which can affect health), sync healing to group fights  
		if req.ItemType == constants.ITEM_TYPE_CONSUMABLE && isInGroupFight {
			// Check if the user used a healing item and sync to group fight
			// This ensures the sync sees the exact same user health that was just updated
			if err := helpers.SyncHealingToGroupFightWithTx(tx, user.ID); err != nil {
				// Log the error but don't fail the item usage transaction
				helpers.LogWarn(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Failed to sync healing to group fight after item usage", map[string]interface{}{
					"action": "UseItem",
					"user_id": user.ID,
					"item_type": req.ItemType,
					"error": err.Error(),
				})
			}
		}
		
		return nil
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": helpers.GetLocalizedMessage(c, "item.failedToUseItem"),
		})
		return
	}
	if errMessage != "" {
		helpers.LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Item usage failed with error message", map[string]interface{}{
			"action": "UseItem",
			"user_id": req.UserItemID,
			"item_type": req.ItemType,
			"amount": req.Amount,
			"error_message": errMessage,
		})
		c.JSON(http.StatusForbidden, gin.H{
			"error": errMessage,
		})
		return
	}

	// Retrieve the updated user information.
	user, err = helpers.GetFullUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser"),
		})
		return
	}

	// Log successful healing sync for consumable items used during group fights
	if req.ItemType == constants.ITEM_TYPE_CONSUMABLE && isInGroupFight && user.Health > originalHealth {
		helpers.LogInfo(db, constants.LOG_CATEGORY_GROUP_FIGHT, "User healed - syncing healing to group fight", map[string]interface{}{
			"user_id": user.ID,
			"previous_health": originalHealth,
			"new_health": user.Health,
			"healing_amount": user.Health - originalHealth,
		})
	}

	// Return the updated user and the success message.
	c.JSON(http.StatusOK, gin.H{
		"user":    user,
		"message": successMsg,
	})
}

// UpgradeItem handles the item upgrade process
func UpgradeItem(c *gin.Context, db *gorm.DB) {
	// Parse request parameters
	var req struct {
		ItemType  uint8 `json:"item_type" binding:"required"`
		UserItemID    uint  `json:"user_item_id" binding:"required"`
		UseSafety bool  `json:"use_safety"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}
	
	// Only allow upgrading weapons, armor, and helmets
	if req.ItemType != constants.ITEM_TYPE_WEAPON && req.ItemType != constants.ITEM_TYPE_ARMOR && req.ItemType != constants.ITEM_TYPE_HELMET {
		helpers.LogWarn(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Invalid item type attempted for upgrade", map[string]interface{}{
			"action": "UpgradeItem",
			"invalid_item_type": req.ItemType,
			"user_item_id": req.UserItemID,
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidItemType")})
		return
	}
	
	// Get current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}
	
	// Apply any user upgrade chance boosts
	var userBoosts []float64
	
	// Get all pre-calculated bonuses (includes equipment, gang, and boost bonuses)
	userBonus := helpers.GetUserBonuses(db, user.ID)
	if userBonus.UpgradeChance > 0 {
		userBoosts = append(userBoosts, userBonus.UpgradeChance)
	}
	
	// Attempt the upgrade
	success, destroyed, newMoney, err := helpers.UpgradeItem(db, user, req.ItemType, req.UserItemID, req.UseSafety, userBoosts...)
	
	// If the upgrade was successful, recalculate user bonuses immediately
	// This ensures any equipment bonus changes from the upgraded item are applied
	if success {
		// Refresh user data from DB to get updated money
		var updatedUser models.User
		if err := db.First(&updatedUser, user.ID).Error; err == nil {
			helpers.CalculateUserBonuses(db, &updatedUser)
		}
	}

	user.Money = newMoney
	if err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Item upgrade failed", map[string]interface{}{
			"action": "UpgradeItem",
			"user_id": user.ID,
			"item_type": req.ItemType,
			"user_item_id": req.UserItemID,
			"use_safety": req.UseSafety,
			"success": success,
			"destroyed": destroyed,
			"new_money": newMoney,
			"error": err.Error(),
		})
		if errors.Is(err, helpers.ErrInsufficientMaterials) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": helpers.GetLocalizedMessage(c, "common.insufficientMaterials"),
				"money": newMoney,
			})
		} else if err.Error() == "not enough money for upgrade" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": helpers.GetLocalizedMessage(c, "errors.insufficientFunds"),
				"money": newMoney,
			})
		} else if err.Error() == "item is already at maximum upgrade level" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": helpers.GetLocalizedMessage(c, "item.maxUpgradeLevelReached"),
				"money": newMoney,
			})
		} else if err.Error() == "item does not belong to user" {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.forbidden")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": helpers.GetLocalizedMessage(c, "errors.serverError"),
				"money": newMoney,
			})
		}
		return
	}
	
	if success {
		// Get updated item details
		var updatedItem interface{}
		var newGrade int
		
		if req.ItemType == constants.ITEM_TYPE_WEAPON {
			var weapon models.UserWeaponItem
			if err := db.First(&weapon, req.UserItemID).Error; err == nil {
				newGrade = weapon.Grade
				updatedItem = weapon
			}
		} else if req.ItemType == constants.ITEM_TYPE_ARMOR {
			var armor models.UserArmorItem
			if err := db.First(&armor, req.UserItemID).Error; err == nil {
				newGrade = armor.Grade
				updatedItem = armor
			}
		} else if req.ItemType == constants.ITEM_TYPE_HELMET {
			var helmet models.UserHelmetItem
			if err := db.First(&helmet, req.UserItemID).Error; err == nil {
				newGrade = helmet.Grade
				updatedItem = helmet
			}
		}
		
		c.JSON(http.StatusOK, gin.H{
			"success":      true,
			"message":      fmt.Sprintf(helpers.GetLocalizedMessage(c, "item.upgradeSuccess"), newGrade),
			"updated_item": updatedItem,
			"grade":        newGrade,
			"money":        newMoney,
		})
	} else if destroyed {
		c.JSON(http.StatusOK, gin.H{
			"success":   false,
			"destroyed": true,
			"message":   helpers.GetLocalizedMessage(c, "item.upgradeFailedDestroyed"),
			"updated_item": nil,
			"money":     newMoney,
		})
	} else {
		// Get original item details to return
		var originalItem interface{}
		var currentGrade int
		
		if req.ItemType == constants.ITEM_TYPE_WEAPON {
			var weapon models.UserWeaponItem
			if err := db.First(&weapon, req.UserItemID).Error; err == nil {
				currentGrade = weapon.Grade
				originalItem = weapon
			}
		} else if req.ItemType == constants.ITEM_TYPE_ARMOR {
			var armor models.UserArmorItem
			if err := db.First(&armor, req.UserItemID).Error; err == nil {
				currentGrade = armor.Grade
				originalItem = armor
			}
		} else if req.ItemType == constants.ITEM_TYPE_HELMET {
			var helmet models.UserHelmetItem
			if err := db.First(&helmet, req.UserItemID).Error; err == nil {
				currentGrade = helmet.Grade
				originalItem = helmet
			}
		}
		
		c.JSON(http.StatusOK, gin.H{
			"success":   false,
			"destroyed": false,
			"message":   helpers.GetLocalizedMessage(c, "item.upgradeFailed"),
			"updated_item": originalItem,
			"grade": currentGrade,
			"money":     newMoney,
		})
	}
}

// GetItemUpgradeInfo returns information about upgrading an item
func GetItemUpgradeInfo(c *gin.Context, db *gorm.DB) {
	var req struct {
		UserItemID uint  `json:"user_item_id" binding:"required"`
		ItemType   uint8 `json:"item_type" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}
	
	// Get current user for bonus calculations
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}
	
	// Get user's upgrade chance boosts
	var userBoosts []float64
	
	// Get all pre-calculated bonuses (includes equipment, gang, and boost bonuses)
	userBonus := helpers.GetUserBonuses(db, user.ID)
	if userBonus.UpgradeChance > 0 {
		userBoosts = append(userBoosts, userBonus.UpgradeChance)
	}
	
	// Get information about the upgrade
	upgradeInfo, err := helpers.GetUpgradeInfo(db, req.ItemType, req.UserItemID, userBoosts...)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "item.notFound")})
		return
	}
	
	c.JSON(http.StatusOK, upgradeInfo)
}

func DeleteItem(c *gin.Context, db *gorm.DB) {
	var req struct {
		UserItemID uint  `json:"user_item_id" binding:"required"`
		ItemType   uint8 `json:"item_type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get User ID from context
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}
	
	// Get the item ID and check if equipped (for weapons/armor)
	var itemID uint16
	var deletedAmount uint32 = 1 // Default for weapons/armor which are always 1
	
	switch req.ItemType {
	case constants.ITEM_TYPE_WEAPON:
		var equipment models.UserWeaponItem
		if err := db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).First(&equipment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			}
			return
		}
		if equipment.IsEquipped {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "inventory.cannotDestroyEquipped")})
			return
		}
		itemID = equipment.ItemID

	case constants.ITEM_TYPE_HELMET:
		var equipment models.UserHelmetItem
		if err := db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).First(&equipment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			}
			return
		}
		if equipment.IsEquipped {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "inventory.cannotDestroyEquipped")})
			return
		}
		itemID = equipment.ItemID

	case constants.ITEM_TYPE_ARMOR:
		var equipment models.UserArmorItem
		if err := db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).First(&equipment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "erros.dbError")})
			}
			return
		}
		if equipment.IsEquipped {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "inventory.cannotDestroyEquipped")})
			return
		}
		itemID = equipment.ItemID

	default:
		// For other item types, get the item just to validate it exists and get itemID + amount
		var exists bool
		switch req.ItemType {
		case constants.ITEM_TYPE_CONSUMABLE:
			var item models.UserConsumableItem
			if err := db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).First(&item).Error; err == nil {
				exists = true
				itemID = item.ItemID
				deletedAmount = item.Amount
			}
		case constants.ITEM_TYPE_GOODS:
			var item models.UserGoodsItem
			if err := db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).First(&item).Error; err == nil {
				exists = true
				itemID = item.ItemID
				deletedAmount = item.Amount
			}
		case constants.ITEM_TYPE_MATERIAL:
			var item models.UserMaterialItem
			if err := db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).First(&item).Error; err == nil {
				exists = true
				itemID = item.ItemID
				deletedAmount = item.Amount
			}
		}
		
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
			return
		}
	}

	// Get base item data to extract MaterialsToYieldOnDestroy
	var materialsToYield []models.DbMaterialToCraft
	baseItem, err := helpers.GetItemByTypeAndID(req.ItemType, itemID)
	if err == nil {
		switch item := baseItem.(type) {
		case *models.DbGoodsItem:
			materialsToYield = item.MaterialsToYieldOnDestroy
		case *models.DbWeaponItem:
			materialsToYield = item.MaterialsToYieldOnDestroy
		case *models.DbArmorItem:
			materialsToYield = item.MaterialsToYieldOnDestroy
		case *models.DbHelmetItem:
			materialsToYield = item.MaterialsToYieldOnDestroy
		case *models.DbMaterialItem:
			materialsToYield = item.MaterialsToYieldOnDestroy
		}
	}

	// Perform the deletion
	var result *gorm.DB
	switch req.ItemType {
	case constants.ITEM_TYPE_CONSUMABLE:
		result = db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).Delete(&models.UserConsumableItem{})
	case constants.ITEM_TYPE_GOODS:
		result = db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).Delete(&models.UserGoodsItem{})
	case constants.ITEM_TYPE_WEAPON:
		result = db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).Delete(&models.UserWeaponItem{})
	case constants.ITEM_TYPE_ARMOR:
		result = db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).Delete(&models.UserArmorItem{})
	case constants.ITEM_TYPE_HELMET:
		result = db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).Delete(&models.UserHelmetItem{})
	case constants.ITEM_TYPE_MATERIAL:
		result = db.Where("id = ? AND user_id = ?", req.UserItemID, user.ID).Delete(&models.UserMaterialItem{})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "error.invalidType"), "item")})
		return
	}

	// Check for errors during delete
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.dbError")})
		return
	}

	// Add MaterialsToYieldOnDestroy to user's inventory if any
	if len(materialsToYield) > 0 {
		for _, material := range materialsToYield {
			// Multiply material yield by the amount of items being deleted
			totalMaterialAmount := uint16(uint32(material.Amount) * deletedAmount)
			if err := helpers.AddDefaultItemToUser(db, user.ID, user.Lang, constants.ITEM_TYPE_MATERIAL, material.ItemID, totalMaterialAmount); err != nil {
				// Log the error but don't fail the deletion - the item is already deleted
				helpers.LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Failed to add material yield after item destruction", map[string]interface{}{
					"action": "DestroyItem",
					"user_id": user.ID,
					"destroyed_item_type": req.ItemType,
					"destroyed_item_id": req.UserItemID,
					"material_id": material.ItemID,
					"material_amount": totalMaterialAmount,
					"error": err.Error(),
				})
			}
		}
	}

	// Return success
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "inventory.itemDestroyed")})
}

func FindPropertyToSellItem(c *gin.Context, db *gorm.DB) {
	var req struct {
		ItemID uint  `json:"item_id" binding:"required"`
		ItemType   uint8 `json:"item_type" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check if item is weapon, armor, or helmet - these need a weapon dealer
	if req.ItemType == constants.ITEM_TYPE_WEAPON || req.ItemType == constants.ITEM_TYPE_ARMOR || req.ItemType == constants.ITEM_TYPE_HELMET {
		// First check if there's a weapon dealer in the current street
		var weaponDealers []models.UserProperty
		if err := db.Where(
			"type = ? AND location_x = ? AND location_y = ?",
			constants.PROPERTY_TYPE_WEAPON_DEALER,
			user.LocationX,
			user.LocationY,
		).Find(&weaponDealers).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// If weapon dealer exists in current street, return its ID
		if len(weaponDealers) > 0 {
			c.JSON(http.StatusOK, gin.H{"property_id": weaponDealers[0].ID})
			return
		}

		// No weapon dealer in this street, direct user to specific locations
		c.JSON(http.StatusNotFound, gin.H{
			"error": helpers.GetLocalizedMessage(c, "property.noWeaponDealer"),
		})
		return
	}

	// For other item types, check shops as before
	var shops []models.UserProperty
	if err := db.Preload("PublicItems").Preload("UserSpecificItems").
		Where("type = ? AND location_x = ? AND location_y = ? AND user_id != ?",
			constants.PROPERTY_TYPE_SHOP,
			user.LocationX,
			user.LocationY,
			user.ID).
		Find(&shops).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	for _, shop := range shops {
		// Check Public Items
		for _, publicItem := range shop.PublicItems {
			if publicItem.ItemID == uint16(req.ItemID) && publicItem.Type == req.ItemType && publicItem.BuyPrice > 0 {
				c.JSON(http.StatusOK, gin.H{"property_id": shop.ID})
				return
			}
		}

		// Check User Specific Items
		for _, userSpecificItem := range shop.UserSpecificItems {
			if userSpecificItem.UserID == user.ID && userSpecificItem.ItemID == uint16(req.ItemID) && userSpecificItem.Type == req.ItemType && userSpecificItem.BuyPrice > 0 {
				c.JSON(http.StatusOK, gin.H{"property_id": shop.ID})
				return
			}
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.noShopBuysItem")})
}

func GetRequiredMaterialsToRepairItem(c *gin.Context, db *gorm.DB) {
	var req struct {
		ItemID     uint16 `json:"item_id" binding:"required"`      // Base Item ID from constants (e.g., constants.Material_1_ScrapMetal)
		UserItemID uint   `json:"user_item_id" binding:"required"` // ID of the user's specific item instance (e.g., user_weapon_items.id)
		ItemType   uint8  `json:"item_type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// 1. Fetch base item definition
	baseItemDefinition, err := helpers.GetItemByTypeAndID(req.ItemType, req.ItemID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	var baseRequiredMaterials []models.DbMaterialToCraft

	switch def := baseItemDefinition.(type) {
	case *models.DbWeaponItem:
		baseRequiredMaterials = def.RequiredMaterialsToRepair
	case *models.DbArmorItem:
		baseRequiredMaterials = def.RequiredMaterialsToRepair
	case *models.DbHelmetItem:
		baseRequiredMaterials = def.RequiredMaterialsToRepair
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid item type definition encountered after fetch."})
		return
	}

	if len(baseRequiredMaterials) == 0 {
		c.JSON(http.StatusOK, gin.H{"required_materials_to_repair": []helpers.UpgradeRequiredMaterialInfo{}}) // Empty list if no materials are defined for repair
		return
	}

	// 2. Fetch user's specific item to get its grade
	var itemGrade int
	var actualBaseItemID uint16 // To verify against req.ItemID

	switch req.ItemType {
	case constants.ITEM_TYPE_WEAPON:
		var userWeapon models.UserWeaponItem
		if errDb := db.First(&userWeapon, req.UserItemID).Error; errDb != nil {
			if errors.Is(errDb, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("User weapon with ID %d not found.", req.UserItemID)})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user weapon details."})
			}
			return
		}
		itemGrade = userWeapon.Grade
		actualBaseItemID = userWeapon.ItemID
	case constants.ITEM_TYPE_ARMOR:
		var userArmor models.UserArmorItem
		if errDb := db.First(&userArmor, req.UserItemID).Error; errDb != nil {
			if errors.Is(errDb, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("User armor with ID %d not found.", req.UserItemID)})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user armor details."})
			}
			return
		}
		itemGrade = userArmor.Grade
		actualBaseItemID = userArmor.ItemID
	case constants.ITEM_TYPE_HELMET:
		var userHelmet models.UserHelmetItem
		if errDb := db.First(&userHelmet, req.UserItemID).Error; errDb != nil {
			if errors.Is(errDb, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("User helmet with ID %d not found.", req.UserItemID)})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user helmet details."})
			}
			return
		}
		itemGrade = userHelmet.Grade
		actualBaseItemID = userHelmet.ItemID
	default:
		// This should ideally be caught by GetItemByTypeAndID if item types are restricted there.
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidItemType")})
		return
	}

	// Verify that the UserItem's base ID matches the requested base ItemID
	if actualBaseItemID != req.ItemID {
		c.JSON(http.StatusBadRequest, 
			gin.H{"error": fmt.Sprintf("User item (ID: %d, Base ID: %d) does not correspond to the requested base item ID %d.", 
				req.UserItemID, actualBaseItemID, req.ItemID)}) 
		return
	}

	// 3. Adjust material amounts based on grade
	materialsForResponse := make([]helpers.UpgradeRequiredMaterialInfo, 0, len(baseRequiredMaterials))
	for _, baseMat := range baseRequiredMaterials {
		// Grade is 0-indexed. Grade 0 item: (0+1)*Amount = 1*Amount. Grade 1 item: (1+1)*Amount = 2*Amount.
		// If an item somehow has a negative grade, this will use 1x amount to prevent issues.
		multiplier := uint(1) 
		if itemGrade >= 0 {
		    // Calculate effective grade multiplier: increases every 2 levels.
		    multiplier = uint((itemGrade / 2) + 1)
		}
		adjustedAmount := uint(baseMat.Amount) * multiplier // Cast baseMat.Amount to uint
		
		materialsForResponse = append(materialsForResponse, helpers.UpgradeRequiredMaterialInfo{
			ItemID: baseMat.ItemID,
			Amount: adjustedAmount,
		})
	}

	c.JSON(http.StatusOK, gin.H{"required_materials_to_repair": materialsForResponse})
}

func RepairItem(c *gin.Context, db *gorm.DB) {
	var req struct {
		UserItemID uint  `json:"user_item_id" binding:"required"`
		ItemType   uint8 `json:"item_type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Only allow repairing weapons, armor, and helmets
	if req.ItemType != constants.ITEM_TYPE_WEAPON && req.ItemType != constants.ITEM_TYPE_ARMOR && req.ItemType != constants.ITEM_TYPE_HELMET {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidItemType")})
		return
	}

	var itemGrade int
	var baseItemID uint16
	var userItemInstance interface{}

	txErr := db.Transaction(func(tx *gorm.DB) error {
		// Fetch user's specific item to get its grade and base ItemID
		switch req.ItemType {
		case constants.ITEM_TYPE_WEAPON:
			var userWeapon models.UserWeaponItem
			if errDb := tx.First(&userWeapon, req.UserItemID).Error; errDb != nil {
				if errors.Is(errDb, gorm.ErrRecordNotFound) {
					return fmt.Errorf("user weapon with ID %d not found", req.UserItemID)
				}
				return fmt.Errorf("failed to fetch user weapon details: %w", errDb)
			}
			if userWeapon.UserID != user.ID {
				return errors.New("item does not belong to user")
			}
			itemGrade = userWeapon.Grade
			baseItemID = userWeapon.ItemID
			userItemInstance = &userWeapon // Store pointer for potential later use (e.g. updating durability)
		case constants.ITEM_TYPE_ARMOR:
			var userArmor models.UserArmorItem
			if errDb := tx.First(&userArmor, req.UserItemID).Error; errDb != nil {
				if errors.Is(errDb, gorm.ErrRecordNotFound) {
					return fmt.Errorf("user armor with ID %d not found", req.UserItemID)
				}
				return fmt.Errorf("failed to fetch user armor details: %w", errDb)
			}
			if userArmor.UserID != user.ID {
				return errors.New("item does not belong to user")
			}
			itemGrade = userArmor.Grade
			baseItemID = userArmor.ItemID
			userItemInstance = &userArmor // Store pointer for potential later use
		case constants.ITEM_TYPE_HELMET:
			var userHelmet models.UserHelmetItem
			if errDb := tx.First(&userHelmet, req.UserItemID).Error; errDb != nil {
				if errors.Is(errDb, gorm.ErrRecordNotFound) {
					return fmt.Errorf("user helmet with ID %d not found", req.UserItemID)
				}
				return fmt.Errorf("failed to fetch user helmet details: %w", errDb)
			}
			if userHelmet.UserID != user.ID {
				return errors.New("item does not belong to user")
			}
			itemGrade = userHelmet.Grade
			baseItemID = userHelmet.ItemID
			userItemInstance = &userHelmet // Store pointer for potential later use
		default:
			// Should have been caught earlier, but good for robustness
			return errors.New("invalid item type for repair")
		}

		_ = userItemInstance // Silences unused variable warning until actual repair logic is implemented

		// Fetch base item definition
		baseItemDefinition, err := helpers.GetItemByTypeAndID(req.ItemType, baseItemID)
		if err != nil {
			return fmt.Errorf("failed to get base item definition for item type %d, id %d: %w", req.ItemType, baseItemID, err)
		}

		// Check and deduct materials
		err = helpers.CheckAndDeductRepairMaterials(tx, user, req.ItemType, baseItemID, itemGrade, baseItemDefinition)
		if err != nil {
			return err // Propagate error (e.g., ErrRepairRequiresMaterialsNotMet or other internal errors)
		}

		// --- Actual repair logic: Set durability to 100 ---
		switch item := userItemInstance.(type) {
		case *models.UserWeaponItem:
			item.Durability = 100 // Assuming Durability is a field (e.g., float64 or int)
			if err := tx.Save(item).Error; err != nil {
				return fmt.Errorf("failed to update weapon durability after repair: %w", err)
			}
		case *models.UserArmorItem:
			item.Durability = 100 // Assuming Durability is a field
			if err := tx.Save(item).Error; err != nil {
				return fmt.Errorf("failed to update armor durability after repair: %w", err)
			}
		case *models.UserHelmetItem:
			item.Durability = 100 // Assuming Durability is a field
			if err := tx.Save(item).Error; err != nil {
				return fmt.Errorf("failed to update helmet durability after repair: %w", err)
			}
		default:
			// This should not be reached if userItemInstance was set correctly
			return fmt.Errorf("unexpected item type %T for durability update", userItemInstance)
		}
		// --- End of repair logic ---

		return nil // Transaction success
	})

	if txErr != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Item repair transaction failed", map[string]interface{}{
			"action": "RepairItem",
			"user_id": user.ID,
			"item_type": req.ItemType,
			"user_item_id": req.UserItemID,
			"error": txErr.Error(),
		})
		if errors.Is(txErr, helpers.ErrInsufficientMaterials) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": helpers.GetLocalizedMessage(c, "common.insufficientMaterials"), // Assuming you'll add this localization key
			})
		} else if txErr.Error() == "item does not belong to user" {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.forbidden")})
		} else if strings.Contains(txErr.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "item.notFound")}) 
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": helpers.GetLocalizedMessage(c, "errors.serverError"),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "item.repairSuccess"), // Assuming you'll add this localization key
		// Optionally return the updated item or user money if repair has a cost
	})
}

func ReRollItemProperties(c *gin.Context, db *gorm.DB) {
	var req struct {
		UserItemID uint  `json:"user_item_id" binding:"required"`
		ItemType   uint8 `json:"item_type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return
	}

	// Reroll the item properties using helper function
	newProperties, shadowCoinCost, err := helpers.RerollItemProperties(db, user, req.UserItemID, req.ItemType)
	if err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Item property reroll failed", map[string]interface{}{
			"user_id":      user.ID,
			"user_item_id": req.UserItemID,
			"item_type":    req.ItemType,
			"error":        err.Error(),
		})

		if err.Error() == constants.ERROR_ITEM_NOT_FOUND {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "item.notFound")})
		} else if err.Error() == constants.ERROR_ITEM_NOT_OWNED {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.forbidden")})
		} else if err.Error() == constants.ERROR_INSUFFICIENT_SHADOW_COINS {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": helpers.GetLocalizedMessage(c, "common.insufficientShadowCoins")})
		} else if err.Error() == constants.ERROR_UNSUPPORTED_ITEM_TYPE {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unsupportedItemType")})
		} else if err.Error() == constants.ERROR_NO_PROPERTIES_TO_REROLL {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "item.noPropertiesToReroll")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		}
		return
	}

	helpers.LogInfo(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Item properties rerolled successfully", map[string]interface{}{
		"user_id":         user.ID,
		"user_item_id":    req.UserItemID,
		"item_type":       req.ItemType,
		"shadow_coin_cost": shadowCoinCost,
		"new_properties":  newProperties,
	})

	c.JSON(http.StatusOK, gin.H{
		"message":         helpers.GetLocalizedMessage(c, "item.rerollSuccess"),
		"new_properties":  newProperties,
		"shadow_coin_cost": shadowCoinCost,
	})
}

func GetReRollCost(c *gin.Context, db *gorm.DB) {
	var req struct {
		UserItemID uint  `json:"user_item_id" binding:"required"`
		ItemType   uint8 `json:"item_type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return
	}

	// Get reroll cost for the item
	cost, err := helpers.GetRerollCostForItem(db, user, req.UserItemID, req.ItemType)
	if err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_ITEM_UPGRADE, "Failed to get reroll cost", map[string]interface{}{
			"user_id":      user.ID,
			"user_item_id": req.UserItemID,
			"item_type":    req.ItemType,
			"error":        err.Error(),
		})

		if err.Error() == constants.ERROR_ITEM_NOT_FOUND {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "item.notFound")})
		} else if err.Error() == constants.ERROR_UNSUPPORTED_ITEM_TYPE {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unsupportedItemType")})
		} else if err.Error() == constants.ERROR_NO_PROPERTIES_TO_REROLL {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "item.noPropertiesToReroll")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"shadow_coin_cost":   cost,
		"user_shadow_coins":  user.ShadowCoin,
		"can_afford":         user.ShadowCoin >= cost,
	})
}