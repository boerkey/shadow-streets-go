package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
)

func GetPriceFromDealer(c *gin.Context, db *gorm.DB) {
	var req struct {
		UserItemID uint  `json:"user_item_id" binding:"required"`
		Type       uint8 `json:"type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from token
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "common.userNotFound")})
		return
	}
	userID := user.ID

	// Fetch UserBonuses
	var userBonuses models.UserBonuses
	db.Where("user_id = ?", userID).First(&userBonuses) // Error handling can be added if UserBonuses might not exist

	var money float64
	var shadowCoins float64

	// Handle different item types
	switch req.Type {
	case constants.ITEM_TYPE_WEAPON:
		var item models.UserWeaponItem
		if err := db.Where("id = ? AND user_id = ?", req.UserItemID, userID).First(&item).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "item.notFound")})
			return
		}
		money, shadowCoins = helpers.CalculateSellingPrice(db, &item)
		// Apply trade efficiency bonus to money
		money = helpers.ApplyTradeEfficiencyToPrice(money, userBonuses.TradeEfficiency)
		
	case constants.ITEM_TYPE_ARMOR:
		var item models.UserArmorItem
		if err := db.Where("id = ? AND user_id = ?", req.UserItemID, userID).First(&item).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "item.notFound")})
			return
		}
		money, shadowCoins = helpers.CalculateSellingPrice(db, &item)
		// Apply trade efficiency bonus to money
		money = helpers.ApplyTradeEfficiencyToPrice(money, userBonuses.TradeEfficiency)
		
	case constants.ITEM_TYPE_HELMET:
		var item models.UserHelmetItem
		if err := db.Where("id = ? AND user_id = ?", req.UserItemID, userID).First(&item).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "item.notFound")})
			return
		}
		money, shadowCoins = helpers.CalculateSellingPrice(db, &item)
		// Apply trade efficiency bonus to money
		money = helpers.ApplyTradeEfficiencyToPrice(money, userBonuses.TradeEfficiency)
		
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "weaponDealer.invalidItemType")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"money":       money,
		"shadow_coin": shadowCoins,
	})
}

func SellItemToDealer(c *gin.Context, db *gorm.DB) {
	var req struct {
		Items []struct {
			UserItemID uint  `json:"user_item_id" binding:"required"`
			Type       uint8 `json:"type" binding:"required"`
		} `json:"items" binding:"required,dive"` // dive is for validating each element in the slice
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "common.userNotFound")})
		return
	}
	userID := user.ID

	var userBonuses models.UserBonuses
	db.Where("user_id = ?", userID).First(&userBonuses)

	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
	}()

	totalMoney := 0.0
	totalShadowCoins := 0.0

	for _, itemToSell := range req.Items {
		switch itemToSell.Type {
		case constants.ITEM_TYPE_WEAPON:
			var item models.UserWeaponItem
			if err := tx.Where("id = ? AND user_id = ?", itemToSell.UserItemID, userID).First(&item).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "item.notFoundSpecific"), itemToSell.UserItemID)})
				return
			}

			if item.IsEquipped {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "weaponDealer.cannotSellEquippedSpecific"), item.Name)})
				return
			}

			money, shadowCoins := helpers.CalculateSellingPrice(tx, &item)
			money = helpers.ApplyTradeEfficiencyToPrice(money, userBonuses.TradeEfficiency)

			totalMoney += money
			totalShadowCoins += shadowCoins

			if err := tx.Delete(&item).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
				return
			}
		case constants.ITEM_TYPE_ARMOR:
			var item models.UserArmorItem
			if err := tx.Where("id = ? AND user_id = ?", itemToSell.UserItemID, userID).First(&item).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "item.notFoundSpecific"), itemToSell.UserItemID)})
				return
			}

			if item.IsEquipped {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "weaponDealer.cannotSellEquippedSpecific"), item.Name)})
				return
			}

			money, shadowCoins := helpers.CalculateSellingPrice(tx, &item)
			money = helpers.ApplyTradeEfficiencyToPrice(money, userBonuses.TradeEfficiency)

			totalMoney += money
			totalShadowCoins += shadowCoins

			if err := tx.Delete(&item).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
				return
			}
		case constants.ITEM_TYPE_HELMET:
			var item models.UserHelmetItem
			if err := tx.Where("id = ? AND user_id = ?", itemToSell.UserItemID, userID).First(&item).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "item.notFoundSpecific"), itemToSell.UserItemID)})
				return
			}

			if item.IsEquipped {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "weaponDealer.cannotSellEquippedSpecific"), item.Name)})
				return
			}

			money, shadowCoins := helpers.CalculateSellingPrice(tx, &item)
			money = helpers.ApplyTradeEfficiencyToPrice(money, userBonuses.TradeEfficiency)

			totalMoney += money
			totalShadowCoins += shadowCoins

			if err := tx.Delete(&item).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
				return
			}
		default:
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "errors.invalidItemTypeSpecific"), itemToSell.Type, itemToSell.UserItemID)})
			return
		}
	}

	user.Money += totalMoney
	user.ShadowCoin += totalShadowCoins
	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToUpdateUserBalance")})
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionCommitError")})
		return
	}

	message := helpers.GetLocalizedMessageFromUser(user.Lang, "weaponDealer.itemsSold")
	formattedMessage := fmt.Sprintf(message, totalMoney, totalShadowCoins)

	c.JSON(http.StatusOK, gin.H{
		"message":             formattedMessage,
		"money_gained":        totalMoney,
		"shadow_coins_gained": totalShadowCoins,
	})
}

func DisassembleItems(c *gin.Context, db *gorm.DB) {
	var req struct {
		Items []struct {
			UserItemID uint  `json:"user_item_id" binding:"required"`
			Type       uint8 `json:"type" binding:"required"`
		} `json:"items" binding:"required,dive"` // dive is for validating each element in the slice
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "common.userNotFound")})
		return
	}
	userID := user.ID

	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
	}()

	// Track all materials to yield
	materialYields := make(map[uint16]uint32) // itemID -> total amount

	for _, itemToDisassemble := range req.Items {
		// Get the item ID and check if equipped (for weapons/armor)
		var itemID uint16
		var deletedAmount uint32 = 1 // Default for weapons/armor which are always 1
		
		switch itemToDisassemble.Type {
		case constants.ITEM_TYPE_WEAPON:
			var equipment models.UserWeaponItem
			if err := tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).First(&equipment).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "item.notFoundSpecific"), itemToDisassemble.UserItemID)})
				return
			}
			if equipment.IsEquipped {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "weaponDealer.cannotSellEquippedSpecific"), equipment.Name)})
				return
			}
			itemID = equipment.ItemID

		case constants.ITEM_TYPE_ARMOR:
			var equipment models.UserArmorItem
			if err := tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).First(&equipment).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "item.notFoundSpecific"), itemToDisassemble.UserItemID)})
				return
			}
			if equipment.IsEquipped {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "weaponDealer.cannotSellEquippedSpecific"), equipment.Name)})
				return
			}
			itemID = equipment.ItemID

		case constants.ITEM_TYPE_HELMET:
			var equipment models.UserHelmetItem
			if err := tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).First(&equipment).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "item.notFoundSpecific"), itemToDisassemble.UserItemID)})
				return
			}
			if equipment.IsEquipped {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "weaponDealer.cannotSellEquippedSpecific"), equipment.Name)})
				return
			}
			itemID = equipment.ItemID

		default:
			// For other item types, get the item just to validate it exists and get itemID + amount
			var exists bool
			switch itemToDisassemble.Type {
			case constants.ITEM_TYPE_CONSUMABLE:
				var item models.UserConsumableItem
				if err := tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).First(&item).Error; err == nil {
					exists = true
					itemID = item.ItemID
					deletedAmount = item.Amount
				}
			case constants.ITEM_TYPE_GOODS:
				var item models.UserGoodsItem
				if err := tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).First(&item).Error; err == nil {
					exists = true
					itemID = item.ItemID
					deletedAmount = item.Amount
				}
			case constants.ITEM_TYPE_MATERIAL:
				var item models.UserMaterialItem
				if err := tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).First(&item).Error; err == nil {
					exists = true
					itemID = item.ItemID
					deletedAmount = item.Amount
				}
			}
			
			if !exists {
				tx.Rollback()
				c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "item.notFoundSpecific"), itemToDisassemble.UserItemID)})
				return
			}
		}

		// Get base item data to extract MaterialsToYieldOnDestroy
		var materialsToYield []models.DbMaterialToCraft
		baseItem, err := helpers.GetItemByTypeAndID(itemToDisassemble.Type, itemID)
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
		switch itemToDisassemble.Type {
		case constants.ITEM_TYPE_CONSUMABLE:
			result = tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).Delete(&models.UserConsumableItem{})
		case constants.ITEM_TYPE_GOODS:
			result = tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).Delete(&models.UserGoodsItem{})
		case constants.ITEM_TYPE_WEAPON:
			result = tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).Delete(&models.UserWeaponItem{})
		case constants.ITEM_TYPE_ARMOR:
			result = tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).Delete(&models.UserArmorItem{})
		case constants.ITEM_TYPE_HELMET:
			result = tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).Delete(&models.UserHelmetItem{})
		case constants.ITEM_TYPE_MATERIAL:
			result = tx.Where("id = ? AND user_id = ?", itemToDisassemble.UserItemID, userID).Delete(&models.UserMaterialItem{})
		default:
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "errors.invalidItemTypeSpecific"), itemToDisassemble.Type, itemToDisassemble.UserItemID)})
			return
		}

		// Check for errors during delete
		if result.Error != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// Accumulate MaterialsToYieldOnDestroy
		if len(materialsToYield) > 0 {
			for _, material := range materialsToYield {
				// Multiply material yield by the amount of items being deleted
				totalMaterialAmount := uint32(material.Amount) * deletedAmount
				materialYields[material.ItemID] += totalMaterialAmount
			}
		}
	}

	// Add all accumulated materials to user's inventory
	for materialItemID, totalAmount := range materialYields {
		if err := helpers.AddDefaultItemToUser(tx, userID, user.Lang, constants.ITEM_TYPE_MATERIAL, materialItemID, uint16(totalAmount)); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionCommitError")})
		return
	}

	// Return success
	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "inventory.itemsDisassembled"),
		"materials_gained": len(materialYields),
	})
}	