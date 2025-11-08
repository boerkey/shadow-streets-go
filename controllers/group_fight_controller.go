package controllers

import (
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

// JoinGroupFight allows a player to join an active group fight
func JoinGroupFight(c *gin.Context, db *gorm.DB) {
	
	var req struct {
		GroupFightID uint `json:"group_fight_id"`
		SideID       uint `json:"side_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get user from context
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // helpers.GetUser already sends JSON response
	}

	// The check for existing participation is now handled below,
	// which correctly manages rejoining after being defeated.
	// isCurrentlyInFight, err := helpers.IsUserInActiveGroupFight(db, user.ID)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
	// 	return
	// }
	// if isCurrentlyInFight {
	// 	c.JSON(http.StatusConflict, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.alreadyInFight")})
	// 	return
	// }
	
	// Validate the group fight exists and is joinable
	var groupFight models.GroupFight
	if err := db.Where("id = ? AND (status = ? OR status = ?)", 
		req.GroupFightID, 
		constants.GROUP_FIGHT_STATUS_PREPARING,
		constants.GROUP_FIGHT_STATUS_FIGHTING,
	).First(&groupFight).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.notJoinable")})
		return
	}

	// Validate side ID
	if req.SideID != constants.GROUP_FIGHT_SIDE_ATTACKER && req.SideID != constants.GROUP_FIGHT_SIDE_DEFENDER {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.invalidSide")})
		return
	}

	// Check if user is at the correct location
	if user.LocationX != groupFight.LocationX || user.LocationY != groupFight.LocationY {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.wrongLocation")})
		return
	}

	// Check if the user is rejoining after being defeated
	var existingParticipant models.GroupFightUser
	err = db.Where("user_id = ? AND group_fight_id = ?", user.ID, req.GroupFightID).First(&existingParticipant).Error
	if err == nil {
		// User exists. If they were defeated, reactivate them in a transaction.
		if existingParticipant.Status == constants.GROUP_FIGHT_USER_STATUS_DEFEATED {
			tx := db.Begin()
			if tx.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
				return
			}

			existingParticipant.Status = constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT
			existingParticipant.Health = user.Health // Restore health
			if err := tx.Save(&existingParticipant).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
				return
			}

			// IMPORTANT: Sync the player's stats to recalculate damage/defense based on current health and equipment
			if err := helpers.SyncGroupFightUserStatsWithTx(tx, db, &existingParticipant); err != nil {
				log.Printf("[GROUP_FIGHT] Warning: Failed to sync stats for rejoining user %d: %v", user.ID, err)
				// Don't fail the rejoin if sync fails, but log the warning
			}

			// If they are a defender, check if they should become the leader
			if existingParticipant.SideID == constants.GROUP_FIGHT_SIDE_DEFENDER {
				if err := helpers.UpdateDefenderSideLeadership(tx, uint(req.GroupFightID), user); err != nil {
					tx.Rollback()
					log.Printf("[GROUP_FIGHT] Failed to update defender leadership on rejoin: %v", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
					return
				}
			}

			if err := tx.Commit().Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
				return
			}

			c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "group_fight.success.rejoined")})
			return
		}

		// If user is already in the fight and not defeated, they can't join again.
		c.JSON(http.StatusConflict, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.alreadyInFight")})
		return
	} else if err != gorm.ErrRecordNotFound {
		// Handle potential database errors when checking for existing participant
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// All checks passed, create the participant in a transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Calculate initial damage and defense
	initialDamage := helpers.CalculateDamage(db, *user)
	initialDefence := helpers.CalculateDefence(db, *user)

	// Create group fight user record
	groupFightUser := models.GroupFightUser{
		UserID:               user.ID,
		SideID:               req.SideID,
		GroupFightID:         req.GroupFightID,
		Status:               constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT,
		Strength:             user.Strength,
		Dexterity:            user.Dexterity,
		Intelligence:         user.Intelligence,
		Charisma:             user.Charisma,
		Damage:               initialDamage,
		Defence:              initialDefence,
		InitialDamage:        initialDamage,
		InitialDefence:       initialDefence,
		Health:               user.Health,
		MaxHealth:            float64(helpers.GetMaxHealth(db, user)),
		GainedMoney:          0,
		GainedShadowCoin:     0,
		GainedExperience:     0,
		TotalDealtDamage:     0,
		TotalReceivedDamage:  0,
	}

	if err := tx.Create(&groupFightUser).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.failedToJoin")})
		return
	}

	// IMPORTANT: Immediately sync the user's stats to ensure they have current equipment/stats
	if err := helpers.SyncGroupFightUserStatsWithTx(tx, db, &groupFightUser); err != nil {
		log.Printf("[GROUP_FIGHT] Warning: Failed to sync initial stats for user %d joining fight %d: %v", 
			user.ID, req.GroupFightID, err)
		// Don't fail the join if sync fails, but log the warning
	}

	// Update user status
	if err := tx.Model(user).Update("status", constants.USER_STATUS_IN_GROUP_FIGHT).Error; err != nil {
		// Rollback the group fight user creation
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.failedToUpdate")})
		return
	}

	// If the new participant is a defender, check for leadership change
	if groupFightUser.SideID == constants.GROUP_FIGHT_SIDE_DEFENDER {
		if err := helpers.UpdateDefenderSideLeadership(tx, uint(req.GroupFightID), user); err != nil {
			tx.Rollback()
			log.Printf("[GROUP_FIGHT] Failed to update defender leadership on join: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "group_fight.success.joined"),
		"group_fight_id": req.GroupFightID,
		"side_id": req.SideID,
	})
}

// GroupFightResponse represents the common response structure for group fights
type GroupFightResponse struct {
	ID              uint      `json:"id"`
	Status          uint8     `json:"status"`
	Round           uint8     `json:"round"`
	LocationX       int8      `json:"location_x"`
	LocationY       int8      `json:"location_y"`
	LocationB       uint8     `json:"location_b"`
	LocationName    string    `json:"location_name"`
	PropertyID      uint      `json:"property_id"`
	CreatedAt       time.Time `json:"created_at"`
	StatusText      string    `json:"status_text"`
	AttackerName    string    `json:"attacker_name"`
	DefenderName    string    `json:"defender_name"`
	AttackerImgURL  string    `json:"attacker_img_url"`
	DefenderImgURL  string    `json:"defender_img_url"`
	IsActive        bool      `json:"is_active"`
	TimeAgo         string    `json:"time_ago"`
}

// getGroupFightStatusText generates a concise status text for group fights
func getGroupFightStatusText(gf models.GroupFight, attackerName, defenderName string) string {
	switch gf.Status {
	case constants.GROUP_FIGHT_STATUS_PREPARING:
		if gf.StartsAt != nil {
			timeUntilStart := time.Until(*gf.StartsAt)
			if timeUntilStart > 0 {
				// Format as hh:mm for time remaining
				hours := int(timeUntilStart.Hours())
				minutes := int(timeUntilStart.Minutes()) % 60
				return fmt.Sprintf("Preparing %02d:%02d", hours, minutes)
			} else {
				return "Preparing 00:00"
			}
		} else {
			return "Preparing"
		}
	case constants.GROUP_FIGHT_STATUS_FIGHTING:
		return fmt.Sprintf("Active Round %d/%d", gf.Round, gf.EndRound)
	case constants.GROUP_FIGHT_STATUS_FINISHED:
		// Determine winner and display result
		switch gf.WinnerSide {
		case constants.GROUP_FIGHT_SIDE_ATTACKER:
			if attackerName != "" {
				return fmt.Sprintf("Finished - %s won", attackerName)
			} else {
				return "Finished - Attackers won"
			}
		case constants.GROUP_FIGHT_SIDE_DEFENDER:
			if defenderName != "" {
				return fmt.Sprintf("Finished - %s won", defenderName)
			} else {
				return "Finished - Defenders won"
			}
		case 0: // No winner (stalemate)
			return "Finished - Stalemate"
		default:
			return "Finished"
		}
	default:
		return "Unknown status"
	}
}

// getLocationName determines the proper location name based on priority: Property -> Building -> Street
func getLocationName(db *gorm.DB, gf models.GroupFight) string {
	// Priority 0: If LocationName is already set in the model, use it
	if gf.LocationName != "" {
		return gf.LocationName
	}
	
	// Priority 1: If PropertyID is set, get the property name
	if gf.PropertyID > 0 {
		var property models.UserProperty
		if err := db.Select("name").Where("id = ?", gf.PropertyID).First(&property).Error; err == nil {
			return property.Name
		}
	}
	
	// Priority 2: If LocationB > 0, it's a building level
	if gf.LocationB > 0 {
		return fmt.Sprintf("Building %d", gf.LocationB)
	}
	
	// Priority 3: Default to street level
	return helpers.GetStreetNameFromCoordinates(gf.LocationX, gf.LocationY)
}

// enrichGroupFightResponse creates a GroupFightResponse from a GroupFight model
func enrichGroupFightResponse(c *gin.Context, db *gorm.DB, gf models.GroupFight) GroupFightResponse {
	// Get location name based on priority
	locationName := getLocationName(db, gf)

	// Get attacker and defender names and image URLs from sides
	var attackerName, defenderName, attackerImgURL, defenderImgURL string
	for _, side := range gf.GroupFightSides {
		if side.SideID == constants.GROUP_FIGHT_SIDE_ATTACKER {
			attackerName = side.Name
			attackerImgURL = side.ImgURL
		} else if side.SideID == constants.GROUP_FIGHT_SIDE_DEFENDER {
			defenderName = side.Name
			defenderImgURL = side.ImgURL
		}
	}

	// Get status text using helper
	statusText := getGroupFightStatusText(gf, attackerName, defenderName)

	return GroupFightResponse{
		ID:             gf.ID,
		Status:         gf.Status,
		Round:          gf.Round,
		LocationX:      gf.LocationX,
		LocationY:      gf.LocationY,
		LocationB:      gf.LocationB,
		LocationName:   locationName,
		PropertyID:     gf.PropertyID,
		CreatedAt:      gf.CreatedAt,
		StatusText:     statusText,
		AttackerName:   attackerName,
		DefenderName:   defenderName,
		AttackerImgURL: attackerImgURL,
		DefenderImgURL: defenderImgURL,
		IsActive:       gf.Status == constants.GROUP_FIGHT_STATUS_PREPARING || gf.Status == constants.GROUP_FIGHT_STATUS_FIGHTING,
		TimeAgo:        helpers.GetTimeAgo(c, gf.CreatedAt),
	}
}

// GetGroupFights returns a list of the last 50 group fights
func GetGroupFights(c *gin.Context, db *gorm.DB) {
	var groupFights []models.GroupFight
	if err := db.Order("created_at DESC").Limit(50).Find(&groupFights).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Load sides separately to avoid preload issues
	for i := range groupFights {
		if err := db.Where("group_fight_id = ?", groupFights[i].ID).Find(&groupFights[i].GroupFightSides).Error; err != nil {
			// Log error but continue - sides might not exist for older fights
			log.Printf("[GROUP_FIGHT] Warning: Failed to load sides for fight %d: %v", groupFights[i].ID, err)
		}
	}

	var response []GroupFightResponse
	for _, gf := range groupFights {
		response = append(response, enrichGroupFightResponse(c, db, gf))
	}

	c.JSON(http.StatusOK, response)
}

// GetActiveGroupFightsInCurrentDistrict returns all active group fights in the user's current district
func GetActiveGroupFightsInCurrentDistrict(c *gin.Context, db *gorm.DB) {
	// Get user from context  
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.userNotFound")})
		return
	}

	// Get active group fights in the same district
	var groupFights []models.GroupFight
	if err := db.Where(
		"location_x = ? AND location_y = ? AND (status = ? OR status = ?)",
		user.LocationX,
		user.LocationY,
		constants.GROUP_FIGHT_STATUS_PREPARING,
		constants.GROUP_FIGHT_STATUS_FIGHTING,
	).Find(&groupFights).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Load sides separately to avoid preload issues
	for i := range groupFights {
		if err := db.Where("group_fight_id = ?", groupFights[i].ID).Find(&groupFights[i].GroupFightSides).Error; err != nil {
			// Log error but continue - sides might not exist for older fights
			log.Printf("[GROUP_FIGHT] Warning: Failed to load sides for fight %d: %v", groupFights[i].ID, err)
		}
	}

	var response []GroupFightResponse
	for _, gf := range groupFights {
		response = append(response, enrichGroupFightResponse(c, db, gf))
	}

	c.JSON(http.StatusOK, response)
}

// GetGroupFightDetails returns detailed information about a specific group fight
func GetGroupFightDetails(c *gin.Context, db *gorm.DB) {
	var req struct {
		GroupFightID uint `json:"group_fight_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get the group fight (without preloading relations since we query participants separately)
	var groupFight models.GroupFight
	if err := db.First(&groupFight, req.GroupFightID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "group_fight.error.notFound")})
		return
	}

	// Load group fight sides for side names
	var groupFightSides []models.GroupFightSide
	if err := db.Where("group_fight_id = ?", groupFight.ID).Find(&groupFightSides).Error; err != nil {
		log.Printf("[GROUP_FIGHT] Warning: Failed to load group fight sides for fight %d: %v", groupFight.ID, err)
	}
	groupFight.GroupFightSides = groupFightSides

	// Get participants by side
	var attackers, defenders []models.GroupFightUser
	db.Where("group_fight_id = ? AND side_id = ?", groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER).Find(&attackers)
	db.Where("group_fight_id = ? AND side_id = ?", groupFight.ID, constants.GROUP_FIGHT_SIDE_DEFENDER).Find(&defenders)

	// Get user details for each participant
	type ParticipantDetails struct {
		UserID              uint    `json:"user_id"`
		UserName            string  `json:"user_name"`
		Level               uint16  `json:"level"`
		Health              float64 `json:"health"`
		MaxHealth           float64 `json:"max_health"`
		Status              uint8   `json:"status"`
		Damage              float64 `json:"damage"`
		Defence             float64 `json:"defence"`
		TotalDealtDamage    float64 `json:"total_dealt_damage"`
		TotalReceivedDamage float64 `json:"total_received_damage"`
		GainedMoney         float64 `json:"gained_money"`
		GainedShadowCoin    float64 `json:"gained_shadow_coin"`
		GainedExperience    float64 `json:"gained_experience"`
		GainedPrestige      float64 `json:"gained_prestige"`
		ImgUrl              string  `json:"img_url"`
		AvatarFrameID       uint8   `json:"avatar_frame_id"`
	}

	enrichParticipants := func(participants []models.GroupFightUser) []ParticipantDetails {
		var details []ParticipantDetails
		for _, p := range participants {
			var user models.User
			var userName string
			var level uint16
			var imgUrl string
			var avatarFrameID uint8
			
			// Try to get user details, but handle missing users gracefully (bots, deleted users, etc.)
			if err := db.Select("id, name, level, img_url, avatar_frame_id").First(&user, p.UserID).Error; err != nil {
				// User not found (likely a bot or deleted user) - use default values
				userName = "Unknown Fighter"
				level = 1
				imgUrl = ""
				avatarFrameID = 0
			} else {
				// User found - use real values
				userName = user.Name
				level = user.Level
				imgUrl = user.ImgURL
				avatarFrameID = user.AvatarFrameID
			}
			
			details = append(details, ParticipantDetails{
				UserID:              p.UserID,
				UserName:            userName,
				Level:               level,
				Health:              p.Health,
				MaxHealth:           p.MaxHealth,
				Status:              p.Status,
				Damage:              p.Damage,
				Defence:             p.Defence,
				TotalDealtDamage:    p.TotalDealtDamage,
				TotalReceivedDamage: p.TotalReceivedDamage,
				GainedMoney:         p.GainedMoney,
				GainedShadowCoin:    p.GainedShadowCoin,
				GainedExperience:    p.GainedExperience,
				GainedPrestige:      p.GainedPrestige,
				ImgUrl:              imgUrl,
				AvatarFrameID:       avatarFrameID,
			})
		}
		return details
	}

	// Find side names and image URLs
	var attackerSideName, defenderSideName, attackerSideImgURL, defenderSideImgURL string
	for _, side := range groupFight.GroupFightSides {
		if side.SideID == constants.GROUP_FIGHT_SIDE_ATTACKER {
			attackerSideName = side.Name
			attackerSideImgURL = side.ImgURL
		} else if side.SideID == constants.GROUP_FIGHT_SIDE_DEFENDER {
			defenderSideName = side.Name
			defenderSideImgURL = side.ImgURL
		}
	}

	// Generate status text using helper
	statusText := getGroupFightStatusText(groupFight, attackerSideName, defenderSideName)

	// Calculate totals for each side
	calculateSideTotals := func(participants []models.GroupFightUser) (float64, float64, float64) {
		var totalDamage, totalDefence, totalHealth float64
		for _, p := range participants {
			totalDamage += p.Damage
			totalDefence += p.Defence
			totalHealth += p.Health
		}
		return totalDamage, totalDefence, totalHealth
	}

	attackerTotalDamage, attackerTotalDefence, attackerTotalHealth := calculateSideTotals(attackers)
	defenderTotalDamage, defenderTotalDefence, defenderTotalHealth := calculateSideTotals(defenders)

	// Create a clean group fight object without the relations
	groupFightClean := gin.H{
		"id":                   groupFight.ID,
		"status":               groupFight.Status,
		"status_text":          statusText,
		"round":                groupFight.Round,
		"end_round":            groupFight.EndRound,
		"location_x":           groupFight.LocationX,
		"location_y":           groupFight.LocationY,
		"location_b":           groupFight.LocationB,
		"location_name":        getLocationName(db, groupFight),
		"property_id":          groupFight.PropertyID,
		"type":                 groupFight.Type,
		"goal":                 groupFight.Goal,
		"winner_side":          groupFight.WinnerSide,
		"average_strength":     groupFight.AverageStrength,
		"average_dexterity":    groupFight.AverageDexterity,
		"average_intelligence": groupFight.AverageIntelligence,
		"average_charisma":     groupFight.AverageCharisma,
		"average_health":       groupFight.AverageHealth,
		"average_damage":       groupFight.AverageDamage,
		"average_defence":      groupFight.AverageDefence,
		"created_at":           groupFight.CreatedAt,
		"updated_at":           groupFight.UpdatedAt,
		"starts_at":            groupFight.StartsAt,
	}

	response := gin.H{
		"group_fight": groupFightClean,
		"sides": gin.H{
			"attacker": gin.H{
				"name":            attackerSideName,
				"participants":    enrichParticipants(attackers),
				"total_damage":    attackerTotalDamage,
				"total_defence":   attackerTotalDefence,
				"total_health":    attackerTotalHealth,
				"img_url":         attackerSideImgURL,
			},
			"defender": gin.H{
				"name":            defenderSideName,
				"participants":    enrichParticipants(defenders),
				"total_damage":    defenderTotalDamage,
				"total_defence":   defenderTotalDefence,
				"total_health":    defenderTotalHealth,
				"img_url":         defenderSideImgURL,
			},
		},
	}

	c.JSON(http.StatusOK, response)
}
