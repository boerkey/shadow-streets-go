package controllers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


func PutItemOnAuction(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint   `json:"property_id" binding:"required"`
		UserItemID uint `json:"user_item_id" binding:"required"`
		ItemType uint8 `json:"item_type" binding:"required"`
		AuctionEntrancePrice uint32 `json:"auction_entrance_price" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("JSON Binding Error:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Check minimum auction entrance price
	if req.AuctionEntrancePrice < constants.MIN_AUCTION_ENTRANCE_PRICE {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf(
				helpers.GetLocalizedMessage(c, "auction.entrancePriceTooLow"),
				helpers.FormatNumber(float64(constants.MIN_AUCTION_ENTRANCE_PRICE)),
			),
		})
		return
	}

	// Only allow weapon and armor items for auction
	if req.ItemType != constants.ITEM_TYPE_WEAPON && req.ItemType != constants.ITEM_TYPE_ARMOR && req.ItemType != constants.ITEM_TYPE_HELMET {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.forbiddenType")})
		return
	}

	// Get the current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Calculate commission
	commissionAmount := float64(req.AuctionEntrancePrice) * constants.AUCTION_START_FEE

	// Check if user has enough money for commission
	if user.Money < commissionAmount {
		c.JSON(http.StatusForbidden, gin.H{
			"error": fmt.Sprintf(
				helpers.GetLocalizedMessage(c, "auction.notEnoughMoneyForCommission"),
				helpers.FormatNumber(commissionAmount),
			),
		})
		return
	}

	// 1. Check if the user is the owner of the property
	var property models.UserProperty
	if err := db.Where("id = ? AND user_id = ?", req.PropertyID, user.ID).First(&property).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notOwner")})
		return
	}

	// Block adding items for auction if property is under maintenance
	if property.Status == constants.PROPERTY_STATUS_PASSIVE {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "common.cannotDoActionPropertyIsUnderMaintenance")})
		return
	}

	// 2. Check if user owns this item and get its details
	userItem, err := helpers.GetUserItemByID(db, user.ID, req.ItemType, req.UserItemID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.itemNotFound")})
		return
	}
	if userItem == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughItem")})
		return
	}

	// Start transaction for atomic operations
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	
	// Deduct listing fee from user's money
	if err := helpers.SubtractMoneyFromUser(user, commissionAmount, tx); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// 3. Create PropertyPublicItem with all properties
	var publicItem models.PropertyPublicItem

	// Set common fields
	publicItem.PropertyID = req.PropertyID
	publicItem.AuctionEntrancePrice = float64(req.AuctionEntrancePrice)
	publicItem.Amount = 1 // Auctions are always for single items
	publicItem.Type = req.ItemType
	
	// Set auction end time (24 hours from now)
	auctionEndTime := time.Now().Add(time.Hour * constants.AUCTION_DURATION_HOURS)
	publicItem.AuctionEndAt = &auctionEndTime

	// Copy all properties based on item type
	switch item := userItem.(type) {
	case *models.UserWeaponItem:
		publicItem.ItemID = item.ItemID
		publicItem.Name = item.Name
		publicItem.Damage = item.Damage // Fixed: No longer converting to uint8
		publicItem.Properties = item.Properties
		publicItem.BaseMainStats = item.BaseMainStats
		publicItem.BaseSubStats = item.BaseSubStats
		publicItem.Quality = uint8(item.Quality)
		publicItem.RequiredLevel = item.RequiredLevel
		publicItem.Grade = uint8(item.Grade)

	case *models.UserArmorItem:
		publicItem.ItemID = item.ItemID
		publicItem.Name = item.Name
		publicItem.Defence = item.Defence // Fixed: No longer converting to uint8
		publicItem.Properties = item.Properties
		publicItem.BaseMainStats = item.BaseMainStats
		publicItem.BaseSubStats = item.BaseSubStats
		publicItem.Quality = uint8(item.Quality)
		publicItem.RequiredLevel = item.RequiredLevel
		publicItem.Grade = uint8(item.Grade)

	case *models.UserHelmetItem:
		publicItem.ItemID = item.ItemID
		publicItem.Name = item.Name
		publicItem.Health = item.Health
		publicItem.Properties = item.Properties
		publicItem.BaseMainStats = item.BaseMainStats
		publicItem.BaseSubStats = item.BaseSubStats
		publicItem.Quality = uint8(item.Quality)
		publicItem.RequiredLevel = item.RequiredLevel
		publicItem.Grade = uint8(item.Grade)

	default:
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.forbiddenType")})
		return
	}

	// Create the public item
	if err := tx.Create(&publicItem).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToAddInventory")})
		return
	}

	// Delete the item from user's inventory
	if err := helpers.DeleteUserItem(tx, req.ItemType, req.UserItemID); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "property.failedToRemoveInventory")})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// 4. Notify users about auction start
	go func() {
		// Get property location for notification
		var street models.StreetData
		for _, s := range constants.Streets {
			if s.LocationX == property.LocationX && s.LocationY == property.LocationY {
				street = s
				break
			}
		}

		helpers.NotifyAuctionStart(db, c, helpers.AuctionStartNotification{
			PropertyID:    property.ID,
			PropertyName:  property.Name,
			StreetName:   street.Name,
			ItemName:     publicItem.Name,
			AuctionEndAt: *publicItem.AuctionEndAt,
			EntrancePrice: publicItem.AuctionEntrancePrice,
			BuildingID:   property.LocationB,
			OwnerID:      property.UserID, // Exclude the owner from notifications
		})
	}()

	// 5. Return success message with commission info
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf(
			helpers.GetLocalizedMessage(c, "auction.itemAddedForAuctionWithCommission"),
			helpers.FormatNumber(commissionAmount),
		),
	})
}

func BidOnAuction(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
		PublicItemID uint `json:"public_item_id" binding:"required"`
		BidAmount uint32 `json:"bid_amount" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[BidOnAuction] JSON Binding Error for request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	log.Printf("[BidOnAuction] Received bid request - PropertyID: %d, PublicItemID: %d, BidAmount: %d", 
		req.PropertyID, req.PublicItemID, req.BidAmount)

	// Get the current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		log.Printf("[BidOnAuction] Failed to get user: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}
	log.Printf("[BidOnAuction] User found - ID: %d, Name: %s, Current Money: %f", user.ID, user.Name, user.Money)

	// Validate the bid request
	publicItem, property, err := helpers.ValidateBidRequest(db, user, req.PropertyID, req.PublicItemID, float64(req.BidAmount))
	if err != nil {
		log.Printf("[BidOnAuction] Bid validation failed: %v", err)
		
		// Handle specific error cases
		switch {
		case err.Error() == constants.BID_ERROR_ITEM_NOT_FOUND:
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "auction.itemNotFound")})
		case err.Error() == constants.BID_ERROR_AUCTION_ENDED:
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "auction.ended")})
		case err.Error() == constants.BID_ERROR_OWN_ITEM:
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "auction.cannotBidOnOwnItem")})
		case strings.HasPrefix(err.Error(), constants.BID_ERROR_BID_TOO_LOW):
			// Parse the required amount from the error
			parts := strings.Split(err.Error(), ":")
			var requiredAmount float64 = 0
			if len(parts) == 2 {
				if parsed, parseErr := strconv.ParseFloat(parts[1], 64); parseErr == nil {
					requiredAmount = parsed
				}
			}
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf(
					helpers.GetLocalizedMessage(c, "auction.bidTooLow"),
					helpers.FormatNumber(requiredAmount),
				),
			})
		case err.Error() == constants.BID_ERROR_NOT_ENOUGH_MONEY:
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "auction.notEnoughMoneyForBid")})
		default:
			log.Printf("[BidOnAuction] Unexpected validation error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.databaseError")})
		}
		return
	}
	log.Printf("[BidOnAuction] Bid validation passed - Item: %s, Entrance Price: %f", publicItem.Name, publicItem.AuctionEntrancePrice)

	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		log.Printf("[BidOnAuction] Failed to start transaction: %v", tx.Error)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Create or update bid
	bid, err := helpers.CreateOrUpdateBid(tx, user, publicItem, req.PropertyID, float64(req.BidAmount))
	if err != nil {
		log.Printf("[BidOnAuction] Failed to create/update bid: %v", err)
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	log.Printf("[BidOnAuction] Bid created/updated successfully - BidID: %d, Amount: %f", bid.ID, bid.BidAmount)

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		log.Printf("[BidOnAuction] Failed to commit transaction: %v", err)
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	log.Printf("[BidOnAuction] Transaction committed successfully")

	// Send notification to the property owner about the new bid
	go helpers.NotifyAuctionBid(db, c, property.UserID, publicItem, float64(req.BidAmount))

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "auction.bidPlaced"),
		"bid": bid,
	})
}

func CancelAuction(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
		PublicItemID uint `json:"public_item_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("JSON Binding Error:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get the current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Validate the cancellation request
	publicItem, property, err := helpers.ValidateAuctionCancellation(db, user, req.PropertyID, req.PublicItemID)
	if err != nil {
		switch err.Error() {
		case constants.BID_ERROR_ITEM_NOT_FOUND:
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "auction.itemNotFound")})
		case constants.AUCTION_ERROR_ALREADY_ENDED:
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "auction.alreadyEnded")})
		case constants.AUCTION_ERROR_NOT_OWNER:
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "auction.notOwner")})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.databaseError")})
		}
		return
	}

	// Fetch bids before deleting them for notifications
	var bids []models.PropertyAuctionBid
	if err := db.Where("public_item_id = ?", req.PublicItemID).Find(&bids).Error; err != nil {
		log.Printf("[ERROR] Failed to fetch bids for notifications: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.databaseError")})
		return
	}

	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Refund all bids
	if err := helpers.RefundAllBids(tx, req.PublicItemID); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Return item to owner's inventory
	if err := helpers.ReturnItemToOwner(tx, publicItem, user.ID); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Notify all bidders about cancellation using the previously fetched bids
	go func() {
		if err := helpers.NotifyAuctionCancellation(db, c, publicItem, property.Name, bids); err != nil {
			log.Printf("[ERROR] Failed to send auction cancellation notifications: %v", err)
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf(
			helpers.GetLocalizedMessage(c, "auction.cancelledByOwner"),
			publicItem.Name,
		),
	})
}

func GetMyBid(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
		PublicItemID uint `json:"public_item_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("JSON Binding Error:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return	
	}

	// Get the current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Look for user's bid on this item
	var bid models.PropertyAuctionBid
	if err := db.Where("public_item_id = ? AND user_id = ?", req.PublicItemID, user.ID).First(&bid).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// User has no bid on this item
			c.JSON(http.StatusOK, gin.H{
				"bid": 0,
			})
			return
		}
		log.Printf("[GetMyBid] Database error fetching user bid: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.databaseError")})
		return
	}

	// Return user's current bid amount
	c.JSON(http.StatusOK, gin.H{
		"bid": bid.BidAmount,
	})
}	