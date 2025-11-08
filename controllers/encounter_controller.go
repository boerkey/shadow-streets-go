package controllers

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetEncounters returns all encounters of the logged-in user with time ago
func GetEncounters(c *gin.Context, db *gorm.DB) {
	// Fetch the logged-in user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "error.unauthorized")})
		return
	}

	// Fetch user's timeout information to calculate attack cooldown
	var userTimeout models.UserTimeout
	var secondsUntilNextAttack int64 = 0
	
	if err := db.Where("user_id = ?", user.ID).First(&userTimeout).Error; err == nil {
		// If timeout record exists and LastAttackedAt is not nil
		if userTimeout.LastAttackedAt != nil {
			// Use same 30-minute cooldown as in fight_controller.go
			attackCooldownMinutes := constants.NEXT_ATTACK_COOLDOWN
			attackCooldownSeconds := attackCooldownMinutes * 60
			timeSinceLastAttack := time.Since(*userTimeout.LastAttackedAt).Seconds()
			
			if timeSinceLastAttack < float64(attackCooldownSeconds) {
				secondsUntilNextAttack = int64(attackCooldownSeconds) - int64(timeSinceLastAttack)
			}
		}
	}

	// Retrieve encounters where the user is involved
	var encounters []models.UserEncounter
	if err := db.Where("user_id = ?", user.ID).Find(&encounters).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}
	
	// Mark all encounters as read
	if len(encounters) > 0 {
		// Update encounters to mark them as read
		if err := db.Model(&models.UserEncounter{}).Where("user_id = ? AND is_read = ?", user.ID, false).Update("is_read", true).Error; err != nil {
			fmt.Printf("Error marking encounters as read: %v\n", err)
		}
	}

	// Prepare response with human-readable time and target cooldown information
	var response []map[string]interface{}
	
	// Get all encountered user IDs to fetch their cooldowns in one query
	var encounteredUserIDs []uint
	for _, encounter := range encounters {
		encounteredUserIDs = append(encounteredUserIDs, encounter.EncounteredUserID)
	}
	
	// Fetch timeout information for all encountered users in one query
	var targetTimeouts []models.UserTimeout
	db.Where("user_id IN ?", encounteredUserIDs).Find(&targetTimeouts)
	
	// Create a map for quick lookup
	targetTimeoutMap := make(map[uint]*models.UserTimeout)
	for i := range targetTimeouts {
		targetTimeoutMap[targetTimeouts[i].UserID] = &targetTimeouts[i]
	}
	
	for _, encounter := range encounters {
		// Calculate target cooldown if available
		var secondsUntilTargetAttackable int64 = 0
		if timeout, exists := targetTimeoutMap[encounter.EncounteredUserID]; exists && timeout.LastAttackReceivedAt != nil {
			targetCooldownMinutes := constants.NEXT_ATTACK_COOLDOWN_FOR_TARGET
			targetCooldownSeconds := targetCooldownMinutes * 60
			timeSinceLastAttack := time.Since(*timeout.LastAttackReceivedAt).Seconds()
			
			if timeSinceLastAttack < float64(targetCooldownSeconds) {
				secondsUntilTargetAttackable = int64(targetCooldownSeconds) - int64(timeSinceLastAttack)
			}
		}

		var encounteredUser models.User
		if err := db.First(&encounteredUser, encounter.EncounteredUserID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
			return
		}
		
		response = append(response, map[string]interface{}{
			"id":                       encounter.ID,
			"user_id":                  encounter.UserID,
			"encountered_user_id":      encounter.EncounteredUserID,
			"encountered_user_name":    encounter.EncounteredUserName,
			"encountered_user_level":   encounter.EncounteredUserLevel,
			"encountered_user_img_url": encounter.EncounteredUserImgURL,
			"encountered_user_avatar_frame_id": encounteredUser.AvatarFrameID,
			"has_searched":             encounter.HasSearched,
			"has_investigated":         encounter.HasInvestigated,
			"location_name":            encounter.LocationName,
			"encounter_location_x":     encounter.EncounterLocationX,
			"encounter_location_y":     encounter.EncounterLocationY,
			"encounter_location_b":     encounter.EncounterLocationB,
			"encounter_location_f":     encounter.EncounterLocationF,
			"found_location_x":         encounter.FoundLocationX,
			"found_location_y":         encounter.FoundLocationY,
			"created_at":               encounter.CreatedAt,
			"time_ago":                 helpers.GetTimeAgo(c, encounter.CreatedAt),
			"seconds_until_target_attackable": secondsUntilTargetAttackable,
			"is_read":                  true, // They're all read now after viewing
		})
	}

	// Return encounters as JSON with attack cooldown information
	c.JSON(http.StatusOK, gin.H{
		"encounters": response,
		"seconds_until_next_attack": secondsUntilNextAttack,
	})
}

func SearchEncounteredUser(c *gin.Context, db *gorm.DB) {
	var req struct {
		ID uint `json:"id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	var encounter models.UserEncounter
	if err := db.First(&encounter, req.ID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// 50% chance to find the encountered user
	found := rand.Intn(2) == 1

	if found {
		searchedUser, err := helpers.GetUserByID(encounter.EncounteredUserID, db)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "encounters.userNotFound")})
			return
		}

		db.Model(&encounter).Updates(models.UserEncounter{
			HasSearched:    true,
			FoundLocationX: searchedUser.LocationX,
			FoundLocationY: searchedUser.LocationY,
			EncounteredUserLevel: int16(searchedUser.Level),
		})

		c.JSON(http.StatusOK, gin.H{
			"message":          helpers.GetLocalizedMessage(c, "encounters.userFound"),
			"found_location_x": searchedUser.LocationX,
			"found_location_y": searchedUser.LocationY,
		})
	} else {
		db.Model(&encounter).Update("has_searched", true)
		// Reload encounter to check both flags
		db.First(&encounter, req.ID)
		if encounter.HasSearched && encounter.HasInvestigated {
			// Only delete the encounter if the user wasn't found
			// Check if FoundLocationX and FoundLocationY are both zero (no location found)
			if encounter.FoundLocationX == 0 && encounter.FoundLocationY == 0 {
				db.Delete(&encounter) // Delete only if both actions are completed and user wasn't found
			}
		}
		c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "encounters.userNotFound")})
	}
}

func InvestigateEncounteredUser(c *gin.Context, db *gorm.DB) {
	const successChance = 70

	var req struct {
		ID uint `json:"id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Retrieve the encounter
	var encounter models.UserEncounter
	if err := db.First(&encounter, req.ID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Retrieve the user who is requesting the investigation
	user, err := helpers.GetUserByID(encounter.UserID, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "common.userNotFound")})
		return
	}

	if user.Money < constants.INVESTIGATION_COST {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}

	// Deduct money from the user
	db.Model(&user).Update("money", user.Money-constants.INVESTIGATION_COST)

	// Find a random detective
	var detective models.User
	detectiveAvailable := db.Where("class = ?", constants.DETECTIVE).Order("RAND()").First(&detective).Error == nil

	// If a detective is available, pay them
	if detectiveAvailable {
		db.Model(&detective).Update("money", detective.Money+constants.INVESTIGATION_COST)
	}

	// Determine if the investigation is successful (70% chance)
	found := rand.Intn(100) < successChance

	if found {
		searchedUser, err := helpers.GetUserByID(encounter.EncounteredUserID, db)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "encounters.userNotFound")})
			return
		}

		db.Model(&encounter).Updates(models.UserEncounter{
			HasInvestigated: true,
			FoundLocationX:  searchedUser.LocationX,
			FoundLocationY:  searchedUser.LocationY,
			EncounteredUserLevel: int16(searchedUser.Level),
		})

		c.JSON(http.StatusOK, gin.H{
			"message":          helpers.GetLocalizedMessage(c, "encounters.userFound"),
			"found_location_x": searchedUser.LocationX,
			"found_location_y": searchedUser.LocationY,
		})
	} else {
		db.Model(&encounter).Update("has_investigated", true)
		// Reload encounter to check both flags
		db.First(&encounter, req.ID)
		if encounter.HasSearched && encounter.HasInvestigated {
			// Only delete the encounter if the user wasn't found
			// Check if FoundLocationX and FoundLocationY are both zero (no location found)
			if encounter.FoundLocationX == 0 && encounter.FoundLocationY == 0 {
				db.Delete(&encounter) // Delete only if both actions are completed and user wasn't found
			}
		}
		c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "encounters.userNotFound")})
	}
}

func RemoveOneEncounter(c *gin.Context, db *gorm.DB) {
	var req struct {
		ID uint `json:"id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get the current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check if user has enough S-coins
	if user.ShadowCoin < float64(constants.REMOVE_ONE_ENCOUNTER_COST) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughShadowCoin")})
		return
	}

	// Check if the encounter belongs to the user
	var encounter models.UserEncounter
	if err := db.Where("id = ? AND user_id = ?", req.ID, user.ID).First(&encounter).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Subtract S-coins from user
	if err := helpers.SubtractShadowCoinFromUser(user, float64(constants.REMOVE_ONE_ENCOUNTER_COST), tx); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	// Delete the encounter
	if err := tx.Delete(&encounter).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToCommitTransaction")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "encounters.encounterRemoved"),
	})
}

func RemoveAllEncounters(c *gin.Context, db *gorm.DB) {
	// Get the current user
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Check if user has enough S-coins
	if user.ShadowCoin < float64(constants.REMOVE_ALL_ENCOUNTERS_COST) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughShadowCoin")})
		return
	}

	// Check if user has any encounters to remove
	var encounterCount int64
	if err := db.Model(&models.UserEncounter{}).Where("user_id = ?", user.ID).Count(&encounterCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if encounterCount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "encounters.noEncountersToRemove")})
		return
	}

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Subtract S-coins from user
	if err := helpers.SubtractShadowCoinFromUser(user, float64(constants.REMOVE_ALL_ENCOUNTERS_COST), tx); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	// Delete all encounters for the user
	if err := tx.Where("user_id = ?", user.ID).Delete(&models.UserEncounter{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToCommitTransaction")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf(helpers.GetLocalizedMessage(c, "encounters.allEncountersRemoved"), encounterCount),
	})
}