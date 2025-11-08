package helpers

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"shadow-streets/constants"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NotifyAuctionStart sends notifications to active users about a new auction
func NotifyAuctionStart(db *gorm.DB, c *gin.Context, notification AuctionStartNotification) {
	// Get active users
	activeUsers, err := GetActiveUsers(db, 24)
	if err != nil {
		log.Printf("[ERROR] Failed to get active users for auction notification: %v", err)
		return
	}

	log.Printf("[INFO] Found %d active users for auction notification", len(activeUsers))
	
	if len(activeUsers) == 0 {
		log.Printf("[WARNING] No active users found in the last 24 hours, trying to get all users instead")
		// If no active users found, get all users as fallback
		if err := db.Find(&activeUsers).Error; err != nil {
			log.Printf("[ERROR] Failed to get all users for auction notification: %v", err)
			return
		}
		log.Printf("[INFO] Found %d total users as fallback", len(activeUsers))
	}

	// Send notification to each active user (except the owner)
	notificationsSent := 0
	for _, user := range activeUsers {
		// Skip the auction owner
		if user.ID == notification.OwnerID {
			log.Printf("[INFO] Skipping notification for auction owner (UserID: %d)", user.ID)
			continue
		}

		title := GetLocalizedMessage(c, "auction.newItemAvailableTitle")
		message := fmt.Sprintf(
			GetLocalizedMessage(c, "auction.newItemAvailable"),
			notification.ItemName,
			notification.PropertyName,
			notification.StreetName,
			FormatNumber(notification.EntrancePrice),
			FormatTimeRemaining(notification.AuctionEndAt),
			notification.BuildingID,
		)

		if err := SendMessageToUserWithNotification(db, user.ID, title, message); err != nil {
			log.Printf("[ERROR] Failed to send auction notification to user %d: %v", user.ID, err)
		} else {
			notificationsSent++
		}
	}

	log.Printf("[INFO] Sent auction start notifications for item %s at %s to %d users (excluded owner %d)",
		notification.ItemName, notification.PropertyName, notificationsSent, notification.OwnerID)
}

// AuctionStartNotification contains information needed for auction start notifications
type AuctionStartNotification struct {
	PropertyID    uint      `json:"property_id"`
	PropertyName  string    `json:"property_name"`
	StreetName    string    `json:"street_name"`
	ItemName      string    `json:"item_name"`
	AuctionEndAt  time.Time `json:"auction_end_at"`
	EntrancePrice float64   `json:"entrance_price"`
	BuildingID    uint8     `json:"building_id"`    // Added building_id field
	OwnerID       uint      `json:"owner_id"`       // ID of the auction owner (should not receive notification)
}

// CreateOrUpdateBid handles creating a new bid or updating an existing one
func CreateOrUpdateBid(tx *gorm.DB, user *models.User, publicItem *models.PropertyPublicItem, propertyID uint, bidAmount float64) (*models.PropertyAuctionBid, error) {
	// Check if user already has a bid
	var existingBid models.PropertyAuctionBid
	err := tx.Where("public_item_id = ? AND user_id = ?", publicItem.ID, user.ID).First(&existingBid).Error

	if err == nil {
		// User has an existing bid, refund it first
		if err := AddMoneyToUser(user, existingBid.BidAmount, tx); err != nil {
			return nil, fmt.Errorf("failed to refund existing bid: %w", err)
		}

		// Deduct the new bid amount
		if err := SubtractMoneyFromUser(user, bidAmount, tx); err != nil {
			return nil, fmt.Errorf("failed to deduct new bid amount: %w", err)
		}

		// Update the bid amount
		if err := tx.Model(&existingBid).Update("bid_amount", bidAmount).Error; err != nil {
			return nil, fmt.Errorf("failed to update bid: %w", err)
		}
		return &existingBid, nil
	} else if err == gorm.ErrRecordNotFound {
		// Create new bid and deduct money
		if err := SubtractMoneyFromUser(user, bidAmount, tx); err != nil {
			return nil, fmt.Errorf("failed to deduct bid amount: %w", err)
		}

		newBid := models.PropertyAuctionBid{
			PublicItemID: publicItem.ID,
			PropertyID:   propertyID,
			UserID:       user.ID,
			BidAmount:    bidAmount,
		}

		if err := tx.Create(&newBid).Error; err != nil {
			return nil, fmt.Errorf("failed to create bid: %w", err)
		}
		return &newBid, nil
	}

	return nil, fmt.Errorf("database error: %w", err)
}

// ValidateBidRequest checks if a bid can be placed
func ValidateBidRequest(db *gorm.DB, user *models.User, propertyID uint, publicItemID uint, bidAmount float64) (*models.PropertyPublicItem, *models.UserProperty, error) {
	log.Printf("[ValidateBidRequest] Starting validation - User: %d, Property: %d, Item: %d, Bid: %f", 
		user.ID, propertyID, publicItemID, bidAmount)

	// Get the auction item
	var publicItem models.PropertyPublicItem
	if err := db.Where("id = ? AND property_id = ?", publicItemID, propertyID).First(&publicItem).Error; err != nil {
		log.Printf("[ValidateBidRequest] Failed to find public item: %v", err)
		if err == gorm.ErrRecordNotFound {
			return nil, nil, fmt.Errorf(constants.BID_ERROR_ITEM_NOT_FOUND)
		}
		return nil, nil, fmt.Errorf("%s: %w", constants.BID_ERROR_DATABASE, err)
	}
	log.Printf("[ValidateBidRequest] Found public item - Name: %s, EntrancePrice: %f, EndTime: %v", 
		publicItem.Name, publicItem.AuctionEntrancePrice, publicItem.AuctionEndAt)

	// Check if auction is still active
	if publicItem.AuctionEndAt == nil || publicItem.AuctionEndAt.Before(time.Now()) {
		log.Printf("[ValidateBidRequest] Auction has ended - EndTime: %v", publicItem.AuctionEndAt)
		return nil, nil, fmt.Errorf(constants.BID_ERROR_AUCTION_ENDED)
	}

	// Get property owner to prevent them from bidding on their own auction
	var property models.UserProperty
	if err := db.Where("id = ?", propertyID).First(&property).Error; err != nil {
		log.Printf("[ValidateBidRequest] Failed to find property: %v", err)
		return nil, nil, fmt.Errorf("%s: %w", constants.BID_ERROR_DATABASE, err)
	}
	log.Printf("[ValidateBidRequest] Found property - Owner: %d", property.UserID)

	// Check if user is not the property owner
	if property.UserID == user.ID {
		log.Printf("[ValidateBidRequest] User is the owner of the property")
		return nil, nil, fmt.Errorf(constants.BID_ERROR_OWN_ITEM)
	}

	// Check if bid amount is at least the entrance price
	if bidAmount < publicItem.AuctionEntrancePrice {
		log.Printf("[ValidateBidRequest] Bid too low - Bid: %f, Required: %f", bidAmount, publicItem.AuctionEntrancePrice)
		return nil, nil, fmt.Errorf("%s:%.2f", constants.BID_ERROR_BID_TOO_LOW, publicItem.AuctionEntrancePrice)
	}

	// Get user's existing bid if any
	var existingBid models.PropertyAuctionBid
	err := db.Where("public_item_id = ? AND user_id = ?", publicItemID, user.ID).First(&existingBid).Error
	
	// Calculate how much money the user needs
	var requiredMoney float64
	if err == nil {
		log.Printf("[ValidateBidRequest] Found existing bid - Amount: %f", existingBid.BidAmount)
		// User will get their existing bid refunded, so they only need the difference
		// If new bid is lower, this could be negative (meaning they'll get money back)
		requiredMoney = bidAmount - existingBid.BidAmount
		log.Printf("[ValidateBidRequest] Additional money required (can be negative): %f", requiredMoney)
	} else {
		// For new bids, they need the full amount
		requiredMoney = bidAmount
		log.Printf("[ValidateBidRequest] No existing bid, full amount required: %f", requiredMoney)
	}

	// Check if user has enough money for the bid (only check if they need more money)
	if requiredMoney > 0 {
		log.Printf("[ValidateBidRequest] Checking user money - Has: %f, Needs: %f", float64(user.Money), requiredMoney)
		if float64(user.Money) < requiredMoney {
			log.Printf("[ValidateBidRequest] User does not have enough money")
			return nil, nil, fmt.Errorf(constants.BID_ERROR_NOT_ENOUGH_MONEY)
		}
	} else {
		log.Printf("[ValidateBidRequest] User will get money back: %f", -requiredMoney)
	}

	log.Printf("[ValidateBidRequest] Validation successful")
	return &publicItem, &property, nil
}

// RefundAllBidsExceptWinner refunds all bids for a public item except the winning bid
func RefundAllBidsExceptWinner(tx *gorm.DB, publicItemID uint, winnerBidID uint) error {
	var bids []models.PropertyAuctionBid
	if err := tx.Where("public_item_id = ? AND id != ?", publicItemID, winnerBidID).Find(&bids).Error; err != nil {
		return fmt.Errorf("failed to fetch bids: %w", err)
	}

	for _, bid := range bids {
		var user models.User
		if err := tx.First(&user, bid.UserID).Error; err != nil {
			return fmt.Errorf("failed to fetch user %d: %w", bid.UserID, err)
		}

		if err := AddMoneyToUser(&user, bid.BidAmount, tx); err != nil {
			return fmt.Errorf("failed to refund bid for user %d: %w", bid.UserID, err)
		}
	}

	return nil
}

// GetHighestBid returns the highest bid for a public item
func GetHighestBid(db *gorm.DB, publicItemID uint) (*models.PropertyAuctionBid, error) {
	var bid models.PropertyAuctionBid
	if err := db.Where("public_item_id = ?", publicItemID).Order("bid_amount DESC").First(&bid).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to fetch highest bid: %w", err)
	}
	return &bid, nil
}

// NotifyAuctionBid sends a notification about a new bid to the property owner
func NotifyAuctionBid(db *gorm.DB, c *gin.Context, propertyOwnerID uint, publicItem *models.PropertyPublicItem, bidAmount float64) {
	title := GetLocalizedMessage(c, "auction.newBidReceivedTitle")
	message := fmt.Sprintf(
		GetLocalizedMessage(c, "auction.newBidReceived"),
		publicItem.Name,
	)

	SendMessageToUserWithNotification(
		db,
		propertyOwnerID,
		title,
		message,
	)
}

// RefundAllBids refunds all bids for a public item
func RefundAllBids(tx *gorm.DB, publicItemID uint) error {
	var bids []models.PropertyAuctionBid
	if err := tx.Where("public_item_id = ?", publicItemID).Find(&bids).Error; err != nil {
		return fmt.Errorf("failed to fetch bids: %w", err)
	}

	for _, bid := range bids {
		var user models.User
		if err := tx.First(&user, bid.UserID).Error; err != nil {
			return fmt.Errorf("failed to fetch user %d: %w", bid.UserID, err)
		}

		if err := AddMoneyToUser(&user, bid.BidAmount, tx); err != nil {
			return fmt.Errorf("failed to refund bid for user %d: %w", bid.UserID, err)
		}

		// Delete the bid after refunding
		if err := tx.Delete(&bid).Error; err != nil {
			return fmt.Errorf("failed to delete bid for user %d: %w", bid.UserID, err)
		}
	}

	return nil
}

// NotifyAuctionCancellation sends notifications to all bidders about auction cancellation using provided bids
func NotifyAuctionCancellation(db *gorm.DB, c *gin.Context, publicItem *models.PropertyPublicItem, propertyName string, bids []models.PropertyAuctionBid) error {
	for _, bid := range bids {
		title := GetLocalizedMessage(c, "auction.cancelledTitle")
		message := fmt.Sprintf(
			GetLocalizedMessage(c, "auction.cancelled"),
			publicItem.Name,
			FormatNumber(bid.BidAmount),
		)

		if err := SendMessageToUserWithNotification(db, bid.UserID, title, message); err != nil {
			log.Printf("[ERROR] Failed to send auction cancellation notification to user %d: %v", bid.UserID, err)
		}
	}

	return nil
}

// ValidateAuctionCancellation checks if an auction can be cancelled
func ValidateAuctionCancellation(db *gorm.DB, user *models.User, propertyID uint, publicItemID uint) (*models.PropertyPublicItem, *models.UserProperty, error) {
	// Get the auction item
	var publicItem models.PropertyPublicItem
	if err := db.Where("id = ? AND property_id = ?", publicItemID, propertyID).First(&publicItem).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, fmt.Errorf(constants.BID_ERROR_ITEM_NOT_FOUND)
		}
		return nil, nil, fmt.Errorf("%s: %w", constants.BID_ERROR_DATABASE, err)
	}

	// Check if auction hasn't ended
	if publicItem.AuctionEndAt != nil && publicItem.AuctionEndAt.Before(time.Now()) {
		return nil, nil, fmt.Errorf(constants.AUCTION_ERROR_ALREADY_ENDED)
	}

	// Get property to verify ownership
	var property models.UserProperty
	if err := db.Where("id = ?", propertyID).First(&property).Error; err != nil {
		return nil, nil, fmt.Errorf("%s: %w", constants.BID_ERROR_DATABASE, err)
	}

	// Check if user is the property owner
	if property.UserID != user.ID {
		return nil, nil, fmt.Errorf(constants.AUCTION_ERROR_NOT_OWNER)
	}

	return &publicItem, &property, nil
}

// ReturnItemToOwner returns an unsold auction item to the owner's inventory
func ReturnItemToOwner(tx *gorm.DB, publicItem *models.PropertyPublicItem, ownerID uint) error {
	switch publicItem.Type {
	case constants.ITEM_TYPE_WEAPON:
		weapon := models.UserWeaponItem{
			UserID:        ownerID,
			ItemID:        publicItem.ItemID,
			Name:          publicItem.Name,
			Damage:        publicItem.Damage, // Fixed: No longer casting from uint8
			Properties:    publicItem.Properties,
			BaseMainStats: publicItem.BaseMainStats,
			BaseSubStats:  publicItem.BaseSubStats,
			Quality:       int(publicItem.Quality),
			RequiredLevel: publicItem.RequiredLevel,
			Grade:         int(publicItem.Grade),
			Type:          constants.ITEM_TYPE_WEAPON,
		}
		if err := tx.Create(&weapon).Error; err != nil {
			return fmt.Errorf("failed to return weapon to owner: %w", err)
		}

	case constants.ITEM_TYPE_ARMOR:
		armor := models.UserArmorItem{
			UserID:        ownerID,
			ItemID:        publicItem.ItemID,
			Name:          publicItem.Name,
			Defence:       publicItem.Defence, // Fixed: No longer casting from uint8
			Properties:    publicItem.Properties,
			BaseMainStats: publicItem.BaseMainStats,
			BaseSubStats:  publicItem.BaseSubStats,
			Quality:       int(publicItem.Quality),
			RequiredLevel: publicItem.RequiredLevel,
			Grade:         int(publicItem.Grade),
			Type:          constants.ITEM_TYPE_ARMOR,
		}
		if err := tx.Create(&armor).Error; err != nil {
			return fmt.Errorf("failed to return armor to owner: %w", err)
		}

	case constants.ITEM_TYPE_HELMET:
		helmet := models.UserHelmetItem{
			UserID:        ownerID,
			ItemID:        publicItem.ItemID,
			Name:          publicItem.Name,
			Health:        publicItem.Health,
			Properties:    publicItem.Properties,
			BaseMainStats: publicItem.BaseMainStats,
			BaseSubStats:  publicItem.BaseSubStats,
			Quality:       int(publicItem.Quality),
			RequiredLevel: publicItem.RequiredLevel,
			Grade:         int(publicItem.Grade),
			Type:          constants.ITEM_TYPE_HELMET,
		}
		if err := tx.Create(&helmet).Error; err != nil {
			return fmt.Errorf("failed to return helmet to owner: %w", err)
		}

	default:
		return fmt.Errorf("unsupported item type: %d", publicItem.Type)
	}

	// Delete the public item after successful return to owner
	if err := tx.Delete(publicItem).Error; err != nil {
		return fmt.Errorf("failed to delete public item after return: %w", err)
	}

	return nil
}

// HandleEndedAuction processes an ended auction, handling bids and item transfer
func HandleEndedAuction(tx *gorm.DB, publicItem *models.PropertyPublicItem, property *models.UserProperty, mainDB *gorm.DB) error {
	// Get all bids for this item, ordered by bid amount descending
	var bids []models.PropertyAuctionBid
	if err := tx.Where("public_item_id = ?", publicItem.ID).
		Order("bid_amount DESC").
		Find(&bids).Error; err != nil {
		return fmt.Errorf("failed to fetch bids: %w", err)
	}

	if len(bids) == 0 {
		// No bids, return item to owner
		if err := ReturnItemToOwner(tx, publicItem, property.UserID); err != nil {
			return fmt.Errorf("failed to return item to owner: %w", err)
		}

		// Delete public item
		if err := tx.Delete(publicItem).Error; err != nil {
			return fmt.Errorf("failed to delete public item: %w", err)
		}

		// No notifications needed - no bidders to notify, and owner already knows their item didn't sell
		return nil
	}

	// Get highest bid amount
	highestBidAmount := bids[0].BidAmount

	// Find all bids with the highest amount
	var highestBids []models.PropertyAuctionBid
	for _, bid := range bids {
		if bid.BidAmount == highestBidAmount {
			highestBids = append(highestBids, bid)
		}
	}

	// Randomly select winner from highest bids
	winnerIdx := 0
	if len(highestBids) > 1 {
		winnerIdx = rand.Intn(len(highestBids))
	}
	winnerBid := highestBids[winnerIdx]

	// Transfer item to winner
	if err := TransferItemToWinner(tx, publicItem, winnerBid.UserID); err != nil {
		return fmt.Errorf("failed to transfer item to winner: %w", err)
	}

	// Transfer full bid amount to owner (no commission since it was charged at listing)
	var owner models.User
	if err := tx.First(&owner, property.UserID).Error; err != nil {
		return fmt.Errorf("failed to fetch owner: %w", err)
	}

	log.Printf("[AUCTION] Before money transfer - Owner ID: %d, Money: %.2f, Bid Amount: %.2f", owner.ID, owner.Money, winnerBid.BidAmount)
	if err := AddMoneyToUser(&owner, winnerBid.BidAmount, tx); err != nil {
		return fmt.Errorf("failed to transfer money to owner: %w", err)
	}
	log.Printf("[AUCTION] After money transfer - Owner ID: %d, Money: %.2f", owner.ID, owner.Money)

	// Refund all other bids
	log.Printf("[AUCTION] Processing %d total bids, winner bid ID: %d", len(bids), winnerBid.ID)
	for _, bid := range bids {
		if bid.ID != winnerBid.ID {
			var bidder models.User
			if err := tx.First(&bidder, bid.UserID).Error; err != nil {
				return fmt.Errorf("failed to fetch bidder %d: %w", bid.UserID, err)
			}

			log.Printf("[AUCTION] Refunding bid - Bidder ID: %d, Money before: %.2f, Refund amount: %.2f", bidder.ID, bidder.Money, bid.BidAmount)
			if err := AddMoneyToUser(&bidder, bid.BidAmount, tx); err != nil {
				return fmt.Errorf("failed to refund bid for user %d: %w", bid.UserID, err)
			}
			log.Printf("[AUCTION] After refund - Bidder ID: %d, Money: %.2f", bidder.ID, bidder.Money)
		} else {
			log.Printf("[AUCTION] Skipping refund for winner bid ID: %d (User ID: %d)", bid.ID, bid.UserID)
		}
	}

	// Get all bidders before deleting bids (for notifications)
	var allBids []models.PropertyAuctionBid
	if err := tx.Where("public_item_id = ?", publicItem.ID).Find(&allBids).Error; err != nil {
		return fmt.Errorf("failed to fetch bids for notifications: %w", err)
	}

	// Delete all bids
	if err := tx.Where("public_item_id = ?", publicItem.ID).Delete(&models.PropertyAuctionBid{}).Error; err != nil {
		return fmt.Errorf("failed to delete bids: %w", err)
	}

	// Delete public item
	if err := tx.Delete(publicItem).Error; err != nil {
		return fmt.Errorf("failed to delete public item: %w", err)
	}

	// Send notifications after successful transaction
	go func() {
		// Use the main DB connection for notifications to avoid transaction conflicts
		NotifyAuctionEndWithBids(mainDB, publicItem, property, &winnerBid.UserID, &winnerBid.BidAmount, allBids)
	}()

	return nil
}

// TransferItemToWinner creates the item in winner's inventory
func TransferItemToWinner(tx *gorm.DB, publicItem *models.PropertyPublicItem, winnerID uint) error {
	switch publicItem.Type {
	case constants.ITEM_TYPE_WEAPON:
		weapon := models.UserWeaponItem{
			UserID:        winnerID,
			ItemID:        publicItem.ItemID,
			Name:          publicItem.Name,
			Damage:        publicItem.Damage, // Fixed: No longer casting from uint8
			Properties:    publicItem.Properties,
			BaseMainStats: publicItem.BaseMainStats,
			BaseSubStats:  publicItem.BaseSubStats,
			Quality:       int(publicItem.Quality),
			RequiredLevel: uint16(publicItem.RequiredLevel),
			Grade:         int(publicItem.Grade),
			Type:          constants.ITEM_TYPE_WEAPON,
		}
		if err := tx.Create(&weapon).Error; err != nil {
			return fmt.Errorf("failed to create weapon item: %w", err)
		}

	case constants.ITEM_TYPE_ARMOR:
		armor := models.UserArmorItem{
			UserID:        winnerID,
			ItemID:        publicItem.ItemID,
			Name:          publicItem.Name,
			Defence:       publicItem.Defence, // Fixed: No longer casting from uint8
			Properties:    publicItem.Properties,
			BaseMainStats: publicItem.BaseMainStats,
			BaseSubStats:  publicItem.BaseSubStats,
			Quality:       int(publicItem.Quality),
			RequiredLevel: uint16(publicItem.RequiredLevel),
			Grade:         int(publicItem.Grade),
			Type:          constants.ITEM_TYPE_ARMOR,
		}
		if err := tx.Create(&armor).Error; err != nil {
			return fmt.Errorf("failed to create armor item: %w", err)
		}

	case constants.ITEM_TYPE_HELMET:
		helmet := models.UserHelmetItem{
			UserID:        winnerID,
			ItemID:        publicItem.ItemID,
			Name:          publicItem.Name,
			Health:        publicItem.Health,
			Properties:    publicItem.Properties,
			BaseMainStats: publicItem.BaseMainStats,
			BaseSubStats:  publicItem.BaseSubStats,
			Quality:       int(publicItem.Quality),
			RequiredLevel: uint16(publicItem.RequiredLevel),
			Grade:         int(publicItem.Grade),
			Type:          constants.ITEM_TYPE_HELMET,
		}
		if err := tx.Create(&helmet).Error; err != nil {
			return fmt.Errorf("failed to create helmet item: %w", err)
		}

	default:
		return fmt.Errorf("unsupported item type: %d", publicItem.Type)
	}

	return nil
}

// NotifyAuctionEnd sends notifications about auction results to all participants
func NotifyAuctionEnd(db *gorm.DB, publicItem *models.PropertyPublicItem, property *models.UserProperty, winnerID *uint, winningBid *float64) {
	// For backward compatibility, fetch bids if needed
	var allBids []models.PropertyAuctionBid
	if winnerID != nil {
		if err := db.Where("public_item_id = ?", publicItem.ID).Find(&allBids).Error; err != nil {
			log.Printf("Failed to fetch bids for notifications: %v", err)
			allBids = []models.PropertyAuctionBid{} // Continue with empty slice
		}
	}
	
	NotifyAuctionEndWithBids(db, publicItem, property, winnerID, winningBid, allBids)
}

// NotifyAuctionEndWithBids sends notifications about auction results to all participants using pre-fetched bids
func NotifyAuctionEndWithBids(db *gorm.DB, publicItem *models.PropertyPublicItem, property *models.UserProperty, winnerID *uint, winningBid *float64, allBids []models.PropertyAuctionBid) {
	// Notify owner
	var ownerTitle, ownerMessage string
	if winnerID != nil {
		// Get winner's username for the notification
		var winner models.User
		winnerName := "Unknown User"
		if err := db.First(&winner, *winnerID).Error; err == nil {
			winnerName = winner.Name
		}
		
		ownerTitle = "Auction Ended - Item Sold"
		ownerMessage = fmt.Sprintf(
			"Your auction for %s has ended. Winning bid: %.0f. You received: %.0f. Winner: %s",
			publicItem.Name,
			*winningBid,
			*winningBid, // Owner receives full amount (commission already deducted at listing)
			winnerName,
		)
	} else {
		ownerTitle = "Auction Ended - No Bids"
		ownerMessage = fmt.Sprintf(
			"Your %s auction ended with no bids. The item has been returned to your inventory.",
			publicItem.Name,
		)
	}

	SendMessageToUserWithNotification(
		db,
		property.UserID,
		ownerTitle,
		ownerMessage,
	)

	// If there was a winner, notify them and other bidders
	if winnerID != nil {
		// Notify winner
		winnerTitle := "Auction Won"
		winnerMessage := fmt.Sprintf(
			"Congratulations! You won the auction for %s from %s with a bid of %s. The item has been added to your inventory.",
			publicItem.Name,
			property.Name,
			FormatNumber(*winningBid),
		)

		SendMessageToUserWithNotification(
			db,
			*winnerID,
			winnerTitle,
			winnerMessage,
		)

		// Notify other bidders using pre-fetched bids
		loserTitle := "Auction Lost"
		loserMessage := fmt.Sprintf(
			"Someone else won the auction for %s from %s with a higher bid. Your bid has been refunded.",
			publicItem.Name,
			property.Name,
		)

		log.Printf("[AUCTION] Sending notifications to %d total bidders", len(allBids))
		for _, bid := range allBids {
			if bid.UserID != *winnerID {
				log.Printf("[AUCTION] Sending loss notification to bidder %d", bid.UserID)
				SendMessageToUserWithNotification(
					db,
					bid.UserID,
					loserTitle,
					loserMessage,
				)
			} else {
				log.Printf("[AUCTION] Skipping notification for winner %d", bid.UserID)
			}
		}
	}
}