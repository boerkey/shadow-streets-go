package crons

import (
	"fmt"
	"log"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// getSideNames retrieves the attacker and defender side names for a group fight
func getSideNames(db *gorm.DB, groupFightID uint) (string, string) {
	var attackerSideName, defenderSideName string
	var groupFightSides []models.GroupFightSide
	if err := db.Where("group_fight_id = ?", groupFightID).Find(&groupFightSides).Error; err == nil {
		for _, side := range groupFightSides {
			if side.SideID == constants.GROUP_FIGHT_SIDE_ATTACKER {
				attackerSideName = side.Name
			} else if side.SideID == constants.GROUP_FIGHT_SIDE_DEFENDER {
				defenderSideName = side.Name
			}
		}
	}
	return attackerSideName, defenderSideName
}

// RunGroupFights processes existing group fights every minute
func RunGroupFights(db *gorm.DB) {
	log.Printf("[GROUP_FIGHT_CRON] Processing existing group fights")
	processActiveGroupFights(db)
}

// processActiveGroupFights handles the combat for all active group fights
// The process follows these steps:
// 1. Find all fights in PREPARING or FIGHTING status
// 2. Check if any PREPARING fights should transition to FIGHTING based on start time
// 3. Process combat rounds for FIGHTING status fights
func processActiveGroupFights(db *gorm.DB) {
	var activeGroupFights []models.GroupFight
	
	// Get all group fights that are currently active (preparing or fighting)
	if err := db.Where("status = ? OR status = ?", 
		constants.GROUP_FIGHT_STATUS_PREPARING, 
		constants.GROUP_FIGHT_STATUS_FIGHTING,
	).Find(&activeGroupFights).Error; err != nil {
		log.Printf("[GROUP_FIGHT_CRON] Error finding active group fights: %v", err)
		return
	}

	log.Printf("[GROUP_FIGHT_CRON] Processing %d active group fights", len(activeGroupFights))

	// First, check and update preparing fights that should transition to fighting
	for i := range activeGroupFights {
		fight := &activeGroupFights[i]
		log.Printf("[GROUP_FIGHT_CRON] Checking fight %d - Status: %d, StartsAt: %v", 
			fight.ID, fight.Status, fight.StartsAt)

		if fight.Status == constants.GROUP_FIGHT_STATUS_PREPARING && fight.StartsAt != nil {
			timeUntilStart := time.Until(*fight.StartsAt)
			if timeUntilStart <= 0 {
				log.Printf("[GROUP_FIGHT_CRON] Fight %d transitioning from PREPARING to FIGHTING (start time was %v ago)",
					fight.ID, -timeUntilStart)
				fight.Status = constants.GROUP_FIGHT_STATUS_FIGHTING
				if err := db.Save(fight).Error; err != nil {
					log.Printf("[GROUP_FIGHT_CRON] Error updating fight %d status: %v", fight.ID, err)
					continue
				}
			} else {
				log.Printf("[GROUP_FIGHT_CRON] Fight %d still preparing - %v until start", 
					fight.ID, timeUntilStart)
			}
		}
	}

	// Then process each fight according to its current state
	for _, groupFight := range activeGroupFights {
		if groupFight.Status == constants.GROUP_FIGHT_STATUS_FIGHTING {
			log.Printf("[GROUP_FIGHT_CRON] Processing combat for fight %d (round %d/%d)", 
				groupFight.ID, groupFight.Round, groupFight.EndRound)
			if err := processGroupFightRound(db, &groupFight); err != nil {
				log.Printf("[GROUP_FIGHT_CRON] Error processing group fight %d: %v", groupFight.ID, err)
			}
		}
	}
}

// processGroupFightRound processes one round of a group fight
// 
// Fight Goals and Victory Conditions:
// 1. Blockade (Goal = 1):
//    - Fight ALWAYS continues until end_round (30 rounds)
//    - No immediate victory even if one side loses all participants
//    - Winner determined by number of active participants at round 30
//    - Supports tactical player rotation (players can join/leave during blockade)
//    - Can end in three ways:
//      a) Attackers win: More attackers than defenders at end
//      b) Defenders win: More defenders than attackers at end
//      c) Stalemate: Equal numbers at end
//
// 2. Other Goals:
//    - Fight ends immediately if one side loses all participants
//    - Also ends if maximum rounds reached
//    - Clear winner based on which side remains
func processGroupFightRound(db *gorm.DB, groupFight *models.GroupFight) error {
	log.Printf("[GROUP_FIGHT] Processing round %d for group fight %d", groupFight.Round, groupFight.ID)

	// Check if fight should end due to max rounds
	if groupFight.Round >= groupFight.EndRound {
		// For blockade goal, determine winner based on final state
		// This is different from other goals because blockades are about maintaining control
		// over time, not just eliminating the opposition
		if groupFight.Goal == constants.GROUP_FIGHT_GOAL_BLOCKADE {
			// Get final participant counts - only count participants who are alive (health > 0) and active
			var attackerCount, defenderCount int64
			if err := db.Model(&models.GroupFightUser{}).Where(
				"group_fight_id = ? AND status = ? AND side_id = ? AND health > 0",
				groupFight.ID,
				constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT,
				constants.GROUP_FIGHT_SIDE_ATTACKER,
			).Count(&attackerCount).Error; err != nil {
				return fmt.Errorf("failed to count attackers: %w", err)
			}
			
			if err := db.Model(&models.GroupFightUser{}).Where(
				"group_fight_id = ? AND status = ? AND side_id = ? AND health > 0",
				groupFight.ID,
				constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT,
				constants.GROUP_FIGHT_SIDE_DEFENDER,
			).Count(&defenderCount).Error; err != nil {
				return fmt.Errorf("failed to count defenders: %w", err)
			}

			// Get side names for winner announcement
			attackerSideName, defenderSideName := getSideNames(db, groupFight.ID)

			// Determine winner based on final alive participant numbers
			// More alive participants = better control of the area
			if attackerCount > defenderCount {
				groupFight.WinnerSide = constants.GROUP_FIGHT_SIDE_ATTACKER
				winnerMessage := "Blockade ended - Attackers maintained control!"
				if attackerSideName != "" {
					winnerMessage = fmt.Sprintf("Blockade ended - %s maintained control!", attackerSideName)
				}
				return endGroupFight(db, groupFight, winnerMessage)
			} else if defenderCount > attackerCount {
				groupFight.WinnerSide = constants.GROUP_FIGHT_SIDE_DEFENDER
				winnerMessage := "Blockade ended - Defenders maintained control!"
				if defenderSideName != "" {
					winnerMessage = fmt.Sprintf("Blockade ended - %s maintained control!", defenderSideName)
				}
				return endGroupFight(db, groupFight, winnerMessage)
			} else {
				groupFight.WinnerSide = 0 // Stalemate
				return endGroupFight(db, groupFight, "Blockade ended in a stalemate!")
			}
		} else {
			// For non-blockade goals, if max rounds reached, it's a stalemate
			groupFight.WinnerSide = 0 // Stalemate
			return endGroupFight(db, groupFight, "Maximum rounds reached")
		}
	}

	// Get all active participants for this round
	var participants []models.GroupFightUser
	if err := db.Where("group_fight_id = ? AND status = ?", 
		groupFight.ID, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).Find(&participants).Error; err != nil {
		return fmt.Errorf("failed to get participants: %w", err)
	}

	// Separate participants by side for processing
	var attackers, defenders []models.GroupFightUser
	for _, p := range participants {
		if p.SideID == constants.GROUP_FIGHT_SIDE_ATTACKER {
			attackers = append(attackers, p)
		} else {
			defenders = append(defenders, p)
		}
	}

	// For non-blockade goals, check for immediate victory if one side is wiped out.
	// This does not apply to blockades, which must continue until the end round
	// to allow players to rejoin, even if one side is temporarily empty.
	log.Printf("[GROUP_FIGHT] Fight %d: Goal=%d, Attackers=%d, Defenders=%d", 
		groupFight.ID, groupFight.Goal, len(attackers), len(defenders))
	
	if groupFight.Goal != constants.GROUP_FIGHT_GOAL_BLOCKADE {
		attackersAlive := 0
		for _, a := range attackers {
			if a.Health > 0 {
				attackersAlive++
			}
		}

		defendersAlive := 0
		for _, d := range defenders {
			if d.Health > 0 {
				defendersAlive++
			}
		}

		log.Printf("[GROUP_FIGHT] Fight %d: Victory check - Attackers alive: %d/%d, Defenders alive: %d/%d", 
			groupFight.ID, attackersAlive, len(attackers), defendersAlive, len(defenders))

		// Get side names for winner announcement
		attackerSideName, defenderSideName := getSideNames(db, groupFight.ID)

		// If there are no attackers at all, or all attackers are defeated, the defenders win.
		if len(attackers) == 0 || attackersAlive == 0 {
			log.Printf("[GROUP_FIGHT] Fight %d: Defenders win - No attackers or all attackers defeated", groupFight.ID)
			groupFight.WinnerSide = constants.GROUP_FIGHT_SIDE_DEFENDER
			winnerMessage := "All attackers defeated - Defenders win!"
			if defenderSideName != "" {
				winnerMessage = fmt.Sprintf("All attackers defeated - %s wins!", defenderSideName)
			}
			return endGroupFight(db, groupFight, winnerMessage)
		}
		// If there are no defenders at all, or all defenders are defeated, the attackers win.
		if len(defenders) == 0 || defendersAlive == 0 {
			log.Printf("[GROUP_FIGHT] Fight %d: Attackers win - No defenders or all defenders defeated", groupFight.ID)
			groupFight.WinnerSide = constants.GROUP_FIGHT_SIDE_ATTACKER
			winnerMessage := "All defenders defeated - Attackers win!"
			if attackerSideName != "" {
				winnerMessage = fmt.Sprintf("All defenders defeated - %s wins!", attackerSideName)
			}
			return endGroupFight(db, groupFight, winnerMessage)
		}
	} else {
		// For blockade fights, there are only 2 ways to end:
		// 1. Max rounds reached (handled elsewhere)
		// 2. ALL attackers defeated (defenders break the blockade)
		// If all defenders are defeated, the blockade continues unopposed until end round
		log.Printf("[GROUP_FIGHT] Fight %d: Blockade fight - checking if attackers defeated", groupFight.ID)
		
		// Count ALL attackers (including defeated ones), not just those still in fight
		var totalAttackers int64
		var defeatedAttackers int64
		
		if err := db.Model(&models.GroupFightUser{}).Where(
			"group_fight_id = ? AND side_id = ?", 
			groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER).Count(&totalAttackers).Error; err != nil {
			log.Printf("[GROUP_FIGHT] Fight %d: Error counting total attackers: %v", groupFight.ID, err)
		}
		
		if err := db.Model(&models.GroupFightUser{}).Where(
			"group_fight_id = ? AND side_id = ? AND status = ?", 
			groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER, constants.GROUP_FIGHT_USER_STATUS_DEFEATED).Count(&defeatedAttackers).Error; err != nil {
			log.Printf("[GROUP_FIGHT] Fight %d: Error counting defeated attackers: %v", groupFight.ID, err)
		}

		log.Printf("[GROUP_FIGHT] Fight %d: Blockade defeat check - Total attackers: %d, Defeated: %d", 
			groupFight.ID, totalAttackers, defeatedAttackers)

		// For blockades: only end if ALL attackers are defeated (defenders break the blockade)
		// Dead defenders don't end the fight - attackers maintain unopposed blockade
		if totalAttackers > 0 && defeatedAttackers == totalAttackers {
			log.Printf("[GROUP_FIGHT] Fight %d: Blockade broken - All attackers defeated, defenders win!", groupFight.ID)
			
			// Get side names for winner announcement
			_, defenderSideName := getSideNames(db, groupFight.ID)
			
			groupFight.WinnerSide = constants.GROUP_FIGHT_SIDE_DEFENDER
			winnerMessage := "Blockade broken - All attackers defeated!"
			if defenderSideName != "" {
				winnerMessage = fmt.Sprintf("Blockade broken - %s wins!", defenderSideName)
			}
			return endGroupFight(db, groupFight, winnerMessage)
		}
		
		log.Printf("[GROUP_FIGHT] Fight %d: Blockade continues - %d/%d attackers still active", 
			groupFight.ID, totalAttackers-defeatedAttackers, totalAttackers)
	}

	// A combat round only occurs if both sides have participants.
	// In a blockade, if either side is empty, the round proceeds without combat.
	// This prevents a panic from targeting an empty participant list and correctly models
	// a blockade, where the goal is maintaining presence over time.
	if len(attackers) > 0 && len(defenders) > 0 {
		if err := helpers.ExecuteGroupFightCombatRound(db, groupFight, attackers, defenders); err != nil {
			return fmt.Errorf("failed to process combat round: %w", err)
		}
	}

	// Increment round and save
	groupFight.Round++
	return db.Save(groupFight).Error
}

// endGroupFight handles the end of a group fight
// This includes:
// - Setting the final status
// - Determining and recording the winner
// - Distributing rewards
// - Resetting participant statuses
func endGroupFight(db *gorm.DB, groupFight *models.GroupFight, reason string) error {
	log.Printf("[GROUP_FIGHT] Ending group fight %d: %s", groupFight.ID, reason)
	
	groupFight.Status = constants.GROUP_FIGHT_STATUS_FINISHED
	
	// WinnerSide should already be set by the calling function based on actual game state
	// We don't determine winner by parsing strings - that's handled where we have the actual data
	
	if err := db.Save(groupFight).Error; err != nil {
		return fmt.Errorf("failed to save group fight end state: %w", err)
	}

	if err := distributeGroupFightRewards(db, groupFight); err != nil {
		log.Printf("[GROUP_FIGHT] Error distributing rewards for fight %d: %v", groupFight.ID, err)
	}

	if err := resetUserStatuses(db, groupFight); err != nil {
		log.Printf("[GROUP_FIGHT] Error resetting user statuses for fight %d: %v", groupFight.ID, err)
	}

	return nil
}

// distributeGroupFightRewards handles reward distribution at the end of a group fight
func distributeGroupFightRewards(db *gorm.DB, groupFight *models.GroupFight) error {
	// Only apply victory bonus if there's a clear winner (not a stalemate)
	if groupFight.WinnerSide == constants.GROUP_FIGHT_SIDE_ATTACKER || groupFight.WinnerSide == constants.GROUP_FIGHT_SIDE_DEFENDER {
		if err := helpers.ApplyGroupFightVictoryBonus(db, groupFight.ID, groupFight.WinnerSide); err != nil {
			return fmt.Errorf("failed to apply victory bonus: %w", err)
		}
		log.Printf("[GROUP_FIGHT] Applied victory bonus to side %d for fight %d", groupFight.WinnerSide, groupFight.ID)
	} else {
		log.Printf("[GROUP_FIGHT] No victory bonus applied for fight %d (stalemate)", groupFight.ID)
	}
	return nil
}

// resetUserStatuses sets the status of all non-defeated, non-bot participants to USER_STATUS_FREE
// and performs final health sync to ensure user records reflect final group fight state
func resetUserStatuses(db *gorm.DB, groupFight *models.GroupFight) error {
	// Get ALL participants (including defeated ones) for final health sync
	var allParticipants []models.GroupFightUser
	if err := db.Where(
		"group_fight_id = ? AND role = ?",
		groupFight.ID,
		constants.GROUP_FIGHT_USER_ROLE_USER,
	).Find(&allParticipants).Error; err != nil {
		return fmt.Errorf("failed to get all participants for final sync: %w", err)
	}

	// Perform final health sync for all participants
	for _, p := range allParticipants {
		if err := helpers.SyncCombatDamageToUser(db, &p); err != nil {
			log.Printf("[GROUP_FIGHT] Warning: Failed to sync final health for user %d: %v", p.UserID, err)
		}
	}

	// Reset status only for active (non-defeated) participants
	var participantsToReset []models.GroupFightUser
	if err := db.Where(
		"group_fight_id = ? AND status = ? AND role = ?",
		groupFight.ID,
		constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT,
		constants.GROUP_FIGHT_USER_ROLE_USER,
	).Find(&participantsToReset).Error; err != nil {
		return fmt.Errorf("failed to get participants to reset: %w", err)
	}

	for _, p := range participantsToReset {
		if err := db.Model(&models.User{}).Where("id = ?", p.UserID).Update("status", constants.USER_STATUS_FREE).Error; err != nil {
			log.Printf("[GROUP_FIGHT] Warning: Failed to reset status for user %d: %v", p.UserID, err)
	}
	}

	log.Printf("[GROUP_FIGHT] Performed final health sync for %d participants and reset statuses for %d active participants in finished fight %d", 
		len(allParticipants), len(participantsToReset), groupFight.ID)
	return nil
}