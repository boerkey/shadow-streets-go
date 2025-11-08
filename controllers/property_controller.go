package controllers

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// GetProperties retrieves properties at the user's current coordinates within a specific building.
func GetProperties(c *gin.Context, db *gorm.DB) {
	// Retrieve building ID (location_b) from query parameters
	buildingID, err := strconv.Atoi(c.Query("location_b"))
	if err != nil || buildingID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "unauthorized")})
		return
	}

		// Check if there is an active group fight in the user's current street.
	// If a fight is ongoing, property access is locked to prevent interference.
	isFightActive, err := helpers.HasActiveFightAtLocation(db, int(user.LocationX), int(user.LocationY))
	if err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Error checking for active group fight", map[string]interface{}{
			"action": "GetProperties",
			"user_id": user.ID,
			"location_x": user.LocationX,
			"location_y": user.LocationY,
			"error": err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}
	if isFightActive {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.propertiesLocked")})
		return
	}


	// Extract user's current location (x, y)
	userLocationX := user.LocationX
	userLocationY := user.LocationY

	helpers.UpdateStoryQuest(db, constants.Story_Quest1_GetMoneyFromBilly, user.ID)
	helpers.UpdateStoryQuest(db, constants.Story_Quest2_GetSuppliesFromBilly, user.ID)

	// Define a slice to hold the result
	var properties []models.UserProperty

	// Get user's OS from header
	userOS := c.GetHeader("os")

	// Calculate 1 week ago timestamp for AFK filtering
	oneWeekAgo := time.Now().AddDate(0, 0, -7)

	// Query properties by location_x, location_y, and location_b (building_id)
	// Join with users table to filter out properties owned by AFK users (1+ week inactive)
	// But keep system properties (user_id = 1) regardless of activity
	if err := db.Select("user_properties.id, user_properties.user_id, user_properties.status, user_properties.health, user_properties.name, user_properties.type, user_properties.location_x, user_properties.location_y, user_properties.location_b, user_properties.location_f, user_properties.sale_price, user_properties.maintenance_cost").
		Table("user_properties").
		Joins("LEFT JOIN users ON user_properties.user_id = users.id").
		Where("user_properties.location_x = ? AND user_properties.location_y = ? AND user_properties.location_b = ?", userLocationX, userLocationY, buildingID).
		Where("user_properties.user_id = ? OR users.last_activity >= ?", constants.SYSTEM_USER_ID, oneWeekAgo).
		Find(&properties).Error; err != nil {

		helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Error retrieving properties for building", map[string]interface{}{
			"action": "GetProperties",
			"building_id": buildingID,
			"location_x": userLocationX,
			"location_y": userLocationY,
			"error": err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Filter out Casino properties for iOS users
	if userOS == "ios" {
		var filteredProperties []models.UserProperty
		for _, property := range properties {
			if property.Type != constants.PROPERTY_TYPE_CASINO {
				filteredProperties = append(filteredProperties, property)
			}
		}
		properties = filteredProperties
	}

	// Return the list of properties (empty array if none found)
	c.JSON(http.StatusOK, gin.H{"properties": properties})
}

func GetPropertyDetails(c *gin.Context, db *gorm.DB) {
	// Retrieve property_id from query parameters
	propertyID, err := strconv.Atoi(c.Query("property_id")) // ✅ Query parameter handling
	if err != nil || propertyID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}

	// Define a variable to hold the property details
	var property models.UserProperty

	// Get the user from context (middleware already extracted it)
	user, err := helpers.GetUser(c, db)
	if err != nil {
		// If GetUser returns an error, it likely already sent a JSON response.
		// Log the error and return to stop execution.
		helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Error getting user in GetPropertyDetails", map[string]interface{}{
			"action": "GetPropertyDetails",
			"property_id": propertyID,
			"error": err.Error(),
		})
		return // Stop processing the request
	}
	// Add an explicit check for nil user, just in case GetUser logic changes
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "unauthorized")})
		return
	}

	// Fetch the property with all related data
	if err := db.
		Preload("PrivateItems").
		Preload("PublicItems").
		Preload("UserSpecificItems").
		Preload("Visitors").  // Include all visitors (both bots and real players)
		Preload("Upgrades").
		Where("id = ?", propertyID).
		First(&property).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.notFound")})
			return
		}

		helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Error retrieving property with ID", map[string]interface{}{
			"action": "GetPropertyDetails",
			"property_id": propertyID,
			"error": err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	helpers.AddUserToPropertyVisitors(db, user.ID, uint(propertyID))
	if property.UserID == constants.SYSTEM_USER_ID && property.Type == constants.PROPERTY_TYPE_SHOP {
		helpers.GenerateUserSpecificItemsForVisitor(db, user, uint(propertyID))
		// Refetch property to get newly generated user-specific items
		if err := db.Preload("UserSpecificItems").Where("id = ?", propertyID).First(&property).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
	}

	// Filter user-specific items for the current user
	var userSpecificItems []models.PropertyUserSpecificItem
	for _, item := range property.UserSpecificItems {
		if item.UserID == user.ID {
			userSpecificItems = append(userSpecificItems, item)
		}
	}

	// Refetch property visitors including all visitors (bots and real players)
	if err := db.Preload("Visitors").Where("id = ?", propertyID).First(&property).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Process ALL visitors (including bots) for encounter generation
	helpers.AddVisitorsToUserEncounters(db, user.ID, property.Visitors, property)

	// Filter out bots for UI display but keep real players
	var realPlayerVisitors []models.PropertyVisitor
	for _, visitor := range property.Visitors {
		// Check if visitor is a bot by querying user role
		var visitorUser models.User
		if err := db.Select("role").Where("id = ?", visitor.UserID).First(&visitorUser).Error; err == nil {
			if !helpers.IsBot(visitorUser.Role) {
				realPlayerVisitors = append(realPlayerVisitors, visitor)
			}
		}
	}

	// Process Real Player Visitors to add "timeAgo"
	processedVisitors := make([]map[string]interface{}, len(realPlayerVisitors))
	for i, visitor := range realPlayerVisitors {
		processedVisitors[i] = map[string]interface{}{
			"id":               visitor.ID,
			"property_id":      visitor.PropertyID,
			"name":             visitor.Name,
			"img_url":          visitor.ImgUrl,
			"message":          visitor.Message,
			"number_of_visits": visitor.NumberOfVisits,
			"time_ago":         helpers.GetTimeAgo(c, visitor.UpdatedAt),
		}
	}

	// Generate bot encounters for the user
	helpers.GenerateBotEncountersForUser(db, user.ID)

	ownerImg := ""
	ownerName := ""
	if property.UserID != 0 {
		if owner, err := helpers.GetUserByID(property.UserID, db); err == nil && owner != nil {
			ownerImg = owner.ImgURL
			ownerName = owner.Name
		}
	}

	if property.UserID == user.ID {
	
		// Calculate and update maintenance cost for property owner
		currentMaintenanceCost := helpers.CalculatePropertyMaintenanceCost(property, db)
		
		// Only update if the cost has changed (to avoid unnecessary db writes)
		if uint32(currentMaintenanceCost) != property.MaintenanceCost {
			// Update the maintenance cost in the database
			if err := db.Model(&property).Update("maintenance_cost", uint32(currentMaintenanceCost)).Error; err != nil {
				helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Error updating property maintenance cost", map[string]interface{}{
					"action": "GetPropertyDetails",
					"property_id": property.ID,
					"old_cost": property.MaintenanceCost,
					"new_cost": uint32(currentMaintenanceCost),
					"error": err.Error(),
				})
			} else {
				// Update the local property object as well
				property.MaintenanceCost = uint32(currentMaintenanceCost)
			}
		}
	}

	if property.UserID != user.ID && property.Type == constants.PROPERTY_TYPE_SHOP {
		helpers.UpdateStoryQuest(db, constants.Story_Quest8_VisitShops, user.ID)
	}

	// Process public items to add auction time remaining
	processedPublicItems := make([]map[string]interface{}, len(property.PublicItems))
	for i, item := range property.PublicItems {
		processedItem := map[string]interface{}{
			"id":                    item.ID,
			"property_id":          item.PropertyID,
			"name":                 item.Name,
			"amount":               item.Amount,
			"type":                 item.Type,
			"item_id":              item.ItemID,
			"price":                item.Price,
			"buy_price":            item.BuyPrice,
			"auction_entrance_price": item.AuctionEntrancePrice,
			"price_modifier":       item.PriceModifier,
			"energy":               item.Energy,
			"health":               item.Health,
			"damage":               item.Damage,
			"defence":              item.Defence,
			"properties":           item.Properties,
			"base_main_stats":      item.BaseMainStats,
			"base_sub_stats":       item.BaseSubStats,
			"quality":              item.Quality,
			"required_level":       item.RequiredLevel,
			"grade":                item.Grade,
			"created_at":           item.CreatedAt,
			"updated_at":           item.UpdatedAt,
			"auction_end_at":       item.AuctionEndAt,
		}

		// Add auction time remaining if this is an auction item
		if item.AuctionEndAt != nil {
			now := time.Now()
			if item.AuctionEndAt.After(now) {
				timeRemaining := item.AuctionEndAt.Sub(now)
				hours := int(timeRemaining.Hours())
				minutes := int(timeRemaining.Minutes()) % 60
				processedItem["auction_time_remaining"] = fmt.Sprintf("%02d:%02d", hours, minutes)
			} else {
				processedItem["auction_time_remaining"] = "00:00" // Auction ended
			}
		} else {
			processedItem["auction_time_remaining"] = nil // Not an auction item
		}

		processedPublicItems[i] = processedItem
	}

	// Return property details with modified visitors and processed public items
	c.JSON(http.StatusOK, gin.H{
		"property": gin.H{
			"id":                         property.ID,
			"user_id":                    property.UserID,
			"user_img_url":               ownerImg,
			"user_name":                  ownerName,
			"type":                       property.Type,
			"name":                       property.Name,
			"money":                      property.Money,
			"maintenance_cost":           property.MaintenanceCost,
			"maintenance_breakdown":      helpers.GetPropertyMaintenanceBreakdown(property, db),
			"upgrades":                   property.Upgrades,
			"sale_price":                 property.SalePrice,
			"visitors":                   processedVisitors, // Include timeAgo for each visitor
			"private_items":              property.PrivateItems,
			"public_items":               processedPublicItems, // Include auction time remaining
			"user_specific_items":        userSpecificItems,
			"production_cost_multiplier": helpers.GetFinalProductionCostReductionMultiplier(db, uint(propertyID), user.ID),
			"usage_fee": property.UsageFee,
			"location_x": property.LocationX,
			"location_y": property.LocationY,
		},
	})
}

type BuyItemRequest struct {
	ID     uint `json:"id" binding:"required"`
	Amount int  `json:"amount" binding:"required,min=1"`
	TargetInventory uint8 `json:"target_inventory"` // 0 = public inventory, 1 = user-specific inventory
}

func BuyItemFromProperty(c *gin.Context, db *gorm.DB) {
	var req BuyItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Println("Error binding JSON:", err)
		return
	}
	fmt.Println("req:", req)

	user, err := helpers.GetUser(c, db)
	if err != nil {
		// GetUser likely sends a response, so just return
		return
	}

	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	var (
		price          float64
		available      int
		itemType       uint8
		itemID         uint16
		propertyID     uint // To store the property ID for tribute calculation
		publicItem     models.PropertyPublicItem
		userItem       models.PropertyUserSpecificItem
		itemFound      bool
	)

	switch req.TargetInventory {
	case 0: // Public item
		if err := tx.Where("id = ?", req.ID).First(&publicItem).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.itemNotAvailable")})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.dbError")})
			}
			return
		}
		
		// Check if item is currently in auction
		if publicItem.AuctionEndAt != nil && publicItem.AuctionEndAt.After(time.Now()) {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.pleaseUpdateGameToDoThisAction")})
			return
		}
		
		price = publicItem.Price
		available = publicItem.Amount
		itemType = publicItem.Type
		itemID = publicItem.ItemID
		propertyID = publicItem.PropertyID
		itemFound = true

		// Check stock
		if available < req.Amount {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughStock")})
			return
		}
		// Deduct stock
		publicItem.Amount -= req.Amount
		if publicItem.Amount > 0 {
			if err := tx.Save(&publicItem).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToUpdateStock")})
				return
			}
		} else {
			if err := tx.Delete(&publicItem).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToDeleteItem")})
				return
			}
		}

	case 1: // User-specific item
		if err := tx.Where("id = ?", req.ID).First(&userItem).Error; err != nil {
			tx.Rollback()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.userItemNotFound")})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.dbError")})
			}
			return
		}
		price = userItem.Price
		available = userItem.Amount
		itemType = userItem.Type
		itemID = userItem.ItemID
		propertyID = userItem.PropertyID
		itemFound = true

		// Check stock
		if available < req.Amount {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughStock")})
			return
		}
		// Deduct stock
		userItem.Amount -= req.Amount
		if userItem.Amount > 0 {
			if err := tx.Save(&userItem).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToUpdateStock")})
				return
			}
		} else {
			if err := tx.Delete(&userItem).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToDeleteItem")})
				return
			}
		}

	default:
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.invalidItemType")}) // Or a more specific error for invalid TargetInventory value
		return
	}

	if !itemFound { // Should be handled by cases, but as a safeguard
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.itemNotAvailable")})
		return
	}

	// Deduct money from user
	totalPrice := price * float64(req.Amount)
	if user.Money < totalPrice {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}
	helpers.SubtractMoneyFromUser(user, totalPrice, tx)

	// Get the property owner to calculate tribute based on their location
	var property models.UserProperty
	if err := tx.First(&property, propertyID).Error; err != nil { 
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Calculate net money for owner after tribute
	// The user (buyer) determines the location for tribute, the totalPrice is the seller's gross income.
	netMoneyForOwner, tributePaid := helpers.GetTributeCutFromMoney(tx, user, int(totalPrice), constants.TRIBUTE_SOURCE_TYPE_SHOP)
	
	
	helpers.AddMoneyToProperty(tx, &property, float64(netMoneyForOwner))	

	// Add item to user's inventory - This needs to use the itemType and itemID determined earlier
	if err := helpers.AddDefaultItemToUser(tx, user.ID, user.Lang, itemType, itemID, uint16(req.Amount)); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToAddInventory")})
		return
	}

	// If a tribute was paid, we can log it or use `tributePaid` for other mechanics if needed
	if tributePaid > 0 {
		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Tribute paid in property item purchase", map[string]interface{}{
			"action": "BuyItemFromProperty",
			"tribute_amount": tributePaid,
			"property_id": property.ID,
			"property_owner_id": property.UserID,
			"sale_total": totalPrice,
			"buyer_id": user.ID,
		})
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.itemPurchased")})
}

func SellItemToProperty(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID      uint   `json:"property_id"`
		ItemID          uint16 `json:"item_id"`
		Type            uint8  `json:"type"`
		Amount          uint32 `json:"amount"`
		InventoryTarget uint8  `json:"inventory_target"` // 0 = public inventory, 1 = user-specific inventory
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

	// Fetch UserBonuses to get trade efficiency
	var userBonuses models.UserBonuses
	db.Where("user_id = ?", user.ID).First(&userBonuses)

	// Check if property exists
	var property models.UserProperty
	if err := db.Where("id = ?", req.PropertyID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	// Get user's item first to check if they have it
	userItemInterface, err := helpers.GetUserItemByItemID(db, user.ID, req.Type, req.ItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.userItemNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	var userItemUniqueID uint // Variable to hold the actual unique ID

	// Type switch to extract the correct ID based on the item type
	switch item := userItemInterface.(type) {
	case *models.UserConsumableItem:
		userItemUniqueID = item.ID
		// Additional validation if needed: Check if item.Amount >= req.Amount
		if item.Amount < req.Amount {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughItem")})
			return
		}
	case *models.UserGoodsItem:
		userItemUniqueID = item.ID
		// Additional validation if needed: Check if item.Amount >= req.Amount
		if item.Amount < req.Amount {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughItem")})
			return
		}
	case *models.UserMaterialItem:
		userItemUniqueID = item.ID
		// Additional validation if needed: Check if item.Amount >= req.Amount
		if item.Amount < req.Amount {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughItem")})
			return
		}	
	// Add cases for Weapon/Armor if they can be sold this way, though unlikely
	// case *models.UserWeaponItem:
	//  userItemUniqueID = item.ID
	// case *models.UserArmorItem:
	//  userItemUniqueID = item.ID
	default:
		// Should not happen if GetUserItemByItemID worked, but good practice
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidItemType")})
		return
	}

	// Check if the property accepts this item for purchase
	itemAccepted, buyPrice, propertyItemAmount, itemErr := helpers.CheckPropertyAcceptsItem(
		db, req.PropertyID, req.ItemID, req.Type, user.ID, req.InventoryTarget)
	
	if !itemAccepted {
		errorMsg := "property.itemNotAvailableForSelling"
		if itemErr != nil {
			if itemErr.Error() == "property not buying this item" {
				errorMsg = "property.notBuyingThisItem"
			}
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, errorMsg)})
		return
	}

	// Calculate total price
	totalPrice := float64(req.Amount) * buyPrice
	
	// Check if this is a buy order fulfillment (buy_price > 0) vs regular property sale
	var isBuyOrderFulfillment bool
	var publicItem models.PropertyPublicItem
	if req.InventoryTarget == 0 {
		if err := db.Where("property_id = ? AND item_id = ? AND type = ?", req.PropertyID, req.ItemID, req.Type).First(&publicItem).Error; err == nil {
			isBuyOrderFulfillment = publicItem.BuyPrice > 0 && publicItem.Price == 0
		}
	}
	
	if isBuyOrderFulfillment {
		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "User fulfilling buy order", map[string]interface{}{
			"action": "SellItemToProperty",
			"order_type": "BUY_ORDER",
			"user_id": user.ID,
			"item_amount": req.Amount,
			"total_price": totalPrice,
			"property_id": req.PropertyID,
		})
	} else {
		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "User making regular sale", map[string]interface{}{
			"action": "SellItemToProperty",
			"order_type": "REGULAR_SALE",
			"user_id": user.ID,
			"item_amount": req.Amount,
			"total_price": totalPrice,
			"property_id": req.PropertyID,
		})
	}

	// Check if the property is willing to buy the amount the user wants to sell
	if int(req.Amount) > propertyItemAmount {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notBuyingThisAmount")})
		return
	}

	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Remove item from user's inventory using the extracted unique ID
	// Note: We pass req.Type still, as SubtractUserItemAmount uses it internally
	if err := helpers.SubtractUserItemAmount(tx, req.Type, userItemUniqueID, req.Amount); err != nil {
		tx.Rollback()
		// Log the specific error from SubtractUserItemAmount for debugging
		helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Failed to subtract item amount from user inventory", map[string]interface{}{
			"action": "SellItemToProperty",
			"user_id": user.ID,
			"item_type": req.Type,
			"item_unique_id": userItemUniqueID,
			"amount": req.Amount,
			"error": err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToRemoveInventory")})
		return
	}

	if property.UserID != constants.SYSTEM_USER_ID {
		helpers.AddDefaultItemToUser(tx, property.UserID, user.Lang, req.Type, req.ItemID, uint16(req.Amount))
	}

	// Calculate total price
	baseTotalPrice := float64(req.Amount) * buyPrice
	totalPrice = baseTotalPrice
	
	// Apply trade efficiency bonus only for system shops (not player shops)
	var tradeEfficiencyBonus float64 = 0
	if property.UserID == constants.SYSTEM_USER_ID {
		totalPrice = helpers.ApplyTradeEfficiencyToPrice(totalPrice, userBonuses.TradeEfficiency)
		tradeEfficiencyBonus = totalPrice - baseTotalPrice
	}

	// Update user's money
	netMoneyForUser, tributePaid := helpers.GetTributeCutFromMoney(tx, user, int(totalPrice), constants.TRIBUTE_SOURCE_TYPE_SHOP)
	user.Money += float64(netMoneyForUser)
	if err := tx.Save(user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}
	if tributePaid > 0 {
		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "User paid tribute on property sale", map[string]interface{}{
			"action": "SellItemToProperty",
			"user_id": user.ID,
			"tribute_amount": tributePaid,
			"sale_amount": totalPrice,
			"property_id": property.ID,
		})
	}

	// Update property's money - Skip money check for system properties (unlimited funds)
	if property.UserID == constants.SYSTEM_USER_ID {
		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "System property purchase from user", map[string]interface{}{
			"action": "SellItemToProperty",
			"property_id": property.ID,
			"buyer_property_type": "SYSTEM",
			"seller_user_id": user.ID,
			"amount": totalPrice,
			"funds_type": "unlimited",
		})
		// System properties have unlimited money, no need to check or deduct
	} else {
		// For user properties, check and deduct money from property balance
		if err := helpers.SubtractMoneyFromProperty(tx, &property, totalPrice); err != nil {
			tx.Rollback()
			c.JSON(http.StatusConflict, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughMoneyInProperty")})
			return
		}
	}

	// 1. Subtract from the property's public/user-specific inventory
	if err := helpers.SubtractItemFromPropertyInventory(tx, req.PropertyID, req.ItemID, req.Type, req.Amount, user.ID, req.InventoryTarget); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToUpdateInventory")})
		return
	}

	// If the sold item was a 'Good', update the Market Trader quest
	if req.Type == constants.ITEM_TYPE_GOODS {
		if qErr := helpers.UpdateStoryQuest(tx, constants.Story_Quest12_MarketTrader, user.ID); qErr != nil {
			// Log error but don't block the sale if quest update fails
			fmt.Printf("[WARN] Failed to update Story_Quest11_MarketTrader for user %d: %v\n", user.ID, qErr)
		}
	}

	tx.Commit()
	
	// Use different messages for system shops vs player shops
	var message string
	if property.UserID == constants.SYSTEM_USER_ID {
		// System shop - show detailed trade efficiency breakdown
		tradeEfficiencyPercent := userBonuses.TradeEfficiency * 100
		message = fmt.Sprintf(helpers.GetLocalizedMessage(c, "property.itemSoldToSystemShop"), 
			totalPrice, baseTotalPrice, tradeEfficiencyBonus, tradeEfficiencyPercent)
	} else {
		// Player shop - simple message with total only
		message = fmt.Sprintf(helpers.GetLocalizedMessage(c, "property.itemSoldToPlayerShop"), totalPrice)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": message,
		"total_price": totalPrice,
	})
}

func LeaveMessageToProperty(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint   `json:"property_id"`
		Message    string `json:"message"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.invalidCredentials")})
		return
	}

	var visitor models.PropertyVisitor
	err = db.Where("property_id = ? AND user_id = ?", req.PropertyID, user.ID).First(&visitor).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.visitorNotFound")})
		return
	}

	visitor.Message = req.Message
	visitor.UpdatedAt = time.Now()

	if err := db.Save(&visitor).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToUpdateMessage")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.messageUpdated")})
}

func BuyProperty(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint16 `json:"property_id" binding:"required"` // represents id in GamePropertyList
		LocationB  uint8  `json:"location_b" binding:"required"`
		Name       string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}
	if len(req.Name) > constants.STR_MAX_LENGTH_12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.nameTooLong")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check if user already has the maximum number of properties
	var propertyCount int64
	if err := db.Model(&models.UserProperty{}).Where("user_id = ?", user.ID).Count(&propertyCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	effectivePropertyLimit := helpers.GetEffectivePropertyLimit(user)
	if propertyCount >= effectivePropertyLimit {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.maxPropertiesReached")})
		return
	}

	var selectedProperty *models.DbProperty
	for _, prop := range constants.GamePropertyList {
		if prop.ID == req.PropertyID {
			selectedProperty = &prop
			break
		}
	}

	if selectedProperty == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	// Check if user is trying to buy a FLAT and already owns one
	if uint8(selectedProperty.Type) == constants.PROPERTY_TYPE_FLAT {
		var existingFlatCount int64
		if err := db.Model(&models.UserProperty{}).Where("user_id = ? AND type = ?", user.ID, constants.PROPERTY_TYPE_FLAT).Count(&existingFlatCount).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		if existingFlatCount > 1 {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.error.onlyTwoFlatAllowed")})
			return
		}
	}

	if user.Money < selectedProperty.Price {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}

	newProperty := models.UserProperty{
		UserID:          user.ID,
		Name:            req.Name,
		Type:            uint8(selectedProperty.Type),
		LocationX:       user.LocationX,
		LocationY:       user.LocationY,
		LocationB:       req.LocationB,
		LocationF:       0,
		MaintenanceCost: 0,
		Money:           0,
		Status:          0,
		Health:          100,
	}

	tx := db.Begin()

	if err := tx.Create(&newProperty).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToCreate")})
		return
	}

	user.Money -= selectedProperty.Price
	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToUpdateUser")})
		return
	}

	tx.Commit()

	// --- Trigger Story Quest 15 --- 
	if err := helpers.UpdateStoryQuest(db, constants.Story_Quest15_EstablishFoothold, user.ID); err != nil {
		// Log error but don't block the response
		fmt.Printf("[WARN] BuyProperty: Failed to update Story_Quest15 for user %d: %v\n", user.ID, err)
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.successfullyPurchased")})
}

func BuyPropertyFromUser(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get property
	var property models.UserProperty
	if err := db.First(&property, req.PropertyID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.propertyNotFound")})
		return
	}

	// Check if property is for sale
	if property.SalePrice == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.propertyNotForSale")})
		return
	}

	// Get buyer
	buyer, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	// Check if buyer has enough money
	if buyer.Money < float64(property.SalePrice) {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "errors.notEnoughMoney"), property.SalePrice)})
		return
	}

	// Check if user is trying to buy a FLAT and already owns one
	if uint8(property.Type) == constants.PROPERTY_TYPE_FLAT {
		var existingFlatCount int64
		if err := db.Model(&models.UserProperty{}).Where("user_id = ? AND type = ?", buyer.ID, constants.PROPERTY_TYPE_FLAT).Count(&existingFlatCount).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}
			if existingFlatCount > 1 {
				c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.error.onlyTwoFlatAllowed")})
				return
			}
	}
 
	// Check if user already has the maximum number of properties
	var propertyCount int64
	if err := db.Model(&models.UserProperty{}).Where("user_id = ?", buyer.ID).Count(&propertyCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	effectivePropertyLimit := helpers.GetEffectivePropertyLimit(buyer)
	if propertyCount >= effectivePropertyLimit {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.maxPropertiesReached")})
		return
	}

	// Start transaction
	tx := db.Begin()

	err = helpers.SubtractMoneyFromUser(buyer, float64(property.SalePrice), tx)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	// Update seller's money
	seller, err := helpers.GetUserByID(property.UserID, db)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}
	helpers.AddMoneyToUser(seller, float64(property.SalePrice), tx)

	// Transfer property ownership
	if err := tx.Model(&property).Updates(map[string]interface{}{
		"user_id": buyer.ID,
		"sale_price": 0,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	tx.Commit()

	helpers.SendMessageToUser(tx, seller.ID, helpers.GetLocalizedMessage(c, "property.propertyPurchased"), property.Name)

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "success.propertyPurchased"),
		"property": property,
	})
}

func ChangePropertyName(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint   `json:"property_id" binding:"required"`
		NewName    string `json:"new_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	if len(req.NewName) > constants.STR_MAX_LENGTH_12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.nameTooLong")})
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

	// Check if user has enough money to change property name
	if user.Money < constants.PROPERTY_NAME_CHANGE_COST {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}
	user.Money -= constants.PROPERTY_NAME_CHANGE_COST

	property.Name = req.NewName

	if err := db.Save(&property).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToUpdateName")})
		return
	}

	// Save updated user money balance
	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.nameUpdated")})
}

func AddItemToPublicInventoryForSale(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint   `json:"property_id" binding:"required"`
		UserItemID int `json:"user_item_id" binding:"required"`
		ItemID     uint16 `json:"item_id" binding:"required"`
		Type       uint8  `json:"type" binding:"gte=0,lte=6"`
		Amount     uint32 `json:"amount" binding:"required,min=1"`
		Price      uint32 `json:"price" binding:"required,min=1"`
		IsBuying   bool   `json:"is_buying"`
	}


	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "JSON binding error in AddItemToPublicInventoryForSale", map[string]interface{}{
			"action": "AddItemToPublicInventoryForSale",
			"error": err.Error(),
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check if the user is the owner of the property
	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", req.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notOwner")})
		return
	}

	// Block adding items for sale if property is under maintenance
	if property.Status == constants.PROPERTY_STATUS_PASSIVE {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "common.cannotDoActionPropertyIsUnderMaintenance")})
		return
	}

	// Count current public items for sale
	var currentPublicItemsCount int64
	db.Model(&models.PropertyPublicItem{}).Where("property_id = ?", req.PropertyID).Count(&currentPublicItemsCount)

	// For buy orders, we don't need to check/remove user items since they want to buy, not sell
	if !req.IsBuying {
		// Retrieve the item and check amount (only for sell orders)
		userItem, err := helpers.GetUserItemByItemID(db, user.ID, req.Type, req.ItemID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.itemNotFound")})
			return
		}
		if userItem == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughItem")})
			return
		}

		switch item := userItem.(type) {
		case *models.UserConsumableItem:
		case *models.UserGoodsItem:
		case *models.UserMaterialItem:
			if item.Amount < (req.Amount) {
				c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughItem")})
				return
			}
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.forbiddenType")})
			return
		}

		// Don't remove item yet - we'll do it in the transaction at the end
	}

	// Check price boundaries
	minPrice, maxPrice := helpers.GetItemMinAndMaxSalePrice(req.Type, req.ItemID)
	
	// Round prices to match frontend display (users can only pass integers)
	// Frontend shows rounded values, so backend should accept them
	roundedMinPrice := math.Floor(minPrice) // Round down for min
	roundedMaxPrice := math.Ceil(maxPrice)  // Round up for max
	requestedPrice := float64(req.Price)
	
	if requestedPrice < roundedMinPrice || requestedPrice > roundedMaxPrice {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "property.invalidPriceRange"), roundedMinPrice, roundedMaxPrice),
		})
		return
	}

	if req.IsBuying {
		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "User creating buy order", map[string]interface{}{
			"action": "AddItemToPublicInventoryForSale",
			"order_type": "BUY_ORDER",
			"user_id": user.ID,
			"amount": req.Amount,
			"item_id": req.ItemID,
			"item_type": req.Type,
			"price_each": req.Price,
			"property_id": req.PropertyID,
		})
	} else {
		helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "User creating sell order", map[string]interface{}{
			"action": "AddItemToPublicInventoryForSale",
			"order_type": "SELL_ORDER",
			"user_id": user.ID,
			"amount": req.Amount,
			"item_id": req.ItemID,
			"item_type": req.Type,
			"price_each": req.Price,
			"property_id": req.PropertyID,
		})
	}

	itemBasePrice := helpers.GetItemBasePrice(req.Type, req.ItemID)
	var priceModifier float64
	
	// Get item name for better debugging
	var itemName string
	switch req.Type {
	case constants.ITEM_TYPE_CONSUMABLE:
		for _, item := range constants.Consumables {
			if item.ID == req.ItemID {
				itemName = item.Name
				break
			}
		}
	case constants.ITEM_TYPE_GOODS:
		for _, item := range constants.Goods {
			if item.ID == req.ItemID {
				itemName = item.Name
				break
			}
		}
	case constants.ITEM_TYPE_MATERIAL:
		for _, item := range constants.Materials {
			if item.ID == req.ItemID {
				itemName = item.Name
				break
			}
		}
	}
	
	// For user-created sales, use base price without street bias adjustments
	// Users control their own pricing without automatic location-based modifications
	adjustedBasePrice := itemBasePrice
	
	// Generate price modifier based on user's selling price vs base price
	if req.IsBuying {
		// Shop is buying from user - use buying modifier calculation
		priceModifier = helpers.CalculatePriceModifierForBuying(adjustedBasePrice, float64(req.Price))
		helpers.LogDebug(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Price modifier calculation for user selling to shop", map[string]interface{}{
			"action": "AddItemToPublicInventoryForSale",
			"item_name": itemName,
			"item_id": req.ItemID,
			"user_price": float64(req.Price),
			"base_price": adjustedBasePrice,
			"price_modifier": priceModifier,
			"transaction_type": "user_selling_to_shop",
		})
	} else {
		// Shop is selling to user - use selling modifier calculation  
		priceModifier = helpers.CalculatePriceModifierForSelling(adjustedBasePrice, float64(req.Price))
		helpers.LogDebug(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Price modifier calculation for shop selling to user", map[string]interface{}{
			"action": "AddItemToPublicInventoryForSale",
			"item_name": itemName,
			"item_id": req.ItemID,
			"user_price": float64(req.Price),
			"base_price": adjustedBasePrice,
			"price_modifier": priceModifier,
			"transaction_type": "shop_selling_to_user",
		})
	}


	var itemEnergy, itemHealth, itemDamage, itemDefence float64
	var itemProperties datatypes.JSONMap

	// For buy orders, we need to get item info from database, not user inventory
	var sourceUserItem interface{}
	if !req.IsBuying {
		sourceUserItem, _ = helpers.GetUserItemByItemID(db, user.ID, req.Type, req.ItemID)
	} else {
		// For buy orders, get item info from database
		dbItem, err := helpers.GetItemByTypeAndID(req.Type, req.ItemID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToGetItemInfo")})
			return
		}
		// Create a mock user item structure for consistency
		switch dbItem.(type) {
		case *models.DbConsumableItem:
			sourceUserItem = &models.UserConsumableItem{Energy: 0, Health: 0} // Will be populated below
		}
	}

	switch s := sourceUserItem.(type) {
	case *models.UserConsumableItem:
		itemEnergy = s.Energy
		itemHealth = s.Health
		// Consumables don't typically have these other detailed stats
	}

	// Start transaction to ensure atomic operations
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Add to public inventory
	var existingItem models.PropertyPublicItem
	whereClause := "property_id = ? AND item_id = ? AND type = ?"
	// For buy orders, we should check if there's already a buy order vs sell order
	if req.IsBuying {
		whereClause += " AND buy_price > 0"
	} else {
		whereClause += " AND (buy_price = 0 OR buy_price IS NULL)"
	}
	
	if err := tx.Where(whereClause, req.PropertyID, req.ItemID, req.Type).First(&existingItem).Error; err == nil {
		// If exists, increase amount
		existingItem.Amount += int(req.Amount)
		if req.IsBuying {
			existingItem.BuyPrice = float64(req.Price)
		} else {
			existingItem.Price = float64(req.Price)
		}
		existingItem.PriceModifier = priceModifier
		existingItem.Energy = uint8(itemEnergy)
		existingItem.Health = itemHealth
		existingItem.Damage = (itemDamage)
		existingItem.Defence = (itemDefence)
		existingItem.Properties = itemProperties
		if err := tx.Save(&existingItem).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToAddInventory")})
			return
		}
	} else {
		currentStockAmount := helpers.GetShopCurrentStockAmount(db, property.ID)
		maxStockAmount := helpers.GetShopMaxStockAmount(db, property.ID)
		if currentStockAmount+1 > maxStockAmount {
			tx.Rollback()
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.youCantAddMoreItemsForSale")})
			return
		}
		// If not exists, create new
		dbItem, err := helpers.GetItemByTypeAndID(req.Type, req.ItemID)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToAddInventory")})
			return
		}
		var name string
		switch v := dbItem.(type) {
		case *models.DbConsumableItem:
			name = v.Name
		case *models.DbGoodsItem:
			name = v.Name
		case *models.DbMaterialItem:
			name = v.Name
		default:
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid item type"})
			return
		}

		publicItem := models.PropertyPublicItem{
			PropertyID:    req.PropertyID,
			ItemID:        req.ItemID,
			Type:          req.Type,
			Amount:        int(req.Amount),
			PriceModifier: priceModifier,
			Name:          name,
			// Populate existing fields for backward compatibility
			Energy:     uint8(itemEnergy), // Convert float64 to uint8
			Health:     itemHealth,
			Damage:     (itemDamage),
			Defence:    (itemDefence),
			Properties: itemProperties, // This is the original item.Properties map
			// Populate new structured field
		}

		// Set price based on whether it's a buy order or sell order
		if req.IsBuying {
			publicItem.BuyPrice = float64(req.Price)
			publicItem.Price = 0 // Set to 0 to indicate it's a buy order, not sell order
		} else {
			publicItem.Price = float64(req.Price)
			publicItem.BuyPrice = 0 // Set to 0 to indicate it's a sell order, not buy order
		}

		if err := tx.Create(&publicItem).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToAddInventory")})
			return
		}
	}

	// Now remove item from user inventory (only for sell orders) - this happens AFTER property inventory is updated successfully
	if !req.IsBuying {
		if err := helpers.SubtractUserItemAmount(tx, req.Type, uint(req.UserItemID), req.Amount); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToRemoveInventory")})
			return
		}
	}

	// Commit transaction - both operations succeed or both fail
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	if req.IsBuying {
		c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.buyOrderCreated")})
	} else {
		c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.itemAddedForSale")})
	}
}

func RemoveItemFromPublicInventory(c *gin.Context, db *gorm.DB) {
	var req struct {
		ID uint32 `json:"id" binding:"required"`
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

	var item models.PropertyPublicItem
	if err := db.Where("id = ?", req.ID).First(&item).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.itemNotFound")})
		return
	}

	// Check ownership
	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", item.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notOwner")})
		return
	}

	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Remove from public inventory
	if err := tx.Delete(&item).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToRemoveInventory")})
		return
	}

	// Check if this was a buy order or sell order
	if item.BuyPrice > 0 && item.Price == 0 {
		// This was a buy order - return money to user
		totalRefund := item.BuyPrice * float64(item.Amount)
		user.Money += totalRefund
		
		if err := tx.Save(&user).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		
		if err := tx.Commit().Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{
			"message": helpers.GetLocalizedMessage(c, "property.buyOrderCanceled"),
			"refund_amount": totalRefund,
		})
	} else {
		// This was a sell order - add items back to user's inventory
		if err := helpers.AddDefaultItemToUser(tx, user.ID, user.Lang, item.Type, item.ItemID, uint16(item.Amount)); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToAddInventory")})
			return
		}
		
		if err := tx.Commit().Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.itemRemovedFromSale")})
	}
}

func PutOnSale(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint    `json:"property_id" binding:"required"`
		Price      float64 `json:"price" binding:"required,min=1"`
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
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notOwner")})
		return
	}

	property.SalePrice = uint(req.Price)
	if err := db.Save(&property).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.putOnSaleSuccess")})
}

func RemoveFromSale(c *gin.Context, db *gorm.DB) {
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
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notOwner")})
		return
	}

	property.SalePrice = 0
	if err := db.Save(&property).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.removeSaleSuccess")})
}

func MakeUpgrade(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
		UpgradeID  uint `json:"upgrade_id" binding:"required"`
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

	var propertyUpgrades = constants.PropertyUpgrades

	// Check if the upgrade exists in the master list
	var selectedUpgrade *models.PropertyUpgradeData
	for _, upg := range propertyUpgrades {
		if upg.ID == req.UpgradeID {
			selectedUpgrade = &upg
			break
		}
	}

	if selectedUpgrade == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Get current upgrade level for this property and upgrade
	var existingUpgrade models.PropertyUpgrade
	err = db.Where("property_id = ? AND upgrade_id = ?", req.PropertyID, req.UpgradeID).First(&existingUpgrade).Error

	var currentLevel uint8 = 0
	if err == nil {
		currentLevel = existingUpgrade.Level
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if currentLevel >= selectedUpgrade.MaxLevel {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.upgradeMaxLevelReached")})
		return
	}

	// Get upgrade cost for next level
	cost := selectedUpgrade.Cost[currentLevel]
	if user.Money < float64(cost) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}

	// Check required materials for this upgrade level
	if len(selectedUpgrade.RequiredMaterialsToUpgrade) > int(currentLevel) {
		requiredMaterials := selectedUpgrade.RequiredMaterialsToUpgrade[currentLevel]
		
		// Convert DbMaterialToCraft to UpgradeRequiredMaterialInfo format
		var materialsToCheck []helpers.UpgradeRequiredMaterialInfo
		for _, material := range requiredMaterials {
			materialsToCheck = append(materialsToCheck, helpers.UpgradeRequiredMaterialInfo{
				ItemID: material.ItemID,
				Amount: uint(material.Amount),
			})
		}

		// Check if user has sufficient materials (this will also deduct them if sufficient)
		if len(materialsToCheck) > 0 {
			tx := db.Begin()
			materialErr := helpers.ProcessMaterialDeduction(tx, user.ID, materialsToCheck)
			if materialErr != nil {
				tx.Rollback()
				if errors.Is(materialErr, helpers.ErrInsufficientMaterials) {
					c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.insufficientMaterials")})
					return
				}
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}
			// Don't commit yet - we'll use this transaction for the rest of the upgrade
			
			// Deduct money
			user.Money -= float64(cost)
			if err := tx.Save(&user).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
				return
			}

			// Create or update the upgrade
			if currentLevel == 0 {
				newUpgrade := models.PropertyUpgrade{
					PropertyID: req.PropertyID,
					UpgradeID:  req.UpgradeID,
					Type:       selectedUpgrade.Type,
					Level:      1,
				}
				if err := tx.Create(&newUpgrade).Error; err != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
					return
				}
			} else {
				existingUpgrade.Level++
				if err := tx.Save(&existingUpgrade).Error; err != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
					return
				}
			}

			tx.Commit()
		} else {
			// No materials required, proceed with original logic
			tx := db.Begin()

			user.Money -= float64(cost)
			if err := tx.Save(&user).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
				return
			}

			if currentLevel == 0 {
				newUpgrade := models.PropertyUpgrade{
					PropertyID: req.PropertyID,
					UpgradeID:  req.UpgradeID,
					Type:       selectedUpgrade.Type,
					Level:      1,
				}
				if err := tx.Create(&newUpgrade).Error; err != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
					return
				}
			} else {
				existingUpgrade.Level++
				if err := tx.Save(&existingUpgrade).Error; err != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
					return
				}
			}

			tx.Commit()
		}
	} else {
		// No materials defined for this level, proceed with original logic
		tx := db.Begin()

		user.Money -= float64(cost)
		if err := tx.Save(&user).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
			return
		}

		if currentLevel == 0 {
			newUpgrade := models.PropertyUpgrade{
				PropertyID: req.PropertyID,
				UpgradeID:  req.UpgradeID,
				Type:       selectedUpgrade.Type,
				Level:      1,
			}
			if err := tx.Create(&newUpgrade).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}
		} else {
			existingUpgrade.Level++
			if err := tx.Save(&existingUpgrade).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}
		}

		tx.Commit()
	}

	// Recalculate user bonuses after upgrade
	helpers.CalculateUserBonuses(db, user)
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.upgradeSuccess")})
}

func DepositMoneyToProperty(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint   `json:"property_id" binding:"required"`
		Money      uint32 `json:"money" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Log the requested deposit amount
	helpers.LogDebug(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Deposit request received", map[string]interface{}{
		"action": "DepositMoneyToProperty",
		"requested_amount": req.Money,
		"property_id": req.PropertyID,
	})

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}
	helpers.LogDebug(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "User fetched for deposit", map[string]interface{}{
		"action": "DepositMoneyToProperty",
		"user_id": user.ID,
		"user_money": user.Money,
	})

	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", req.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}
	helpers.LogDebug(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Property fetched for deposit", map[string]interface{}{
		"action": "DepositMoneyToProperty",
		"property_id": property.ID,
		"current_property_money": property.Money,
	})

	maxDepositAmount := helpers.GetMaxMoneyDepositAmountForProperty(db, req.PropertyID)
	if property.Money+req.Money > maxDepositAmount {
		c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "property.youCantDepositMore"), float64(maxDepositAmount))})
		return
	}

	if user.Money < float64(req.Money) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}

	tx := db.Begin()

	// Check if property was in a poor status before deposit
	wasPoorlyMaintained := property.Status == 0

	// Log before deducting money
	helpers.LogDebug(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Before money deduction", map[string]interface{}{
		"action": "DepositMoneyToProperty",
		"user_id": user.ID,
		"deduction_amount": float64(req.Money),
		"user_money_before": user.Money,
	})

	property.Money += uint32(req.Money)
	helpers.SubtractMoneyFromUser(user, float64(req.Money), tx)

	// Log after deduction
	helpers.LogDebug(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "After money deduction", map[string]interface{}{
		"action": "DepositMoneyToProperty",
		"user_id": user.ID,
		"user_money_after": user.Money,
		"property_money_after": property.Money,
	})

	// Update property maintenance status based on new money amount
	if err := helpers.UpdatePropertyMaintenanceStatus(tx, &property); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Set property fields to update
	updateFields := map[string]interface{}{
		"money": property.Money,
		"status": property.Status, // Include status from helper update
	}

	// If it's a production property, reactivate any stopped item productions
	if property.Type == constants.PROPERTY_TYPE_PRODUCTION {
		var passiveProductions []models.PropertyItemProduction
		if err := tx.Where("property_id = ? AND status = ?", property.ID, constants.PRODUCTION_STATUS_PASSIVE).Find(&passiveProductions).Error; err != nil {
			tx.Rollback()
			helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Failed to fetch passive productions for property", map[string]interface{}{
				"action": "DepositMoneyToProperty",
				"property_id": property.ID,
				"error": err.Error(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		if len(passiveProductions) > 0 {
			productionSpeedBonus := helpers.GetEffectiveProductionSpeed(tx, user) // user is property owner
			effectiveInitialCycleDuration, _ := helpers.CalculateEffectiveProductionCycleDuration(constants.PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER, productionSpeedBonus)

			for i := range passiveProductions { // Iterate by index to modify the actual element
				passiveProductions[i].Status = constants.PRODUCTION_STATUS_ACTIVE
				passiveProductions[i].ProductionEndAt = time.Now().Add(effectiveInitialCycleDuration).Add(time.Second * 5)
				if err := tx.Save(&passiveProductions[i]).Error; err != nil {
					tx.Rollback()
					helpers.LogError(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Failed to reactivate production after deposit", map[string]interface{}{
						"action": "DepositMoneyToProperty",
						"production_id": passiveProductions[i].ID,
						"property_id": property.ID,
						"error": err.Error(),
					})
					c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
					return
				}
			}
			helpers.LogInfo(db, constants.LOG_CATEGORY_PROPERTY_MONEY, "Reactivated productions after deposit", map[string]interface{}{
				"action": "DepositMoneyToProperty",
				"property_id": property.ID,
				"productions_reactivated": len(passiveProductions),
			})
		}
	}

	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if err := tx.Model(&property).Updates(updateFields).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	tx.Commit()

	response := gin.H{"message": helpers.GetLocalizedMessage(c, "property.depositSuccessful")}

	// If status was updated, let the user know
	if wasPoorlyMaintained && property.Status == constants.PROPERTY_STATUS_ACTIVE {
		response["status_changed"] = true
		response["status_message"] = helpers.GetLocalizedMessage(c, "property.statusChangedToActive")
	}

	helpers.CalculateUserBonuses(db, user)

	c.JSON(http.StatusOK, response)
}

func WithDrawMoneyFromProperty(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint   `json:"property_id" binding:"required"`
		Money      uint32 `json:"money" binding:"required,min=1"`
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

	if property.Type == constants.PROPERTY_TYPE_PRODUCTION {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.cantWithdrawMoneyFromThisProperty")})
		return
	}

	if property.Money < uint32(req.Money) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughMoneyInProperty")})
		return
	}
	

	tx := db.Begin()

	property.Money -= uint32(req.Money)
	user.Money += float64(req.Money)

	if err := tx.Save(&property).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.withdrawSuccessful")})
}

func DeleteProperty(c *gin.Context, db *gorm.DB) {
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

	if property.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.forbidden")})
		return
	}

	tx := db.Begin()

	if err := tx.Delete(&property).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.deletedSuccessfully")})
}

func ChangePropertyLocation(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
		StreetID uint `json:"street_id" binding:"required"`
		BuildingID uint `json:"building_id" binding:"required"`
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
	
	if property.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.forbidden")})
		return
	}
	
	// Check if user has enough shadow coins
	if user.ShadowCoin < constants.CHANGE_PROPERTY_LOCATION_COST {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughShadowCoin")})
		return
	}

	// Find the street data by street_id
	var targetStreet *models.StreetData
	for _, street := range constants.Streets {
		if street.ID == req.StreetID {
			targetStreet = &street
			break
		}
	}

	if targetStreet == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update property location
	property.LocationX = targetStreet.LocationX
	property.LocationY = targetStreet.LocationY
	property.LocationB = uint8(req.BuildingID)

	if err := tx.Save(&property).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Deduct shadow coins from user
	user.ShadowCoin -= constants.CHANGE_PROPERTY_LOCATION_COST
	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "property.locationChangedSuccessfully"),
	})
}