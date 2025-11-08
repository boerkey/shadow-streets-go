package helpers

import (
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TargetLocation represents a location that can be targeted by group fights
type TargetLocation struct {
	X          int8
	Y          int8
	B          uint8
	PropertyID uint
	Name       string
	Type       string // "street", "building", "property"
}

// SelectRandomTargetLocation selects a random street for group fight (simplified)
func SelectRandomTargetLocation() TargetLocation {
	// Just select a random street
	if len(constants.Streets) == 0 {
		log.Printf("[GROUP_FIGHT] Warning: No streets available, using default location")
		return TargetLocation{X: 0, Y: 0, B: 0, Name: "Unknown Street", Type: "street"}
	}

	street := constants.Streets[rand.Intn(len(constants.Streets))]
	return TargetLocation{
		X:    street.LocationX,
		Y:    street.LocationY,
		B:    0, // Street level
		Name: street.Name,
		Type: "street",
	}
}

// Removed duplicate function - use helpers.GetMaxHealth(db, user) instead

// CleanupGroupFightBots was removed - keeping bot data for historical display purposes

// SyncGroupFightUserStats updates a group fight participant's stats to match their current user stats
// Uses pessimistic locking to prevent race conditions with concurrent item usage
func SyncGroupFightUserStats(db *gorm.DB, groupFightUser *models.GroupFightUser) error {
	// If the participant is a bot, we don't sync their stats with a user record.
	// Their stats are set at creation and only change due to combat.
	if groupFightUser.Role == constants.GROUP_FIGHT_USER_ROLE_BOT {
		// It's still useful to log their current state.
		LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Skipping stat sync for bot participant", map[string]interface{}{
			"bot_user_id": groupFightUser.UserID,
			"max_health": groupFightUser.MaxHealth,
			"current_health": groupFightUser.Health,
		})
		return nil
	}

	// Start a transaction to ensure atomicity and enable pessimistic locking
	tx := db.Begin()
	if tx.Error != nil {
		LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to start transaction for stat sync", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"error": tx.Error.Error(),
		})
		return fmt.Errorf("failed to start transaction for stat sync: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Transaction rolled back due to panic in stat sync", map[string]interface{}{
				"user_id": groupFightUser.UserID,
				"panic": r,
			})
		}
	}()

	// CRITICAL: Use pessimistic locking (SELECT FOR UPDATE) to prevent concurrent modifications
	// This prevents race conditions where:
	// 1. Combat thread reads user stats
	// 2. Item usage thread updates user stats/bonuses  
	// 3. Combat thread saves outdated stats to group fight user
	var user models.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, groupFightUser.UserID).Error; err != nil {
		tx.Rollback()
		LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to acquire user lock for stat sync", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"error": err.Error(),
		})
		// If the user record is gone for some reason, log it but don't fail the whole process.
		return fmt.Errorf("failed to get user %d for stat sync (with lock): %w", groupFightUser.UserID, err)
	}

	LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Acquired user lock for stat sync", map[string]interface{}{
		"user_id": groupFightUser.UserID,
		"user_health": user.Health,
		"group_fight_health": groupFightUser.Health,
	})

	// Update the group fight user's base stats from the live user record.
	groupFightUser.Strength = user.Strength
	groupFightUser.Dexterity = user.Dexterity
	groupFightUser.Intelligence = user.Intelligence
	groupFightUser.Charisma = user.Charisma

	// Recalculate damage, defense, and max health based on current equipment and stats.
	// These calculations will use the locked user record and current bonuses
	currentDamage := CalculateDamage(tx, user)
	currentDefence := CalculateDefence(tx, user)
	maxHealth := float64(GetMaxHealth(tx, &user))

	// Update initial values to reflect the user's current "true" stats.
	groupFightUser.InitialDamage = currentDamage
	groupFightUser.InitialDefence = currentDefence

	// DESIGN CHANGE: Sync external healing (when user health > group fight health) during stat sync
	// This allows external healing from regen, autoheal, manual healing, etc. to be reflected in group fights
	// But we only sync healing UP, never damage DOWN (that's handled by SyncCombatDamageToUser)
	
	if user.Health != groupFightUser.Health {
		healthDifference := user.Health - groupFightUser.Health
		
		if user.Health > groupFightUser.Health {
			// External healing occurred - sync it to group fight
			previousGroupFightHealth := groupFightUser.Health
			groupFightUser.Health = user.Health
			
			// Ensure health doesn't exceed max health
			if groupFightUser.Health > groupFightUser.MaxHealth {
				groupFightUser.Health = groupFightUser.MaxHealth
				LogGroupFightEvent(db, constants.LOG_LEVEL_WARN, "External healing capped to max health", map[string]interface{}{
					"user_id": user.ID,
					"capped_health": groupFightUser.MaxHealth,
				})
			}
			
			LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "External healing synced to group fight during stat sync", map[string]interface{}{
				"user_id": user.ID,
				"user_health": user.Health,
				"previous_group_fight_health": previousGroupFightHealth,
				"new_group_fight_health": groupFightUser.Health,
				"healing_amount": healthDifference,
				"reason": "external_healing_detected",
			})
		} else {
			// User health is lower - this means combat damage hasn't been synced yet
			// Don't sync damage here - that's handled by SyncCombatDamageToUser during combat
			LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Health mismatch detected - combat damage not yet synced", map[string]interface{}{
				"user_id": user.ID,
				"user_health": user.Health,
				"group_fight_health": groupFightUser.Health,
				"health_difference": healthDifference,
				"reason": "combat_damage_pending_sync",
			})
		}
	} else {
		LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Health values already synchronized", map[string]interface{}{
			"user_id": user.ID,
			"health": user.Health,
			"reason": "no_sync_needed",
		})
	}

	// Update max health if it changed (equipment/bonuses)
	if groupFightUser.MaxHealth != maxHealth {
		LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "User max health changed - updating group fight", map[string]interface{}{
			"user_id": user.ID,
			"previous_max_health": groupFightUser.MaxHealth,
			"new_max_health": maxHealth,
			"reason": "equipment_or_bonus_change",
		})
		groupFightUser.MaxHealth = maxHealth
		
		// If current health now exceeds new max health, cap it
		if groupFightUser.Health > maxHealth {
			groupFightUser.Health = maxHealth
			LogGroupFightEvent(db, constants.LOG_LEVEL_WARN, "Health capped to new max health", map[string]interface{}{
				"user_id": user.ID,
				"capped_health": maxHealth,
			})
		}
	}

	// Apply current health effect to combat stats.
	// This ensures that wounded fighters deal less damage and have less defense.
	participantHealthRatio := groupFightUser.Health / groupFightUser.MaxHealth
	
	// Update damage and defense based on current health ratio
	groupFightUser.Damage = groupFightUser.InitialDamage * CalculateHealthEffectOnDamageAndDefence(participantHealthRatio)
	groupFightUser.Defence = groupFightUser.InitialDefence * CalculateHealthEffectOnDamageAndDefence(participantHealthRatio)

	// Save the updated stats within the same transaction
	if err := tx.Save(groupFightUser).Error; err != nil {
		tx.Rollback()
		LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to save updated group fight user stats", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"error": err.Error(),
		})
		return fmt.Errorf("failed to save updated group fight user stats: %w", err)
	}

	// Commit the transaction to release the lock
	if err := tx.Commit().Error; err != nil {
		LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to commit stat sync transaction", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"error": err.Error(),
		})
		return fmt.Errorf("failed to commit stat sync transaction: %w", err)
	}

	LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Successfully synced participant stats", map[string]interface{}{
		"user_id": groupFightUser.UserID,
		"damage": groupFightUser.Damage,
		"defence": groupFightUser.Defence,
		"max_health": maxHealth,
		"current_health": groupFightUser.Health,
		"health_ratio_percent": participantHealthRatio * 100,
	})

	return nil
}

// SyncGroupFightUserStatsWithTx is a version that can use an existing transaction to avoid nested transactions
func SyncGroupFightUserStatsWithTx(tx *gorm.DB, db *gorm.DB, groupFightUser *models.GroupFightUser) error {
	// Use the provided clean database connection for logging
	// If the participant is a bot, we don't sync their stats with a user record.
	// Their stats are set at creation and only change due to combat.
	if groupFightUser.Role == constants.GROUP_FIGHT_USER_ROLE_BOT {
		// It's still useful to log their current state.
		LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Skipping stat sync for bot participant", map[string]interface{}{
			"bot_user_id": groupFightUser.UserID,
			"max_health": groupFightUser.MaxHealth,
			"current_health": groupFightUser.Health,
		})
		return nil
	}

	// CRITICAL: Use pessimistic locking (SELECT FOR UPDATE) to prevent concurrent modifications
	// This prevents race conditions where:
	// 1. Combat thread reads user stats
	// 2. Item usage thread updates user stats/bonuses  
	// 3. Combat thread saves outdated stats to group fight user
	var user models.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, groupFightUser.UserID).Error; err != nil {
		LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to acquire user lock for stat sync", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"error": err.Error(),
		})
		// If the user record is gone for some reason, log it but don't fail the whole process.
		return fmt.Errorf("failed to get user %d for stat sync (with lock): %w", groupFightUser.UserID, err)
	}

	LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Acquired user lock for stat sync", map[string]interface{}{
		"user_id": groupFightUser.UserID,
		"user_health": user.Health,
		"group_fight_health": groupFightUser.Health,
	})

	// Update the group fight user's base stats from the live user record.
	groupFightUser.Strength = user.Strength
	groupFightUser.Dexterity = user.Dexterity
	groupFightUser.Intelligence = user.Intelligence
	groupFightUser.Charisma = user.Charisma

	// Recalculate damage, defense, and max health based on current equipment and stats.
	// These calculations will use the locked user record and current bonuses
	currentDamage := CalculateDamage(tx, user)
	currentDefence := CalculateDefence(tx, user)
	maxHealth := float64(GetMaxHealth(tx, &user))

	// Update initial values to reflect the user's current "true" stats.
	groupFightUser.InitialDamage = currentDamage
	groupFightUser.InitialDefence = currentDefence

	// DESIGN CHANGE: Sync external healing (when user health > group fight health) during stat sync
	// This allows external healing from regen, autoheal, manual healing, etc. to be reflected in group fights
	// But we only sync healing UP, never damage DOWN (that's handled by SyncCombatDamageToUser)
	
	if user.Health != groupFightUser.Health {
		healthDifference := user.Health - groupFightUser.Health
		
		if user.Health > groupFightUser.Health {
			// External healing occurred - sync it to group fight
			previousGroupFightHealth := groupFightUser.Health
			groupFightUser.Health = user.Health
			
			// Ensure health doesn't exceed max health
			if groupFightUser.Health > groupFightUser.MaxHealth {
				groupFightUser.Health = groupFightUser.MaxHealth
				LogGroupFightEvent(db, constants.LOG_LEVEL_WARN, "External healing capped to max health", map[string]interface{}{
					"user_id": user.ID,
					"capped_health": groupFightUser.MaxHealth,
				})
			}
			
			LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "External healing synced to group fight during stat sync", map[string]interface{}{
				"user_id": user.ID,
				"user_health": user.Health,
				"previous_group_fight_health": previousGroupFightHealth,
				"new_group_fight_health": groupFightUser.Health,
				"healing_amount": healthDifference,
				"reason": "external_healing_detected",
			})
		} else {
			// User health is lower - this means combat damage hasn't been synced yet
			// Don't sync damage here - that's handled by SyncCombatDamageToUser during combat
			LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Health mismatch detected - combat damage not yet synced", map[string]interface{}{
				"user_id": user.ID,
				"user_health": user.Health,
				"group_fight_health": groupFightUser.Health,
				"health_difference": healthDifference,
				"reason": "combat_damage_pending_sync",
			})
		}
	} else {
		LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "Health values already synchronized", map[string]interface{}{
			"user_id": user.ID,
			"health": user.Health,
			"reason": "no_sync_needed",
		})
	}

	// Update max health if it changed (equipment/bonuses)
	if groupFightUser.MaxHealth != maxHealth {
		LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "User max health changed - updating group fight", map[string]interface{}{
			"user_id": user.ID,
			"previous_max_health": groupFightUser.MaxHealth,
			"new_max_health": maxHealth,
			"reason": "equipment_or_bonus_change",
		})
		groupFightUser.MaxHealth = maxHealth
		
		// If current health now exceeds new max health, cap it
		if groupFightUser.Health > maxHealth {
			groupFightUser.Health = maxHealth
			LogGroupFightEvent(db, constants.LOG_LEVEL_WARN, "Health capped to new max health", map[string]interface{}{
				"user_id": user.ID,
				"capped_health": maxHealth,
			})
		}
	}

	// Apply current health effect to combat stats.
	// This ensures that wounded fighters deal less damage and have less defense.
	participantHealthRatio := groupFightUser.Health / groupFightUser.MaxHealth
	
	// Update damage and defense based on current health ratio
	groupFightUser.Damage = groupFightUser.InitialDamage * CalculateHealthEffectOnDamageAndDefence(participantHealthRatio)
	groupFightUser.Defence = groupFightUser.InitialDefence * CalculateHealthEffectOnDamageAndDefence(participantHealthRatio)

	// Save the updated stats within the same transaction
	if err := tx.Save(groupFightUser).Error; err != nil {
		LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to save updated group fight user stats", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"error": err.Error(),
		})
		return fmt.Errorf("failed to save updated group fight user stats: %w", err)
	}

	LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Successfully synced participant stats", map[string]interface{}{
		"user_id": groupFightUser.UserID,
		"damage": groupFightUser.Damage,
		"defence": groupFightUser.Defence,
		"max_health": maxHealth,
		"current_health": groupFightUser.Health,
		"health_ratio_percent": participantHealthRatio * 100,
	})

	return nil
}

// SyncAllGroupFightParticipants syncs all participants in a group fight with their current user stats
func SyncAllGroupFightParticipants(db *gorm.DB, groupFightID uint) error {
	var participants []models.GroupFightUser
	if err := db.Where("group_fight_id = ? AND status = ?", groupFightID, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).Find(&participants).Error; err != nil {
		return fmt.Errorf("failed to get group fight participants: %w", err)
	}

	for i := range participants {
		if err := SyncGroupFightUserStats(db, &participants[i]); err != nil {
			log.Printf("[GROUP_FIGHT] Warning: Failed to sync stats for user %d: %v", participants[i].UserID, err)
		}
	}

	log.Printf("[GROUP_FIGHT] Synced stats for %d participants in fight %d", len(participants), groupFightID)
	return nil
}

// IsUserInActiveGroupFight checks if a user is currently in an active group fight.
// The cooldown functionality has been removed.
// Returns: (isCurrentlyInFight bool, err error)
func IsUserInActiveGroupFight(db *gorm.DB, userID uint) (bool, error) {
	var existingParticipation models.GroupFightUser
	err := db.Where("user_id = ? AND status = ?", userID, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).First(&existingParticipation).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// User is not in a fight, which is a valid state, not an error.
			return false, nil
		}
		// A real database error occurred.
		return false, fmt.Errorf("failed to check participation status: %w", err)
	}

	// Found a participation record, now check if the fight itself is still active
	var groupFight models.GroupFight
	err = db.Where("id = ? AND (status = ? OR status = ?)", 
		existingParticipation.GroupFightID, 
		constants.GROUP_FIGHT_STATUS_PREPARING, 
		constants.GROUP_FIGHT_STATUS_FIGHTING).First(&groupFight).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Fight is over or doesn't exist, user is not in active fight
			return false, nil
		}
		return false, fmt.Errorf("failed to check fight status: %w", err)
	}

	// Both participation and fight are active
	return true, nil
}

// DamageContribution tracks individual player damage contributions
type DamageContribution struct {
	UserID        uint
	BaseDamage    float64
	CritDamage    float64
	TotalDamage   float64
	Penetration   float64
	EffectiveHit  float64  // After defense
}

// calculateEffectiveDefense calculates defense after penetration
func calculateEffectiveDefense(db *gorm.DB, attacker, defender *models.GroupFightUser, totalRounds float64) float64 {
	// Base penetration
	penetration := constants.BASE_DEFENSE_PENETRATION
	
	// Damage/Defense ratio penetration
	if defender.Defence > 0 { // Prevent division by zero
		damageRatio := attacker.Damage / defender.Defence
		if damageRatio > 1.0 {
			penetrationBonus := math.Min((damageRatio/constants.MAX_DAMAGE_DEFENSE_RATIO) * constants.MAX_PENETRATION_BONUS, 
				constants.MAX_PENETRATION_BONUS)
			penetration += penetrationBonus
		}
	}
	
	// Use scaled defense per round for longer, more strategic fights
	defensePerRound := defender.Defence / constants.GROUP_FIGHT_DAMAGE_SCALE_FACTOR
	// Apply penetration
	defenseAfterPen := defensePerRound * (1.0 - penetration)
	// Calculate damage reduction using shared helper
	return CalculateDamageReduction(defenseAfterPen)
}

// calculateGroupDamage calculates individual damage contributions for each attacker
func calculateGroupDamage(db *gorm.DB, attackers []models.GroupFightUser, defender *models.GroupFightUser, totalRounds float64) []DamageContribution {
	contributions := make([]DamageContribution, len(attackers))
	
	for i, attacker := range attackers {
		contribution := &contributions[i]
		contribution.UserID = attacker.UserID
		
		// Base damage per round - scaled down by GROUP_FIGHT_DAMAGE_SCALE_FACTOR for longer, more strategic fights
		contribution.BaseDamage = RandomizeNumber(attacker.Damage) / constants.GROUP_FIGHT_DAMAGE_SCALE_FACTOR
		
		// Critical calculation
		critChance := calculateGroupFightCriticalChance(db, &attacker, nil)
		if rand.Float64() < critChance {
			contribution.CritDamage = contribution.BaseDamage * (constants.CRITICAL_HIT_MULTIPLIER - 1)
			log.Printf("[GROUP_FIGHT] User %d scored a critical hit! Base damage %.1f -> %.1f", 
				attacker.UserID, contribution.BaseDamage, contribution.BaseDamage+contribution.CritDamage)
		}
		
		// Total raw damage
		contribution.TotalDamage = contribution.BaseDamage + contribution.CritDamage
		
		// Get effective defense after penetration
		effectiveDefense := calculateEffectiveDefense(db, &attacker, defender, totalRounds)
		contribution.Penetration = effectiveDefense // Store reduction factor for logging
		
		// Calculate final damage using the shared helper
		contribution.EffectiveHit = CalculateFinalDamage(contribution.TotalDamage, effectiveDefense)
		
		// Apply minimum damage if too low
		if contribution.EffectiveHit < constants.MIN_GROUP_FIGHT_DAMAGE {
			contribution.EffectiveHit = constants.MIN_GROUP_FIGHT_DAMAGE
		}
	}
	
	return contributions
}

// calculateGroupFightCriticalChance calculates critical hit chance for group fights
func calculateGroupFightCriticalChance(db *gorm.DB, attacker *models.GroupFightUser, _ *models.GroupFightUser) float64 {
	// Get the group fight to use average stats
	var groupFight models.GroupFight
	if err := db.First(&groupFight, attacker.GroupFightID).Error; err != nil {
		log.Printf("[GROUP_FIGHT] Warning: Failed to get group fight for crit calculation: %v", err)
		return constants.BASE_CRIT_CHANCE
	}
	
	// === 50% FROM STATS ===
	// Calculate attacker's score using the weights
	attackerScore := attacker.Dexterity*constants.INITIATIVE_STAT_WEIGHT_DEX + 
		attacker.Intelligence*constants.INITIATIVE_STAT_WEIGHT_INT
	
	// Use group fight average stats
	avgScore := groupFight.AverageDexterity*constants.INITIATIVE_STAT_WEIGHT_DEX + 
		groupFight.AverageIntelligence*constants.INITIATIVE_STAT_WEIGHT_INT
	
	// Calculate how far attacker's score is from the group average (normalized)
	var diff float64
	if avgScore > 0 {
		diff = (attackerScore - avgScore) / avgScore
	}
	
	// Calculate influence: higher difference means higher chance
	influence := clamp(diff*constants.GROUP_FIGHT_CRIT_INFLUENCE_FACTOR, 
		constants.GROUP_FIGHT_CRIT_INFLUENCE_MIN, 
		constants.GROUP_FIGHT_CRIT_INFLUENCE_MAX)
	
	// Base critical chance plus or minus the influence for stats (50% of total)
	statsCritChance := clamp(constants.BASE_CRIT_CHANCE+influence, constants.MIN_CRIT_CHANCE, constants.MAX_CRIT_CHANCE)
	
	// === 50% FROM EQUIPMENT BONUSES ===
	// Get critical chance bonus from equipment for this user
	var equipmentCritChance float64 = constants.BASE_CRIT_CHANCE // Default fallback
	
	// Get user's critical chance bonus from user_bonuses table
	var userBonuses models.UserBonuses
	if err := db.Where("user_id = ?", attacker.UserID).First(&userBonuses).Error; err == nil {
		equipmentCritChance = math.Max(userBonuses.CriticalChance, constants.BASE_CRIT_CHANCE)
	}
	
	// Combine stats-based (50%) and equipment-based (50%) critical chance
	finalCritChance := (statsCritChance * 0.5) + (equipmentCritChance * 0.5)
	
	// Apply overall bounds to prevent extreme values
	return clamp(finalCritChance, constants.MIN_CRIT_CHANCE, constants.MAX_CRIT_CHANCE)
}

// recalculateStatsBasedOnHealth recalculates damage and defense based on current health
func recalculateStatsBasedOnHealth(db *gorm.DB, participants []models.GroupFightUser) error {
	for i := range participants {
		participant := &participants[i]
		
		// Skip defeated participants
		if participant.Status != constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT {
			continue
		}

		// Calculate health ratio
		healthRatio := participant.Health / participant.MaxHealth
		
		// Apply health effect to damage and defense (using initial values)
		participant.Damage = participant.InitialDamage * CalculateHealthEffectOnDamageAndDefence(healthRatio)
		participant.Defence = participant.InitialDefence * CalculateHealthEffectOnDamageAndDefence(healthRatio)

		// Update in database
		if err := db.Save(participant).Error; err != nil {
			log.Printf("[GROUP_FIGHT] Warning: Failed to update stats for user %d: %v", participant.UserID, err)
		}
	}

	return nil
}

// ExecuteGroupFightCombatRound handles combat with proportional damage distribution
func ExecuteGroupFightCombatRound(db *gorm.DB, groupFight *models.GroupFight, attackers, defenders []models.GroupFightUser) error {
	log.Printf("[GROUP_FIGHT] Combat round for fight %d: %d attackers vs %d defenders", 
		groupFight.ID, len(attackers), len(defenders))

	// CRITICAL: Sync all participants' stats with their real user stats before combat
	log.Printf("[GROUP_FIGHT] Syncing participant stats with current user stats for fight %d", groupFight.ID)
	if err := SyncAllGroupFightParticipants(db, groupFight.ID); err != nil {
		log.Printf("[GROUP_FIGHT] Warning: Failed to sync participant stats for fight %d: %v", groupFight.ID, err)
	}

	// Reload participants after stat sync to get updated values
	var updatedAttackers, updatedDefenders []models.GroupFightUser
	if err := db.Where("group_fight_id = ? AND side_id = ? AND status = ?", 
		groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).Find(&updatedAttackers).Error; err != nil {
		return fmt.Errorf("failed to reload attackers after stat sync: %w", err)
	}
	if err := db.Where("group_fight_id = ? AND side_id = ? AND status = ?", 
		groupFight.ID, constants.GROUP_FIGHT_SIDE_DEFENDER, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).Find(&updatedDefenders).Error; err != nil {
		return fmt.Errorf("failed to reload defenders after stat sync: %w", err)
	}

	// Use the updated participants for combat calculations
	attackers, defenders = updatedAttackers, updatedDefenders

	// Calculate individual damage contributions for each side
	attackerContributions := calculateGroupDamage(db, attackers, &defenders[0], float64(groupFight.EndRound))
	defenderContributions := calculateGroupDamage(db, defenders, &attackers[0], float64(groupFight.EndRound))

	// Track round damage for reward distribution
	roundDamageDealt := make(map[uint]float64)
	roundDamageTaken := make(map[uint]float64)
	
	// Process attacks from both sides
	if err := processAttacks(db, attackers, defenders, attackerContributions, roundDamageDealt, roundDamageTaken); err != nil {
		log.Printf("[GROUP_FIGHT] Error processing attacker side attacks: %v", err)
	}
	
	if err := processAttacks(db, defenders, attackers, defenderContributions, roundDamageDealt, roundDamageTaken); err != nil {
		log.Printf("[GROUP_FIGHT] Error processing defender side attacks: %v", err)
	}

	// After all attacks, recalculate stats for all participants based on current health
	allParticipants := append(attackers, defenders...)
	if err := recalculateStatsBasedOnHealth(db, allParticipants); err != nil {
		log.Printf("[GROUP_FIGHT] Error recalculating stats: %v", err)
	}

	// Distribute round rewards based on damage dealt
	if err := DistributeGroupFightRoundRewards(db, groupFight.ID, roundDamageDealt, roundDamageTaken); err != nil {
		log.Printf("[GROUP_FIGHT] Warning: Failed to distribute round rewards for fight %d: %v", groupFight.ID, err)
		// Don't return error as this is not critical for combat mechanics
	}

	return nil
}

//go:noinline
// processAttacks handles attacks from one side to the other using damage contributions
// ORIGINAL APPROACH: Apply damage to GroupFightUser.Health first, then sync to User.Health
func processAttacks(db *gorm.DB, attackers, targets []models.GroupFightUser, contributions []DamageContribution, roundDamageDealt, roundDamageTaken map[uint]float64) error {
	if len(attackers) == 0 || len(targets) == 0 {
		return nil
	}

	// Create a list of target indices as long as the number of attackers
	targetIndices := make([]int, len(attackers))
	for i := range targetIndices {
		targetIndices[i] = rand.Intn(len(targets))
	}

	// Process each attack
	for i := range attackers {
		attacker := &attackers[i]  // Use pointer to modify original struct
		target := &targets[targetIndices[i]]  // Use pointer to modify original struct
		contribution := contributions[i]

		// Apply the effective hit
		effectiveDamage := contribution.EffectiveHit

		// Track damage statistics for rewards
		roundDamageDealt[attacker.UserID] += effectiveDamage
		roundDamageTaken[target.UserID] += effectiveDamage
		
		// Track damage statistics - NOW ACTUALLY UPDATING THE ORIGINAL STRUCTS
		attacker.TotalDealtDamage += effectiveDamage
		target.TotalReceivedDamage += effectiveDamage

		// Apply damage to GroupFightUser.Health first
		target.Health -= effectiveDamage
		if target.Health < 0 {
			target.Health = 0
		}

		// Sync combat damage to main user record so users can see their health decrease
		// This is a one-way sync that only reduces health, preventing healing conflicts
		if err := SyncCombatDamageToUser(db, target); err != nil {
			log.Printf("[GROUP_FIGHT] Warning: Failed to sync combat damage to user %d: %v", target.UserID, err)
			// Don't fail the combat round, just log the warning
		}

		if target.Health <= 0 {
			target.Health = 0
			target.Status = constants.GROUP_FIGHT_USER_STATUS_DEFEATED
			log.Printf("[GROUP_FIGHT] User %d defeated by %d", target.UserID, attacker.UserID)

			// Hospitalize the defeated user if they are not a bot
			if target.Role != constants.GROUP_FIGHT_USER_ROLE_BOT {
				// Get the full user record for hospitalization
				var targetUser models.User
				if err := db.First(&targetUser, target.UserID).Error; err == nil {
					hospitalDurationMinutes := 5 
					hospitalDurationSeconds := hospitalDurationMinutes * 60

					wasHospitalized, message, err := HospitalizeUser(db, &targetUser, hospitalDurationSeconds)
					if err != nil {
						log.Printf("[GROUP_FIGHT] Failed to send user %d to hospital: %v", targetUser.ID, err)
					} else if wasHospitalized {
						log.Printf("[GROUP_FIGHT] User %d sent to hospital for %d minutes: %s", targetUser.ID, hospitalDurationMinutes, message)
					} else {
						log.Printf("[GROUP_FIGHT] User %d avoided hospitalization: %s", targetUser.ID, message)
					}
				}
			}
		}

		// Update both attacker and target in database
		if err := db.Save(attacker).Error; err != nil {
			return fmt.Errorf("failed to save attacker after attack: %w", err)
		}
		if err := db.Save(target).Error; err != nil {
			return fmt.Errorf("failed to save target after attack: %w", err)
		}

		log.Printf("[GROUP_FIGHT] User %d attacked %d for %.1f damage (Health: %.1f) [Base: %.1f, Crit: %.1f, Pen: %.1f]", 
			attacker.UserID, target.UserID, effectiveDamage, target.Health,
			contribution.BaseDamage, contribution.CritDamage, contribution.Penetration)
	}

	return nil
}

// SyncCombatDamageToUser syncs combat damage from group fight to main user record
// This is a one-way sync that only reduces user health, never increases it
// This ensures users see their health decrease during group fights while preventing healing conflicts
func SyncCombatDamageToUser(db *gorm.DB, groupFightUser *models.GroupFightUser) error {
	// Only sync for real users, not bots
	if groupFightUser.Role == constants.GROUP_FIGHT_USER_ROLE_BOT {
		return nil
	}

	// Start a transaction with pessimistic locking
	tx := db.Begin()
	if tx.Error != nil {
		LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to start transaction for combat damage sync", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"error": tx.Error.Error(),
		})
		return fmt.Errorf("failed to start transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Get the user with pessimistic locking to prevent race conditions
	var user models.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, groupFightUser.UserID).Error; err != nil {
		tx.Rollback()
		LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to get user with lock for combat damage sync", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"error": err.Error(),
		})
		return fmt.Errorf("failed to get user %d with lock: %w", groupFightUser.UserID, err)
	}

	// CRITICAL: Only sync if group fight health is LOWER than user health
	// This prevents healing conflicts - we only sync damage down, never healing up
	if groupFightUser.Health < user.Health {
		previousHealth := user.Health
		user.Health = groupFightUser.Health

		// Save the updated user
		if err := tx.Save(&user).Error; err != nil {
			tx.Rollback()
			LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to save user health after combat damage sync", map[string]interface{}{
				"user_id": groupFightUser.UserID,
				"error": err.Error(),
			})
			return fmt.Errorf("failed to save user health: %w", err)
		}

		// Commit the transaction
		if err := tx.Commit().Error; err != nil {
			LogGroupFightEvent(db, constants.LOG_LEVEL_ERROR, "Failed to commit combat damage sync", map[string]interface{}{
				"user_id": groupFightUser.UserID,
				"error": err.Error(),
			})
			return fmt.Errorf("failed to commit combat damage sync: %w", err)
		}

		LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "Combat damage synced to main user record", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"previous_health": previousHealth,
			"new_health": user.Health,
			"damage_applied": previousHealth - user.Health,
		})
	} else {
		// No sync needed - group fight health is higher (due to healing or no damage)
		tx.Rollback()
		LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "No combat damage sync needed", map[string]interface{}{
			"user_id": groupFightUser.UserID,
			"user_health": user.Health,
			"group_fight_health": groupFightUser.Health,
			"reason": "group_fight_health_higher_or_equal",
		})
	}

	return nil
}

// SyncHealingToGroupFight syncs healing from user health to group fight health
// This should be called immediately after a user uses a healing item during a group fight
func SyncHealingToGroupFight(db *gorm.DB, userID uint) error {
	// Use transaction with pessimistic locking to prevent race conditions
	tx := db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to start transaction: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Lock the user record to prevent concurrent modifications
	var user models.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, userID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to lock user %d: %w", userID, err)
	}

	// Find active group fight user record
	var groupFightUser models.GroupFightUser
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(
		"user_id = ? AND status = ?", 
		userID, 
		constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT,
	).First(&groupFightUser).Error; err != nil {
		tx.Rollback()
		if err == gorm.ErrRecordNotFound {
			// User not in active group fight, no sync needed
			return nil
		}
		return fmt.Errorf("failed to find group fight user %d: %w", userID, err)
	}

	// Calculate health difference (positive means healing occurred)
	healthDiff := user.Health - groupFightUser.Health
	
	// Log all sync attempts for user 7 to debug the healing issue
	if userID == 7 {
		LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "SyncHealingToGroupFight called for user 7", map[string]interface{}{
			"user_id": userID,
			"user_health": user.Health,
			"group_fight_health": groupFightUser.Health,
			"health_diff": healthDiff,
			"will_sync": healthDiff > 0,
		})
	}
	
	if healthDiff > 0 {
		// User was healed, sync the healing to group fight
		groupFightUser.Health = user.Health
		
		// Ensure health doesn't exceed max health
		if groupFightUser.Health > groupFightUser.MaxHealth {
			groupFightUser.Health = groupFightUser.MaxHealth
			// DO NOT modify user health - only cap group fight health
			// This prevents reverse sync that was causing the bidirectional health sync bug
		}

		if err := tx.Save(&groupFightUser).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to update group fight user health: %w", err)
		}

		LogGroupFightEvent(db, constants.LOG_LEVEL_INFO, "User healed - syncing healing to group fight", map[string]interface{}{
			"user_id": userID,
			"previous_health": user.Health - healthDiff,
			"new_health": groupFightUser.Health,
			"healing_amount": healthDiff,
		})
	} else if userID == 7 {
		LogGroupFightEvent(db, constants.LOG_LEVEL_DEBUG, "No healing sync needed for user 7", map[string]interface{}{
			"user_id": userID,
			"reason": "no_healing_detected",
			"user_health": user.Health,
			"group_fight_health": groupFightUser.Health,
		})
	}

	return tx.Commit().Error
}

// SyncHealingToGroupFightWithTx syncs healing from user health to group fight health using an existing transaction
// This version should be used when item usage and healing sync need to be atomic
func SyncHealingToGroupFightWithTx(tx *gorm.DB, userID uint) error {
	// Lock the user record to prevent concurrent modifications
	var user models.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, userID).Error; err != nil {
		return fmt.Errorf("failed to get user %d: %w", userID, err)
	}

	// Check if user is in an active group fight
	var groupFightUser models.GroupFightUser
	if err := tx.Where("user_id = ? AND status = ?", userID, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT).First(&groupFightUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// User not in group fight, no sync needed
			return nil
		}
		return fmt.Errorf("failed to check group fight status for user %d: %w", userID, err)
	}

	// Only sync if user health is higher (healing occurred)
	if user.Health <= groupFightUser.Health {
		// No healing to sync
		return nil
	}

	// Update group fight health to match user health
	groupFightUser.Health = user.Health

	// Update group fight user health
	if err := tx.Save(&groupFightUser).Error; err != nil {
		return fmt.Errorf("failed to update group fight health for user %d: %w", userID, err)
	}

	// Log successful healing sync (using a separate DB connection to avoid transaction conflicts)
	// Note: We can't log from within the transaction, so this will be logged by the calling function
	
	return nil
}

// IsCurrentLocationBlocked checks if the given location is blocked by an active group fight
func IsCurrentLocationBlocked(locationX, locationY, locationB int8, propertyID uint, db *gorm.DB) bool {
	// Check for active group fights at the street level (locationB = 0)
	if locationB == 0 {
		var count int64
		if err := db.Model(&models.GroupFight{}).
			Where("(status = ? OR status = ?) AND location_x = ? AND location_y = ? AND location_b = 0",
				constants.GROUP_FIGHT_STATUS_PREPARING, constants.GROUP_FIGHT_STATUS_FIGHTING,
				locationX, locationY).
			Count(&count).Error; err != nil {
			log.Printf("[GROUP_FIGHT] Error checking street blockade: %v", err)
			return false // Default to not blocked on error
		}
		return count > 0
	}

	// Check for active group fights targeting the specific property
	if propertyID > 0 {
		var count int64
		if err := db.Model(&models.GroupFight{}).
			Where("(status = ? OR status = ?) AND property_id = ?",
				constants.GROUP_FIGHT_STATUS_PREPARING, constants.GROUP_FIGHT_STATUS_FIGHTING,
				propertyID).
			Count(&count).Error; err != nil {
			log.Printf("[GROUP_FIGHT] Error checking property blockade: %v", err)
			return false // Default to not blocked on error
		}
		return count > 0
	}

	// Check for active group fights at the building level (locationB > 0)
	var count int64
	if err := db.Model(&models.GroupFight{}).
		Where("(status = ? OR status = ?) AND location_x = ? AND location_y = ? AND location_b = ?",
			constants.GROUP_FIGHT_STATUS_PREPARING, constants.GROUP_FIGHT_STATUS_FIGHTING,
			locationX, locationY, locationB).
		Count(&count).Error; err != nil {
		log.Printf("[GROUP_FIGHT] Error checking building blockade: %v", err)
		return false // Default to not blocked on error
	}
	return count > 0
}

// DistributeGroupFightRoundRewards calculates and distributes incremental rewards based on performance in the current round
// This function should be called after each combat round
func DistributeGroupFightRoundRewards(db *gorm.DB, groupFightID uint, roundDamageDealt, roundDamageTaken map[uint]float64) error {
	log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Starting round reward distribution for fight %d", groupFightID)

	if len(roundDamageDealt) == 0 && len(roundDamageTaken) == 0 {
		log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] No damage data for round, skipping rewards")
		return nil
	}
	
	// Combine all participants who either dealt or took damage
	participantIDs := make(map[uint]bool)
	for userID := range roundDamageDealt {
		participantIDs[userID] = true
	}
	for userID := range roundDamageTaken {
		participantIDs[userID] = true
	}

	// Start transaction for reward distribution
	tx := db.Begin()
	if tx.Error != nil {
		log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Failed to start transaction: %v", tx.Error)
		return tx.Error
	}

	// Distribute rewards based on performance this round
	for userID := range participantIDs {
		damageDealt := roundDamageDealt[userID]   // Will be 0 if user didn't deal damage
		damageTaken := roundDamageTaken[userID]   // Will be 0 if user didn't take damage

		// Calculate performance score
		performanceScore := (damageDealt * constants.REWARD_DAMAGE_DEALT_WEIGHT) + (damageTaken * constants.REWARD_DAMAGE_TAKEN_WEIGHT)

		// Skip if no meaningful contribution
		if performanceScore < constants.GROUP_FIGHT_MINIMUM_DAMAGE_FOR_REWARDS {
			continue
		}

		// Fetch user details
		var user models.User
		if err := tx.First(&user, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] User %d not found (possibly deleted), skipping", userID)
				continue
			}
			log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Error fetching user %d: %v", userID, err)
			continue
		}

		// Skip bots using proper role check
		if user.Role == constants.ROLE_DYNAMIC_BOT || user.Role == constants.ROLE_STATIC_BOT {
			continue
		}

		// Calculate contribution-based rewards (scale with performance score)
		performanceRatio := performanceScore / 100.0 // Normalize score to a reasonable scale
		if performanceRatio > 1.0 {
			performanceRatio = 1.0 // Cap at 100% for very high performance
		}

		// Base rewards per round (smaller amounts since this happens every round)
		roundMoneyReward := constants.GROUP_FIGHT_PARTICIPATION_MONEY_BONUS * constants.GROUP_FIGHT_ROUND_REWARD_PERCENTAGE * performanceRatio
		roundExperienceReward := constants.GROUP_FIGHT_PARTICIPATION_EXPERIENCE_BONUS * constants.GROUP_FIGHT_ROUND_REWARD_PERCENTAGE * performanceRatio
		roundShadowCoinReward := constants.GROUP_FIGHT_PARTICIPATION_SHADOW_COIN_BONUS * constants.GROUP_FIGHT_ROUND_REWARD_PERCENTAGE * performanceRatio
		roundPrestigeReward := constants.GROUP_FIGHT_PARTICIPATION_PRESTIGE_BONUS * constants.GROUP_FIGHT_ROUND_REWARD_PERCENTAGE * performanceRatio

		log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] UserID %d (%s): Score %.2f (Dealt: %.1f, Taken: %.1f), Ratio %.3f, Money: %.2f, Exp: %.2f, SC: %.2f, Prestige: %.2f",
			userID, user.Name, performanceScore, damageDealt, damageTaken, performanceRatio, roundMoneyReward, roundExperienceReward, roundShadowCoinReward, roundPrestigeReward)

		// Apply rewards using helper functions
		if err := AddMoneyToUser(&user, roundMoneyReward, tx); err != nil {
			log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Failed to add money to user %d: %v", userID, err)
			tx.Rollback()
			return err
		}

		if err := AddExperienceToUser(&user, roundExperienceReward, tx); err != nil {
			log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Failed to add experience to user %d: %v", userID, err)
			tx.Rollback()
			return err
		}

		if err := AddShadowCoinsToUser(&user, roundShadowCoinReward, tx); err != nil {
			log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Failed to add shadow coins to user %d: %v", userID, err)
			tx.Rollback()
			return err
		}

		if err := AddPrestigeToUser(&user, roundPrestigeReward, tx); err != nil {
			log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Failed to add prestige to user %d: %v", userID, err)
			tx.Rollback()
			return err
		}

		// Update accumulated rewards in GroupFightUser
		var participant models.GroupFightUser
		if err := tx.Where("group_fight_id = ? AND user_id = ?", groupFightID, userID).First(&participant).Error; err == nil {
			participant.GainedMoney += roundMoneyReward
			participant.GainedExperience += roundExperienceReward
			participant.GainedShadowCoin += roundShadowCoinReward
			participant.GainedPrestige += roundPrestigeReward
			tx.Save(&participant)
		}

		// Add money gain statistic
		if err := AddToUserStatistic(tx, userID, constants.STATISTIC_MONEY_GAIN, roundMoneyReward); err != nil {
			log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Warning: Failed to update money gain statistics for user %d: %v", userID, err)
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Failed to commit round reward distribution: %v", err)
		return err
	}

	log.Printf("[GROUP_FIGHT] [ROUND_REWARDS] Successfully distributed round rewards for %d participants", len(participantIDs))
	return nil
}

// ApplyGroupFightVictoryBonus applies a victory bonus multiplier to winners at the end of the fight
// This function should be called when a group fight ends
func ApplyGroupFightVictoryBonus(db *gorm.DB, groupFightID uint, winningSide uint8) error {
	log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Starting victory bonus distribution for fight %d, winning side: %d", groupFightID, winningSide)
	
	// Get all participants on the winning side
	var participants []models.GroupFightUser
	if err := db.Where("group_fight_id = ? AND side_id = ?", groupFightID, winningSide).Find(&participants).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Error fetching winning participants for fight %d: %v", groupFightID, err)
		return err
	}
	
	// Start transaction for bonus distribution
	tx := db.Begin()
	if tx.Error != nil {
		log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Failed to start transaction: %v", tx.Error)
		return tx.Error
	}
	
	victoryMultiplier := 2.0 // 2x bonus for victory
	
	for _, participant := range participants {
		// Skip if participant didn't earn any rewards during the fight
		if participant.GainedMoney <= 0 && participant.GainedExperience <= 0 {
			continue
		}
		
		// Fetch user details
		var user models.User
		if err := tx.First(&user, participant.UserID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] User %d not found (possibly deleted), skipping", participant.UserID)
				continue
			}
			log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Error fetching user %d: %v", participant.UserID, err)
			continue
		}

		// Skip bots using proper role check
		if user.Role == constants.ROLE_DYNAMIC_BOT || user.Role == constants.ROLE_STATIC_BOT {
			continue
		}
		
		// Calculate victory bonus (additional reward equal to what they already earned)
		bonusMoneyReward := participant.GainedMoney * (victoryMultiplier - 1.0) // Additional amount beyond what they already got
		bonusExperienceReward := participant.GainedExperience * (victoryMultiplier - 1.0)
		bonusShadowCoinReward := participant.GainedShadowCoin * (victoryMultiplier - 1.0)
		bonusPrestigeReward := participant.GainedPrestige * (victoryMultiplier - 1.0)
		
		// Add fixed victory bonus
		bonusMoneyReward += constants.GROUP_FIGHT_VICTORY_MONEY_BONUS
		bonusExperienceReward += constants.GROUP_FIGHT_VICTORY_EXPERIENCE_BONUS
		bonusShadowCoinReward += constants.GROUP_FIGHT_VICTORY_SHADOW_COIN_BONUS
		bonusPrestigeReward += constants.GROUP_FIGHT_VICTORY_PRESTIGE_BONUS
		
		log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] UserID %d (%s): Victory Bonus - Money: %.2f, Exp: %.2f, SC: %.2f, Prestige: %.2f", 
			user.ID, user.Name, bonusMoneyReward, bonusExperienceReward, bonusShadowCoinReward, bonusPrestigeReward)
		
		// Apply bonus rewards
		if err := AddMoneyToUser(&user, bonusMoneyReward, tx); err != nil {
			log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Failed to add bonus money to user %d: %v", user.ID, err)
			tx.Rollback()
			return err
		}
		
		if err := AddExperienceToUser(&user, bonusExperienceReward, tx); err != nil {
			log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Failed to add bonus experience to user %d: %v", user.ID, err)
			tx.Rollback()
			return err
		}
		
		if err := AddShadowCoinsToUser(&user, bonusShadowCoinReward, tx); err != nil {
			log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Failed to add bonus shadow coins to user %d: %v", user.ID, err)
			tx.Rollback()
			return err
		}
		
		if err := AddPrestigeToUser(&user, bonusPrestigeReward, tx); err != nil {
			log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Failed to add bonus prestige to user %d: %v", user.ID, err)
			tx.Rollback()
			return err
		}
		
		// Update final accumulated rewards in GroupFightUser
		participant.GainedMoney += bonusMoneyReward
		participant.GainedExperience += bonusExperienceReward
		participant.GainedShadowCoin += bonusShadowCoinReward
		participant.GainedPrestige += bonusPrestigeReward
		tx.Save(&participant)
		
		// Add attack statistic for victory
		if err := AddToUserStatistic(tx, user.ID, constants.STATISTIC_WON_FIGHTS, 1); err != nil {
			log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Warning: Failed to update won fights statistics for user %d: %v", user.ID, err)
		}
	}
	
	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Failed to commit victory bonus distribution: %v", err)
		return err
	}
	
	log.Printf("[GROUP_FIGHT] [VICTORY_BONUS] Successfully distributed victory bonuses for fight %d", groupFightID)
	return nil
}

// GetPlayersByPrestigeRank fetches a list of users ordered by prestige within a specific rank range.
func GetPlayersByPrestigeRank(db *gorm.DB, limit, offset int) ([]models.User, error) {
	var players []models.User
	
	// First, let's check how many users we have with prestige > 0
	var totalUsersWithPrestige int64
	if err := db.Model(&models.User{}).Where("role = ? AND prestige > 0", constants.ROLE_USER).Count(&totalUsersWithPrestige).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [PRESTIGE_QUERY] Error counting users with prestige: %v", err)
	} else {
		log.Printf("[GROUP_FIGHT] [PRESTIGE_QUERY] Found %d users with prestige > 0", totalUsersWithPrestige)
	}
	
	// If no users have prestige, fall back to all users
	query := db.Where("role = ?", constants.ROLE_USER)
	if totalUsersWithPrestige > 0 {
		query = query.Where("prestige > 0")
	}
	
	// Fix offset calculation - offset should be 0-based
	actualOffset := offset - 1
	if actualOffset < 0 {
		actualOffset = 0
	}
	
	err := query.Order("prestige desc").Limit(limit).Offset(actualOffset).Find(&players).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get players by prestige rank: %w", err)
	}
	
	log.Printf("[GROUP_FIGHT] [PRESTIGE_QUERY] Query returned %d players (limit: %d, offset: %d)", len(players), limit, actualOffset)
	return players, nil
}

// GetTopPlayersByPrestigePercentage gets the top X% of players by prestige
func GetTopPlayersByPrestigePercentage(db *gorm.DB, percentage float64) ([]models.User, error) {
	var totalUsers int64
	if err := db.Model(&models.User{}).Where("role = ?", constants.ROLE_USER).Count(&totalUsers).Error; err != nil {
		return nil, fmt.Errorf("failed to count total users: %w", err)
	}
	
	if totalUsers == 0 {
		return nil, fmt.Errorf("no users found")
	}
	
	limit := int(float64(totalUsers) * percentage)
	if limit < 1 {
		limit = 1
	}
	
	var players []models.User
	err := db.Where("role = ?", constants.ROLE_USER).Order("prestige desc").Limit(limit).Find(&players).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get top players by prestige: %w", err)
	}
	
	log.Printf("[GROUP_FIGHT] [PRESTIGE_QUERY] GetTopPlayersByPrestigePercentage: %.1f%% of %d users = %d players", percentage*100, totalUsers, len(players))
	return players, nil
}

// GetBottomPlayersByPrestigePercentage gets the bottom X% of players by prestige
func GetBottomPlayersByPrestigePercentage(db *gorm.DB, percentage float64) ([]models.User, error) {
	var totalUsers int64
	if err := db.Model(&models.User{}).Where("role = ?", constants.ROLE_USER).Count(&totalUsers).Error; err != nil {
		return nil, fmt.Errorf("failed to count total users: %w", err)
	}
	
	if totalUsers == 0 {
		return nil, fmt.Errorf("no users found")
	}
	
	limit := int(float64(totalUsers) * percentage)
	if limit < 1 {
		limit = 1
	}
	
	var players []models.User
	err := db.Where("role = ?", constants.ROLE_USER).Order("prestige asc").Limit(limit).Find(&players).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get bottom players by prestige: %w", err)
	}
	
	log.Printf("[GROUP_FIGHT] [PRESTIGE_QUERY] GetBottomPlayersByPrestigePercentage: %.1f%% of %d users = %d players", percentage*100, totalUsers, len(players))
	return players, nil
}

// GetPlayersByPrestigePercentageRange gets players within a percentage range by prestige
func GetPlayersByPrestigePercentageRange(db *gorm.DB, startPercentage, endPercentage float64) ([]models.User, error) {
	var totalUsers int64
	if err := db.Model(&models.User{}).Where("role = ?", constants.ROLE_USER).Count(&totalUsers).Error; err != nil {
		return nil, fmt.Errorf("failed to count total users: %w", err)
	}
	
	if totalUsers == 0 {
		return nil, fmt.Errorf("no users found")
	}
	
	offset := int(float64(totalUsers) * startPercentage)
	limit := int(float64(totalUsers) * (endPercentage - startPercentage))
	if limit < 1 {
		limit = 1
	}
	
	var players []models.User
	err := db.Where("role = ?", constants.ROLE_USER).Order("prestige desc").Offset(offset).Limit(limit).Find(&players).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get players by prestige range: %w", err)
	}
	
	log.Printf("[GROUP_FIGHT] [PRESTIGE_QUERY] GetPlayersByPrestigePercentageRange: %.1f%%-%.1f%% of %d users = %d players (offset: %d, limit: %d)", startPercentage*100, endPercentage*100, totalUsers, len(players), offset, limit)
	return players, nil
}

// CreateBotFromPlayer creates a group fight bot based on a real player's stats
func CreateBotFromPlayer(db *gorm.DB, player *models.User, groupFightID uint, sideID uint8) (*models.GroupFightUser, error) {
	log.Printf("[GROUP_FIGHT] [BOT_CREATION] Starting CreateBotFromPlayer for player %d (%s)", player.ID, player.Name)
	
	// Generate a unique, realistic name for the bot
	botName, err := GenerateUniqueBotName(db)
	if err != nil {
		log.Printf("[GROUP_FIGHT] [BOT_CREATION] Error generating bot name: %v", err)
		return nil, fmt.Errorf("failed to generate unique name for bot: %w", err)
	}
	log.Printf("[GROUP_FIGHT] [BOT_CREATION] Generated bot name: '%s'", botName)

	// Create a new user record for the bot with the generated name
	now := time.Now()
	botUser := models.User{
		Name:         botName,
		Role:         constants.ROLE_DYNAMIC_BOT,
		Level:        player.Level,
		Class:        player.Class,
		Strength:     player.Strength,
		Dexterity:    player.Dexterity,
		Intelligence: player.Intelligence,
		Charisma:     player.Charisma,
		Health:       player.Health,
		Money:        player.Money,
		Status:       constants.USER_STATUS_IN_GROUP_FIGHT,
		Lang:         "en",
		LastActivity: now, // Set valid datetime to prevent MySQL error
	}

	log.Printf("[GROUP_FIGHT] [BOT_CREATION] Creating bot user record with name '%s'...", botName)
	if err := db.Create(&botUser).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [BOT_CREATION] Error creating bot user: %v", err)
		return nil, fmt.Errorf("failed to create bot user from player %d: %w", player.ID, err)
	}
	log.Printf("[GROUP_FIGHT] [BOT_CREATION] Successfully created bot user ID: %d", botUser.ID)

	// Calculate initial damage and defense as if we were the real player
	// This is critical for making the bot a true copy
	initialDamage := CalculateDamage(db, *player)
	initialDefence := CalculateDefence(db, *player)
	maxHealth := float64(GetMaxHealth(db, player))

	// Apply random penalty to make group fight bots weaker (15-50% reduction)
	randomPenalty := GetRandomNumber(constants.GROUP_FIGHT_BOT_MIN_PENALTY_PERCENT, constants.GROUP_FIGHT_BOT_MAX_PENALTY_PERCENT, false) // Random between 15-50
	penaltyMultiplier := 1.0 - (float64(randomPenalty) / 100.0)     // Convert to multiplier (0.5 to 0.85)
	
	// Apply penalty to combat stats
	initialDamage *= penaltyMultiplier
	initialDefence *= penaltyMultiplier
	
	log.Printf("[GROUP_FIGHT] [BOT_CREATION] Applied %d%% penalty to bot from player %d (%s): Damage %.1f->%.1f, Defence %.1f->%.1f", 
		randomPenalty, player.ID, player.Name, 
		CalculateDamage(db, *player), initialDamage,
		CalculateDefence(db, *player), initialDefence)

	// Create the GroupFightUser record for the bot
	log.Printf("[GROUP_FIGHT] [BOT_CREATION] Creating GroupFightUser record...")
	groupFightUser := models.GroupFightUser{
		UserID:         botUser.ID,
		SideID:         uint(sideID),
		GroupFightID:   groupFightID,
		Status:         constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT,
		Role:           constants.GROUP_FIGHT_USER_ROLE_BOT,
		Strength:       botUser.Strength,
		Dexterity:      botUser.Dexterity,
		Intelligence:   botUser.Intelligence,
		Charisma:       botUser.Charisma,
		Damage:         initialDamage,
		Defence:        initialDefence,
		InitialDamage:  initialDamage,
		InitialDefence: initialDefence,
		Health:         maxHealth,
		MaxHealth:      maxHealth,
	}

	if err := db.Create(&groupFightUser).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [BOT_CREATION] Error creating GroupFightUser: %v", err)
		return nil, fmt.Errorf("failed to create group fight user for bot %d: %w", botUser.ID, err)
	}
	log.Printf("[GROUP_FIGHT] [BOT_CREATION] Successfully created GroupFightUser ID: %d for bot '%s'", groupFightUser.ID, botName)

	return &groupFightUser, nil
}

// GetActivePlayerCount returns the number of real players active in the last N hours
func GetActivePlayerCount(db *gorm.DB, hours int) (int64, error) {
	var activeCount int64
	timeThreshold := time.Now().Add(-time.Duration(hours) * time.Hour)
	
	err := db.Model(&models.User{}).
		Where("role = ? AND last_activity > ?", constants.ROLE_USER, timeThreshold).
		Count(&activeCount).Error
	
	return activeCount, err
}

// CalculateDynamicMinionCount calculates the number of minions based on recent player activity
// Returns a count between 1 and 10 based on active players in last 12 hours
func CalculateDynamicMinionCount(db *gorm.DB) int {
	activePlayerCount, err := GetActivePlayerCount(db, 12)
	if err != nil {
		log.Printf("[GROUP_FIGHT] [DYNAMIC_COUNT] Error getting active player count: %v, using default", err)
		return constants.GROUP_FIGHT_MINION_COUNT // Fallback to hardcoded value
	}
	
	log.Printf("[GROUP_FIGHT] [DYNAMIC_COUNT] Found %d active players in last 12 hours", activePlayerCount)
	
	// Dynamic scaling: scale based on activity - more active players = more minions for balanced fights
	minionCount := int(activePlayerCount)
	
	// Apply min/max bounds from constants
	if minionCount < constants.GROUP_FIGHT_DYNAMIC_MINION_MIN {
		minionCount = constants.GROUP_FIGHT_DYNAMIC_MINION_MIN
	} else if minionCount > constants.GROUP_FIGHT_DYNAMIC_MINION_MAX {
		minionCount = constants.GROUP_FIGHT_DYNAMIC_MINION_MAX
	}
	
	log.Printf("[GROUP_FIGHT] [DYNAMIC_COUNT] Calculated minion count: %d (based on %d active players)", minionCount, activePlayerCount)
	return minionCount
}

// CreateBossFightBots generates a team of bots (1 boss + dynamic minions) for a given fight grade.
func CreateBossFightBots(db *gorm.DB, groupFight *models.GroupFight) error {
	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Starting CreateBossFightBots for fight %d, grade %d", groupFight.ID, groupFight.Grade)
	
	// Always fetch from top players, but limit pool size by grade
	var playerLimit int
	switch groupFight.Grade {
	case constants.GROUP_FIGHT_GRADE_STRONG:
		// Strong fights: Top 10 players
		playerLimit = 10
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] STRONG grade: Fetching top %d players by prestige", playerLimit)
	case constants.GROUP_FIGHT_GRADE_MIDDLE:
		// Middle fights: Top 20 players
		playerLimit = 20
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] MIDDLE grade: Fetching top %d players by prestige", playerLimit)
	case constants.GROUP_FIGHT_GRADE_WEAK:
		// Weak fights: Top 30 players
		playerLimit = 30
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] WEAK grade: Fetching top %d players by prestige", playerLimit)
	default:
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] ERROR: Invalid boss fight grade: %d", groupFight.Grade)
		return fmt.Errorf("invalid boss fight grade: %d", groupFight.Grade)
	}
	
	// Fetch top players by prestige with the specified limit
	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Executing database query for top %d players...", playerLimit)
	var players []models.User
	err := db.Where("role = ?", constants.ROLE_USER).
		Order("prestige desc").
		Limit(playerLimit).
		Find(&players).Error
	
	if err != nil {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] ERROR: Failed to fetch top %d players: %v", playerLimit, err)
		return err
	}
	if len(players) == 0 {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] ERROR: No players found in top %d", playerLimit)
		return fmt.Errorf("no players found in top %d", playerLimit)
	}
	
	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Found %d players from top %d for grade %d", len(players), playerLimit, groupFight.Grade)
	// Log first few players for debugging
	for i, player := range players {
		if i < 3 { // Only log first 3 to avoid spam
			log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Player %d: ID=%d, Name='%s', Prestige=%.1f", i+1, player.ID, player.Name, player.Prestige)
		}
	}

	// Calculate dynamic minion count based on recent player activity
	dynamicMinionCount := CalculateDynamicMinionCount(db)
	
	// Create dynamic minions and 1 potential boss
	totalBotsToCreate := dynamicMinionCount + constants.GROUP_FIGHT_BOSS_COUNT
	createdBots := make([]*models.GroupFightUser, 0, totalBotsToCreate)
	var strongestBot *models.GroupFightUser
	strongestBotDamage := 0.0

	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Creating %d bots (%d dynamic minions + %d boss)", totalBotsToCreate, dynamicMinionCount, constants.GROUP_FIGHT_BOSS_COUNT)

	for i := 0; i < totalBotsToCreate; i++ {
		// Select a random player from the fetched list to clone
		playerToClone := players[rand.Intn(len(players))]

		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Creating bot %d/%d from player %d (%s)", i+1, totalBotsToCreate, playerToClone.ID, playerToClone.Name)
		bot, err := CreateBotFromPlayer(db, &playerToClone, groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER)
		if err != nil {
			log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Warning: failed to create bot from player %d: %v", playerToClone.ID, err)
			continue // Skip this bot if creation fails
		}
		createdBots = append(createdBots, bot)

		// Track the strongest bot to promote it to BOSS
		if bot.InitialDamage > strongestBotDamage {
			strongestBotDamage = bot.InitialDamage
			strongestBot = bot
		}
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Successfully created bot %d with damage %.2f (strongest so far: %.2f)", bot.UserID, bot.InitialDamage, strongestBotDamage)
	}

	// Safety check: if no bot was selected as strongest (all have 0 damage), select the first one
	if strongestBot == nil && len(createdBots) > 0 {
		strongestBot = createdBots[0]
		strongestBotDamage = strongestBot.InitialDamage
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] SAFETY CHECK: No strongest bot found, selecting first bot (UserID: %d, Damage: %.2f)", strongestBot.UserID, strongestBotDamage)
	}

	if strongestBot == nil {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] ERROR: Failed to create any bots for boss fight %d", groupFight.ID)
		return fmt.Errorf("failed to create any bots for boss fight %d", groupFight.ID)
	}

	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Promoting strongest bot (UserID: %d) to BOSS status...", strongestBot.UserID)
	
	// Promote the strongest bot to be the BOSS
	strongestBot.Damage *= constants.GROUP_FIGHT_BOSS_STRENGTH_MULTIPLIER
	strongestBot.InitialDamage *= constants.GROUP_FIGHT_BOSS_STRENGTH_MULTIPLIER
	strongestBot.Defence *= constants.GROUP_FIGHT_BOSS_STRENGTH_MULTIPLIER
	strongestBot.InitialDefence *= constants.GROUP_FIGHT_BOSS_STRENGTH_MULTIPLIER
	strongestBot.MaxHealth *= constants.GROUP_FIGHT_BOSS_STRENGTH_MULTIPLIER
	strongestBot.Health = strongestBot.MaxHealth

	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Boss stats after promotion - Damage: %.2f, Defence: %.2f, Health: %.2f", strongestBot.Damage, strongestBot.Defence, strongestBot.Health)

	// Rename the underlying user to signify it's a boss
	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Fetching boss user record (UserID: %d)...", strongestBot.UserID)
	var bossUser models.User
	if err := db.First(&bossUser, strongestBot.UserID).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Critical: failed to find boss user %d: %v", strongestBot.UserID, err)
		return fmt.Errorf("failed to find boss user %d: %w", strongestBot.UserID, err)
	}
	
	// Store the original name for the side name before adding the boss prefix
	originalBossName := bossUser.Name
	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Original boss name: '%s' for fight %d", originalBossName, groupFight.ID)
	
	// Use the bot's own generated name as the base for the boss name
	bossDisplayName := fmt.Sprintf("B-%s", bossUser.Name)
	if len(bossDisplayName) > 15 { // Keep name length reasonable
		bossDisplayName = bossDisplayName[:15]
	}

	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Updating boss display name from '%s' to '%s'", bossUser.Name, bossDisplayName)
	bossUser.Name = bossDisplayName // Update the bot user's name
	if err := db.Save(&bossUser).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Critical: failed to save boss user name for user %d: %v", bossUser.ID, err)
		return err
	}
	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Updated boss display name to '%s' for fight %d", bossDisplayName, groupFight.ID)

	// Update the attacker side's name and image URL using the ORIGINAL boss name (without B- prefix)
	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Searching for attacker side record (GroupFightID: %d, SideID: %d)...", groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER)
	var attackerSide models.GroupFightSide
	if err := db.Where("group_fight_id = ? AND side_id = ?", groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER).First(&attackerSide).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Critical: failed to find attacker side for fight %d: %v", groupFight.ID, err)
		return fmt.Errorf("failed to find attacker side for fight %d: %w", groupFight.ID, err)
	} else {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Found attacker side record - ID: %d, Current Name: '%s', Current ImgURL: '%s'", attackerSide.ID, attackerSide.Name, attackerSide.ImgURL)
		
		sideNameTemplates := []string{"'s Crew", "'s Team", "'s Squad", "'s Gang"}
		template := sideNameTemplates[rand.Intn(len(sideNameTemplates))]
		newSideName := fmt.Sprintf("%s%s", originalBossName, template)
		
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Updating attacker side - New Name: '%s', New ImgURL: '%s'", newSideName, bossUser.ImgURL)
		
		attackerSide.Name = newSideName
		attackerSide.ImgURL = bossUser.ImgURL // Set the attacker side image to the boss's image
		
		if err := db.Save(&attackerSide).Error; err != nil {
			log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Critical: failed to update attacker side name and image for fight %d: %v", groupFight.ID, err)
			return fmt.Errorf("failed to update attacker side for fight %d: %w", groupFight.ID, err)
		} else {
			log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Successfully set attacker side name to '%s' and image URL to '%s' for fight %d", attackerSide.Name, attackerSide.ImgURL, groupFight.ID)
		}
	}

	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Saving boss stats to database...")
	if err := db.Save(strongestBot).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Error saving boss stats: %v", err)
		return fmt.Errorf("failed to save upgraded boss stats for user %d: %w", strongestBot.UserID, err)
	}

	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] Successfully created %d minions and promoted user %d to BOSS for fight %d",
		len(createdBots)-1, strongestBot.UserID, groupFight.ID)

	// Final verification: Check that the attacker side name was actually set
	log.Printf("[GROUP_FIGHT] [BOSS_CREATION] VERIFICATION: Checking final attacker side name...")
	var finalAttackerSide models.GroupFightSide
	if err := db.Where("group_fight_id = ? AND side_id = ?", groupFight.ID, constants.GROUP_FIGHT_SIDE_ATTACKER).First(&finalAttackerSide).Error; err != nil {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] ERROR: Failed to verify attacker side name: %v", err)
	} else {
		log.Printf("[GROUP_FIGHT] [BOSS_CREATION] VERIFICATION: Final attacker side name = '%s', image = '%s'", finalAttackerSide.Name, finalAttackerSide.ImgURL)
		if finalAttackerSide.Name == "" {
			log.Printf("[GROUP_FIGHT] [BOSS_CREATION] ❌ CRITICAL: Attacker side name is EMPTY after boss creation!")
		} else {
			log.Printf("[GROUP_FIGHT] [BOSS_CREATION] ✅ SUCCESS: Attacker side name set correctly")
		}
	}

	return nil
}

// UpdateDefenderSideLeadership checks if a joining defender should become the new "leader" of the side.
// If they are the only active participant, the side's name and image are updated to match theirs.
func UpdateDefenderSideLeadership(tx *gorm.DB, groupFightID uint, user *models.User) error {
	var activeDefendersCount int64
	if err := tx.Model(&models.GroupFightUser{}).Where(
		"group_fight_id = ? AND side_id = ? AND status = ?",
		groupFightID, constants.GROUP_FIGHT_SIDE_DEFENDER, constants.GROUP_FIGHT_USER_STATUS_IN_FIGHT,
	).Count(&activeDefendersCount).Error; err != nil {
		return fmt.Errorf("failed to count active defenders: %w", err)
	}

	log.Printf("[GROUP_FIGHT] [DEFENDER_LEADERSHIP] Fight %d: Found %d active defenders after user %s joined", groupFightID, activeDefendersCount, user.Name)

	// If the current user is the only active defender, update the side info
	if activeDefendersCount == 1 {
		var defenderSide models.GroupFightSide
		if err := tx.Where("group_fight_id = ? AND side_id = ?", groupFightID, constants.GROUP_FIGHT_SIDE_DEFENDER).First(&defenderSide).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				log.Printf("[GROUP_FIGHT] No defender side record found for fight %d to update leadership.", groupFightID)
				return nil // Not a critical error, just means no side record to update
			}
			return fmt.Errorf("failed to find defender side: %w", err)
		}

		// Update name and image URL
		sideNameTemplates := []string{"'s Crew", "'s Team", "'s Squad", "'s Gang"}
		template := sideNameTemplates[rand.Intn(len(sideNameTemplates))]
		newSideName := fmt.Sprintf("%s%s", user.Name, template)
		
		log.Printf("[GROUP_FIGHT] [DEFENDER_LEADERSHIP] Updating defender side for fight %d: '%s' -> '%s', ImgURL: '%s'", 
			groupFightID, defenderSide.Name, newSideName, user.ImgURL)
		
		defenderSide.Name = newSideName
		defenderSide.ImgURL = user.ImgURL
		if err := tx.Save(&defenderSide).Error; err != nil {
			return fmt.Errorf("failed to save defender side leadership: %w", err)
		}
		log.Printf("[GROUP_FIGHT] [DEFENDER_LEADERSHIP] Successfully updated defender side for fight %d: User %s (%d) is now the leader", groupFightID, user.Name, user.ID)
	} else {
		log.Printf("[GROUP_FIGHT] [DEFENDER_LEADERSHIP] Fight %d: Not updating defender side name because there are %d active defenders (need exactly 1)", groupFightID, activeDefendersCount)
	}
	return nil
}


// Legacy function - now deprecated in favor of the round-based system above
// DistributeGroupFightRewards calculates and distributes rewards to all real users in a group fight
// This function should be called when a group fight ends

// HasActiveFightAtLocation checks if there is an ongoing group fight at a specific street location.
// A fight is considered "active" if its status is FIGHTING or PREPARING.
func HasActiveFightAtLocation(db *gorm.DB, locationX int, locationY int) (bool, error) {
	var count int64
	err := db.Model(&models.GroupFight{}).
		Where("location_x = ? AND location_y = ? AND status = ?",
			locationX, locationY, constants.GROUP_FIGHT_STATUS_FIGHTING).
		Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("failed to check for active group fights at location (%d, %d): %w", locationX, locationY, err)
	}

	return count > 0, nil
}

// GenerateUniqueBotName selects a random name from the common names list and ensures it's unique.
// It will try a few times to find a unique name before giving up.
func GenerateUniqueBotName(db *gorm.DB) (string, error) {
	log.Printf("[GROUP_FIGHT] [BOT_NAME] Starting bot name generation...")
	log.Printf("[GROUP_FIGHT] [BOT_NAME] Available bot names count: %d", len(constants.CommonBotNames))
	
	for i := 0; i < 10; i++ { // Try up to 10 times to find a unique name
		name := constants.CommonBotNames[rand.Intn(len(constants.CommonBotNames))]
		log.Printf("[GROUP_FIGHT] [BOT_NAME] Attempt %d: Trying name '%s'", i+1, name)

		var count int64
		if err := db.Model(&models.User{}).Where("name = ?", name).Count(&count).Error; err != nil {
			log.Printf("[GROUP_FIGHT] [BOT_NAME] Error checking name uniqueness: %v", err)
			return "", fmt.Errorf("failed to check for existing user name: %w", err)
		}

		log.Printf("[GROUP_FIGHT] [BOT_NAME] Name '%s' exists %d times in database", name, count)
		if count == 0 {
			log.Printf("[GROUP_FIGHT] [BOT_NAME] Found unique name: '%s'", name)
			return name, nil // Found a unique name
		}
	}
	// If we couldn't find a unique name after 10 tries, append a random number
	fallbackName := fmt.Sprintf("%s%d", constants.CommonBotNames[rand.Intn(len(constants.CommonBotNames))], rand.Intn(1000))
	log.Printf("[GROUP_FIGHT] [BOT_NAME] No unique name found after 10 attempts, using fallback: '%s'", fallbackName)
	return fallbackName, nil
}