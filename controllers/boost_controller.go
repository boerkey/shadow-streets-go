package controllers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	SHADOW_COIN_AD_LIMIT = 150.0
	SHADOW_COIN_GAIN = 10
)

func GetBoostList(c *gin.Context) {
	boosts := constants.BoostList

	// Create response with language translations and actual values
	response := make([]gin.H, len(boosts))
	for i, boost := range boosts {
		// Get name and description template from language file
		nameKey := fmt.Sprintf("boosts.%d.name", boost.ID)
		descKey := fmt.Sprintf("boosts.%d.description", boost.ID)
		
		// Prepare values for description template
		values := make([]interface{}, len(boost.BonusValues))
		for j, value := range boost.BonusValues {
			if boost.BonusMultiplier == 100 {
				values[j] = fmt.Sprintf("%.0f%%", value*boost.BonusMultiplier)
			} else {
				values[j] = fmt.Sprintf("%.0f", value*boost.BonusMultiplier)
			}
		}

		// Format description using template and values
		description := fmt.Sprintf(helpers.GetLocalizedMessage(c, descKey), values...)

		response[i] = gin.H{
			"id":          boost.ID,
			"name":        helpers.GetLocalizedMessage(c, nameKey),
			"description": description,
			"price":       boost.Price,
			"duration":    boost.Duration,
			"image_id":    boost.ImageID,
		}
	}

	c.JSON(http.StatusOK, gin.H{"boosts": response})
}

func GetMyBoosts(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}

	// Get user's active boosts
	var userBoosts []models.UserBoost
	if err := db.Where("user_id = ? AND ends_at > ?", user.ID, time.Now()).Find(&userBoosts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Create response with only necessary data
	response := make([]gin.H, len(userBoosts))
	for i, userBoost := range userBoosts {
		// Calculate remaining time in seconds
		remainingSeconds := int64(time.Until(userBoost.EndsAt).Seconds())
		if remainingSeconds < 0 {
			remainingSeconds = 0
		}

		response[i] = gin.H{
			"boost_id":         userBoost.BoostID,
			"ends_at":          userBoost.EndsAt,
			"ends_at_seconds":  remainingSeconds,
		}
	}

	c.JSON(http.StatusOK, gin.H{"boosts": response})
}

func ActivateBoost(c *gin.Context, db *gorm.DB) {
	var req struct {
		BoostID uint `json:"boost_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get user from database
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}

	// Find the boost in BoostList
	var boost *models.BoostData
	for _, b := range constants.BoostList {
		if b.ID == req.BoostID {
			boost = &b
			break
		}
	}
	if boost == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Check if user has enough shadow coins
	price := float64(boost.Price)
	if user.ShadowCoin < price {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}

	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}

	// Check if user already has this boost
	var existingBoost models.UserBoost
	err = tx.Where("user_id = ? AND boost_id = ?", user.ID, boost.ID).First(&existingBoost).Error

	if err == nil {
		// Boost exists, update EndsAt
		duration := time.Duration(boost.Duration) * time.Hour
		if err := tx.Model(&existingBoost).Update("ends_at", existingBoost.EndsAt.Add(duration)).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
			return
		}
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// Boost doesn't exist, create new one
		endsAt := time.Now().Add(time.Duration(boost.Duration) * time.Hour)
		newBoost := models.UserBoost{
			UserID:  user.ID,
			BoostID: boost.ID,
			EndsAt:  endsAt,
		}
		if err := tx.Create(&newBoost).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
			return
		}
	} else {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Deduct shadow coins
	if err := tx.Model(&user).Update("shadow_coin", user.ShadowCoin-price).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "boosts.error.failedToDeductCoins")})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "boosts.error.transactionFailed")})
		return
	}

	helpers.CalculateUserBonuses(db, user)

	// Return success message based on whether we extended or created a new boost
	successKey := "boosts.success.activated"
	if err == nil {
		successKey = "boosts.success.extended"
	}
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, successKey)})
}

func GetAdIds(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}
	
	// Default canGainReward to true, will be set to false if limit reached
	canGainReward := true
	
	// Find user's ad record
	var userAd models.UserAd
	result := db.Where("user_id = ?", user.ID).FirstOrCreate(&userAd, models.UserAd{UserID: user.ID})
	if result.Error == nil {
		// Check if daily limit is reached
		if userAd.GainedShadowCoins >= SHADOW_COIN_AD_LIMIT {
			canGainReward = false
		}
	}
	
	c.JSON(http.StatusOK, gin.H{
		"ios": []string{"ca-app-pub-8619066754565216/6960344762"},
		"android": []string{"ca-app-pub-8619066754565216/6860497752"},
		"can_gain_reward": canGainReward,
	})
}

func GainShadowCoinsWithAd(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}
	
	var userAd models.UserAd
	var gainedAmount float64 = 0
	limitReached := true
	
	err = db.Transaction(func(tx *gorm.DB) error {
		// Find or create user ad record
		if err := tx.Where("user_id = ?", user.ID).FirstOrCreate(&userAd, models.UserAd{UserID: user.ID}).Error; err != nil {
			return err
		}
		
		// Check if limit is reached
		if userAd.GainedShadowCoins < SHADOW_COIN_AD_LIMIT {
			limitReached = false
			
			// Generate random gain between min and max
			gainedAmount = SHADOW_COIN_GAIN 
			
			// Ensure not exceeding the limit
			if userAd.GainedShadowCoins + gainedAmount > SHADOW_COIN_AD_LIMIT {
				gainedAmount = SHADOW_COIN_AD_LIMIT - userAd.GainedShadowCoins
			}
			
			// Update user's shadow coin
			if err := tx.Model(user).Update("shadow_coin", gorm.Expr("shadow_coin + ?", gainedAmount)).Error; err != nil {
				return err
			}
			
			// Update user's ad record
			if err := tx.Model(&userAd).Update("gained_shadow_coins", gorm.Expr("gained_shadow_coins + ?", gainedAmount)).Error; err != nil {
				return err
			}
		}
		
		// Always increment watched_ads_count
		if err := tx.Model(&userAd).Update("watched_ads_count", gorm.Expr("watched_ads_count + ?", 1)).Error; err != nil {
			return err
		}
		
		return nil
	})
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}
	
	// Success response
	c.JSON(http.StatusOK, gin.H{
		"gained_amount": gainedAmount,
		"limit_reached": limitReached,
		"total_gained_today": userAd.GainedShadowCoins + gainedAmount,
		"watched_today": userAd.WatchedAdsCount + 1,
		"final_shadow_coin": user.ShadowCoin+gainedAmount,
	})
}

const DailyPackLimit = 3

func GetPacks(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}

	userPacks := models.UserPack{}
	// Use FirstOrCreate to find the record or create it if it doesn't exist
	// Initialize with UserID to ensure it's set correctly on creation
	result := db.Where("user_id = ?", user.ID).FirstOrCreate(&userPacks, models.UserPack{UserID: user.ID})
	if result.Error != nil {
		// Log the error, but proceed as the userPacks might still be usable (default empty struct)
		// or the error might be non-critical for this specific response.
		log.Printf("[ERROR] GetPacks: Failed to FirstOrCreate UserPack for UserID %d: %v", user.ID, result.Error)
		// Depending on requirements, you might want to return an error response here
	}
	
	// Localize Daily Packs
	localizedDailyPacks := make([]models.Pack, 0, len(constants.DailyPackList))
	for _, pack := range constants.DailyPackList {
		localizedPack := pack // Create a copy
		nameKey := fmt.Sprintf("daily_pack.%d.name", pack.ID)
		descKey := fmt.Sprintf("daily_pack.%d.description", pack.ID)
		localizedPack.Name = helpers.GetLocalizedMessage(c, nameKey)
		localizedPack.Description = helpers.GetLocalizedMessage(c, descKey)
		localizedPack.DailyLimit = DailyPackLimit
		localizedDailyPacks = append(localizedDailyPacks, localizedPack)
	}

	// Localize Sound Packs
	localizedSoundPacks := make([]models.Pack, 0, len(constants.SoundPackList))
	for _, pack := range constants.SoundPackList {
		localizedPack := pack // Create a copy
		nameKey := fmt.Sprintf("sound_pack.%d.name", pack.ID)
		descKey := fmt.Sprintf("sound_pack.%d.description", pack.ID)
		localizedPack.Name = helpers.GetLocalizedMessage(c, nameKey)
		localizedPack.Description = helpers.GetLocalizedMessage(c, descKey)
		localizedSoundPacks = append(localizedSoundPacks, localizedPack)
	}

	c.JSON(http.StatusOK, gin.H{
		"daily_packs": localizedDailyPacks, // Return localized list
		"sound_packs": localizedSoundPacks, // Return localized list
		"user_packs":  userPacks,
	})
}

func BuyPack(c *gin.Context, db *gorm.DB) {
	var req struct {
		PackID   uint   `json:"pack_id"`
		PackType uint8  `json:"pack_type"` // Expect uint8 matching constants.PACK_TYPE_*
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}

	var selectedPack *models.Pack
	var isDailyPack bool

	// Use numeric constants for pack type
	switch req.PackType {
	case constants.PACK_TYPE_DAILY:
		isDailyPack = true
		for i := range constants.DailyPackList {
			if constants.DailyPackList[i].ID == req.PackID {
				packCopy := constants.DailyPackList[i]
				packCopy.DailyLimit = DailyPackLimit // Ensure DailyLimit is set for checks
				selectedPack = &packCopy
				break
			}
		}
	case constants.PACK_TYPE_SOUND:
		isDailyPack = false
		for i := range constants.SoundPackList {
			if constants.SoundPackList[i].ID == req.PackID {
				packCopy := constants.SoundPackList[i]
				selectedPack = &packCopy
				break
			}
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	if selectedPack == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Fetch or create UserPack record
	userPacks := models.UserPack{UserID: user.ID} // Initialize with UserID
	if err := db.Where("user_id = ?", user.ID).FirstOrCreate(&userPacks).Error; err != nil {
		log.Printf("[ERROR] BuyPack: Failed to FirstOrCreate UserPack for UserID %d: %v", user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// --- Eligibility Checks using direct fields ---
	var currentPurchaseCount uint8
	var alreadyPurchased bool = false
	var fieldName string // To store the DB column name for updates

	if isDailyPack {
		// Construct field name dynamically
		fieldName = fmt.Sprintf("daily_pack_%d", selectedPack.ID)

		// Need to fetch the current count using reflection or a switch
		// For simplicity and given the current model structure, we'll keep the switch for reading the value
		switch selectedPack.ID {
		case 1:
			currentPurchaseCount = userPacks.DailyPack_1
		case 2:
			currentPurchaseCount = userPacks.DailyPack_2
		case 11:
			currentPurchaseCount = userPacks.DailyPack_11
		// Add more cases if you have DailyPack_3, etc.
		default:
			log.Printf("[ERROR] BuyPack: Unsupported Daily Pack ID %d for UserID %d while getting count", selectedPack.ID, user.ID)
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
			return
		}

		if currentPurchaseCount >= DailyPackLimit {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "packs.dailyLimitReached")})
			return
		}
	} else { // Sound pack (or other one-time purchase types)
		// Construct field name dynamically
		fieldName = fmt.Sprintf("sound_pack_%d", selectedPack.ID)

		// Similar to daily packs, keep switch for reading the value for simplicity
		switch selectedPack.ID {
		case 1:
			alreadyPurchased = userPacks.SoundPack_1 > 0
		// Add more cases if you have SoundPack_2, etc.
		default:
			log.Printf("[ERROR] BuyPack: Unsupported Sound Pack ID %d for UserID %d while checking purchase status", selectedPack.ID, user.ID)
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
			return
		}

		if alreadyPurchased {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "packs.alreadyPurchased")})
			return
		}
	}

	// Check price
	if user.ShadowCoin < float64(selectedPack.Price) {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughShadowCoin")})
		return
	}

	// --- Transaction for Purchase ---
	err = db.Transaction(func(tx *gorm.DB) error {
		// 1. Deduct cost
		if err := tx.Model(&user).Update("shadow_coin", gorm.Expr("shadow_coin - ?", selectedPack.Price)).Error; err != nil {
			return fmt.Errorf("failed to deduct shadow coins: %w", err)
		}

		// 2. Grant all rewards defined in the pack content using the shared helper
		if err := helpers.ProcessRewards(tx, user, selectedPack.Content); err != nil {
			// Return the error to trigger transaction rollback
			return fmt.Errorf("failed to process pack rewards for pack ID %d: %w", selectedPack.ID, err)
		}

		// 3. Update UserPack tracking using direct fields
		if fieldName == "" {
			// This should not happen if checks passed, but safety check
			return fmt.Errorf("internal error: pack field name not set for pack ID %d", selectedPack.ID)
		}

		if isDailyPack {
			// Increment the count for the specific daily pack field
			if err := tx.Model(&userPacks).Update(fieldName, gorm.Expr(fieldName+" + ?", 1)).Error; err != nil {
				return fmt.Errorf("failed to update daily pack count for %s: %w", fieldName, err)
			}

			// If this is the Special-Run Pack (ID: 11), add +3 to AvailableSpecialRuns
			if selectedPack.ID == 11 {
				if err := tx.Model(&models.UserTimeout{}).Where("user_id = ?", user.ID).
					Update("available_special_runs", gorm.Expr("available_special_runs + ?", 3)).Error; err != nil {
					return fmt.Errorf("failed to update available special runs: %w", err)
				}
				log.Printf("[INFO] Added +3 special runs for user %d after purchasing Special-Run Pack", user.ID)
			}
		} else { // Sound pack
			// Set the specific sound pack field to 1 (purchased)
			if err := tx.Model(&userPacks).Update(fieldName, 1).Error; err != nil {
				return fmt.Errorf("failed to update sound pack status for %s: %w", fieldName, err)
			}
		}

		return nil // Commit
	})

	if err != nil {
		log.Printf("[ERROR] BuyPack: Transaction failed for UserID %d, PackID %d, PackType %d: %v", user.ID, req.PackID, req.PackType, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "packs.error.purchaseFailed")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "packs.purchased")})
}