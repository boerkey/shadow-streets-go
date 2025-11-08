package controllers

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
)

// BlackjackResult represents possible game outcomes
type BlackjackResult int

const (
	RESULT_CONTINUE BlackjackResult = iota
	RESULT_WIN
	RESULT_LOSE
	RESULT_PUSH
)

// Blackjack action constants
const (
	ACTION_HIT         = 1
	ACTION_STAND       = 2
	ACTION_DOUBLE_DOWN = 3
)

// Blackjack game status constants
const (
	// Game flow statuses
	BLACKJACK_STATUS_CONTINUE = "continue"
	// Final game outcomes
	BLACKJACK_STATUS_WIN         = "win"
	BLACKJACK_STATUS_LOSE        = "lose"
	BLACKJACK_STATUS_PUSH        = "push"
	BLACKJACK_STATUS_DEALER_BUST = "dealer_bust"
)

func GetCasinoDetails(c *gin.Context, db *gorm.DB) {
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
	if err := db.Where("id = ?", propertyID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	// Get casino upgrades to calculate bet limits
	var minBetAmount uint32 = constants.CASINO_DEFAULT_MINIMUM_BET_AMOUNT
	var maxBetAmount uint32 = constants.CASINO_DEFAULT_MAXIMUM_BET_AMOUNT

	var upgrade models.PropertyUpgrade
	err = db.Where("property_id = ? AND upgrade_id = ?", propertyID, constants.CasinoUpgrade1.ID).First(&upgrade).Error
	if err == nil {
		maxBetAmount += uint32(constants.CasinoUpgrade1.Bonus[upgrade.Level-1])
	}

	// Check for active bet
	var activeBet models.PropertyCasinoBet
	err = db.Where("property_id = ? AND user_id = ? AND status = ?",
		propertyID,
		user.ID,
		constants.PROPERTY_CASINO_BET_STATUS_IN_PROGRESS,
	).First(&activeBet).Error

	// Available games
	availableGames := []map[string]interface{}{
		{
			"id":   constants.PROPERTY_CASINO_GAME_ID_BLACKJACK,
			"name": "Blackjack",
		},
	}

	response := gin.H{
		"min_bet_amount":  minBetAmount,
		"max_bet_amount":  maxBetAmount,
		"available_games": availableGames,
	}

	// If there's an active bet, include it in the response
	if err == nil {
		response["active_bet"] = gin.H{
			"bet_id":       activeBet.ID,
			"bet_amount":   activeBet.BetAmount,
			"player_cards": activeBet.PlayerCards,
			"dealer_cards": activeBet.DealerCards,
			"status":       BLACKJACK_STATUS_CONTINUE,
		}
	}

	c.JSON(http.StatusOK, response)
}

func StartBlackjackBet(c *gin.Context, db *gorm.DB) {
	// Get request parameters
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
		BetAmount  uint `json:"bet_amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Get property
	var property models.UserProperty
	if err := db.Where("id = ?", req.PropertyID).First(&property).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	// Check if property is a casino
	if property.Type != constants.PROPERTY_TYPE_CASINO {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notCasino")})
		return
	}

	// Get casino upgrades to calculate bet limits
	var minBetAmount uint32 = constants.CASINO_DEFAULT_MINIMUM_BET_AMOUNT
	var maxBetAmount uint32 = constants.CASINO_DEFAULT_MAXIMUM_BET_AMOUNT

	var upgrade models.PropertyUpgrade
	err = db.Where("property_id = ? AND upgrade_id = ?", req.PropertyID, constants.CasinoUpgrade1.ID).First(&upgrade).Error
	if err == nil {
		maxBetAmount += uint32(constants.CasinoUpgrade1.Bonus[upgrade.Level-1])
	}

	// Validate bet amount
	if uint32(req.BetAmount) < minBetAmount || uint32(req.BetAmount) > maxBetAmount {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "casino.invalidBetAmount"), minBetAmount, maxBetAmount),
			"min":   minBetAmount,
			"max":   maxBetAmount,
		})
		return
	}

	// Check if casino has enough money to cover potential winnings
	// In blackjack, maximum win is 1.5x bet (for natural blackjack)
	maxPotentialWin := uint32(float64(req.BetAmount) * constants.CASINO_WIN_RATE)
	if property.Money < maxPotentialWin {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": helpers.GetLocalizedMessage(c, "casino.notEnoughMoney"),
		})
		return
	}

	// Check if user has enough money
	if user.Money < float64(req.BetAmount) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}

	// Deduct bet amount from user
	user.Money -= float64(req.BetAmount)
	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Initialize player and dealer cards
	playerCards := make(models.CardArray, 0)
	dealerCards := make(models.CardArray, 0)
	usedCards := make(map[uint16]bool)

	// Deal initial cards
	playerCards = append(playerCards, dealCard(usedCards), dealCard(usedCards))
	dealerCards = append(dealerCards, dealCard(usedCards))

	// Create new bet record
	bet := models.PropertyCasinoBet{
		PropertyID:   req.PropertyID,
		UserID:       user.ID,
		GameID:       constants.PROPERTY_CASINO_GAME_ID_BLACKJACK,
		BetAmount:    req.BetAmount,
		ResultAmount: -int(req.BetAmount), // Initially negative since we deducted the bet
		Status:       constants.PROPERTY_CASINO_BET_STATUS_IN_PROGRESS,
		PlayerCards:  playerCards,
		DealerCards:  dealerCards,
		CreatedAt:    time.Now(),
	}

	if err := db.Create(&bet).Error; err != nil {
		// If bet creation fails, refund the user
		user.Money += float64(req.BetAmount)
		db.Save(&user)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Return game state
	c.JSON(http.StatusOK, gin.H{
		"bet_id":       bet.ID,
		"player_cards": bet.PlayerCards,
		"dealer_cards": bet.DealerCards,
		"bet_amount":   req.BetAmount,
	})
}

func DoNextBlackjackAction(c *gin.Context, db *gorm.DB) {
	// Get user from context
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Get bet ID from request
	var request struct {
		BetID  uint   `json:"bet_id" binding:"required"`
		Action string `json:"action" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get bet record
	var bet models.PropertyCasinoBet
	if err := db.First(&bet, request.BetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "casino.betNotFound")})
		return
	}

	// Verify bet belongs to user
	if bet.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Verify bet is not completed
	if bet.Status != constants.PROPERTY_CASINO_BET_STATUS_IN_PROGRESS {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "casino.betAlreadyCompleted")})
		return
	}

	// Get property
	var property models.UserProperty
	if err := db.First(&property, bet.PropertyID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}

	// Verify property is a casino
	if property.Type != constants.PROPERTY_TYPE_CASINO {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "casino.notCasino")})
		return
	}

	// Initialize result variables
	var message string
	var result BlackjackResult

	// Process action
	switch request.Action {
	case "hit":
		// Deal new card to player
		usedCards := make(map[uint16]bool)
		for _, card := range bet.PlayerCards {
			usedCards[card] = true
		}
		for _, card := range bet.DealerCards {
			usedCards[card] = true
		}
		newCard := dealCard(usedCards)
		bet.PlayerCards = append(bet.PlayerCards, newCard)

		// Check if player busted
		playerTotal := calculateHandTotal(bet.PlayerCards)
		fmt.Printf("Player cards after hit: %v, Total: %d\n", bet.PlayerCards, playerTotal)

		if playerTotal > 21 {
			// Player busts, game over
			message = "bust"
			result = RESULT_LOSE

			// Complete dealer's hand
			for calculateHandTotal(bet.DealerCards) < 17 {
				newCard := dealCard(usedCards)
				bet.DealerCards = append(bet.DealerCards, newCard)
			}

			// Check if dealer also busted
			dealerTotal := calculateHandTotal(bet.DealerCards)
			fmt.Printf("Dealer cards after player bust: %v, Total: %d\n", bet.DealerCards, dealerTotal)
			if dealerTotal > 21 {
				message = "both_bust"
				// Keep result as LOSE since player busted first
			}
		} else {
			// Continue game
			message = "continue"
			result = RESULT_CONTINUE
		}

	case "stand":
		// Check for natural blackjack first
		if isNaturalBlackjack(bet.PlayerCards) {
			message = "blackjack"
			result = RESULT_WIN
		} else {
			// Dealer's turn
			message = "dealer_turn"
			result = RESULT_CONTINUE

			// Dealer draws until 17 or higher
			usedCards := make(map[uint16]bool)
			for _, card := range bet.PlayerCards {
				usedCards[card] = true
			}
			for _, card := range bet.DealerCards {
				usedCards[card] = true
			}

			// Debug logging for initial dealer cards
			fmt.Printf("Initial dealer cards: %v, Total: %d\n", bet.DealerCards, calculateHandTotal(bet.DealerCards))

			for calculateHandTotal(bet.DealerCards) < 17 {
				newCard := dealCard(usedCards)
				bet.DealerCards = append(bet.DealerCards, newCard)
				fmt.Printf("Dealer drew card: %d, New total: %d\n", newCard, calculateHandTotal(bet.DealerCards))
			}

			// Compare totals
			playerTotal := calculateHandTotal(bet.PlayerCards)
			dealerTotal := calculateHandTotal(bet.DealerCards)

			// Debug logging
			fmt.Printf("Final player cards: %v, Total: %d\n", bet.PlayerCards, playerTotal)
			fmt.Printf("Final dealer cards: %v, Total: %d\n", bet.DealerCards, dealerTotal)

			if dealerTotal > 21 {
				// Dealer busts, player wins
				message = "dealer_bust"
				result = RESULT_WIN
			} else if dealerTotal == 21 {
				// Dealer has 21, player loses unless they also have 21
				if playerTotal == 21 {
					message = "push"
					result = RESULT_PUSH
				} else {
					message = "lose"
					result = RESULT_LOSE
				}
			} else if playerTotal > dealerTotal {
				// Player wins
				message = "win"
				result = RESULT_WIN
			} else if playerTotal < dealerTotal {
				// Player loses
				message = "lose"
				result = RESULT_LOSE
			} else {
				// Push (tie) - both have same total
				message = "push"
				result = RESULT_PUSH
			}
		}

	case "double":
		// Verify player has enough money
		if user.Money < float64(bet.BetAmount) {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
			return
		}

		// Verify property has enough money to cover potential winnings
		potentialWinnings := uint32(bet.BetAmount * 2)
		if property.Money < potentialWinnings {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     helpers.GetLocalizedMessage(c, "casino.notEnoughMoney"),
				"required":  potentialWinnings,
				"available": property.Money,
			})
			return
		}

		// Deduct additional bet from user
		user.Money -= float64(bet.BetAmount)
		if err := db.Save(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// Update bet amount
		bet.BetAmount *= 2
		if err := db.Save(&bet).Error; err != nil {
			// Revert user's money if bet update fails
			user.Money += float64(bet.BetAmount / 2)
			db.Save(&user)
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// Deal one more card to player
		usedCards := make(map[uint16]bool)
		for _, card := range bet.PlayerCards {
			usedCards[card] = true
		}
		for _, card := range bet.DealerCards {
			usedCards[card] = true
		}
		newCard := dealCard(usedCards)
		bet.PlayerCards = append(bet.PlayerCards, newCard)

		// Check if player busted
		if isBusted(bet.PlayerCards) {
			// Player busts, game over
			message = "bust"
			result = RESULT_LOSE
		} else {
			// Dealer's turn
			message = "dealer_turn"
			result = RESULT_CONTINUE

			// Dealer draws until 17 or higher
			for calculateHandTotal(bet.DealerCards) < 17 {
				newCard := dealCard(usedCards)
				bet.DealerCards = append(bet.DealerCards, newCard)
			}

			// Compare totals
			playerTotal := calculateHandTotal(bet.PlayerCards)
			dealerTotal := calculateHandTotal(bet.DealerCards)

			if dealerTotal > 21 {
				// Dealer busts, player wins
				message = "dealer_bust"
				result = RESULT_WIN
			} else if playerTotal > dealerTotal {
				// Player wins
				message = "win"
				result = RESULT_WIN
			} else if playerTotal < dealerTotal {
				// Player loses
				message = "lose"
				result = RESULT_LOSE
			} else {
				// Push (tie) - both have same total
				message = "push"
				result = RESULT_PUSH
			}
		}

	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "casino.invalidAction")})
		return
	}

	// Handle game result
	switch result {
	case RESULT_CONTINUE:
		// Just update the bet record
		if err := db.Save(&bet).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// For continue status, only show dealer's first card
		visibleDealerCards := make([]uint16, 1)
		visibleDealerCards[0] = bet.DealerCards[0]

		c.JSON(http.StatusOK, gin.H{
			"status":       BLACKJACK_STATUS_CONTINUE,
			"message":      message,
			"player_cards": bet.PlayerCards,
			"dealer_cards": visibleDealerCards,
		})

	case RESULT_WIN:
		// Calculate winnings (1.5x for blackjack, 1x for regular win)
		winMultiplier := float64(1.0)
		if message == "blackjack" {
			winMultiplier = 1.5
		}

		// Calculate winnings, which should be the additional money beyond the original bet
		winnings := uint(float64(bet.BetAmount) * winMultiplier)
		
		// Start database transaction to ensure atomicity
		tx := db.Begin()
		if tx.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		
		// Check for self-casino (user playing in their own casino)
		isSelfCasino := property.UserID == user.ID
		if isSelfCasino {
			fmt.Printf("SELF-CASINO WIN: User %d won %d in their own casino (ID: %d)\n", 
				user.ID, winnings, property.ID)
		}

		// Calculate net winnings after tribute
		netWinnings, tributePaid := helpers.GetTributeCutFromMoney(tx, user, int(winnings), constants.TRIBUTE_SOURCE_TYPE_CASINO)
		if tributePaid > 0 {
			log.Printf("[INFO] Casino Win: User %d paid tribute of %d from winnings %d", user.ID, tributePaid, winnings)
		}
		
		// Add back both the original bet and the net winnings to user
		user.Money += float64(bet.BetAmount) + float64(netWinnings)
		if err := tx.Save(&user).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		
		// Add prestige and statistics in the transaction using net winnings
		helpers.AddPrestigeToUser(user, helpers.CalculatePrestigeGained(uint64(netWinnings), constants.PRESTIGE_ACTIVITY_GAMBLING), tx)
		helpers.AddToUserStatistic(tx, user.ID, constants.STATISTIC_GAMBLING_GAIN, float64(netWinnings))
		
		// Update property's money (deduct netWinnings plus original bet)
		// The casino pays out the netWinnings to the player, and the original bet is returned.
		// The tribute was already handled and paid by the player from their gross winnings.
		totalDeductionFromCasino := uint32(bet.BetAmount + uint(netWinnings))
		
		// Check if property has enough money to pay
		if property.Money < totalDeductionFromCasino {
			// Casino doesn't have enough money to pay - this is the problematic case
			fmt.Printf("CRITICAL: Casino ID %d doesn't have enough money to pay winnings. Has: %d, Needs: %d\n", 
				property.ID, property.Money, totalDeductionFromCasino)
			
			// Only deduct what's available then set to 0
			actualDeduction := property.Money
			property.Money = 0
			
			// Log the exact issue that would have caused the 4-billion overflow
			fmt.Printf("PREVENTED UINT32 UNDERFLOW: Attempting to subtract %d from %d would cause underflow\n",
				totalDeductionFromCasino, actualDeduction)
			
			// Record this event
			if isSelfCasino {
				fmt.Printf("SELF-CASINO ERROR: User %d would have triggered uint32 underflow in their own casino (ID: %d)\n", 
					user.ID, property.ID)
			}
		} else {
			// Normal case - casino has enough money
			property.Money -= totalDeductionFromCasino
		}
		
		if err := tx.Save(&property).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// Update bet record
		bet.Status = constants.PROPERTY_CASINO_BET_STATUS_WIN
		bet.ResultAmount = int(bet.BetAmount + uint(netWinnings)) // Reflects net gain for user on top of bet
		if err := tx.Save(&bet).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		
		// Commit the transaction
		if err := tx.Commit().Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// For win status, show all dealer cards
		c.JSON(http.StatusOK, gin.H{
			"status":       BLACKJACK_STATUS_WIN,
			"message":      message,
			"winnings":     netWinnings, // Show net winnings to the user
			"player_cards": bet.PlayerCards,
			"dealer_cards": bet.DealerCards,
			"player_total": calculateHandTotal(bet.PlayerCards),
			"dealer_total": calculateHandTotal(bet.DealerCards),
		})

	case RESULT_LOSE:
		// Start database transaction
		tx := db.Begin()
		if tx.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		
		// Check for self-casino
		isSelfCasino := property.UserID == user.ID
		if isSelfCasino {
			fmt.Printf("SELF-CASINO LOSS: User %d lost %d in their own casino (ID: %d)\n", 
				user.ID, bet.BetAmount, property.ID)
		}
		
		// Calculate how much to add to the property's money
		// Prevent potential overflow by checking maximum value
		var moneyToAdd uint32
		maxSafeMoney := ^uint32(0) - property.Money // Maximum that can be added without overflow
		
		if uint32(bet.BetAmount) > maxSafeMoney {
			// If adding bet amount would overflow, cap at max safe value
			moneyToAdd = maxSafeMoney
			fmt.Printf("WARNING: Casino ID %d money would overflow. Capping addition at %d\n", 
				property.ID, moneyToAdd)
		} else {
			moneyToAdd = uint32(bet.BetAmount)
		}
		
		// Update property's money
		property.Money += moneyToAdd
		
		// Add negative prestige for losing
		negativeMultiplier := -0.9
		helpers.AddPrestigeToUser(user, helpers.CalculatePrestigeGained(uint64(float64(bet.BetAmount)*negativeMultiplier), constants.PRESTIGE_ACTIVITY_GAMBLING), tx)
		
		if err := tx.Save(&property).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// Update bet record
		bet.Status = constants.PROPERTY_CASINO_BET_STATUS_LOSE
		bet.ResultAmount = -int(bet.BetAmount)
		if err := tx.Save(&bet).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		
		// Commit the transaction
		if err := tx.Commit().Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// For lose status, show all dealer cards
		// Ensure we have all dealer cards
		if len(bet.DealerCards) < 2 {
			// If dealer only has one card, they need to draw more
			usedCards := make(map[uint16]bool)
			for _, card := range bet.PlayerCards {
				usedCards[card] = true
			}
			for _, card := range bet.DealerCards {
				usedCards[card] = true
			}

			// Dealer draws until 17 or higher
			for calculateHandTotal(bet.DealerCards) < 17 {
				newCard := dealCard(usedCards)
				bet.DealerCards = append(bet.DealerCards, newCard)
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"status":       BLACKJACK_STATUS_LOSE,
			"message":      message,
			"bet_amount":   bet.BetAmount,
			"bet_id":       bet.ID,
			"player_cards": bet.PlayerCards,
			"dealer_cards": bet.DealerCards, // Show all dealer cards
			"player_total": calculateHandTotal(bet.PlayerCards),
			"dealer_total": calculateHandTotal(bet.DealerCards),
		})

	case RESULT_PUSH:
		// Start transaction
		tx := db.Begin()
		if tx.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		
		// Return bet to user
		user.Money += float64(bet.BetAmount)
		if err := tx.Save(&user).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// Update bet record
		bet.Status = constants.PROPERTY_CASINO_BET_STATUS_PUSH
		bet.ResultAmount = 0
		if err := tx.Save(&bet).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		
		// Commit transaction
		if err := tx.Commit().Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}

		// For push status, show all dealer cards
		c.JSON(http.StatusOK, gin.H{
			"status":       BLACKJACK_STATUS_PUSH,
			"message":      message,
			"player_cards": bet.PlayerCards,
			"dealer_cards": bet.DealerCards,
			"player_total": calculateHandTotal(bet.PlayerCards),
			"dealer_total": calculateHandTotal(bet.DealerCards),
		})
	}
}

// Helper function to deal a new card from the deck
func dealCard(usedCards map[uint16]bool) uint16 {
	for {
		card := uint16(rand.Intn(52) + 1)
		if !usedCards[card] {
			usedCards[card] = true
			return card
		}
	}
}

// Helper function to check for natural blackjack (21 with first two cards)
func isNaturalBlackjack(cards []uint16) bool {
	if len(cards) != 2 {
		return false
	}
	return calculateHandTotal(cards) == 21
}

// calculateHandTotal calculates the total value of a blackjack hand
func calculateHandTotal(cards []uint16) int {
	total := 0
	aces := 0

	for _, card := range cards {
		// Card numbers are 1-52. Subtract 1 for 0-based rank calculation.
		zeroBasedCard := card - 1
		rank := int(zeroBasedCard % 13) // 0=Ace, 1=2, ..., 10=Jack, 11=Queen, 12=King

		value := 0
		if rank == 0 { // Ace
			aces++
			value = 11
		} else if rank >= 10 { // Face cards (Jack, Queen, King)
			value = 10
		} else { // Number cards (2-10)
			value = rank + 1
		}
		total += value
	}

	// Adjust for aces if total is over 21
	for total > 21 && aces > 0 {
		total -= 10
		aces--
	}

	// Debug logging (Keep or adjust as needed)
	fmt.Printf("Cards: %v, Ranks: ", cards)
	for _, card := range cards {
		zeroBasedCard := card - 1
		rank := int(zeroBasedCard % 13)
		fmt.Printf("%d ", rank)
	}
	fmt.Printf(", Total: %d\n", total)

	return total
}

// Helper function to check if hand is busted
func isBusted(cards []uint16) bool {
	return calculateHandTotal(cards) > 21
}
