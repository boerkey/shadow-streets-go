package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductionItemRequest struct {
	PropertyID uint   `json:"property_id" binding:"required"`
	ItemID     uint16 `json:"item_id" binding:"required"`
	ItemType   uint8  `json:"item_type" binding:"required,gte=0"`
}

func GetPropertyItemProductionList(c *gin.Context, db *gorm.DB) {
	propertyIDStr := c.Query("property_id")
	if propertyIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	propertyIDUint64, err := strconv.ParseUint(propertyIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}
	propertyID := uint(propertyIDUint64)

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", propertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	var productions []models.PropertyItemProduction
	if err := db.Where("property_id = ?", propertyID).Find(&productions).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			productions = []models.PropertyItemProduction{}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	helpers.CheckAndUpdateAllProductionItemTimers(db, propertyID, false)

	// Fetch the property to get the owner's UserID
	var propertyOwner models.UserProperty
	if err := db.First(&propertyOwner, propertyID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch property details"})
		return
	}

	// Fetch the property owner to calculate their production speed bonus
	var propertyOwnerUser models.User
	if err := db.First(&propertyOwnerUser, propertyOwner.UserID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch property owner details"})
		return
	}

	productionSpeedBonus := helpers.GetEffectiveProductionSpeed(db, &propertyOwnerUser)
	effectiveCycleTimeForDisplay, productionSpeedBonus := helpers.CalculateEffectiveProductionCycleDuration(constants.PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER, productionSpeedBonus)
	eachProductionCycleAsSeconds := int(effectiveCycleTimeForDisplay.Seconds())

	var responseProductions []map[string]interface{} = make([]map[string]interface{}, 0)
	for _, prod := range productions {
		var productionCost float64 = 0
		endInSeconds := helpers.GetTimeDifferenceWithNowAsSeconds(prod.ProductionEndAt)
		itemData, err := helpers.GetItemByTypeAndID(prod.ItemType, prod.ItemID)
		if err != nil {
			continue
		}

		switch item := itemData.(type) {
		case *models.DbConsumableItem:
			productionCost = item.ProductionCost
		case *models.DbGoodsItem:
		case *models.DbWeaponItem:
		case *models.DbArmorItem:
		}

		responseProductions = append(responseProductions, map[string]interface{}{
			"id":                       prod.ID,
			"status":                   prod.Status,
			"property_id":              prod.PropertyID,
			"item_type":                prod.ItemType,
			"item_id":                  prod.ItemID,
			"production_cost":          helpers.GetFinalProductionCost(db, propertyID, user.ID, productionCost),
			"produced_amount":          prod.ProducedAmount,
			"production_end_at":        prod.ProductionEndAt,
			"production_end_as_second": endInSeconds,
			"created_at":               prod.CreatedAt,
			"updated_at":               prod.UpdatedAt,
		})
	}

	maxProductionLimit := helpers.GetProductionSiteMaxProductionLimitPerItem(db, propertyID)

	c.JSON(http.StatusOK,
		gin.H{
			"productions":                      responseProductions,
			"max_production_limit":             maxProductionLimit,
			"each_production_cycle_as_seconds": eachProductionCycleAsSeconds,
		},
	)
}

func AddItemToProduction(c *gin.Context, db *gorm.DB) {
	fmt.Println("[AddItemToProduction DEBUG] Starting function")
	var req ProductionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", req.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	var productions []models.PropertyItemProduction
	if err := db.Where("property_id = ?", req.PropertyID).Find(&productions).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			productions = []models.PropertyItemProduction{}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	// Check if this item is already in production (even if paused)
	var existingProduction models.PropertyItemProduction
	err = db.Where("property_id = ? AND item_type = ? AND item_id = ?", req.PropertyID, req.ItemType, req.ItemID).First(&existingProduction).Error
	if err == nil {
		// If it already exists, update the status to active
		existingProduction.Status = constants.PRODUCTION_STATUS_ACTIVE
		if err := db.Save(&existingProduction).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.productionResumed")})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// If there's another error
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// If not found, check max allowed production amount before creating new
	maxAllowedProductionAmount := helpers.GetProductionSiteMaxAllowedItemAmount(db, req.PropertyID)
	productionCount := len(productions)
	if productionCount >= int(maxAllowedProductionAmount) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.productionMaxAllowedAmountReached")})
		return
	}

	// First, get the user's current production speed bonus
	productionSpeedBonus := helpers.GetEffectiveProductionSpeed(db, user)
	// Then, use this bonus to calculate the effective initial cycle duration and get the capped bonus value
	effectiveInitialCycleDuration, productionSpeedBonus := helpers.CalculateEffectiveProductionCycleDuration(constants.PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER, productionSpeedBonus)

	// The actual ProductionEndAt for a new item should be Now + effective duration + buffer
	// The buffer is added to give a small delay before the first production cycle check happens,
	initialProductionEndAt := time.Now().Add(effectiveInitialCycleDuration).Add(time.Second * 5)

	newProduction := models.PropertyItemProduction{
		PropertyID: req.PropertyID,
		ItemType:   req.ItemType,
		ItemID:     req.ItemID,
		Status:     constants.PRODUCTION_STATUS_ACTIVE,
		ProductionEndAt: initialProductionEndAt, // Use calculated end time
	}

	if err := db.Create(&newProduction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.productionStarted")})
}

func StopItemProduction(c *gin.Context, db *gorm.DB) {
	var req ProductionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", req.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	var production models.PropertyItemProduction
	if err := db.Where("property_id = ? AND item_type = ? AND item_id = ?", req.PropertyID, req.ItemType, req.ItemID).First(&production).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.productionNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	production.Status = constants.PRODUCTION_STATUS_PASSIVE
	if err := db.Save(&production).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.productionStopped") })
}

func RemoveItemFromProduction(c *gin.Context, db *gorm.DB) {
	var req ProductionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", req.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	// First check if the production exists
	var production models.PropertyItemProduction
	if err := db.Where("property_id = ? AND item_type = ? AND item_id = ?", req.PropertyID, req.ItemType, req.ItemID).First(&production).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.productionNotFound")})
		return
	}

	// Start a new transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// If the item has a produced amount, add it back to the user's inventory
	if production.ProducedAmount > 0 {
		if err := helpers.AddDefaultItemToUser(tx, user.ID, user.Lang, production.ItemType, production.ItemID, production.ProducedAmount); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	// Then delete it
	if err := tx.Delete(&production).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback() // Rollback on commit error as well
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.productionRemoved")})
}

func TakeProducedItem(c *gin.Context, db *gorm.DB) {
	var req ProductionItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", req.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	var production models.PropertyItemProduction
	if err := db.Where("property_id = ? AND item_type = ? AND item_id = ?", req.PropertyID, req.ItemType, req.ItemID).First(&production).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.productionNotFound")})
		return
	}

	if production.ProducedAmount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.noProducedItem")})
		return
	}

	if err := helpers.AddDefaultItemToUser(db, user.ID, user.Lang, production.ItemType, production.ItemID, production.ProducedAmount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	production.ProducedAmount = 0
	production.Status = constants.PRODUCTION_STATUS_ACTIVE
	if err := db.Save(&production).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.itemTakenFromProduction")})
}

func TakeAllProducedItems(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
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

	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", req.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}
	
	// Find all productions with items ready to take
	var productions []models.PropertyItemProduction
	if err := db.Where("property_id = ? AND produced_amount > 0", req.PropertyID).Find(&productions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if len(productions) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.noProducedItems")})
		return
	}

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

	// Track items taken for response
	itemsTaken := make([]map[string]interface{}, 0)

	// Process each production
	for _, production := range productions {
		// Add items to user inventory
		if err := helpers.AddDefaultItemToUser(tx, user.ID, user.Lang, production.ItemType, production.ItemID, production.ProducedAmount); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Track what was taken
		itemsTaken = append(itemsTaken, map[string]interface{}{
			"item_type": production.ItemType,
			"item_id":   production.ItemID,
			"amount":    production.ProducedAmount,
		})

		// Reset production
		production.ProducedAmount = 0
		production.Status = constants.PRODUCTION_STATUS_ACTIVE
		if err := tx.Save(&production).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionCommitError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     helpers.GetLocalizedMessage(c, "property.allItemsTakenFromProduction"),
	})
} 