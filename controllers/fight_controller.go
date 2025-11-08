package controllers

import (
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

func Attack(c *gin.Context, db *gorm.DB) {
	var req struct {
		TargetUserID uint `json:"target_user_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get the attacker (current user)
	attacker, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Get the target user
	targetUser, err := helpers.GetUserByID(req.TargetUserID, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "error.userNotFound")})
		return
	}

	confined, err := helpers.CheckIsUserConfined(db, targetUser.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}
	if confined {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "fight.targetConfined")})
		return
	}

	// Check if users are in the same location
	if attacker.LocationX != targetUser.LocationX || attacker.LocationY != targetUser.LocationY {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "fight.notInSameLocation")})
		return
	}

	// Get attacker's timeout info
	var attackerTimeout models.UserTimeout
	if err := db.Where("user_id = ?", attacker.ID).FirstOrCreate(&attackerTimeout, models.UserTimeout{UserID: attacker.ID}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	// Check if attacker can attack (30 minutes cooldown)
	var attackerCooldown time.Duration
	if attackerTimeout.LastAttackedAt != nil {
		attackerCooldown = time.Since(*attackerTimeout.LastAttackedAt)
	} else {
		attackerCooldown = constants.NEXT_ATTACK_COOLDOWN * time.Minute + 1 * time.Minute // More than the cooldown period
	}
	
	if attackerCooldown < constants.NEXT_ATTACK_COOLDOWN*time.Minute {
		remainingMinutes := int((constants.NEXT_ATTACK_COOLDOWN*time.Minute - attackerCooldown).Minutes()) + 1
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "fight.attackerCooldown"), remainingMinutes),
		})
		return
	}

	// Get target's timeout info
	var targetTimeout models.UserTimeout
	if err := db.Where("user_id = ?", targetUser.ID).FirstOrCreate(&targetTimeout, models.UserTimeout{UserID: targetUser.ID}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	} 

	// Check if target can be attacked (60 minutes cooldown)
	var targetCooldown time.Duration
	if targetTimeout.LastAttackReceivedAt != nil {
		targetCooldown = time.Since(*targetTimeout.LastAttackReceivedAt)
	} else {
		targetCooldown = constants.NEXT_ATTACK_COOLDOWN * time.Minute + 1 * time.Minute // More than the cooldown period
	}
	
	if targetCooldown < constants.NEXT_ATTACK_COOLDOWN*time.Minute {
		remainingMinutes := int((constants.NEXT_ATTACK_COOLDOWN*time.Minute - targetCooldown).Minutes()) + 1
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "fight.targetCooldown"), remainingMinutes),
		})
		return
	}

	// If target is a bot, ensure they are at full health before the fight
	if helpers.IsBot(targetUser.Role) {
		maxHealth := helpers.GetMaxHealth(db, targetUser)
		if targetUser.Health < float64(maxHealth) {
			targetUser.Health = float64(maxHealth)
			if err := db.Save(targetUser).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
				return
			}
		}
	}

	fightID, err := helpers.InitiateFightBetweenTwoPlayers(db, attacker, targetUser)
	
	helpers.AddToUserStatistic(db, attacker.ID, constants.STATISTIC_ATTACKS)
	helpers.AddToUserStatistic(db, targetUser.ID, constants.STATISTIC_RECEIVED_ATTACKS)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}
	helpers.UpdateDailyQuest(db, constants.DAILY_QUEST_TYPE_ATTACK, attacker.ID)
	helpers.RemoveEncountersForBothUsers(db, attacker.ID, targetUser.ID)
	helpers.SendMessageToUserWithNotification(
		db, 
		targetUser.ID, 
		helpers.GetLocalizedMessageFromUser(targetUser.Lang, "fight.someoneAttackedYouTitle"), 
		fmt.Sprintf(helpers.GetLocalizedMessageFromUser(targetUser.Lang, "fight.someoneAttackedYouMessage"), attacker.Name),
	)
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "fight.initiated"), "fight_id": fightID})
}

func GetFightList(c *gin.Context, db *gorm.DB) {
	// Get limit from query params, default to 50 if not provided
	limit := 50
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	var fights []models.Fight
	if err := db.Order("created_at DESC").Limit(limit).Find(&fights).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Create a slice with capacity but zero length to collect valid fight entries
	response := make([]gin.H, 0, len(fights))
	
	for _, fight := range fights {
		attacker, err := helpers.GetUserByID(fight.AttackerID, db)
		if err != nil {
			continue // Skip this fight if attacker not found
		}	
		defender, err := helpers.GetUserByID(fight.DefenderID, db)
		if err != nil {
			continue // Skip this fight if defender not found
		}
		
		// Only add to response when both users are found
		streetName := helpers.GetStreetNameFromCoordinates(fight.LocationX, fight.LocationY)
		enhancedLocationName := helpers.GetEnhancedLocationName(streetName)
		
		response = append(response, gin.H{
			"id":              fight.ID,
			"attacker_id":     attacker.ID,
			"attacker_name":   attacker.Name,
			"attacker_img_url": attacker.ImgURL,
			"attacker_avatar_frame_id": attacker.AvatarFrameID,
			"defender_id":     defender.ID,
			"defender_name":   defender.Name,
			"defender_img_url": defender.ImgURL,
			"defender_avatar_frame_id": defender.AvatarFrameID,
			"time_ago":        helpers.GetTimeAgo(c, fight.CreatedAt),
			"location_name":   enhancedLocationName,
		})
	}

	c.JSON(http.StatusOK, response)
}

// GetFightDetails returns both raw and aggregated statistics for a fight
func GetFightDetails(c *gin.Context, db *gorm.DB) {
	var req struct {
		FightID uint `json:"fight_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})	
		return
	}

	var fight models.Fight
	if err := db.Preload("Messages").Preload("Result").
		First(&fight, req.FightID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Get attacker and defender avatar frame IDs
	var attacker, defender models.User
	if err := db.Select("avatar_frame_id").First(&attacker, fight.AttackerID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}
	if err := db.Select("avatar_frame_id").First(&defender, fight.DefenderID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Create response with additional avatar frame IDs
	response := struct {
		models.Fight
		AttackerAvatarFrameID uint8 `json:"attacker_avatar_frame_id"`
		DefenderAvatarFrameID uint8 `json:"defender_avatar_frame_id"`
	}{
		Fight:                 fight,
		AttackerAvatarFrameID: attacker.AvatarFrameID,
		DefenderAvatarFrameID: defender.AvatarFrameID,
	}

	// Debug: Print fight results
	fmt.Println("==== FIGHT DETAILS DEBUG ====")
	fmt.Printf("Fight ID: %d, Winner ID: %d\n", fight.ID, fight.WinnerID)
	fmt.Printf("Attacker Avatar Frame ID: %d, Defender Avatar Frame ID: %d\n", 
		attacker.AvatarFrameID, defender.AvatarFrameID)
	
	// Print result details if any
	if len(fight.Result) > 0 {
		for i, result := range fight.Result {
			fmt.Printf("Result %d - User ID: %d, MoneyGain: %.2f, BountyGain: %.2f\n", 
				i, result.UserID, result.MoneyGain, result.BountyGain)
		}
	} else {
		fmt.Println("No fight results loaded!")
	}

	c.JSON(http.StatusOK, response)
}

// GetFightStatisticsCombined combines both raw and aggregated statistics for a fight
func GetFightStatisticsCombined(c *gin.Context, db *gorm.DB) {
	fightIDStr := c.Param("id")
	fightID, err := strconv.ParseUint(fightIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.invalidRequest")})
		return
	}

	// Get the fight details
	var fight models.Fight
	if err := db.First(&fight, fightID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Get user details for both participants
	attacker, err := helpers.GetUserByID(fight.AttackerID, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	defender, err := helpers.GetUserByID(fight.DefenderID, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Get all round statistics
	var roundStats []models.FightStatistics
	if err := db.Where("fight_id = ?", fightID).Order("round").Find(&roundStats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Get fight results
	var results []models.FightResult
	if err := db.Where("fight_id = ?", fightID).Find(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Raw fight data
	fightDetails := gin.H{
		"id":                   fight.ID,
		"attacker_id":          fight.AttackerID,
		"attacker_name":        attacker.Name,
		"attacker_img_url":     attacker.ImgURL,
		"defender_id":          fight.DefenderID,
		"defender_name":        defender.Name,
		"defender_img_url":     defender.ImgURL,
		"attacker_damage":      fight.AttackerDamage,
		"defender_damage":      fight.DefenderDamage,
		"attacker_defence":     fight.AttackerDefence,
		"defender_defence":     fight.DefenderDefence,
		"attacker_max_health":  fight.AttackerMaxHealth,
		"defender_max_health":  fight.DefenderMaxHealth,
		"attacker_level":       fight.AttackerLevel,
		"defender_level":       fight.DefenderLevel,
		"attacker_final_health": fight.AttackerHealth,
		"defender_final_health": fight.DefenderHealth,
		"result_type":          fight.ResultType,
		"winner_id":            fight.WinnerID,
		"created_at":           fight.CreatedAt,
	}

	// Calculate aggregate statistics
	attackerInitiativeWins := 0
	attackerAttackCount := 0
	attackerHitCount := 0
	attackerDodgeCount := 0
	attackerTotalDamageDealt := 0.0
	
	defenderInitiativeWins := 0
	defenderAttackCount := 0
	defenderHitCount := 0
	defenderDodgeCount := 0
	defenderTotalDamageDealt := 0.0
	
	highestSingleHitDamage := 0.0
	highestSingleHitAttackerID := uint(0)
	
	// Process round statistics
	for _, round := range roundStats {
		// Count initiative wins
		if round.AttackerWentFirst {
			attackerInitiativeWins++
		} else {
			defenderInitiativeWins++
		}
		
		// First attack of the round
		if round.FirstAttackerID == fight.AttackerID {
			attackerAttackCount++
			if !round.FirstAttackDodged && round.FirstAttackDamage > 0 {
				attackerHitCount++
				attackerTotalDamageDealt += round.FirstAttackDamage
				
				if round.FirstAttackDamage > highestSingleHitDamage {
					highestSingleHitDamage = round.FirstAttackDamage
					highestSingleHitAttackerID = fight.AttackerID
				}
			}
		} else {
			defenderAttackCount++
			if !round.FirstAttackDodged && round.FirstAttackDamage > 0 {
				defenderHitCount++
				defenderTotalDamageDealt += round.FirstAttackDamage
				
				if round.FirstAttackDamage > highestSingleHitDamage {
					highestSingleHitDamage = round.FirstAttackDamage
					highestSingleHitAttackerID = fight.DefenderID
				}
			}
		}
		
		// Track dodges for first attack
		if round.FirstAttackDodged {
			if round.FirstAttackerID == fight.AttackerID {
				defenderDodgeCount++
			} else {
				attackerDodgeCount++
			}
		}
		
		// Second attack of the round (if applicable)
		if round.SecondAttackerID > 0 {
			if round.SecondAttackerID == fight.AttackerID {
				attackerAttackCount++
				if !round.SecondAttackDodged && round.SecondAttackDamage > 0 {
					attackerHitCount++
					attackerTotalDamageDealt += round.SecondAttackDamage
					
					if round.SecondAttackDamage > highestSingleHitDamage {
						highestSingleHitDamage = round.SecondAttackDamage
						highestSingleHitAttackerID = fight.AttackerID
					}
				}
			} else {
				defenderAttackCount++
				if !round.SecondAttackDodged && round.SecondAttackDamage > 0 {
					defenderHitCount++
					defenderTotalDamageDealt += round.SecondAttackDamage
					
					if round.SecondAttackDamage > highestSingleHitDamage {
						highestSingleHitDamage = round.SecondAttackDamage
						highestSingleHitAttackerID = fight.DefenderID
					}
				}
			}
			
			// Track dodges for second attack
			if round.SecondAttackDodged {
				if round.SecondAttackerID == fight.AttackerID {
					defenderDodgeCount++
				} else {
					attackerDodgeCount++
				}
			}
		}
	}
	
	// Calculate hit and dodge rates
	attackerHitRate := 0.0
	defenderHitRate := 0.0
	attackerDodgeRate := 0.0
	defenderDodgeRate := 0.0
	
	if attackerAttackCount > 0 {
		attackerHitRate = float64(attackerHitCount) / float64(attackerAttackCount)
	}
	
	if defenderAttackCount > 0 {
		defenderHitRate = float64(defenderHitCount) / float64(defenderAttackCount)
	}
	
	totalAttacksAgainstAttacker := defenderAttackCount
	totalAttacksAgainstDefender := attackerAttackCount
	
	if totalAttacksAgainstAttacker > 0 {
		attackerDodgeRate = float64(attackerDodgeCount) / float64(totalAttacksAgainstAttacker)
	}
	
	if totalAttacksAgainstDefender > 0 {
		defenderDodgeRate = float64(defenderDodgeCount) / float64(totalAttacksAgainstDefender)
	}
	
	// Calculate average damage
	attackerAvgDamage := 0.0
	defenderAvgDamage := 0.0
	
	if attackerHitCount > 0 {
		attackerAvgDamage = attackerTotalDamageDealt / float64(attackerHitCount)
	}
	
	if defenderHitCount > 0 {
		defenderAvgDamage = defenderTotalDamageDealt / float64(defenderHitCount)
	}
	
	// Determine highest hit attacker name
	var highestSingleHitAttackerName string
	if highestSingleHitAttackerID == fight.AttackerID {
		highestSingleHitAttackerName = attacker.Name
	} else {
		highestSingleHitAttackerName = defender.Name
	}
	
	// Create aggregate statistics
	aggregateStats := gin.H{
		"rounds_completed": len(roundStats),
		"result_type": fight.ResultType,
		"winner_id": fight.WinnerID,
		
		"attacker_statistics": gin.H{
			"id": fight.AttackerID,
			"name": attacker.Name,
			"img_url": attacker.ImgURL,
			"initiative_wins": attackerInitiativeWins,
			"initiative_rate": float64(attackerInitiativeWins) / float64(len(roundStats)),
			"attack_count": attackerAttackCount,
			"hit_count": attackerHitCount,
			"hit_rate": attackerHitRate,
			"dodge_count": attackerDodgeCount,
			"dodge_rate": attackerDodgeRate,
			"total_damage_dealt": attackerTotalDamageDealt,
			"avg_damage_per_hit": attackerAvgDamage,
			"total_damage_taken": defenderTotalDamageDealt,
			"initial_health": fight.AttackerMaxHealth,
			"final_health": fight.AttackerHealth,
			"health_percentage_remaining": fight.AttackerHealth / fight.AttackerMaxHealth * 100,
		},
		
		"defender_statistics": gin.H{
			"id": fight.DefenderID,
			"name": defender.Name,
			"img_url": defender.ImgURL,
			"initiative_wins": defenderInitiativeWins,
			"initiative_rate": float64(defenderInitiativeWins) / float64(len(roundStats)),
			"attack_count": defenderAttackCount,
			"hit_count": defenderHitCount,
			"hit_rate": defenderHitRate,
			"dodge_count": defenderDodgeCount,
			"dodge_rate": defenderDodgeRate,
			"total_damage_dealt": defenderTotalDamageDealt,
			"avg_damage_per_hit": defenderAvgDamage,
			"total_damage_taken": attackerTotalDamageDealt,
			"initial_health": fight.DefenderMaxHealth,
			"final_health": fight.DefenderHealth,
			"health_percentage_remaining": fight.DefenderHealth / fight.DefenderMaxHealth * 100,
		},
		
		"highlight_statistics": gin.H{
			"highest_single_hit_damage": highestSingleHitDamage,
			"highest_single_hit_attacker_id": highestSingleHitAttackerID,
			"highest_single_hit_attacker_name": highestSingleHitAttackerName,
			"total_attacks": attackerAttackCount + defenderAttackCount,
			"total_hits": attackerHitCount + defenderHitCount,
			"total_dodges": attackerDodgeCount + defenderDodgeCount,
			"total_damage_dealt": attackerTotalDamageDealt + defenderTotalDamageDealt,
		},
	}
	
	// Combine raw and aggregated data in response
	response := gin.H{
		"fight_details": fightDetails,
		"rounds": roundStats,
		"fight_results": results,
		"aggregate_statistics": aggregateStats,
	}
	
	c.JSON(http.StatusOK, response)
}

// GetFightMechanics returns all fight mechanics data to explain the game rules to players
func GetFightMechanics(c *gin.Context, db *gorm.DB) {
	mechanics := helpers.GetFightMechanics()
	c.JSON(http.StatusOK, mechanics)
}