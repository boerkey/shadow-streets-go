package crons

import (
	"errors"
	"fmt"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	preparationPhaseDuration = 24 * time.Hour
	battlePhaseDuration      = 48 * time.Hour
	owningPhaseDuration      = 96 * time.Hour
)

// formatNumber formats a number to a nice readable string (12K, 1.2M, etc.)
func formatNumber(num float64) string {
	if num < 1000 {
		return fmt.Sprintf("%.0f", num)
	} else if num < 1000000 {
		return fmt.Sprintf("%.1fK", num/1000)
	} else {
		return fmt.Sprintf("%.1fM", num/1000000)
	}
}

func DistrictFightManager(db *gorm.DB) {
	var currentPhase models.DistrictFightPhase

	err := db.Order("created_at desc").First(&currentPhase).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helpers.LogDistrictFightEvent(db, "No existing DistrictFightPhase found, initializing to PREPARING", 0, 0, 0, 0, map[string]interface{}{
				"initializing_phase": constants.DISTRICT_FIGHT_PHASE_PREPARING,
			})
			
			nextTimeValue := time.Now().Add(preparationPhaseDuration)
			currentPhase = models.DistrictFightPhase{
				Phase:       constants.DISTRICT_FIGHT_PHASE_PREPARING,
				NextPhaseAt: nextTimeValue,
			}
			if db.Create(&currentPhase).Error != nil {
				helpers.LogError(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Failed to create initial DistrictFightPhase", map[string]interface{}{
					"error": err.Error(),
				})
				return
			}
			
			helpers.LogDistrictFightEvent(db, "Created initial DistrictFightPhase", 0, 0, 0, 0, map[string]interface{}{
				"phase":        currentPhase.Phase,
				"next_phase_at": currentPhase.NextPhaseAt,
			})
			handleStartOfPreparingPhase(db)
			return
		} else {
			helpers.LogError(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Error fetching DistrictFightPhase", map[string]interface{}{
				"error": err.Error(),
			})
			return
		}
	}

	helpers.LogDebug(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Current phase details", map[string]interface{}{
		"phase_id":      currentPhase.ID,
		"phase":         currentPhase.Phase,
		"next_phase_at": currentPhase.NextPhaseAt,
		"current_time":  time.Now(),
	})

	if time.Now().After(currentPhase.NextPhaseAt) {
		helpers.LogInfo(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Phase transition needed - time has passed", map[string]interface{}{
			"current_phase": currentPhase.Phase,
			"next_phase_at": currentPhase.NextPhaseAt,
		})

		helpers.LogDebug(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Processing phase transition", map[string]interface{}{
			"current_phase": currentPhase.Phase,
		})

		switch currentPhase.Phase {
		case constants.DISTRICT_FIGHT_PHASE_PREPARING:
			helpers.LogInfo(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Transitioning from PREPARING phase", nil)
			handleEndOfPreparingPhase(db, &currentPhase)
			currentPhase.Phase = constants.DISTRICT_FIGHT_PHASE_FIGHTING
			currentPhase.NextPhaseAt = time.Now().Add(battlePhaseDuration)
		case constants.DISTRICT_FIGHT_PHASE_FIGHTING:
			helpers.LogInfo(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Transitioning from FIGHTING phase", nil)
			handleEndOfFightingPhase(db, &currentPhase)
			currentPhase.Phase = constants.DISTRICT_FIGHT_PHASE_OWNING
			currentPhase.NextPhaseAt = time.Now().Add(owningPhaseDuration)
		case constants.DISTRICT_FIGHT_PHASE_OWNING:
			helpers.LogInfo(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Transitioning from OWNING phase", nil)
			handleEndOfOwningPhase(db)
			currentPhase.Phase = constants.DISTRICT_FIGHT_PHASE_PREPARING
			currentPhase.NextPhaseAt = time.Now().Add(preparationPhaseDuration)
		default:
			helpers.LogWarn(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Unknown phase in transition, defaulting to PREPARING", map[string]interface{}{
				"unknown_phase": currentPhase.Phase,
			})
			currentPhase.Phase = constants.DISTRICT_FIGHT_PHASE_PREPARING
			currentPhase.NextPhaseAt = time.Now().Add(preparationPhaseDuration)
		}

		if err := db.Save(&currentPhase).Error; err != nil {
			helpers.LogError(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Failed to save updated DistrictFightPhase", map[string]interface{}{
				"error": err.Error(),
			})
			return
		}
		
		helpers.LogInfo(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Saved new DistrictFightPhase", map[string]interface{}{
			"phase_id":      currentPhase.ID,
			"phase":         currentPhase.Phase,
			"next_phase_at": currentPhase.NextPhaseAt,
		})

		helpers.LogDebug(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Processing post-transition actions", map[string]interface{}{
			"new_phase": currentPhase.Phase,
		})

		switch currentPhase.Phase {
		case constants.DISTRICT_FIGHT_PHASE_PREPARING:
			helpers.LogInfo(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Handling start of new PREPARING phase", nil)
			handleStartOfPreparingPhase(db)
		case constants.DISTRICT_FIGHT_PHASE_FIGHTING:
			helpers.LogInfo(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Handling start of new FIGHTING phase", nil)
			handleStartOfFightingPhase(db, &currentPhase)
		case constants.DISTRICT_FIGHT_PHASE_OWNING:
			helpers.LogInfo(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Handling start of new OWNING phase", nil)
			handleStartOfOwningPhase(db, &currentPhase)
		default:
			helpers.LogWarn(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Unknown new phase in post-transition switch", map[string]interface{}{
				"unknown_phase": currentPhase.Phase,
			})
		}
	} else {
		helpers.LogDebug(db, constants.LOG_CATEGORY_DISTRICT_FIGHT, "No phase transition needed yet", map[string]interface{}{
			"current_time":  time.Now(),
			"next_phase_at": currentPhase.NextPhaseAt,
		})
	}
}

// --- Helper functions for phase-specific logic ---

func handleEndOfPreparingPhase(db *gorm.DB, phase *models.DistrictFightPhase) {
	// Targets are set by gangs during this phase.
}

func handleStartOfFightingPhase(db *gorm.DB, phase *models.DistrictFightPhase) {
	// Announce battle start.
}

func determineDistrictWinnersAndSetOwners(db *gorm.DB, endedFightingPhase *models.DistrictFightPhase) {
	if endedFightingPhase.NextPhaseAt.IsZero() {
		return
	}

	var targets []models.DistrictFightTarget
	if err := db.Find(&targets).Error; err != nil {
		return
	}

	uniqueTargetedDistrictIDs := make(map[uint]bool)
	for _, target := range targets {
		uniqueTargetedDistrictIDs[target.DistrictID] = true
	}

	if len(uniqueTargetedDistrictIDs) == 0 {
		return
	}

	// First, get global scores for all gangs from the just-ended fighting phase
	type GangScore struct {
		GangID      uint
		TotalPoints int64 // Sum of points can be large
	}
	var allGangsGlobalScores []GangScore
	if err := db.Model(&models.DistrictFight{}).
		Select("gang_id, SUM(points) as total_points").
		Group("gang_id").
		Order("total_points DESC"). // Keep this for initial broad sorting
		Scan(&allGangsGlobalScores).Error; err != nil {
		return // If we can't get any scores, we can't determine winners
	}

	for districtID := range uniqueTargetedDistrictIDs {

		// Identify gangs targeting the current districtID
		gangsTargetingThisDistrict := make(map[uint]bool)
		for _, target := range targets {
			if target.DistrictID == districtID {
				gangsTargetingThisDistrict[target.GangID] = true
			}
		}
		if len(gangsTargetingThisDistrict) == 0 {
			continue
		}

		// Filter allGangsGlobalScores to get scores for gangs targeting this district
		// The slice 'scores' will maintain the descending order of TotalPoints from allGangsGlobalScores
		// because we iterate through the pre-sorted allGangsGlobalScores.
		var scores []GangScore
		for _, globalScore := range allGangsGlobalScores {
			if _, isTargeting := gangsTargetingThisDistrict[globalScore.GangID]; isTargeting {
				scores = append(scores, globalScore)
			}
		}

		if len(scores) == 0 || scores[0].TotalPoints == 0 {
			continue
		}

		winningScoreCandidate := scores[0]
		var tiedGangs []GangScore
		tiedGangs = append(tiedGangs, winningScoreCandidate)

		if len(scores) > 1 {
			for i := 1; i < len(scores); i++ {
				if scores[i].TotalPoints == winningScoreCandidate.TotalPoints {
					tiedGangs = append(tiedGangs, scores[i])
				} else {
					break
				}
			}
		}
		
		var finalWinner GangScore
		if len(tiedGangs) > 1 {
			finalWinner = tiedGangs[rand.Intn(len(tiedGangs))] // User removed rand.Seed
		} else {
			finalWinner = winningScoreCandidate
		}

		winningGangID := finalWinner.GangID
		newOwningEndTimeValue := time.Now().Add(owningPhaseDuration)
		
		// Always create a new owner record as old ones are cleared in prep phase
		ownerToCreate := models.DistrictOwner{
			DistrictID:             districtID,
			OwnerGangID:            winningGangID,
			CollectedTributeAmount: 0,
			OwningEndsAt:           &newOwningEndTimeValue,
		}
		if err := db.Create(&ownerToCreate).Error; err != nil {
			continue // Error creating new owner record, move to next district
		}

		var winningGangIDPtr *uint = &winningGangID
		sendDistrictOwnershipChangeNotifications(db, districtID, winningGangIDPtr)
	}
}

func handleEndOfFightingPhase(db *gorm.DB, currentFightingPhase *models.DistrictFightPhase) {
	determineDistrictWinnersAndSetOwners(db, currentFightingPhase)

	// Clear all DistrictFightTarget records at the end of the fighting phase.
	if err := db.Exec("DELETE FROM district_fight_targets").Error; err != nil {
		// Log or handle error: Failed to clear DistrictFightTarget records.
	}
}

func handleStartOfOwningPhase(db *gorm.DB, phase *models.DistrictFightPhase) {
	// Announce winners and start of tribute collection.
}

func handleEndOfOwningPhase(db *gorm.DB) {
	// Declare types at function level to avoid goto issues
	type UserAggregatedPoints struct {
		UserID      uint
		TotalPoints int
	}

	var districtOwners []models.DistrictOwner
	if err := db.Find(&districtOwners).Error; err != nil {
		return
	}

	for _, owner := range districtOwners {
		if owner.CollectedTributeAmount == 0 {
			continue
		}

		var gangMembers []models.User
		var userAggregatedPoints []UserAggregatedPoints
		
		// Use a flag to track if we should skip to next owner
		shouldSkipToNext := false

		tx := db.Begin()
		if tx.Error != nil {
			continue
		}

		totalTributeMoney := float64(owner.CollectedTributeAmount) * constants.DISTRICT_FIGHT_TRIBUTE_MONEY_SHARE
		totalTributeShadowCoins := (float64(owner.CollectedTributeAmount) * constants.DISTRICT_FIGHT_TRIBUTE_SHADOW_COIN_SHARE) / constants.ONE_SHADOW_COIN_TO_MONEY_RATIO

		attackersShareMoney := totalTributeMoney * constants.DISTRICT_FIGHT_ATTACKERS_SHARE
		attackersShareShadowCoins := totalTributeShadowCoins * constants.DISTRICT_FIGHT_ATTACKERS_SHARE

		gangMembersShareMoney := totalTributeMoney * constants.DISTRICT_FIGHT_GANG_MEMBERS_SHARE
		gangMembersShareShadowCoins := totalTributeShadowCoins * constants.DISTRICT_FIGHT_GANG_MEMBERS_SHARE

		// STEP 1: Get ALL gang members first (for 20% equal distribution)
		if err := tx.Where("gang_id = ?", owner.OwnerGangID).Find(&gangMembers).Error; err != nil {
			tx.Rollback()
			continue
		}

		// Validation: Ensure we have gang members
		if len(gangMembers) == 0 {
			tx.Rollback()
			continue
		}

		// STEP 2: Distribute 20% equally among ALL gang members
		moneyPerMember := gangMembersShareMoney / float64(len(gangMembers))
		shadowCoinsPerMember := gangMembersShareShadowCoins / float64(len(gangMembers))

		// Get district name once for all members
		var districtNameForMessage string
		foundStreet := false
		for _, street := range constants.Streets {
			if street.ID == owner.DistrictID {
				districtNameForMessage = street.Name
				foundStreet = true
				break
			}
		}
		if !foundStreet {
			districtNameForMessage = fmt.Sprintf("District %d", owner.DistrictID)
		}

		for _, member := range gangMembers {
			// Get member's current balance BEFORE update
			var memberBefore models.User
			tx.Select("id, money, shadow_coin").First(&memberBefore, member.ID)

			// Get full user object with row-level lock to prevent concurrent updates
			var fullMember models.User
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&fullMember, member.ID).Error; err != nil {
				tx.Rollback()
				shouldSkipToNext = true
				break
			}

			// Use helper functions to add money and shadow coins
			if err := helpers.AddMoneyToUser(&fullMember, moneyPerMember, tx); err != nil {
				tx.Rollback()
				shouldSkipToNext = true
				break
			}

			if err := helpers.AddShadowCoinsToUser(&fullMember, shadowCoinsPerMember, tx); err != nil {
				tx.Rollback()
				shouldSkipToNext = true
				break
			}

		}

		if shouldSkipToNext {
			continue
		}

		// STEP 3: Get fighters and distribute 80% based on contribution
		
		if err := tx.Model(&models.DistrictFight{}).
			Select("user_id, SUM(points) as total_points").
			Where("gang_id = ?", owner.OwnerGangID).
			Group("user_id").
			Scan(&userAggregatedPoints).Error; err != nil {
			tx.Rollback()
			continue
		}
		
		// Calculate total points by all fighters in this gang
		totalPointsByFighters := 0
		for _, userPoints := range userAggregatedPoints {
			totalPointsByFighters += userPoints.TotalPoints
		}

		// STEP 3: Distribute 80% to fighters only (based on contribution)
		if totalPointsByFighters > 0 {
			
			// Distribute attackers' share ONLY to users who actually fought (have points > 0)
			for _, userPoints := range userAggregatedPoints {
				if userPoints.TotalPoints > 0 {
					fighterProportion := float64(userPoints.TotalPoints) / float64(totalPointsByFighters)
					moneyShare := attackersShareMoney * fighterProportion
					shadowCoinShare := attackersShareShadowCoins * fighterProportion

					// Get user's current balance BEFORE update for logging
					var userBefore models.User
					tx.Select("id, money, shadow_coin").First(&userBefore, userPoints.UserID)

					// Get full user object with row-level lock to prevent concurrent updates
					var fullUser models.User
					if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&fullUser, userPoints.UserID).Error; err != nil {
						tx.Rollback()
						shouldSkipToNext = true
						break
					}

					// Use helper functions to add money and shadow coins
					if err := helpers.AddMoneyToUser(&fullUser, moneyShare, tx); err != nil {
						tx.Rollback()
						shouldSkipToNext = true
						break
					}

					if err := helpers.AddShadowCoinsToUser(&fullUser, shadowCoinShare, tx); err != nil {
						tx.Rollback()
						shouldSkipToNext = true
						break
					}

				}
			}
		} else {
			// No fighters with points - the 80% attackers share is NOT distributed to anyone
		}

		// Check if we should skip to next owner due to errors
		if shouldSkipToNext {
			continue
		}

		// Reset collected tribute amount
		if err := tx.Model(&models.DistrictOwner{}).Where("id = ?", owner.ID).Update("collected_tribute_amount", 0).Error; err != nil {
			tx.Rollback()
			continue
		}

		if err := tx.Commit().Error; err != nil {
			continue
		}

		// FIX #4: Prepare and send notifications ONLY AFTER successful transaction commit
		// Prepare fighter notifications
		var fighterNotifications []struct {
			UserID      uint
			UserLang    string
			MoneyShare  float64
			ShadowShare float64
			DistrictName string
		}
		
		var gangMemberNotifications []struct {
			UserID       uint
			UserLang     string
			MoneyShare   float64
			ShadowShare  float64
			DistrictName string
		}

		// Prepare fighter notifications (only for users who actually fought)
		if totalPointsByFighters > 0 {
			for _, userPoints := range userAggregatedPoints {
				if userPoints.TotalPoints > 0 {
					fighterProportion := float64(userPoints.TotalPoints) / float64(totalPointsByFighters)
					moneyShare := attackersShareMoney * fighterProportion
					shadowCoinShare := attackersShareShadowCoins * fighterProportion

					var userToNotify models.User
					if db.First(&userToNotify, userPoints.UserID).Error == nil {
						fighterNotifications = append(fighterNotifications, struct {
							UserID      uint
							UserLang    string
							MoneyShare  float64
							ShadowShare float64
							DistrictName string
						}{
							UserID:      userToNotify.ID,
							UserLang:    userToNotify.Lang,
							MoneyShare:  moneyShare,
							ShadowShare: shadowCoinShare,
							DistrictName: districtNameForMessage,
						})
					}
				}
			}
		}

		// Prepare gang member notifications (always just the 20% equal share)
		for _, member := range gangMembers {
			gangMemberNotifications = append(gangMemberNotifications, struct {
				UserID       uint
				UserLang     string
				MoneyShare   float64
				ShadowShare  float64
				DistrictName string
			}{
				UserID:       member.ID,
				UserLang:     member.Lang,
				MoneyShare:   moneyPerMember,
				ShadowShare:  shadowCoinsPerMember,
				DistrictName: districtNameForMessage,
			})
		}

		// Send notifications
		for _, notification := range fighterNotifications {
			titleKey := "district.tribute.fighter.title"
			messageKey := "district.tribute.fighter.message"
			// Use nice formatting for numbers (12K, 1.2M, etc.)
			moneyStr := formatNumber(notification.MoneyShare)
			shadowStr := formatNumber(notification.ShadowShare)
			// FIX #5: Correct parameter order for fighter message: {money, shadow, district}
			paramsForMessage := []interface{}{moneyStr, shadowStr, notification.DistrictName}

			title := helpers.GetLocalizedMessageFromUser(notification.UserLang, titleKey)
			localizedPattern := helpers.GetLocalizedMessageFromUser(notification.UserLang, messageKey)
			
			message := localizedPattern
			if len(paramsForMessage) > 0 {
				tempMessage := localizedPattern
				for j, param := range paramsForMessage {
					placeholder := fmt.Sprintf("{%d}", j)
					paramStr := fmt.Sprintf("%v", param)
					tempMessage = strings.ReplaceAll(tempMessage, placeholder, paramStr)
				}
				message = tempMessage
			}
			
			helpers.SendMessageToUserWithNotification(db, notification.UserID, title, message)
		}

		// Send gang member notifications
		for _, notification := range gangMemberNotifications {
			titleKey := "district.tribute.gang_member.title"
			messageKey := "district.tribute.gang_member.message"
			// Use nice formatting for numbers (12K, 1.2M, etc.)
			moneyStr := formatNumber(notification.MoneyShare)
			shadowStr := formatNumber(notification.ShadowShare)
			// FIX #5: Correct parameter order for gang member message: {district, money, shadow}
			paramsForMessage := []interface{}{notification.DistrictName, moneyStr, shadowStr}

			title := helpers.GetLocalizedMessageFromUser(notification.UserLang, titleKey)
			localizedPattern := helpers.GetLocalizedMessageFromUser(notification.UserLang, messageKey)

			message := localizedPattern
			if len(paramsForMessage) > 0 {
				tempMessage := localizedPattern
				for j, param := range paramsForMessage {
					placeholder := fmt.Sprintf("{%d}", j)
					paramStr := fmt.Sprintf("%v", param)
					tempMessage = strings.ReplaceAll(tempMessage, placeholder, paramStr)
				}
				message = tempMessage
			}
			
			helpers.SendMessageToUserWithNotification(db, notification.UserID, title, message)
		}

	}
}

func handleStartOfPreparingPhase(db *gorm.DB) {
	// Clear all data from previous cycles by deleting all records from these tables.
	if err := db.Exec("DELETE FROM district_fights").Error; err != nil {
		// Log or handle error: Failed to clear old DistrictFight scores.
	}
	if err := db.Exec("DELETE FROM district_owners").Error; err != nil {
		// Log or handle error: Failed to clear old DistrictOwner records.
	}
	if err := db.Exec("DELETE FROM district_fight_targets").Error; err != nil {
		// Log or handle error: Failed to clear old DistrictFightTarget records.
	}
	// Announce new preparation phase.
}

// Simplified: only notifies about the new owner.
func sendDistrictOwnershipChangeNotifications(db *gorm.DB, districtID uint, newOwnerGangID *uint) {
	// Attempt to get the actual street name
	var districtName string
	foundStreet := false
	for _, street := range constants.Streets {
		if street.ID == districtID {
			districtName = street.Name
			foundStreet = true
			break
		}
	}
	if !foundStreet {
		districtName = fmt.Sprintf("District %d", districtID) // Fallback if name not found
	}

	if newOwnerGangID != nil {
		var newOwnerGang models.Gang
		if db.First(&newOwnerGang, *newOwnerGangID).Error == nil {
			newOwnerTitleKey := "districtFight.won.title"
			// Message: "Your gang has successfully taken control of {0}!"
			newOwnerMessageKey := "districtFight.won.message" 
			paramsForMessage := []interface{}{districtName}

			// Use the same robust messaging logic from sendMassMessageToGang
			// Need to send this to all members of the newOwnerGang
			var usersInWinningGang []models.User
			db.Where("gang_id = ?", *newOwnerGangID).Find(&usersInWinningGang)

			for _, user := range usersInWinningGang {
				title := helpers.GetLocalizedMessageFromUser(user.Lang, newOwnerTitleKey)
				localizedPattern := helpers.GetLocalizedMessageFromUser(user.Lang, newOwnerMessageKey)
				
				message := localizedPattern
				if len(paramsForMessage) > 0 {
					tempMessage := localizedPattern
					for i, param := range paramsForMessage {
						placeholder := fmt.Sprintf("{%d}", i)
						paramStr := fmt.Sprintf("%v", param) // Convert param to string
						tempMessage = strings.ReplaceAll(tempMessage, placeholder, paramStr)
					}
					message = tempMessage
				}
				helpers.SendMessageToUserWithNotification(db, user.ID, title, message)
			}

			globalNotifTitleKey := "districtFight.new_owner.global_notification.title"
			// Message: "{0} has taken control of {1}."
			// {0} = Winning Gang Name, {1} = District Name
			globalNotifMessageKey := "districtFight.new_owner.global_notification.message"
			
			englishPattern := helpers.GetLocalizedMessageFromUser("en", globalNotifMessageKey)
			//This global message might be sent to users of different languages, 
			//so using the english pattern directly for placeholder replacement is safer if the engine doesn't support per-user localization for global messages.
			//Or, ideally, SendMessageToAllUsersWithNotification would handle per-user localization.
			//For now, we prepare it with english placeholders if any.

			// Let's assume the placeholders are {0} for gang name and {1} for district name
			// This needs to match the actual englishPattern from languages.go
			var globalNotifMessageFormatted string
			// Check if the pattern contains the expected placeholders before trying to format
			// This is a simplified check; a more robust solution would parse the string for {n}
			if strings.Contains(englishPattern, "{0}") && strings.Contains(englishPattern, "{1}") {
				globalNotifMessageFormatted = strings.ReplaceAll(englishPattern, "{0}", newOwnerGang.Name)
				globalNotifMessageFormatted = strings.ReplaceAll(globalNotifMessageFormatted, "{1}", districtName)
			} else if strings.Contains(englishPattern, "%s") { // Fallback for older %s style - assuming it only expects districtName
                 globalNotifMessageFormatted = fmt.Sprintf(englishPattern, districtName)
            } else {
				globalNotifMessageFormatted = englishPattern // No known placeholders, use as is
			}
			helpers.SendMessageToAllUsersWithNotification(db, globalNotifTitleKey, globalNotifMessageFormatted, 24)
		}
	}
}
