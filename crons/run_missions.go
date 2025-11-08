package crons

import (
	"encoding/json"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"gorm.io/gorm"
)

const (
	MISSION_MONEY_YIELD_MULTIPLIER_PER_LEVEL = 600
	MISSION_SHADOW_COIN_YIELD_MULTIPLIER_PER_LEVEL = 0.5
	MISSION_COMPLETION_BONUS_MULTIPLIER = 0.3
)

// // GetMissionDefinition retrieves a specific mission's details from the list of all missions.
// // NOTE: This is inefficient for a cron. Ideally, load all missions into a map once.
// func GetMissionDefinition(missionID uint8, allMissions []models.Mission) *models.Mission {
// 	for i := range allMissions {
// 		if allMissions[i].ID == missionID {
// 			return &allMissions[i]
// 		}
// 	}
// 	return nil
// }

func RunMissions(db *gorm.DB) {
	var userMissions []models.UserMission
	// Fetch missions that are not yet completed (status 0: preparing, 1: active)
	if err := db.Where("status = ? OR status = ?", constants.MISSION_STATUS_PREPARING, constants.MISSION_STATUS_ACTIVE).Find(&userMissions).Error; err != nil {
		return
	}

	if len(userMissions) == 0 {
		return
	}

	// Get all static mission data once
	allMissionStaticData := helpers.GetAllMissionStaticData()
	missionDataMap := make(map[uint8]models.MissionStaticData)
	for _, data := range allMissionStaticData {
		missionDataMap[data.ID] = data
	}

	for _, um := range userMissions {
		tx := db.Begin()
		if tx.Error != nil {
			continue
		}

		currentUserMission := um // Work with a copy for modifications within the loop iteration

		// Get static data for this mission from the map
		missionStaticData, ok := missionDataMap[currentUserMission.MissionID]
		if !ok {
			tx.Rollback()
			continue
		}

		user, err := helpers.GetUserByID(currentUserMission.UserID, tx)
		if err != nil {
			tx.Rollback()
			continue
		}

		// --- 1) Handle Preparing Missions ---
		if currentUserMission.Status == constants.MISSION_STATUS_PREPARING {
			currentUserMission.Status = constants.MISSION_STATUS_ACTIVE
			currentUserMission.Round = 0 // Explicitly set round to 0 when starting
			if err := tx.Save(&currentUserMission).Error; err != nil {
				tx.Rollback()
				continue
			}
			// Mission will be processed in the next cron run as active, or could fall through to active processing this run.
			// For simplicity, let's assume it falls through if no other round processing is done yet.
		}

		// --- 2) Handle Active Missions (Round Processing) ---
		if currentUserMission.Status == constants.MISSION_STATUS_ACTIVE {
			currentUserMission.Round++

			// User Deals Damage
			// helpers.CalculateDamage requires a full user model with potentially preloaded stats/items.
			// For cron, we might need a simplified version or ensure 'user' is complete.
			// The user object from GetUserByID might be sufficient if CalculateDamage handles missing equipment.
			userDamageDealt := helpers.CalculateDamage(tx, *user)
			randomizedUserDamage := userDamageDealt * (constants.MIN_DAMAGE_VARIANCE + rand.Float64()*(constants.MAX_DAMAGE_VARIANCE-constants.MIN_DAMAGE_VARIANCE)) // 0.8 to 1.2
			currentUserMission.DamageDealt += randomizedUserDamage

			// Mission Deals Damage (User Receives Damage)
			missionBaseDamage := missionStaticData.DamagePerRound // Use static data
			randomizedMissionAttackDamage := missionBaseDamage * (constants.MIN_DAMAGE_VARIANCE + rand.Float64()*(constants.MAX_DAMAGE_VARIANCE-constants.MIN_DAMAGE_VARIANCE))

			// Calculate User's Defense
			userDefence := helpers.CalculateDefence(tx, *user)
			randomizedUserDefence := userDefence * (constants.MIN_DAMAGE_VARIANCE + rand.Float64()*(constants.MAX_DAMAGE_VARIANCE-constants.MIN_DAMAGE_VARIANCE))

			damageToUser := randomizedMissionAttackDamage - randomizedUserDefence
			if damageToUser < constants.MIN_DAMAGE {
				damageToUser = constants.MIN_DAMAGE // Ensure mission always deals at least MIN_DAMAGE
			}

			currentUserMission.DamageReceived += damageToUser
			
			user.Health -= damageToUser
			if user.Health < 0 {
				user.Health = 0
			}

			missionOutcome := models.JobOutcome{} // Initialize empty
			missionEndedThisRound := false       // Renamed from missionCompletedThisRound for clarity
			finalMissionStatus := currentUserMission.Status

			// --- Determine if the mission ends this round (either by defeat or max rounds) ---
			if user.Health <= 0 {
				missionEndedThisRound = true
				finalMissionStatus = constants.MISSION_STATUS_FAILED
				missionOutcome.Succeeded = false
				missionOutcome.Message = "Mission failed: You were incapacitated."
				
				hospitalDuration := constants.HOSPITAL_BASE_DURATION + (int(user.Level) * constants.HOSPITAL_DURATION_PER_LEVEL)
				if hospitalDuration > constants.HOSPITAL_MAX_DURATION {
					hospitalDuration = constants.HOSPITAL_MAX_DURATION
				}
				missionOutcome.StatusYield = constants.USER_STATUS_HOSPITALIZED
				missionOutcome.StatusYieldDuration = uint16(hospitalDuration)
				// No direct money/SC rewards on defeat by health loss
				missionOutcome.MoneyYield = 0
				missionOutcome.ShadowCoinYield = 0
				helpers.HospitalizeUser(tx, user, hospitalDuration)

			} else if currentUserMission.Round >= missionStaticData.Rounds {
				missionEndedThisRound = true

				// Strict Success: Survived all rounds AND dealt 100% of mission target's health
				if currentUserMission.DamageDealt >= missionStaticData.TotalHealth {
					finalMissionStatus = constants.MISSION_STATUS_COMPLETED
					missionOutcome.Succeeded = true
					missionOutcome.Message = "Mission accomplished! Target eliminated."
				} else {
					finalMissionStatus = constants.MISSION_STATUS_FAILED
					missionOutcome.Succeeded = false
					missionOutcome.Message = "Mission ended: Target survived. Rewards based on damage dealt."
				}
			}

			// --- If mission ended this round, calculate rewards and finalize --- 
			if missionEndedThisRound {
				currentUserMission.Status = finalMissionStatus
				helpers.AddToUserStatistic(tx, user.ID, constants.STATISTIC_MISSIONS)
				// Calculate rewards proportionally to damage dealt, regardless of strict success/fail status for rounds completion
				damageRatio := 0.0
				if missionStaticData.TotalHealth > 0 { // Avoid division by zero
					damageRatio = currentUserMission.DamageDealt / missionStaticData.TotalHealth
					if damageRatio < 0.0 { damageRatio = 0.0 } // Floor at 0%
					if damageRatio > 1.0 { damageRatio = 1.0 } // Cap at 100%
					// Allow damageRatio to be > 1.0 if user over-damaged, rewards will scale up
				}

				// Base potential rewards if 100% damage was dealt
				potentialFullMoneyYield := float64(missionStaticData.RequiredLevel) * MISSION_MONEY_YIELD_MULTIPLIER_PER_LEVEL
				potentialFullShadowCoinYield := float64(missionStaticData.RequiredLevel) * MISSION_SHADOW_COIN_YIELD_MULTIPLIER_PER_LEVEL

				scaledMoney := potentialFullMoneyYield * damageRatio
				scaledShadowCoin := potentialFullShadowCoinYield * damageRatio

				// Add completion bonus ONLY if it was a strict success (100% damage + survived rounds)
				if finalMissionStatus == constants.MISSION_STATUS_COMPLETED && missionOutcome.Succeeded {
					completionBonusMoney := scaledMoney * MISSION_COMPLETION_BONUS_MULTIPLIER
					completionBonusSC := scaledShadowCoin * MISSION_COMPLETION_BONUS_MULTIPLIER
					scaledMoney += completionBonusMoney
					scaledShadowCoin += completionBonusSC
				}

				// Apply randomization to the (potentially bonused) scaled rewards
				missionOutcome.MoneyYield = helpers.GetRandomNumber(int(scaledMoney*0.75), int(scaledMoney*1.25), false)
				missionOutcome.ShadowCoinYield = helpers.GetRandomNumber(int(scaledShadowCoin*0.75), int(scaledShadowCoin*1.25), false)

				// Add rewards to user only if they weren't defeated by health loss THIS ROUND
				if user.Health > 0 { // Note: user.Health reflects health AFTER this round's damage
					user.Money += missionOutcome.MoneyYield
					user.ShadowCoin += missionOutcome.ShadowCoinYield
				} else {
					// User was defeated by health loss this round, ensure no currency rewards
					missionOutcome.MoneyYield = 0
					missionOutcome.ShadowCoinYield = 0
				}

				// Set user status back to free IF the mission has ended AND they were not hospitalized by the mission outcome
				if missionOutcome.StatusYield != constants.USER_STATUS_HOSPITALIZED {
					user.Status = constants.USER_STATUS_FREE
				} else {
					// If mission outcome is hospitalization, HospitalizeUser already sets the status.
					// The user.Status here might already be USER_STATUS_HOSPITALIZED from that helper call.
				}
			}

			// Save user state (health, money, status which might have been updated)
			if err := tx.Save(&user).Error; err != nil {
				tx.Rollback()
				continue
			}
			
			if missionEndedThisRound {
				// Assign total damage received to the outcome before marshaling
				missionOutcome.HealthDamage = currentUserMission.DamageReceived

				// Marshal the outcome struct into JSON bytes
				jsonData, err := json.Marshal(missionOutcome)
				if err != nil {	
					tx.Rollback()
					continue // Skip this mission if marshaling fails
				}

				userMissionResult := models.UserMissionResult{
					UserID:    currentUserMission.UserID,
					MissionID: currentUserMission.MissionID,
					Outcome:   jsonData, // Assign the marshaled []byte
				}
				if err := tx.Create(&userMissionResult).Error; err != nil {
					tx.Rollback()
					continue
				}
			}
		} // End if status is active

		// Save UserMission (status, round, damage dealt/received)
		if err := tx.Save(&currentUserMission).Error; err != nil {
			tx.Rollback()
			continue
		}

		if err := tx.Commit().Error; err != nil {
			// No rollback here as commit failed, GORM might handle it or data is partially committed.
		} else {
		}
	}
}
