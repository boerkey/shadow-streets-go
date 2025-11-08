package crons

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// CreateGroupFights runs every 30 minutes and checks if current hour is in most active hours
// Creates fights with higher chance during active hours, normal chance during other hours
func CreateGroupFights(db *gorm.DB) {
	// Use concurrent logging for group fight creation events
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Checking if new group fight should be created", map[string]interface{}{
		"timestamp": time.Now(),
	})

	// Check if there are any active group fights
	var activeCount int64
	if err := db.Model(&models.GroupFight{}).Where("status = ? OR status = ?", 
		constants.GROUP_FIGHT_STATUS_PREPARING,
		constants.GROUP_FIGHT_STATUS_FIGHTING,
	).Count(&activeCount).Error; err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error checking active fights", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	// Only create if no active fights
	if activeCount > 0 {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Active group fight exists, skipping creation", map[string]interface{}{
			"active_count": activeCount,
		})
		return
	}

	// Check daily limit - don't create more than the maximum allowed per day
	dailyCount, err := getTodaysGroupFightCount(db)
	if err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error checking daily fight count", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	if dailyCount >= constants.GROUP_FIGHT_MAX_DAILY_FIGHTS {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Daily group fight limit reached, skipping creation", map[string]interface{}{
			"daily_count": dailyCount,
			"max_daily_fights": constants.GROUP_FIGHT_MAX_DAILY_FIGHTS,
		})
		return
	}

	// Check if current hour is active and adjust creation chance accordingly
	isActiveHour := isCurrentHourActive(db)
	var creationChance float64
	
	if isActiveHour {
		// During active hours, use much higher chance (e.g., 80% instead of 10%)
		creationChance = 100.0
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Active hour detected - using enhanced creation chance", map[string]interface{}{
			"creation_chance": creationChance,
		})
	} else {
		// During non-active hours, use normal chance
		creationChance = float64(constants.GROUP_FIGHT_CREATION_CHANCE_PERCENT)
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Non-active hour - using normal creation chance", map[string]interface{}{
			"creation_chance": creationChance,
		})
	}

	// Roll for fight creation
	if helpers.GetRandomNumber(1, 100, false) > creationChance {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Random chance failed, no fight created this time", map[string]interface{}{
			"is_active_hour": isActiveHour,
			"creation_chance": creationChance,
		})
		return
	}
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Creating new group fight", map[string]interface{}{
		"is_active_hour": isActiveHour,
		"creation_chance": creationChance,
		"daily_count": dailyCount,
		"max_daily_fights": constants.GROUP_FIGHT_MAX_DAILY_FIGHTS,
	})
	
	if err := createRandomGroupFight(db); err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to create group fight", map[string]interface{}{
			"error": err.Error(),
		})
	}
}

// isCurrentHourActive checks if the current hour is one of the most active hours
func isCurrentHourActive(db *gorm.DB) bool {
	currentHour := time.Now().Hour()
	
	// Get the latest daily report
	var latestReport models.DailyReport
	if err := db.Order("created_at DESC").First(&latestReport).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "No daily reports found, allowing fight creation", map[string]interface{}{
				"current_hour": currentHour,
			})
			return true // If no reports exist yet, allow fights to be created
		}
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error fetching latest daily report", map[string]interface{}{
			"error": err.Error(),
			"current_hour": currentHour,
		})
		return true // On error, default to allowing fight creation
	}
	
	// Check if the daily report is recent (within last 25 hours to account for timing)
	if time.Since(latestReport.CreatedAt) > 25*time.Hour {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Latest daily report is too old, allowing fight creation", map[string]interface{}{
			"report_created_at": latestReport.CreatedAt,
			"current_hour": currentHour,
		})
		return true
	}
	
	// Parse the active hours from JSON
	var activeHours []int
	if err := json.Unmarshal(latestReport.ActiveHours, &activeHours); err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error parsing active hours JSON", map[string]interface{}{
			"error": err.Error(),
			"current_hour": currentHour,
		})
		return true // On error, default to allowing fight creation
	}
	
	// Check if current hour is in the active hours
	for _, hour := range activeHours {
		if hour == currentHour {
			helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Current hour is in active hours", map[string]interface{}{
				"current_hour": currentHour,
				"active_hours": activeHours,
			})
			return true
		}
	}
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Current hour is NOT in active hours", map[string]interface{}{
		"current_hour": currentHour,
		"active_hours": activeHours,
	})
	return false
}

// createRandomGroupFight creates a simplified bot vs player group fight
func createRandomGroupFight(db *gorm.DB) error {
	// 1. Select random street and enhance with atmospheric suffix
	targetLocation := helpers.SelectRandomTargetLocation()
	enhancedLocationName := helpers.GetEnhancedLocationName(targetLocation.Name)
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Creating fight at location", map[string]interface{}{
		"location_name": enhancedLocationName,
		"location_x": targetLocation.X,
		"location_y": targetLocation.Y,
	})

	// Check if there's already an active fight at this location
	var existingFightCount int64
	if err := db.Model(&models.GroupFight{}).Where(
		"location_x = ? AND location_y = ? AND (status = ? OR status = ?)",
		targetLocation.X,
		targetLocation.Y,
		constants.GROUP_FIGHT_STATUS_PREPARING,
		constants.GROUP_FIGHT_STATUS_FIGHTING,
	).Count(&existingFightCount).Error; err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error checking existing fights at location", map[string]interface{}{
			"error": err.Error(),
			"location_x": targetLocation.X,
			"location_y": targetLocation.Y,
		})
		return err
	}

	if existingFightCount > 0 {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Active fight already exists at location, skipping creation", map[string]interface{}{
			"location_name": targetLocation.Name,
			"location_x": targetLocation.X,
			"location_y": targetLocation.Y,
			"existing_fights": existingFightCount,
		})
		return nil
	}

	// Randomly select a grade for the boss fight
	grades := []uint8{
		constants.GROUP_FIGHT_GRADE_WEAK,
		constants.GROUP_FIGHT_GRADE_MIDDLE,
		constants.GROUP_FIGHT_GRADE_STRONG,
	}
	fightGrade := grades[rand.Intn(len(grades))]
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Selected boss fight grade", map[string]interface{}{
		"fight_grade": fightGrade,
	})

	// Calculate random preparation time (5-15 minutes)
	randomPrepMinutes := helpers.GetRandomNumber(constants.GROUP_FIGHT_PREPARATION_MIN_TIME, constants.GROUP_FIGHT_PREPARATION_MAX_TIME, false)
	startsAt := time.Now().Add(time.Duration(randomPrepMinutes) * time.Minute)

	// Calculate random total rounds (20-90 rounds)
	randomTotalRounds := helpers.GetRandomNumber(constants.GROUP_FIGHT_ROUNDS_MIN, constants.GROUP_FIGHT_ROUNDS_MAX, false)
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Calculated fight parameters", map[string]interface{}{
		"preparation_minutes": randomPrepMinutes,
		"total_rounds": randomTotalRounds,
		"starts_at": startsAt,
	})

	// 2. Create the group fight
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Creating GroupFight record", map[string]interface{}{
		"location_name": enhancedLocationName,
		"grade": fightGrade,
	})
	
	groupFight := models.GroupFight{
		Type:         constants.GROUP_FIGHT_TYPE_BOT_VS_PLAYER,
		Goal:         constants.GROUP_FIGHT_GOAL_BLOCKADE,
		Grade:        fightGrade,
		Status:       constants.GROUP_FIGHT_STATUS_PREPARING,
		Round:        0,
		EndRound:     uint8(randomTotalRounds),
		PropertyID:   0, // Street fight
		LocationName: enhancedLocationName,
		LocationX:    targetLocation.X,
		LocationY:    targetLocation.Y,
		LocationB:    0, // Street level
		StartsAt:     &startsAt,
	}

	if err := db.Create(&groupFight).Error; err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error creating GroupFight record", map[string]interface{}{
			"error": err.Error(),
		})
		return err
	}
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Successfully created GroupFight", map[string]interface{}{
		"group_fight_id": groupFight.ID,
	})

	// 3. Create sides
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Creating attacker side record", map[string]interface{}{
		"group_fight_id": groupFight.ID,
	})
	
	attackerSide := models.GroupFightSide{
		GroupFightID: uint(groupFight.ID),
		SideID:       constants.GROUP_FIGHT_SIDE_ATTACKER,
		Name:         "", // Will be set in CreateBossFightBots
	}
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Creating defender side record", map[string]interface{}{
		"group_fight_id": groupFight.ID,
	})
	
	defenderSide := models.GroupFightSide{
		GroupFightID: uint(groupFight.ID),
		SideID:       constants.GROUP_FIGHT_SIDE_DEFENDER,
		Name:         "", // Left empty as defenders haven't formed yet
	}

	if err := db.Create(&attackerSide).Error; err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error creating attacker side", map[string]interface{}{
			"error": err.Error(),
		})
		return err
	}
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Successfully created attacker side", map[string]interface{}{
		"attacker_side_id": attackerSide.ID,
	})

	if err := db.Create(&defenderSide).Error; err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error creating defender side", map[string]interface{}{
			"error": err.Error(),
		})
		return err
	}
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Successfully created defender side", map[string]interface{}{
		"defender_side_id": defenderSide.ID,
	})

	// 4. Create the boss fight bots
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Starting boss fight bot creation", map[string]interface{}{
		"group_fight_id": groupFight.ID,
	})
	
	if err := helpers.CreateBossFightBots(db, &groupFight); err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Critical: Failed to create boss fight bots", map[string]interface{}{
			"error": err.Error(),
			"group_fight_id": groupFight.ID,
		})
		return err
	}
	
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Successfully completed boss fight bot creation", map[string]interface{}{
		"group_fight_id": groupFight.ID,
	})
	
	// Get the actual dynamic bot count that was created
	dynamicMinionCount := helpers.CalculateDynamicMinionCount(db)
	botCount := dynamicMinionCount + constants.GROUP_FIGHT_BOSS_COUNT
	
	// 5. Verify attacker side was updated with name
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Verifying attacker side name was set", map[string]interface{}{
		"group_fight_id": groupFight.ID,
	})
	
	var updatedAttackerSide models.GroupFightSide
	if err := db.Where("group_fight_id = ? AND side_id = ?", groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER).First(&updatedAttackerSide).Error; err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Error verifying attacker side", map[string]interface{}{
			"error": err.Error(),
		})
	} else {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Attacker side verification successful", map[string]interface{}{
			"name": updatedAttackerSide.Name,
			"img_url": updatedAttackerSide.ImgURL,
		})
	}

	// 6. Notify all active players with a more engaging message
	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Sending notifications to active players", map[string]interface{}{
		"group_fight_id": groupFight.ID,
	})
	
	if err := notifyActivePlayers(db, groupFight, targetLocation); err != nil {
		helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_WARN, "Failed to notify players", map[string]interface{}{
			"error": err.Error(),
		})
	}

	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Successfully created group fight", map[string]interface{}{
		"group_fight_id": groupFight.ID,
		"grade": groupFight.Grade,
		"location_name": enhancedLocationName,
		"bot_count": botCount,
	})
	
	return nil
}

// notifyActivePlayers sends a notification to all players who were active in the last 2 hours
func notifyActivePlayers(db *gorm.DB, groupFight models.GroupFight, location helpers.TargetLocation) error {
	// Only notify players who were active in the last 2 hours
	twoHoursAgo := time.Now().Add(-6 * time.Hour)
	
	var activePlayers []models.User
	if err := db.Where("role = ? AND last_activity > ?", 
		constants.ROLE_USER, twoHoursAgo).Find(&activePlayers).Error; err != nil {
		return err
	}

	// Calculate actual bot count for dynamic message
	dynamicMinionCount := helpers.CalculateDynamicMinionCount(db)
	actualBotCount := dynamicMinionCount + constants.GROUP_FIGHT_BOSS_COUNT
	
	// More urgent and engaging message that emphasizes the need for defenders
	message := fmt.Sprintf("⚔️ ALERT: A hostile force of %d enemies is gathering at %s! Defenders needed - join the fight to protect the territory!", 
		actualBotCount, groupFight.LocationName) // Use the actual bot count and enhanced location name

	var failedNotifications int
	for _, player := range activePlayers {
		if err := helpers.SendMessageToUserWithNotification(db, player.ID, "Territory Under Attack!", message); err != nil {
			helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_WARN, "Failed to send notification to user", map[string]interface{}{
				"user_id": player.ID,
				"error": err.Error(),
			})
			failedNotifications++
		}
	}

	helpers.LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Notified active players about incoming attack", map[string]interface{}{
		"total_players": len(activePlayers),
		"failed_notifications": failedNotifications,
		"location_name": location.Name,
	})
	
	return nil
}

// getTodaysGroupFightCount returns the number of group fights created today
func getTodaysGroupFightCount(db *gorm.DB) (int64, error) {
	// Get start and end of today in UTC
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	var count int64
	err := db.Model(&models.GroupFight{}).
		Where("created_at >= ? AND created_at < ?", startOfDay, endOfDay).
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count, nil
}