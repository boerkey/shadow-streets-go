package helpers

import (
	"fmt"
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"
	"strconv"
	"strings"
	"time"

	"log"

	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Constants for fight mechanics are now defined in the constants/fight_constants.go file

type FightYield struct {
	MoneyYield                   float64
	ExperienceYield              float64
	StrengthYield                float64
	DexterityYield               float64
	IntelligenceYield            float64
	CharismaYield                float64
	PrestigeYield                float64
	BullyingBountyForWinnerIfAttacker float64 // Bullying bounty IF the winner was the original attacker
	BountyPointsLostByActualLoser float64   // Bounty points the actual loser of the fight loses
}

// CalculateHealthEffectOnDamageAndDefence calculates the damage multiplier based on health ratio
// The multiplier scales linearly between MIN_DAMAGE_MULTIPLIER and MAX_DAMAGE_MULTIPLIER
// based on the health ratio between MIN_HEALTH_RATIO and MAX_HEALTH_RATIO
func CalculateHealthEffectOnDamageAndDefence(healthRatio float64) float64 {
	// Safety check: if healthRatio is NaN or Inf, return max multiplier
	if math.IsNaN(healthRatio) || math.IsInf(healthRatio, 0) {
		return constants.MAX_DAMAGE_MULTIPLIER
	}

	// If health ratio is above MAX_HEALTH_RATIO, return full damage
	if healthRatio >= constants.MAX_HEALTH_RATIO {
		return constants.MAX_DAMAGE_MULTIPLIER
	}

	// If health ratio is below MIN_HEALTH_RATIO, return minimum damage
	if healthRatio <= constants.MIN_HEALTH_RATIO {
		return constants.MIN_DAMAGE_MULTIPLIER
	}

	// Calculate how far along we are between MIN_HEALTH_RATIO and MAX_HEALTH_RATIO
	progress := (healthRatio - constants.MIN_HEALTH_RATIO) / (constants.MAX_HEALTH_RATIO - constants.MIN_HEALTH_RATIO)

	// Scale damage multiplier between MIN_DAMAGE_MULTIPLIER and MAX_DAMAGE_MULTIPLIER
	result := constants.MIN_DAMAGE_MULTIPLIER + (progress * (constants.MAX_DAMAGE_MULTIPLIER - constants.MIN_DAMAGE_MULTIPLIER))
	
	// Final safety check: ensure result is valid
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return constants.MAX_DAMAGE_MULTIPLIER
	}
	
	return result
}

// CalculateDamage retrieves the equipped weapon and armor for the given user
// and then calculates the effective damage based on their stats and item properties.
// If no weapon or armor is equipped, it uses default empty values.
func CalculateDamage(db *gorm.DB, user models.User) float64 {
	// Retrieve the equipped weapon.
	weapon, err := GetEquippedWeapon(db, user.ID)
	if err != nil {
		// If no weapon is equipped, use a default weapon with 0 damage.
		weapon = &models.UserWeaponItem{
			Damage:     0,
			Properties: nil,
		}
	}

	// Retrieve the equipped armor.
	armor, err := GetEquippedArmor(db, user.ID)
	if err != nil {
		// If no armor is equipped, use a default armor with 0 properties.
		armor = &models.UserArmorItem{
			Defence:    0,
			Properties: nil,
		}
	}

	// Calculate base damage from stats and equipment
	baseDamage := CalculateDamageStats(user, *weapon, *armor)

	// Calculate health ratio impact with safety check
	maxHealth := GetMaxHealth(db, &user)
	if maxHealth == 0 {
		maxHealth = 100 // Default fallback to prevent division by zero
	}
	healthRatio := float64(user.Health) / float64(maxHealth)
	
	// Ensure healthRatio is valid (not NaN or Inf)
	if math.IsNaN(healthRatio) || math.IsInf(healthRatio, 0) {
		healthRatio = 1.0 // Default to full health ratio
	}

	// Calculate damage multiplier based on health ratio
	healthDamageEffect := CalculateHealthEffectOnDamageAndDefence(healthRatio)

	// Apply health ratio impact to base damage
	effectiveDamage := (float64(baseDamage) * healthDamageEffect)

	return effectiveDamage
}

// CalculateDamageStats calculates the total damage output based on player's stats,
// the equipped weapon's base damage, and any additional damage bonuses from sub-properties.
func CalculateDamageStats(player models.User, userWeapon models.UserWeaponItem, userArmor models.UserArmorItem) float64 {
	// Apply logarithmic scaling to stats for more balanced progression
	scalingFactor := constants.LOGARITHMIC_SCALING_FACTOR
	
	// Safety checks for stats to prevent invalid logarithm inputs
	strength := math.Max(float64(player.Strength), 0)
	dexterity := math.Max(float64(player.Dexterity), 0) 
	intelligence := math.Max(float64(player.Intelligence), 0)
	
	effectiveStrength := scalingFactor * math.Log10(strength+1)
	effectiveDexterity := scalingFactor * math.Log10(dexterity+1)
	effectiveIntelligence := scalingFactor * math.Log10(intelligence+1)
	
	// Ensure logarithmic results are valid
	if math.IsNaN(effectiveStrength) || math.IsInf(effectiveStrength, 0) {
		effectiveStrength = 0
	}
	if math.IsNaN(effectiveDexterity) || math.IsInf(effectiveDexterity, 0) {
		effectiveDexterity = 0
	}
	if math.IsNaN(effectiveIntelligence) || math.IsInf(effectiveIntelligence, 0) {
		effectiveIntelligence = 0
	}
	
	// Calculate stats influence on damage with logarithmically scaled stats
	statMultiplier := (effectiveStrength * constants.STRENGTH_DMG_WEIGHT) + 
		(effectiveDexterity * constants.DEXTERITY_DMG_WEIGHT) + 
		(effectiveIntelligence * constants.INTELLIGENCE_DMG_WEIGHT)

	// Calculate bonus damage from weapon and armor sub-properties.
	bonusDamage := sumBonusProperty(userWeapon.Properties, constants.USER_BONUS_TYPE_DAMAGE) +
		sumBonusProperty(userArmor.Properties, constants.USER_BONUS_TYPE_DAMAGE)

	// Calculate final weapon damage.
	totalWeaponDamage := userWeapon.Damage + bonusDamage

	// Apply the stat multiplier and add base damage of 2.
	effectiveDamage := ((totalWeaponDamage + constants.BASE_DAMAGE) * (1 + (float64(statMultiplier) / 100)))

	return effectiveDamage
}

// GetEquippedWeapon retrieves the currently equipped weapon for the given user.
func GetEquippedWeapon(db *gorm.DB, userID uint) (*models.UserWeaponItem, error) {
	var weapon models.UserWeaponItem
	err := db.Where("user_id = ? AND is_equipped = ?", userID, true).First(&weapon).Error
	if err != nil {
		return nil, err
	}
	return &weapon, nil
}

// GetEquippedArmor retrieves the currently equipped armor for the given user.
func GetEquippedArmor(db *gorm.DB, userID uint) (*models.UserArmorItem, error) {
	var armor models.UserArmorItem
	err := db.Where("user_id = ? AND is_equipped = ?", userID, true).First(&armor).Error
	if err != nil {
		return nil, err
	}
	return &armor, nil
}

// sumBonusProperty calculates additional value (damage/defence) ONLY from SUBSTRING matches in item properties.
func sumBonusProperty(properties map[string]interface{}, propertyKey string) float64 {
	if properties == nil {
		return 0
	}

	totalBonus := 0.0

	// ONLY check for substring matches (for backward compatibility or typed bonuses)
	// EXCLUDE the exact key match, assuming it's handled elsewhere (e.g., userWeapon.Damage)
	for key, val := range properties {
		// Ensure key is not the exact propertyKey we are summing for
		// and check if the key contains the propertyKey substring (case-insensitive)
		if key != propertyKey && strings.Contains(strings.ToLower(key), strings.ToLower(propertyKey)) {
			// Attempt to extract float value from different possible types
			if d, ok := val.(float64); ok {
				totalBonus += d
			} else if i, ok := val.(int); ok {
				totalBonus += float64(i)
			} else if s, ok := val.(string); ok {
				if f, err := strconv.ParseFloat(s, 64); err == nil {
					totalBonus += f
				}
			}
		}
	}

	return totalBonus
}

// CalculateDefence retrieves the equipped armor and calculates the player's effective defence.
func CalculateDefence(db *gorm.DB, user models.User) float64 {
	// Retrieve the equipped armor.
	armor, err := GetEquippedArmor(db, user.ID)
	if err != nil {
		// If no armor is equipped, use a default armor with 0 properties.
		armor = &models.UserArmorItem{
			Defence:    0,
			Properties: nil,
		}
	}

	// Retrieve the equipped weapon (for potential defensive sub-properties).
	weapon, err := GetEquippedWeapon(db, user.ID)
	if err != nil {
		weapon = &models.UserWeaponItem{
			Damage:     0,
			Properties: nil,
		}
	}

	// Calculate base defence from stats and equipment
	baseDefence := CalculateDefenceStats(user, *weapon, *armor)

	// Calculate health ratio impact with safety check
	maxHealth := GetMaxHealth(db, &user)
	if maxHealth == 0 {
		maxHealth = 100 // Default fallback to prevent division by zero
	}
	healthRatio := float64(user.Health) / float64(maxHealth)
	
	// Ensure healthRatio is valid (not NaN or Inf)
	if math.IsNaN(healthRatio) || math.IsInf(healthRatio, 0) {
		healthRatio = 1.0 // Default to full health ratio
	}

	// Calculate defence multiplier based on health ratio
	healthDefenceEffect := CalculateHealthEffectOnDamageAndDefence(healthRatio)

	// Apply health ratio impact to base defence
	effectiveDefence := (float64(baseDefence) * healthDefenceEffect)

	return effectiveDefence
}

// CalculateDefenceStats computes the total defence value based on the player's stats,
// the equipped armor's base defence, and any additional bonuses from sub-properties.
func CalculateDefenceStats(player models.User, userWeapon models.UserWeaponItem, userArmor models.UserArmorItem) float32 {
	// Apply logarithmic scaling to stats for more balanced progression
	scalingFactor := constants.LOGARITHMIC_SCALING_FACTOR
	
	// Safety checks for stats to prevent invalid logarithm inputs
	strength := math.Max(float64(player.Strength), 0)
	dexterity := math.Max(float64(player.Dexterity), 0) 
	intelligence := math.Max(float64(player.Intelligence), 0)
	
	effectiveStrength := scalingFactor * math.Log10(strength+1)
	effectiveDexterity := scalingFactor * math.Log10(dexterity+1)
	effectiveIntelligence := scalingFactor * math.Log10(intelligence+1)
	
	// Ensure logarithmic results are valid
	if math.IsNaN(effectiveStrength) || math.IsInf(effectiveStrength, 0) {
		effectiveStrength = 0
	}
	if math.IsNaN(effectiveDexterity) || math.IsInf(effectiveDexterity, 0) {
		effectiveDexterity = 0
	}
	if math.IsNaN(effectiveIntelligence) || math.IsInf(effectiveIntelligence, 0) {
		effectiveIntelligence = 0
	}
	
	// Compute the stat multiplier based on logarithmically scaled stats
	statMultiplier := (effectiveStrength * constants.STRENGTH_DEF_WEIGHT) + 
		(effectiveDexterity * constants.DEXTERITY_DEF_WEIGHT) + 
		(effectiveIntelligence * constants.INTELLIGENCE_DEF_WEIGHT)

	// Calculate bonus defence from both weapon and armor sub-properties.
	bonusDefence := sumBonusProperty(userWeapon.Properties, constants.USER_BONUS_TYPE_DEFENCE) +
		sumBonusProperty(userArmor.Properties, constants.USER_BONUS_TYPE_DEFENCE)

	// Calculate total armor defence.
	totalArmorDefence := userArmor.Defence + bonusDefence

	effectiveDefence := float32(((totalArmorDefence + constants.BASE_DEFENSE) * 
		(1 + (float64(statMultiplier) / 100))))

	return effectiveDefence
}

// CalculateFirstAttackChances calculates the probability of each player attacking first
func CalculateFirstAttackChances(player1, player2 models.User) (float64, float64) {
	s1 := float64(player1.Intelligence + player1.Dexterity)
	s2 := float64(player2.Intelligence + player2.Dexterity)
	avg := (s1 + s2) / 2
	diff := (s1 - avg) / avg

	influence := clamp(diff*0.4, -0.2, 0.2)
	chanceP1 := clamp(0.5+influence, 0.3, 0.7)
	chanceP2 := 1 - chanceP1

	return chanceP1, chanceP2
}

// CalculateCriticalHitChance calculates the probability of a player landing a critical hit
// Critical hits deal 1.75x damage and are based on stats (50%) and equipment bonuses (50%)
// Note: This version uses a default equipment bonus. Use CalculateCriticalHitChanceWithDB for accurate bonuses.
func CalculateCriticalHitChance(attacker, defender models.User) float64 {
	// === 50% FROM STATS ===
	// Calculate combined stat values for attacker and defender (weighted dex/int)
	attackerScore := float64(attacker.Dexterity)*0.6 + float64(attacker.Intelligence)*0.4
	defenderScore := float64(defender.Dexterity)*0.6 + float64(defender.Intelligence)*0.4
	
	// Calculate average score
	avgScore := (attackerScore + defenderScore) / 2
	
	// Calculate how far attacker's score is from the average (normalized)
	diff := (attackerScore - avgScore) / avgScore
	
	// Calculate influence: higher difference means higher chance
	influence := clamp(diff*0.3, -0.04, 0.04)
	
	// Base critical chance of 5% plus or minus the influence (this represents 50% of total)
	statsCritChance := clamp(0.05+influence, 0.01, 0.10)
	
	// Detective class bonus: +15% critical hit chance in fights
	if attacker.Class == constants.DETECTIVE {
		statsCritChance += 0.15 // +15% critical hit chance
		statsCritChance = clamp(statsCritChance, 0.01, 0.25) // Cap at 25% max
	}
	
	// === 50% FROM EQUIPMENT BONUSES ===
	// Get critical chance bonus from equipment and other bonuses (use default if no DB access)
	equipmentCritChance := 0.05 // 5% base equipment critical chance as fallback
	
	// Combine stats-based (50%) and equipment-based (50%) critical chance
	// We scale each component to represent their respective contributions
	finalCritChance := (statsCritChance * 0.5) + (equipmentCritChance * 0.5)
	
	// Apply overall bounds to prevent extreme values
	finalCritChance = clamp(finalCritChance, 0.01, 0.40) // Cap at 40% max total
	
	return finalCritChance
}


// CalculateCriticalHitChanceWithDB calculates critical hit chance with accurate equipment bonuses
func CalculateCriticalHitChanceWithDB(db *gorm.DB, attacker, defender models.User) float64 {
	// === 50% FROM STATS ===
	// Calculate combined stat values for attacker and defender (weighted dex/int)
	attackerScore := float64(attacker.Dexterity)*0.6 + float64(attacker.Intelligence)*0.4
	defenderScore := float64(defender.Dexterity)*0.6 + float64(defender.Intelligence)*0.4
	
	// Calculate average score
	avgScore := (attackerScore + defenderScore) / 2
	
	// Calculate how far attacker's score is from the average (normalized)
	diff := (attackerScore - avgScore) / avgScore
	
	// Calculate influence: higher difference means higher chance
	influence := clamp(diff*0.3, -0.04, 0.04)
	
	// Base critical chance of 5% plus or minus the influence (this represents 50% of total)
	statsCritChance := clamp(0.05+influence, 0.01, 0.10)
	
	// Detective class bonus: +15% critical hit chance in fights
	if attacker.Class == constants.DETECTIVE {
		statsCritChance += 0.15 // +15% critical hit chance
		statsCritChance = clamp(statsCritChance, 0.01, 0.25) // Cap at 25% max
	}
	
	// === 50% FROM EQUIPMENT BONUSES ===
	// Get critical chance bonus from equipment and other bonuses using database
	var userBonuses models.UserBonuses
	equipmentCritChance := 0.05 // Default fallback
	if err := db.Where("user_id = ?", attacker.ID).First(&userBonuses).Error; err == nil {
		equipmentCritChance = math.Max(userBonuses.CriticalChance, 0.05)
	}
	
	// Combine stats-based (50%) and equipment-based (50%) critical chance
	// We scale each component to represent their respective contributions
	finalCritChance := (statsCritChance * 0.5) + (equipmentCritChance * 0.5)
	
	// Apply overall bounds to prevent extreme values
	finalCritChance = clamp(finalCritChance, 0.01, 0.40) // Cap at 40% max total
	
	return finalCritChance
}

// CalculateDodgeChances calculates the dodge probability for each player
func CalculateDodgeChances(player1, player2 models.User) (float64, float64) {
	avg := float64(player1.Dexterity+player2.Dexterity) / 2

	diffP1 := (float64(player1.Dexterity) - avg) / avg
	diffP2 := (float64(player2.Dexterity) - avg) / avg

	influenceP1 := clamp(diffP1*0.5, -0.25, 0.25)
	influenceP2 := clamp(diffP2*0.5, -0.25, 0.25)

	dodgeP1 := clamp(0.05+influenceP1, 0.05, 0.30)
	dodgeP2 := clamp(0.05+influenceP2, 0.05, 0.30)

	return dodgeP1, dodgeP2
}

// clamp ensures a value stays within specified bounds
func clamp(value, min, max float64) float64 {
	// Handle infinity cases
	if math.IsInf(value, 1) { // Positive infinity
		return max
	}
	if math.IsInf(value, -1) { // Negative infinity
		return min
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func InitiateFightBetweenTwoPlayers(db *gorm.DB, attacker *models.User, defender *models.User) (uint, error) {
	log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: Starting new fight. AttackerID: %d (%s, Health: %.1f) vs DefenderID: %d (%s, Health: %.1f)", attacker.ID, attacker.Name, attacker.Health, defender.ID, defender.Name, defender.Health)

	// Start a transaction
	tx := db.Begin()
	if tx.Error != nil {
		log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Failed to start transaction: %v", attacker.ID, defender.ID, tx.Error)
		return 0, fmt.Errorf("failed to start transaction: %w", tx.Error)
	}

	// Lock user rows in a consistent order (lower ID first) to prevent deadlocks
	var user1, user2 *models.User
	var lockedUser1, lockedUser2 models.User // Temporary structs to hold locked data

	if attacker.ID < defender.ID {
		user1 = attacker
		user2 = defender
	} else {
		user1 = defender
		user2 = attacker
	}

	// Lock user with the lower ID first
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedUser1, user1.ID).Error; err != nil {
		tx.Rollback()
		log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Failed to lock user %d: %v", attacker.ID, defender.ID, user1.ID, err)
		return 0, fmt.Errorf("failed to lock user %d: %w", user1.ID, err)
	}

	// Lock user with the higher ID second
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedUser2, user2.ID).Error; err != nil {
		tx.Rollback()
		log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Failed to lock user %d: %v", attacker.ID, defender.ID, user2.ID, err)
		return 0, fmt.Errorf("failed to lock user %d: %w", user2.ID, err)
	}

	// Assign locked data back to original attacker/defender pointers
	if attacker.ID == lockedUser1.ID {
		attacker = &lockedUser1
		defender = &lockedUser2
	} else {
		attacker = &lockedUser2
		defender = &lockedUser1
	}

	// Define variables to capture the return values
	var fightID uint
	var finalErr error

	// Defer transaction handling - commit on success, rollback on error
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Panic during fight: %v. Rolled back transaction.", attacker.ID, defender.ID, r)
			finalErr = fmt.Errorf("panic during fight: %v", r)
		} else if finalErr != nil {
			tx.Rollback()
			log.Printf("[FIGHT] [WARN] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Fight ended with error: %v. Rolled back transaction.", attacker.ID, defender.ID, finalErr)
		} else {
			if err := tx.Commit().Error; err != nil {
				log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Failed to commit transaction: %v", attacker.ID, defender.ID, err)
				finalErr = fmt.Errorf("failed to commit transaction: %w", err)
			} else {
				log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d, FightID: %d - Transaction committed successfully.", attacker.ID, defender.ID, fightID)
			}
		}
	}()

	attackerDamage := CalculateDamage(tx, *attacker)
	defenderDamage := CalculateDamage(tx, *defender)
	
	log.Printf("[FIGHT] [DEBUG] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Base attacker damage: %.1f, Base defender damage: %.1f", attacker.ID, defender.ID, attackerDamage, defenderDamage)

	attackerMaxHealth := GetMaxHealth(tx, attacker)
	defenderMaxHealth := GetMaxHealth(tx, defender)
	
	attackerDefence := CalculateDefence(tx, *attacker)
	defenderDefence := CalculateDefence(tx, *defender)
	
	log.Printf("[FIGHT] [DEBUG] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Base attacker defence: %.1f, Base defender defence: %.1f", attacker.ID, defender.ID, attackerDefence, defenderDefence)

	// Create a new fight
	fight := models.Fight{
		AttackerID:        attacker.ID,
		DefenderID:        defender.ID,

		AttackerDamage:    float64(attackerDamage),
		DefenderDamage:    float64(defenderDamage),

		AttackerDefence:   float64(attackerDefence),
		DefenderDefence:   float64(defenderDefence),

		AttackerMaxHealth: float64(attackerMaxHealth),
		DefenderMaxHealth: float64(defenderMaxHealth),

		AttackerInitialHealth: float64(attacker.Health),
		DefenderInitialHealth: float64(defender.Health),
		
		LocationX: attacker.LocationX,
		LocationY: attacker.LocationY,

		AttackerLevel: attacker.Level,
		DefenderLevel: defender.Level,
	}

	if err := tx.Create(&fight).Error; err != nil {
		log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Failed to create fight record: %v", attacker.ID, defender.ID, err)
		return 0, fmt.Errorf("failed to create fight: %w", err)
	}
	fightID = fight.ID // Assign fightID after successful creation
	log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: AttackerID: %d, DefenderID: %d - Fight record created with ID: %d", attacker.ID, defender.ID, fightID)
	
	// Create fight start message
	if err := createFightMessage(tx, fight.ID, "fight.started", 
		[]string{attacker.Name, defender.Name}, 
		[]string{attacker.Name, defender.Name}); err != nil {
		log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: FightID: %d - Error creating fight start message: %v", fight.ID, err)
		return 0, err // Keep finalErr assignment for defer
	}
	
	// Initialize the fight statistics tracker
	fightStats := NewFightStatisticsTracker(&fight, attacker, defender)

	// Calculate charisma dodge chance
	baseCharismaDodgeChanceRate := 0.05 // At 1.5x charisma ratio
	maxCharismaDodgeChanceRate := 0.25  // At 5x charisma ratio

	// Calculate charisma ratio
	charismaRatio := float64(defender.Charisma) / float64(attacker.Charisma)

	// !! CHARISMA DODGE !! - If defender's charisma is significantly higher, they might dodge the fight
	if charismaRatio > 1.5 {
		// Clamp the ratio between 1.5x and 5x
		clampedRatio := clamp(charismaRatio, 1.5, 5.0)

		// Calculate how far along we are between 1.5x and 5x
		progress := (clampedRatio - 1.5) / 3.5

		// Calculate the charisma dodge chance
		charismaDodgeChance := baseCharismaDodgeChanceRate + (progress * (maxCharismaDodgeChanceRate - baseCharismaDodgeChanceRate))
		log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d, DefenderID: %d - Charisma ratio: %.2f, Charisma dodge chance: %.2f", fight.ID, defender.ID, charismaRatio, charismaDodgeChance)

		// Roll a dice to determine if defender dodges the fight using charisma
		roll := rand.Float64()
		if charismaDodgeChance > roll {
			log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d, DefenderID: %d - Successfully dodged fight with charisma (roll: %.2f).", fight.ID, defender.ID, roll)
			// Defender successfully dodged the fight using their charisma
			fight.ResultType = constants.RESULT_TYPE_DEFENDER_CHARISMA_DODGE
			if err := tx.Save(&fight).Error; err != nil {
				log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: FightID: %d - Failed to save charisma dodge fight result: %v", fight.ID, err)
				return 0, fmt.Errorf("failed to save fight result: %w", err)
			}

			if err := createFightMessage(tx, fight.ID, "fight.targetCharismaDodged", []string{defender.Name, attacker.Name}, []string{defender.Name, attacker.Name}); err != nil {
				log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: FightID: %d - Failed to create charisma dodge message: %v", fight.ID, err)
				return 0, fmt.Errorf("failed to create charisma dodge message: %w", err)
			}
			
			// Record charisma dodge in statistics
			fightStats.RecordFightEnd(constants.RESULT_TYPE_DEFENDER_CHARISMA_DODGE, defender.ID, attacker.Health, defender.Health)
			SaveFightStatistics(tx, fightStats)

			if err := finalizeFight(tx, &fight, constants.RESULT_TYPE_DEFENDER_CHARISMA_DODGE, 0, 0); err != nil {
				log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: FightID: %d - Failed to finalize charisma dodge fight: %v", fight.ID, err)
				return 0, fmt.Errorf("failed to finalize fight: %w", err)
			}

			// Commit the transaction - fightID is already set
			return fightID, nil
		} else {
			log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d, DefenderID: %d - Failed charisma dodge roll (roll: %.2f).", fight.ID, defender.ID, roll)
		}
	}

	var effectiveDamageAttacker, effectiveDamageDefender float64

	// Loop through rounds of the fight
	for i := 1; i <= constants.FIGHT_MAX_ROUNDS; i++ {
		log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d - Starting Round %d", fight.ID, i)
		
		// Create a statistics object for this round
		roundStats := models.FightStatistics{
			FightID:       fight.ID,
			Round:         i,
			AttackerID:    attacker.ID,
			DefenderID:    defender.ID,
		}
		
		// Calculate who attacks first
		attackerFirstAttackChance, defenderFirstAttackChance := CalculateFirstAttackChances(*attacker, *defender)
		log.Printf("[FIGHT] [DEBUG] InitiateFightBetweenTwoPlayers: FightID: %d, Round: %d - Attack chance: Attacker %.2f vs Defender %.2f", fight.ID, i, attackerFirstAttackChance, defenderFirstAttackChance)
		
		// Record initiative chances
		roundStats.AttackerInitiativeChance = attackerFirstAttackChance
		
		attackerDodgeChance, defenderDodgeChance := CalculateDodgeChances(*attacker, *defender)
		log.Printf("[FIGHT] [DEBUG] InitiateFightBetweenTwoPlayers: FightID: %d, Round: %d - Dodge chance: Attacker %.2f vs Defender %.2f", fight.ID, i, attackerDodgeChance, defenderDodgeChance)
		
		// Determine the order of attacks for this round
		attackerGoesFirst := rand.Float64() < attackerFirstAttackChance
		roundStats.AttackerWentFirst = attackerGoesFirst
		log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d, Round: %d - Attacker goes first: %v", fight.ID, i, attackerGoesFirst)
		
		// Record initiative win in global statistics
		if attackerGoesFirst {
			fightStats.RecordInitiativeWin(attacker.ID)
		} else {
			fightStats.RecordInitiativeWin(defender.ID)
		}

		// First attack of the round
		var firstAttacker, firstDefender, secondAttacker, secondDefender *models.User
		var firstDodgeChance, secondDodgeChance float64
		
		if attackerGoesFirst {
			log.Printf("[FIGHT] [DEBUG] InitiateFightBetweenTwoPlayers: FightID: %d, Round: %d - Attacker (ID: %d) attacking first.", fight.ID, i, attacker.ID)
			firstAttacker, firstDefender = attacker, defender
			firstDodgeChance = defenderDodgeChance
			secondAttacker, secondDefender = defender, attacker
			secondDodgeChance = attackerDodgeChance
		} else {
			log.Printf("[FIGHT] [DEBUG] InitiateFightBetweenTwoPlayers: FightID: %d, Round: %d - Defender (ID: %d) attacking first.", fight.ID, i, defender.ID)
			firstAttacker, firstDefender = defender, attacker
			firstDodgeChance = attackerDodgeChance
			secondAttacker, secondDefender = attacker, defender
			secondDodgeChance = defenderDodgeChance
		}
		
		// Process first attack
		fightOver, err := handleAttackSequence(
			tx, 
			&fight,
			firstAttacker, 
			firstDefender,
			firstDodgeChance,
			secondDodgeChance,
			&effectiveDamageAttacker,
			&effectiveDamageDefender,
			fightStats,
			&roundStats,
			true, // isFirstAttack
		)
		
		if err != nil || fightOver {
			saveRoundStats(tx, &roundStats, attacker.Health, defender.Health, roundStats.FirstAttackCritical, roundStats.SecondAttackCritical)
			break
		}
		
		// Process second attack
		fightOver, err = handleAttackSequence(
			tx, 
			&fight,
			secondAttacker, 
			secondDefender,
			attackerDodgeChance,
			defenderDodgeChance,
			&effectiveDamageAttacker,
			&effectiveDamageDefender,
			fightStats,
			&roundStats,
			false, // isFirstAttack
		)
		
		if err != nil || fightOver {
			saveRoundStats(tx, &roundStats, attacker.Health, defender.Health, roundStats.FirstAttackCritical, roundStats.SecondAttackCritical)
			break
		}
		
		// Save health values at the end of the round
		saveRoundStats(tx, &roundStats, attacker.Health, defender.Health, roundStats.FirstAttackCritical, roundStats.SecondAttackCritical)
		
		// Record round completion in aggregate statistics
		fightStats.RecordRoundCompletion()
		
		log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d - End of round %d. Attacker health: %.1f, Defender health: %.1f", 
			fight.ID, i, attacker.Health, defender.Health)
	}

	// If we reached max rounds without a winner
	if fightStats.RoundsCompleted == constants.FIGHT_MAX_ROUNDS {
		log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d - Fight ended after max rounds (%d).", fight.ID, constants.FIGHT_MAX_ROUNDS)
		log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d - Final health - Attacker: %.1f, Defender: %.1f", fight.ID, attacker.Health, defender.Health)
		log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d - Total damage - Attacker dealt: %.1f, Defender dealt: %.1f", 
			fight.ID, effectiveDamageAttacker, effectiveDamageDefender)
		
		// Determine the winner based on remaining health
		var winnerID uint
		var winnerName string
		var resultType uint8 = constants.RESULT_TYPE_END_AFTER_TURNS
		var fightYields FightYield
		
		if attacker.Health > defender.Health {
			winnerID = attacker.ID
			winnerName = attacker.Name
			// Determine start levels for yield calculation
			fightYields = CalculateYieldsOfFight(attacker, defender, fight.AttackerLevel, fight.DefenderLevel, attacker.ID)
		} else {
			winnerID = defender.ID
			winnerName = defender.Name
			// Determine start levels for yield calculation (winner is defender, loser is attacker)
			fightYields = CalculateYieldsOfFight(defender, attacker, fight.DefenderLevel, fight.AttackerLevel, attacker.ID)
		}
		
		
		// Also create a winner message
		if err := createFightMessage(tx, fight.ID, "fight.resultType.endAfterTurnsWithWinner", 
			[]string{winnerName, strconv.Itoa(constants.FIGHT_MAX_ROUNDS)}, 
			[]string{winnerName}); err != nil {
			log.Printf("[FIGHT] [ERROR] InitiateFightBetweenTwoPlayers: FightID: %d - Error creating winner message for max rounds: %v", fight.ID, err)
			return 0, err
		}
		log.Printf("[FIGHT] [INFO] InitiateFightBetweenTwoPlayers: FightID: %d - Winner after max rounds: %s (ID: %d)", fight.ID, winnerName, winnerID)
		
		fightStats.RecordFightEnd(resultType, winnerID, attacker.Health, defender.Health)
		fightStats.RecordYields(fightYields)
		SaveFightStatistics(tx, fightStats)
		
		finalizeFight(tx, &fight, resultType, effectiveDamageAttacker, effectiveDamageDefender)
	}

	fightID = fight.ID
	return fightID, finalErr
}

// handleAttackSequence handles a single attack sequence between two players
func handleAttackSequence(
	tx *gorm.DB, 
	fight *models.Fight,
	attacker, defender *models.User,
	attackerDodgeChance, defenderDodgeChance float64,
	effectiveDamageAttacker, effectiveDamageDefender *float64,
	fightStats *FightStatisticsTracker,
	roundStats *models.FightStatistics,
	isFirstAttack bool,
) (bool, error) {
	// Record the attack attempt in statistics
	fightStats.RecordAttack(attacker.ID)
	
	// Set statistics based on which attack this is
	if isFirstAttack {
		roundStats.FirstAttackerID = attacker.ID
		roundStats.FirstAttackDodgeChance = defenderDodgeChance
	} else {
		roundStats.SecondAttackerID = attacker.ID
		roundStats.SecondAttackDodgeChance = defenderDodgeChance
	}
	
	// Process the attack
	dodgeChance := defenderDodgeChance
	isFightOver, isDodged, damage, isCriticalHit, err := handleAttackAndRecordStats(
		tx, fight, attacker, defender, dodgeChance, effectiveDamageAttacker, effectiveDamageDefender)
	
	// Update statistics
	if isFirstAttack {
		roundStats.FirstAttackDodged = isDodged
		roundStats.FirstAttackDamage = damage
		roundStats.FirstAttackCritical = isCriticalHit
	} else {
		roundStats.SecondAttackDodged = isDodged
		roundStats.SecondAttackDamage = damage
		roundStats.SecondAttackCritical = isCriticalHit
	}
	
	// Handle error in attack
	if err != nil {
		log.Printf("[FIGHT] [ERROR] handleAttackSequence: FightID: %d, AttackerID: %d - Error during attack: %v", fight.ID, attacker.ID, err)
		fightStats.RecordFightEnd(constants.RESULT_TYPE_UNEXPECTED_SYSTEM_ERROR, 0, attacker.Health, defender.Health)
		SaveFightStatistics(tx, fightStats)
		
		// Create system error message
		if createErr := createFightMessage(tx, fight.ID, "fight.resultType.systemError", 
			[]string{}, []string{}); createErr != nil {
			log.Printf("[FIGHT] [ERROR] handleAttackSequence: FightID: %d - Error creating system error message: %v", fight.ID, createErr)
			return false, createErr
		}
		
		finalizeFight(tx, fight, constants.RESULT_TYPE_UNEXPECTED_SYSTEM_ERROR, *effectiveDamageAttacker, *effectiveDamageDefender)
		roundStats.RoundEndedFight = true
		return true, err
	}
	
	// Handle result of the attack
	if isDodged {
		fightStats.RecordDodge(defender.ID)
		// Create dodge message
		if err := createFightMessage(tx, fight.ID, "fight.attackDodged", 
			[]string{defender.Name, attacker.Name}, 
			[]string{defender.Name, attacker.Name}); err != nil {
			log.Printf("[FIGHT] [ERROR] handleAttackSequence: FightID: %d - Error creating dodge message: %v", fight.ID, err)
			return false, err
		}
	} else {
		fightStats.RecordHit(attacker.ID, defender.ID, damage, isCriticalHit)
		log.Printf("[FIGHT] [INFO] handleAttackSequence: FightID: %d, Round: %d, AttackerID: %d hit DefenderID: %d for %.1f damage. Critical: %v", fight.ID, roundStats.Round, attacker.ID, defender.ID, damage, isCriticalHit)
		
		// Create hit message, with special handling for critical hits
		messageKey := "fight.attackSuccess"
		if isCriticalHit {
			messageKey = constants.FIGHT_MSG_CRITICAL_HIT
		}
		
		damageStr := fmt.Sprintf("%.1f", damage)
		if err := createFightMessage(tx, fight.ID, messageKey, 
			[]string{attacker.Name, "", damageStr, defender.Name}, 
			[]string{attacker.Name, defender.Name, damageStr}); err != nil {
			log.Printf("[FIGHT] [ERROR] handleAttackSequence: FightID: %d - Error creating hit message: %v", fight.ID, err)
			return false, err
		}
	}
	
	// Check if the fight is over due to this attack
	if isFightOver {
		var winnerID uint
		var resultType uint8
		
		if attacker.ID == fight.AttackerID {
			log.Printf("[FIGHT] [INFO] handleAttackSequence: FightID: %d - Fight over! Original Attacker (ID: %d, Name: %s) wins by KO.", fight.ID, attacker.ID, attacker.Name)
			winnerID = attacker.ID
			resultType = constants.RESULT_TYPE_ATTACKER_WIN
		} else {
			log.Printf("[FIGHT] [INFO] handleAttackSequence: FightID: %d - Fight over! Original Defender (ID: %d, Name: %s) wins by KO.", fight.ID, attacker.ID, attacker.Name)
			winnerID = attacker.ID // current attacker is the winner
			resultType = constants.RESULT_TYPE_DEFENDER_WIN
		}
		
		fightStats.RecordFightEnd(resultType, winnerID, fight.AttackerInitialHealth, fight.DefenderInitialHealth) // Use initial health for RecordFightEnd context if available, or current from attacker/defender if more appropriate for this call.
		
		// Create win message
		// The createFightMessage for attackerOrDefenderWin uses the *current* attacker and defender in the sequence, so its parameters are correct.
		if err := createFightMessage(tx, fight.ID, "fight.resultType.attackerOrDefenderWin", 
			[]string{attacker.Name, defender.Name}, // Current attacker and defender in this sequence
			[]string{attacker.Name, defender.Name}); err != nil {
			log.Printf("[FIGHT] [ERROR] handleAttackSequence: FightID: %d - Error creating win message: %v", fight.ID, err)
			return false, err
		}
		
		// Determine start levels for yield calculation
		var actualWinnerLevelAtStart, actualLoserLevelAtStart uint16
		if attacker.ID == fight.AttackerID { // Current attacker in handleAttackSequence is the original attacker
			actualWinnerLevelAtStart = fight.AttackerLevel
			actualLoserLevelAtStart = fight.DefenderLevel
		} else { // Current attacker in handleAttackSequence is the original defender
			actualWinnerLevelAtStart = fight.DefenderLevel
			actualLoserLevelAtStart = fight.AttackerLevel
		}
		fightYields := CalculateYieldsOfFight(attacker, defender, actualWinnerLevelAtStart, actualLoserLevelAtStart, fight.AttackerID)
		fightStats.RecordYields(fightYields)
		SaveFightStatistics(tx, fightStats)
		
		finalizeFight(tx, fight, resultType, *effectiveDamageAttacker, *effectiveDamageDefender)
		roundStats.RoundEndedFight = true
		roundStats.WinnerID = winnerID
		return true, nil
	}
	
	return false, nil
}

// Modified handleAttack to return dodge status and damage for statistics tracking
func handleAttackAndRecordStats(tx *gorm.DB, fight *models.Fight, attacker, defender *models.User, defenderDodgeChance float64, 
	effectiveDamageAttacker, effectiveDamageDefender *float64) (isFightOver bool, isDodged bool, damage float64, isCriticalHit bool, err error) {
	
	// Check if the defender dodges the attack
	isDodged = checkIfDodged(defenderDodgeChance)
	
	// If the attack is dodged, no damage is dealt
	if isDodged {
		return false, true, 0, false, nil
	}
	
	// Otherwise, trigger the attack
	damage, isCriticalHit, isFightOver, err = triggerAttackOnOpponent(tx, attacker, defender)
	if err != nil {
		return false, false, 0, false, fmt.Errorf("attack error: %w", err)
	}
	
	// Update damage counters
	if attacker.ID == fight.AttackerID {
		*effectiveDamageAttacker += damage
	} else {
		*effectiveDamageDefender += damage
	}
	
	return isFightOver, false, damage, isCriticalHit, nil
}

// Helper function to save round statistics
func saveRoundStats(tx *gorm.DB, stats *models.FightStatistics, attackerHealth, defenderHealth float64, firstAttackCritical, secondAttackCritical bool) error {
	stats.AttackerHealthAfter = attackerHealth
	stats.DefenderHealthAfter = defenderHealth
	stats.FirstAttackCritical = firstAttackCritical
	stats.SecondAttackCritical = secondAttackCritical
	
	if err := tx.Create(stats).Error; err != nil {
		log.Printf("[FIGHT] [ERROR] saveRoundStats: FightID: %d, Round: %d - Error saving round statistics: %v", stats.FightID, stats.Round, err)
		return err
	}
	log.Printf("[FIGHT] [DEBUG] saveRoundStats: FightID: %d, Round: %d - Round stats saved. AttackerHealth: %.1f, DefenderHealth: %.1f", stats.FightID, stats.Round, attackerHealth, defenderHealth)
	return nil
}

// Helper function to check if an attack is dodged based on dodge chance
func checkIfDodged(dodgeChance float64) bool {
	return rand.Float64() < dodgeChance
}

// createFightMessage creates a new fight message and associates it with a fight
func createFightMessage(db *gorm.DB, fightID uint, messageKey string, wordsToReplace []string, highlightedWords []string) error {
	// Debug logging
	log.Printf("[FIGHT] [DEBUG] createFightMessage: FightID: %d - Key: %s, Words: %v, Highlighted: %v", 
		fightID, messageKey, wordsToReplace, highlightedWords)
	
	// Convert highlightedWords to []interface{} for Sprintf
	args := make([]interface{}, len(wordsToReplace))
	for i, v := range wordsToReplace {
		args[i] = v
	}

	// Get messages in all languages
	messages := make(datatypes.JSONMap)
	for lang, msg := range GetMessagesInAllLanguages(messageKey) {
		// Debug the format string
		log.Printf("[FIGHT] [TRACE] createFightMessage: FightID: %d - Format string in %s: %s", fightID, lang, msg) // TRACE level for very verbose
		
		// Format each message with the arguments
		formattedMsg := fmt.Sprintf(msg, args...)
		messages[lang] = formattedMsg
		log.Printf("[FIGHT] [TRACE] createFightMessage: FightID: %d - Formatted message in %s: %s", fightID, lang, formattedMsg) // TRACE level
	}

	fightMessage := models.FightMessage{
		FightID:          fightID,
		Messages:         messages,
		HighlightedWords: strings.Join(highlightedWords, "|"),
	}

	if err := db.Create(&fightMessage).Error; err != nil {
		log.Printf("[FIGHT] [ERROR] createFightMessage: FightID: %d - Error creating fight message record for key %s: %v", fightID, messageKey, err)
		return err
	}
	return nil
}

// Templates must use positional specifiers like %[1]s, %[2]f to ensure correct argument mapping across languages.
// FormatMessagesInAllLanguages formats messages for all languages with given arguments.
func FormatMessagesInAllLanguages(key string, args ...interface{}) datatypes.JSONMap {
	rawMessages := GetMessagesInAllLanguages(key)
	formatted := make(datatypes.JSONMap)
	for lang, template := range rawMessages {
		formatted[lang] = fmt.Sprintf(template, args...)
	}
	return formatted
}

// CalculateDamageReduction calculates damage reduction using a modified formula
// Returns a percentage (0-1) of how much damage should be reduced
func CalculateDamageReduction(defense float64) float64 {
	// Using a lower coefficient to reduce defense scaling
	coefficient := 0.03 // Reduced from 0.06 to make defense less powerful
	
	// Calculate base reduction using the formula
	baseReduction := (coefficient * defense) / (1 + coefficient * math.Abs(defense))
	
	// Apply softer diminishing returns (30% instead of 50%)
	// This makes high defense more valuable while still preventing extreme reduction
	if baseReduction > 0.5 {
		// After 50% reduction, additional reduction is reduced by 30% in effectiveness
		extraReduction := (baseReduction - 0.5) * 0.7
		return 0.5 + extraReduction
	}
	
	return baseReduction
}

// CalculateFinalDamage calculates the final damage after defense reduction
func CalculateFinalDamage(rawDamage, defense float64) float64 {
	// Calculate damage reduction using Dota-like formula
	damageReduction := CalculateDamageReduction(defense)
	
	// Apply the reduction to get final damage
	finalDamage := rawDamage * (1 - damageReduction)

	// Ensure minimum damage of 5
	if finalDamage < 5 {
		finalDamage = 5
		log.Printf("[FIGHT] [DEBUG] Damage was below minimum (%.2f), setting to minimum damage: 5", finalDamage)
	}
	
	return finalDamage
}

// triggerAttackOnOpponent handles a single attack attempt between two players
func triggerAttackOnOpponent(tx *gorm.DB, attacker, defender *models.User) (damage float64, isCriticalHit bool, isFightOver bool, err error) {
	// Calculate damage and defence
	attackerDamage := RandomizeNumber(CalculateDamage(tx, *attacker))
	defenderDefence := RandomizeNumber(CalculateDefence(tx, *defender))
	
	// Calculate effective damage using the helper
	effectiveDamage := CalculateFinalDamage(attackerDamage, defenderDefence)

	// Check for critical hit using database-aware calculation
	criticalChance := CalculateCriticalHitChanceWithDB(tx, *attacker, *defender)
	isCriticalHit = rand.Float64() < criticalChance
	
	// Apply critical hit damage multiplier (1.5x)
	if isCriticalHit {
		effectiveDamage = effectiveDamage * constants.CRITICAL_HIT_MULTIPLIER
		log.Printf("[FIGHT] [INFO] triggerAttackOnOpponent: AttackerID: %d vs DefenderID: %d - Critical hit! Damage %.1f -> %.1f", 
			attacker.ID, defender.ID, effectiveDamage/constants.CRITICAL_HIT_MULTIPLIER, effectiveDamage)
	}

	// Deduct health from defender
	log.Printf("[FIGHT] [DEBUG] triggerAttackOnOpponent: AttackerID: %d dealt %.1f damage to DefenderID: %d (Health %.1f -> %.1f)", attacker.ID, effectiveDamage, defender.ID, defender.Health, defender.Health-effectiveDamage)
	defender.Health -= effectiveDamage

	// Check if defender is defeated
	if defender.Health <= 0 {
		defender.Health = 0
		log.Printf("[FIGHT] [INFO] triggerAttackOnOpponent: DefenderID: %d defeated by AttackerID: %d.", defender.ID, attacker.ID)
		if err := tx.Save(defender).Error; err != nil {
			log.Printf("[FIGHT] [ERROR] triggerAttackOnOpponent: AttackerID: %d, DefenderID: %d - Failed to save defender health after knockout: %v", attacker.ID, defender.ID, err)
			return 0, isCriticalHit, false, fmt.Errorf("failed to save defender health after knockout: %w", err)
		}
		return effectiveDamage, isCriticalHit, true, nil
	}

	// Save the updated health to database
	if err := tx.Save(defender).Error; err != nil {
		log.Printf("[FIGHT] [ERROR] triggerAttackOnOpponent: AttackerID: %d, DefenderID: %d - Failed to save defender health: %v", attacker.ID, defender.ID, err)
		return 0, isCriticalHit, false, fmt.Errorf("failed to save defender health: %w", err)
	}

	return effectiveDamage, isCriticalHit, false, nil
}

// healBotAfterFight restores a bot's health to maximum if they were involved in a fight
func healBotAfterFight(tx *gorm.DB, fight *models.Fight) error {
	// Check if defender is a bot and needs healing
	if fight.DefenderID > 0 {
		var defender models.User
		if err := tx.First(&defender, fight.DefenderID).Error; err == nil {
			if defender.Role == constants.ROLE_STATIC_BOT || defender.Role == constants.ROLE_DYNAMIC_BOT {
				maxHealth := GetMaxHealth(tx, &defender)
				defender.Health = float64(maxHealth)
				if err := tx.Save(&defender).Error; err != nil {
					return fmt.Errorf("failed to heal defender bot: %w", err)
				}
				log.Printf("[FIGHT] [INFO] Healed defender bot %d back to full health: %.2f", defender.ID, defender.Health)
			}
		}
	}

	// Check if attacker is a bot and needs healing
	if fight.AttackerID > 0 {
		var attacker models.User
		if err := tx.First(&attacker, fight.AttackerID).Error; err == nil {
			if attacker.Role == constants.ROLE_STATIC_BOT || attacker.Role == constants.ROLE_DYNAMIC_BOT {
				maxHealth := GetMaxHealth(tx, &attacker)
				attacker.Health = float64(maxHealth)
				if err := tx.Save(&attacker).Error; err != nil {
					return fmt.Errorf("failed to heal attacker bot: %w", err)
				}
				log.Printf("[FIGHT] [INFO] Healed attacker bot %d back to full health: %.2f", attacker.ID, attacker.Health)
			}
		}
	}

	return nil
}

func finalizeFight(tx *gorm.DB, fight *models.Fight, resultType uint8, effectiveDamageAttacker, effectiveDamageDefender float64) error {
	log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Finalizing fight. ResultType: %d, AttackerDamage: %.1f, DefenderDamage: %.1f", fight.ID, resultType, effectiveDamageAttacker, effectiveDamageDefender)
	
	attacker, err := GetUserByID(fight.AttackerID, tx)
	if err != nil {
		log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - Failed to get attacker (ID: %d): %v", fight.ID, fight.AttackerID, err)
		return err
	}
	defender, err := GetUserByID(fight.DefenderID, tx)
	if err != nil {
		log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - Failed to get defender (ID: %d): %v", fight.ID, fight.DefenderID, err)
		return err
	}
	
	log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Current health - Attacker %s (ID: %d): %.1f, Defender %s (ID: %d): %.1f", 
		fight.ID, attacker.Name, attacker.ID, attacker.Health, defender.Name, defender.ID, defender.Health)
	
	// Update the fight result type
	fight.ResultType = resultType
	fight.AttackerHealth = attacker.Health
	fight.DefenderHealth = defender.Health

	// Create fight result records for both participants
	attackerResult := models.FightResult{
		FightID: fight.ID,
		UserID:  attacker.ID,
		DamageDealt: effectiveDamageAttacker,
		DamageTaken: effectiveDamageDefender,
	}

	defenderResult := models.FightResult{
		FightID: fight.ID,
		UserID:  defender.ID,
		DamageDealt: effectiveDamageDefender,
		DamageTaken: effectiveDamageAttacker,
	}

	var fightYields FightYield
	var winner *models.User
	var loser *models.User

	switch resultType {
	case constants.RESULT_TYPE_DEFENDER_WIN:
		winner = defender
		loser = attacker
		fight.WinnerID = defender.ID
		AddToUserStatistic(tx, attacker.ID, constants.STATISTIC_LOST_FIGHTS)
		AddToUserStatistic(tx, defender.ID, constants.STATISTIC_WON_FIGHTS)
		
	case constants.RESULT_TYPE_ATTACKER_WIN:
		winner = attacker
		loser = defender
		fight.WinnerID = attacker.ID
		AddToUserStatistic(tx, defender.ID, constants.STATISTIC_LOST_FIGHTS)
		AddToUserStatistic(tx, attacker.ID, constants.STATISTIC_WON_FIGHTS)
		
		// --- Trigger Story Quest 16 --- 
		if err := UpdateStoryQuest(tx, constants.Story_Quest16_TerritorialExpansion, attacker.ID); err != nil {
			// Log error but don't block the fight finalization
			log.Printf("[FIGHT] [WARN] finalizeFight: FightID: %d - Failed to update Story_Quest16 for attacker %d: %v", fight.ID, attacker.ID, err)
		}
		
	case constants.RESULT_TYPE_END_AFTER_TURNS:
		if attacker.Health > defender.Health {
			winner = attacker
			loser = defender
			fight.WinnerID = attacker.ID
			AddToUserStatistic(tx, defender.ID, constants.STATISTIC_LOST_FIGHTS)
			AddToUserStatistic(tx, attacker.ID, constants.STATISTIC_WON_FIGHTS)
			// --- Trigger Story Quest 16 (Attacker wins on health) --- 
			if err := UpdateStoryQuest(tx, constants.Story_Quest16_TerritorialExpansion, attacker.ID); err != nil {
				// Log error but don't block the fight finalization
				log.Printf("[FIGHT] [WARN] finalizeFight: FightID: %d - Failed to update Story_Quest16 for attacker %d (won on health): %v", fight.ID, attacker.ID, err)
			}
		} else {
			winner = defender
			loser = attacker
			fight.WinnerID = defender.ID
			AddToUserStatistic(tx, attacker.ID, constants.STATISTIC_LOST_FIGHTS)
			AddToUserStatistic(tx, defender.ID, constants.STATISTIC_WON_FIGHTS)
		}
	case constants.RESULT_TYPE_DEFENDER_CHARISMA_DODGE:
		// No yields for charisma dodge
		winner = defender // Defender technically "won" by dodging
		loser = attacker
	default:
		log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - Unknown fight result type: %d", fight.ID, resultType)
		return fmt.Errorf("unknown fight result type: %d", resultType)
	}

	// Calculate yields if there's a winner/loser and not a charisma dodge
	if winner != nil && loser != nil && resultType != constants.RESULT_TYPE_DEFENDER_CHARISMA_DODGE {
		log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Calculating yields for WinnerID: %d, LoserID: %d", fight.ID, winner.ID, loser.ID)
		// Determine winner and loser levels AT THE START OF THE FIGHT
		var actualWinnerLevelAtStart, actualLoserLevelAtStart uint16
		if winner.ID == fight.AttackerID {
			actualWinnerLevelAtStart = fight.AttackerLevel
			actualLoserLevelAtStart = fight.DefenderLevel
		} else { // Winner was the original defender
			actualWinnerLevelAtStart = fight.DefenderLevel
			actualLoserLevelAtStart = fight.AttackerLevel
		}
		fightYields = CalculateYieldsOfFight(winner, loser, actualWinnerLevelAtStart, actualLoserLevelAtStart, fight.AttackerID) 
	}

	// Store old bounty levels for calculating gain/loss for FightResult records
	attackerOldBounty := attacker.BountyLevel
	defenderOldBounty := defender.BountyLevel

	// --- Apply Yields directly to winner and loser users --- 
	if winner != nil && loser != nil && resultType != constants.RESULT_TYPE_DEFENDER_CHARISMA_DODGE {
		log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Applying fight yields.", fight.ID)
		log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Winner (ID: %d, Name: %s) before yields: Money: %.2f, Exp: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f, Prestige: %.2f, Bounty: %.2f",
			fight.ID, winner.ID, winner.Name, winner.Money, winner.Experience, winner.Strength, winner.Dexterity, winner.Intelligence, winner.Charisma, winner.Prestige, winner.BountyLevel)
		log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Loser (ID: %d, Name: %s) before yields: Money: %.2f, Exp: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f, Prestige: %.2f, Bounty: %.2f",
			fight.ID, loser.ID, loser.Name, loser.Money, loser.Experience, loser.Strength, loser.Dexterity, loser.Intelligence, loser.Charisma, loser.Prestige, loser.BountyLevel)
		log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Applying yields: Money: %.2f, Exp: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f, Prestige: %.2f, BullyingBounty: %.2f, BountyLost: %.2f",
			fight.ID, fightYields.MoneyYield, fightYields.ExperienceYield, fightYields.StrengthYield, fightYields.DexterityYield, 
			fightYields.IntelligenceYield, fightYields.CharismaYield, fightYields.PrestigeYield,
			fightYields.BullyingBountyForWinnerIfAttacker, fightYields.BountyPointsLostByActualLoser)

		// Winner gains (non-bounty)
		winner.Money += fightYields.MoneyYield
		if winner.Money < 0 { winner.Money = 0 }
		winner.Prestige += fightYields.PrestigeYield
		winner.Experience += fightYields.ExperienceYield
		winner.Strength += fightYields.StrengthYield
		winner.Dexterity += fightYields.DexterityYield
		winner.Intelligence += fightYields.IntelligenceYield
		winner.Charisma += fightYields.CharismaYield

		// Loser loses (non-bounty, with clamps)
		loser.Money -= fightYields.MoneyYield
		if loser.Money < 0 { loser.Money = 0 }
		
		loser.Prestige -= fightYields.PrestigeYield // Prestige can go negative
		
		loser.Strength -= fightYields.StrengthYield
		if loser.Strength < 5 { loser.Strength = 5 }
		loser.Dexterity -= fightYields.DexterityYield
		if loser.Dexterity < 5 { loser.Dexterity = 5 }
		loser.Intelligence -= fightYields.IntelligenceYield
		if loser.Intelligence < 5 { loser.Intelligence = 5 }
		loser.Charisma -= fightYields.CharismaYield
		if loser.Charisma < 5 { loser.Charisma = 5 }
		
		// --- Apply Bounty Changes ---
		// 1. Apply bullying bounty IF the original attacker won
		if winner.ID == attacker.ID { // Original attacker is the winner
			attacker.BountyLevel += fightYields.BullyingBountyForWinnerIfAttacker
			log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Original attacker (ID: %d) won, adding bullying bounty: %.2f. New Bounty: %.2f", fight.ID, attacker.ID, fightYields.BullyingBountyForWinnerIfAttacker, attacker.BountyLevel)
		}

		// 2. Deduct bounty from the actual loser of the fight
		if loser.ID == attacker.ID { // Original attacker lost
			attacker.BountyLevel -= fightYields.BountyPointsLostByActualLoser
			log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Original attacker (ID: %d) lost, deducting bounty: %.2f. New Bounty: %.2f", fight.ID, attacker.ID, fightYields.BountyPointsLostByActualLoser, attacker.BountyLevel)
		} else if loser.ID == defender.ID { // Original defender lost
			defender.BountyLevel -= fightYields.BountyPointsLostByActualLoser
			log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Original defender (ID: %d) lost, deducting bounty: %.2f. New Bounty: %.2f", fight.ID, defender.ID, fightYields.BountyPointsLostByActualLoser, defender.BountyLevel)
		}
		
		// Clamp bounty levels to prevent negative values
		if attacker.BountyLevel < 0 { 
			attacker.BountyLevel = 0 
		}
		if defender.BountyLevel < 0 { 
			defender.BountyLevel = 0 
		}

		log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Winner (ID: %d) after yields: Money: %.2f, Exp: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f, Prestige: %.2f, Bounty: %.2f",
			fight.ID, winner.ID, winner.Money, winner.Experience, winner.Strength, winner.Dexterity, winner.Intelligence, winner.Charisma, winner.Prestige, winner.BountyLevel)
		log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Loser (ID: %d) after yields: Money: %.2f, Exp: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f, Prestige: %.2f, Bounty: %.2f",
			fight.ID, loser.ID, loser.Money, loser.Experience, loser.Strength, loser.Dexterity, loser.Intelligence, loser.Charisma, loser.Prestige, loser.BountyLevel)
		
		// Save updated original attacker and original defender stats (covers both yield and bounty changes)
		// Note: 'winner' and 'loser' point to 'attacker' or 'defender' structs, so saving 'attacker' and 'defender' is correct.
		log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Original Attacker (ID %d) after all changes: Bounty: %.2f", fight.ID, attacker.ID, attacker.BountyLevel)
		log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Original Defender (ID %d) after all changes: Bounty: %.2f", fight.ID, defender.ID, defender.BountyLevel)
		if err := tx.Save(attacker).Error; err != nil {
			log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - ERROR saving original attacker (ID: %d) stats: %v", fight.ID, attacker.ID, err)
			return err 
		}
		if err := tx.Save(defender).Error; err != nil {
			log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - ERROR saving original defender (ID: %d) stats: %v", fight.ID, defender.ID, err)
			return err
		}
	}
	// --- End Apply Yields --- 
	
	// Assign gains/losses to the result records (for display/history)
	if resultType != constants.RESULT_TYPE_DEFENDER_CHARISMA_DODGE {
		// Assign other yields based on winner/loser for the result records
		// Note: The 'winner' and 'loser' here are the actual winner and loser of the fight.
		// 'attacker' and 'defender' are the original roles.
		if winner.ID == attacker.ID { // Original Attacker Won
			attackerResult.MoneyGain = fightYields.MoneyYield
			attackerResult.ExperienceGain = fightYields.ExperienceYield
			attackerResult.StrengthGain = fightYields.StrengthYield
			attackerResult.DexterityGain = fightYields.DexterityYield
			attackerResult.IntelligenceGain = fightYields.IntelligenceYield
			attackerResult.CharismaGain = fightYields.CharismaYield
			attackerResult.PrestigeGain = fightYields.PrestigeYield
			
			defenderResult.MoneyGain = -fightYields.MoneyYield
			defenderResult.ExperienceGain = 0 // Loser does not lose experience from this yield model
			defenderResult.StrengthGain = -fightYields.StrengthYield
			defenderResult.DexterityGain = -fightYields.DexterityYield
			defenderResult.IntelligenceGain = -fightYields.IntelligenceYield
			defenderResult.CharismaGain = -fightYields.CharismaYield
			defenderResult.PrestigeGain = -fightYields.PrestigeYield * constants.LOSER_PRESTIGE_MULTIPLIER

		} else if winner.ID == defender.ID { // Original Defender Won
			defenderResult.MoneyGain = fightYields.MoneyYield
			defenderResult.ExperienceGain = fightYields.ExperienceYield
			defenderResult.StrengthGain = fightYields.StrengthYield
			defenderResult.DexterityGain = fightYields.DexterityYield
			defenderResult.IntelligenceGain = fightYields.IntelligenceYield
			defenderResult.CharismaGain = fightYields.CharismaYield
			defenderResult.PrestigeGain = fightYields.PrestigeYield

			attackerResult.MoneyGain = -fightYields.MoneyYield
			attackerResult.ExperienceGain = 0 // Loser does not lose experience from this yield model
			attackerResult.StrengthGain = -fightYields.StrengthYield
			attackerResult.DexterityGain = -fightYields.DexterityYield
			attackerResult.IntelligenceGain = -fightYields.IntelligenceYield
			attackerResult.CharismaGain = -fightYields.CharismaYield
			attackerResult.PrestigeGain = -fightYields.PrestigeYield * constants.LOSER_PRESTIGE_MULTIPLIER
		}
	}
	
	// Bounty gain/loss for fight result records reflect the net change to original attacker/defender
	attackerResult.BountyGain = attacker.BountyLevel - attackerOldBounty
	defenderResult.BountyGain = defender.BountyLevel - defenderOldBounty
	log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Attacker (ID: %d) Bounty Change for Record: %.2f (Old: %.2f, New: %.2f)", fight.ID, attacker.ID, attackerResult.BountyGain, attackerOldBounty, attacker.BountyLevel)
	log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Defender (ID: %d) Bounty Change for Record: %.2f (Old: %.2f, New: %.2f)", fight.ID, defender.ID, defenderResult.BountyGain, defenderOldBounty, defender.BountyLevel)


	// Check if loser should be hospitalized
	if loser != nil {
		log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Checking hospitalization for loser: %s (ID: %d)", fight.ID, loser.Name, loser.ID)
		var initialHealth, currentHealth, maxHealth float64
		
		if loser.ID == attacker.ID { // If the original attacker lost
			initialHealth = fight.AttackerInitialHealth
			currentHealth = attacker.Health
			maxHealth = fight.AttackerMaxHealth
		} else { // If the original defender lost
			initialHealth = fight.DefenderInitialHealth
			currentHealth = defender.Health
			maxHealth = fight.DefenderMaxHealth
		}
		
		// Check and process hospitalization
		wasHospitalized, hospErr := CheckAndProcessHospitalization(tx, loser, initialHealth, currentHealth, maxHealth)
		if hospErr != nil {
			log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - Error processing hospitalization for UserID: %d: %v", fight.ID, loser.ID, hospErr)
			// Don't return error, just log it
		} else if wasHospitalized {
			log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - UserID: %d was hospitalized.", fight.ID, loser.ID)
			// Add a fight message about hospitalization
			createFightMessage(tx, fight.ID, constants.FIGHT_MSG_PLAYER_HOSPITALIZED,
				[]string{loser.Name}, 
				[]string{loser.Name})
		}
	}
	
	UpdateDailyQuest(tx, constants.DAILY_QUEST_TYPE_TRAVEL, attacker.ID)

	// Log the fight results before saving
	log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Attacker result record - Money: %.2f, Exp: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f, Prestige: %.2f, Bounty: %.2f",
		fight.ID, attackerResult.MoneyGain, attackerResult.ExperienceGain, attackerResult.StrengthGain, 
		attackerResult.DexterityGain, attackerResult.IntelligenceGain, attackerResult.CharismaGain, 
		attackerResult.PrestigeGain, attackerResult.BountyGain)
	
	log.Printf("[FIGHT] [DEBUG] finalizeFight: FightID: %d - Defender result record - Money: %.2f, Exp: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f, Prestige: %.2f, Bounty: %.2f",
		fight.ID, defenderResult.MoneyGain, defenderResult.ExperienceGain, defenderResult.StrengthGain, 
		defenderResult.DexterityGain, defenderResult.IntelligenceGain, defenderResult.CharismaGain, 
		defenderResult.PrestigeGain, defenderResult.BountyGain)

	// Save the fight results records
	if err := tx.Create(&attackerResult).Error; err != nil {
		log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - Failed to create attacker result record: %v", fight.ID, err)
		return err
	}
	if err := tx.Create(&defenderResult).Error; err != nil {
		log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - Failed to create defender result record: %v", fight.ID, err)
		return err
	}

	// Add bounty point to gang if attacker wins
	if resultType == constants.RESULT_TYPE_ATTACKER_WIN || 
	   (resultType == constants.RESULT_TYPE_END_AFTER_TURNS && fight.WinnerID == attacker.ID) {
		// Add bounty point to the attacker's gang if they win
		AddBountyPointsToGang(attacker, tx)
	}

	// Save the final fight state
	if err := tx.Save(fight).Error; err != nil {
		log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - Failed to save final fight state: %v", fight.ID, err)
		return err
	}

	// Update cooldowns for both attacker and defender
	if err := updateFightCooldowns(tx, attacker, defender); err != nil {
		log.Printf("[FIGHT] [ERROR] finalizeFight: FightID: %d - Failed to update fight cooldowns: %v", fight.ID, err)
		return err
	}
	log.Printf("[FIGHT] [INFO] finalizeFight: FightID: %d - Fight finalized successfully.", fight.ID)

	go DecayEquippedItemsForUser(tx, attacker.ID, attacker.Lang, constants.EQUIPPED_ITEMS_AFTER_FIGHT_DECAY_RATE)
	go DecayEquippedItemsForUser(tx, defender.ID, defender.Lang, constants.EQUIPPED_ITEMS_AFTER_FIGHT_DECAY_RATE)

	// Heal bots after the fight
	if err := healBotAfterFight(tx, fight); err != nil {
		log.Printf("[FIGHT] [WARN] Failed to heal bots after fight: %v", err)
		// Don't return error here, continue with fight finalization
	}

	return nil
}

// CalculateLevelBonus calculates the bonus or penalty based on the level difference.
func CalculateLevelBonus(levelDiff int) float64 {
	if levelDiff > constants.SAFE_LEVEL_BOUNDARY {
		levelsOverBoundary := int(levelDiff - constants.SAFE_LEVEL_BOUNDARY)
		bonus := 1.0 + (float64(levelsOverBoundary) * constants.BONUS_PER_LEVEL_OVER_BOUNDARY)
		// Cap the bonus at 1000% to prevent extreme values
		return math.Min(bonus, 10.0)
	}
	if levelDiff < (constants.SAFE_LEVEL_BOUNDARY) {
		levelsUnderBoundary := int(-levelDiff - constants.SAFE_LEVEL_BOUNDARY)
		penalty := float64(levelsUnderBoundary) * constants.PENALTY_PER_LEVEL_UNDER_BOUNDARY
		return math.Max(1.0-penalty, constants.MIN_YIELD_PERCENTAGE)
	}
	return 1.0
}

func CalculateIfAttackerGetsBounty(levelDiff int) float64 {
	// Only calculate bullying bounty if attacker is higher level (positive levelDiff)
	if levelDiff > constants.SAFE_LEVEL_BOUNDARY {
		levelsOverBoundary := float64(levelDiff) - constants.SAFE_LEVEL_BOUNDARY
		bountyPoints := math.Min(levelsOverBoundary*constants.BULLYING_MULTIPLIER, constants.MAX_BULLYING_POINTS)
		return bountyPoints
	} else if levelDiff < -constants.SAFE_LEVEL_BOUNDARY {
		// This is when attacker is significantly lower level than defender
		// You might want to give a different reward here instead of bullying penalty
		/*
		levelsUnderBoundary := math.Abs(float64(levelDiff)) - constants.SAFE_LEVEL_BOUNDARY
		bountyPoints := math.Min(levelsUnderBoundary*constants.BULLYING_MULTIPLIER*constants.BULLING_REDUCTION_FACTOR_FOR_LOWER_LEVEL_ATTACKER, constants.MAX_BULLYING_POINTS)
		*/
		return 0 // Return 0 instead of bountyPoints to fix the issue
	}
	return 0
}

func CalculateDeductedBountyLevelOfLoser(loser *models.User) float64 {
	MAX_BOUNTY_LEVEL_TO_LOSE := constants.MAX_BOUNTY_MULTIPLIER * constants.BOUNTY_POINTS_PER_LEVEL // 3.0 * 10 = 30.0
	if loser.BountyLevel > 0 {
		if loser.BountyLevel > MAX_BOUNTY_LEVEL_TO_LOSE {
			return MAX_BOUNTY_LEVEL_TO_LOSE // Return 30.0 instead of 3.0
		} else {
			return loser.BountyLevel
		}
	}
	return 0
}


// Helper function to ensure consistent decimal precision
func roundToFixed(value float64, precision int) float64 {
	multiplier := math.Pow10(precision)
	return math.Round(value*multiplier) / multiplier
}

// applyDiminishingReturns applies a diminishing returns formula to a raw calculated yield.
// The actual yield approaches the saturationPoint as rawValue increases.
// When rawValue == saturationPoint, actualYield is saturationPoint / 2.
func applyDiminishingReturns(rawValue float64, saturationPoint float64) float64 {
	if rawValue <= 0 || saturationPoint <= 0 {
		// If there's no raw yield, or saturation point is invalid, return the raw value (or 0 if raw is negative).
		// Ensures negative yields (if possible from other mechanics) aren't made positive, and zero remains zero.
		if rawValue < 0 {
			return rawValue // Or specific handling for negative raw yields if needed
		}
		return 0 // For non-positive rawValue or invalid saturationPoint, yield is 0.
	}
	return saturationPoint * rawValue / (saturationPoint + rawValue)
}

// CalculateYieldsOfFight calculates the yields of a fight between two players.
// The yield calculation takes into account:
// - Base yield percentage (5%)
// - Level difference bonus/penalty
// - Bounty multiplier (if defender has bounty)
// - Bullying points (if defender is significantly lower level)
//
// Parameters:
//   - winnerUser: The winning player's current user object (for current stats)
//   - loserUser: The losing player's current user object (for current stats)
//   - winnerLevelAtStart: The level of the winner at the start of the fight
//   - loserLevelAtStart: The level of the loser at the start of the fight
//   - originalAttackerID: The ID of the user who initiated the fight
//
// Returns:
//   - FightYield struct containing all calculated yields
func CalculateYieldsOfFight(winnerUser, loserUser *models.User, winnerLevelAtStart, loserLevelAtStart uint16, originalAttackerID uint) FightYield {
	log.Printf("[FIGHT] [INFO] CalculateYieldsOfFight: WinnerID: %d (StartLvl: %d), LoserID: %d (StartLvl: %d), OriginalAttackerID: %d",
		winnerUser.ID, winnerLevelAtStart, loserUser.ID, loserLevelAtStart, originalAttackerID)
	
	// Calculate level difference and bonus using levels from the start of the fight
	levelDiff := int(loserLevelAtStart) - int(winnerLevelAtStart) // Loser Level (start) - Winner Level (start)
	levelBonus := CalculateLevelBonus(levelDiff)
	log.Printf("[FIGHT] [DEBUG] CalculateYieldsOfFight: WinnerID: %d, LoserID: %d - Level difference (LoserStart - WinnerStart): %d, Level bonus: %.2f", winnerUser.ID, loserUser.ID, levelDiff, levelBonus)

	var bullyingBountyForWinner float64
	if winnerUser.ID == originalAttackerID { // Only calculate bullying bounty if the winner is the original attacker
		// Use start levels for bullying calculation
		// Correctly cast to int before subtraction to avoid uint underflow
		attackerLevelDiffVsDefender := int(winnerLevelAtStart) - int(loserLevelAtStart)
		bullyingBountyForWinner = CalculateIfAttackerGetsBounty(attackerLevelDiffVsDefender)
		log.Printf("[FIGHT] [DEBUG] CalculateYieldsOfFight: WinnerID: %d (Original Attacker) - Bullying Bounty: %.2f (based on start level diff: %d)",
			winnerUser.ID, bullyingBountyForWinner, attackerLevelDiffVsDefender)
	} else {
		log.Printf("[FIGHT] [DEBUG] CalculateYieldsOfFight: WinnerID: %d is not original attacker (ID: %d). No bullying bounty for winner.",
			winnerUser.ID, originalAttackerID)
	}

	bountyPointsLostByLoser := CalculateDeductedBountyLevelOfLoser(loserUser) // This uses the loser's current bounty level
	log.Printf("[FIGHT] [DEBUG] CalculateYieldsOfFight: LoserID: %d (Name: %s, Current Bounty: %.2f) - Bounty points to be lost: %.2f", loserUser.ID, loserUser.Name, loserUser.BountyLevel, bountyPointsLostByLoser)

	// This bountyMultiplier is based on the points the *loser* of the fight stands to lose from their own bounty level.
	// It's used to augment the general yields (money, stats) for the winner.
	bountyMultiplier := bountyPointsLostByLoser * 0.1 
	log.Printf("[FIGHT] [DEBUG] CalculateYieldsOfFight: LoserID: %d - Yield-enhancing bounty multiplier (based on loser's potential lost points): %.2f", loserUser.ID, bountyMultiplier)

	// Calculate yield multiplier and final yield percentage
	yieldMultiplier := levelBonus * (1.0 + bountyMultiplier)
	finalYieldPercentage := roundToFixed(constants.BASE_YIELD_PERCENTAGE*yieldMultiplier, 4)
	log.Printf("[FIGHT] [DEBUG] CalculateYieldsOfFight: WinnerID: %d, LoserID: %d - Base yield: %.2f%%, Yield multiplier: %.2f, Final yield: %.2f%%", 
		winnerUser.ID, loserUser.ID, constants.BASE_YIELD_PERCENTAGE*100, yieldMultiplier, finalYieldPercentage*100)

	// Calculate average level for experience yield using start levels
	averageLevel := (float64(winnerLevelAtStart) + float64(loserLevelAtStart)) / 2.0

	// Check loser stats for debugging (these are current stats from loserUser)
	log.Printf("[FIGHT] [TRACE] CalculateYieldsOfFight: LoserID: %d current stats - Money: %.2f, Strength: %.2f, Dexterity: %.2f, Intelligence: %.2f, Charisma: %.2f",
		loserUser.ID, loserUser.Money, loserUser.Strength, loserUser.Dexterity, loserUser.Intelligence, loserUser.Charisma)
	
	// Calculate "raw" yields for each stat based on percentage of loserUser's current stats
	rawMoneyYield := loserUser.Money * finalYieldPercentage
	rawStrYield := loserUser.Strength * finalYieldPercentage
	rawDexYield := loserUser.Dexterity * finalYieldPercentage
	rawIntYield := loserUser.Intelligence * finalYieldPercentage
	rawChaYield := loserUser.Charisma * finalYieldPercentage

	// Apply diminishing returns to money and stat yields
	moneyYield := applyDiminishingReturns(rawMoneyYield, constants.MONEY_YIELD_SATURATION_POINT)
	strYield := applyDiminishingReturns(rawStrYield, constants.STAT_YIELD_SATURATION_POINT)
	dexYield := applyDiminishingReturns(rawDexYield, constants.STAT_YIELD_SATURATION_POINT)
	intYield := applyDiminishingReturns(rawIntYield, constants.STAT_YIELD_SATURATION_POINT)
	chaYield := applyDiminishingReturns(rawChaYield, constants.STAT_YIELD_SATURATION_POINT)

	// Clamp final moneyYield: Winner should not gain negative money from this process.
	// (The applyDiminishingReturns function handles rawMoneyYield <= 0 by returning 0 or raw if negative)
	if moneyYield < 0 {
		moneyYield = 0
	}

	// Round yields after diminishing returns
	moneyYield = roundToFixed(moneyYield, 2)
	strYield = roundToFixed(strYield, 2)
	dexYield = roundToFixed(dexYield, 2)
	intYield = roundToFixed(intYield, 2)
	chaYield = roundToFixed(chaYield, 2)

	// Experience yield is calculated differently (not typically subject to this type of DR)
	expYield := roundToFixed(averageLevel*10, 2)
	
	// Calculate prestige ONLY if moneyYield is positive (actual money yielded after DR)
	var prestigeYield float64
	if moneyYield > 0 {
		prestigeYield = CalculatePrestigeGained(uint64(constants.PVP_PRESTIGE_BASE_GAIN + moneyYield), constants.PRESTIGE_ACTIVITY_PVP)
	} else {
		prestigeYield = 0 // No prestige gain if no positive money was yielded
	}
	
	// Gangster class bonus: 2x yield gains in fights
	if winnerUser.Class == constants.GANGSTER {
		moneyYield *= 1.5
		strYield *= 1.5
		dexYield *= 1.5
		intYield *= 1.5
		chaYield *= 1.5
		expYield *= 1.5
		prestigeYield *= 1.5
	}
	
	log.Printf("[FIGHT] [INFO] CalculateYieldsOfFight: WinnerID: %d, LoserID: %d - Calculated yields - Money: %.2f, Exp: %.2f, Str: %.2f, Dex: %.2f, Int: %.2f, Cha: %.2f, Prestige: %.2f",
		winnerUser.ID, loserUser.ID, moneyYield, expYield, strYield, dexYield, intYield, chaYield, prestigeYield)
	
	return FightYield{
		MoneyYield:                   moneyYield,
		ExperienceYield:              expYield,
		StrengthYield:                strYield,
		DexterityYield:               dexYield,
		IntelligenceYield:            intYield,
		CharismaYield:                chaYield,
		PrestigeYield:                prestigeYield,
		BullyingBountyForWinnerIfAttacker: bullyingBountyForWinner,
		BountyPointsLostByActualLoser: bountyPointsLostByLoser,
	}
}

// Test helper functions
// These functions are exported versions of private helper functions for testing purposes

// ClampForTest is an exported version of clamp for testing
func ClampForTest(value, min, max float64) float64 {
	return clamp(value, min, max)
}

// RoundToFixedForTest is an exported version of roundToFixed for testing
func RoundToFixedForTest(value float64, precision int) float64 {
	return roundToFixed(value, precision)
}

func RandomizeNumber(value float64) float64 {
	// Safety check: if input is NaN or Inf, return a safe default
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0.0
	}
	
	// Generate a random multiplier between 0.8 and 1.2
	multiplier := 0.8 + rand.Float64()*0.4
	result := value * multiplier
	
	// Final safety check: ensure result is valid
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0.0
	}
	
	return result
}

// Helper function to get a user's name by ID
func GetUserNameById(tx *gorm.DB, userId uint) string {
	var user models.User
	if err := tx.Select("name").Where("id = ?", userId).First(&user).Error; err != nil {
		return fmt.Sprintf("Unknown User %d", userId)
	}
	return user.Name
}

func updateFightCooldowns(tx *gorm.DB, attacker, defender *models.User) error {
	now := time.Now()
	
	// Get or create timeout records for both users
	var attackerTimeout, defenderTimeout models.UserTimeout
	
	// Get or create attacker timeout
	if err := tx.Where("user_id = ?", attacker.ID).First(&attackerTimeout).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Printf("[FIGHT] [INFO] updateFightCooldowns: AttackerID: %d - No timeout record found, creating new one.", attacker.ID)
			// Create a new timeout record with proper initialization
			nowPtr := now // Create a copy of now for each pointer
			attackerTimeout = models.UserTimeout{
				UserID:               attacker.ID,
				RelocationCooldown:   &nowPtr,
				MissionCooldown:      &nowPtr,
				LastAttackedAt:       &nowPtr,
				LastAttackReceivedAt: &nowPtr,
			}
			if err := tx.Create(&attackerTimeout).Error; err != nil {
				log.Printf("[FIGHT] [ERROR] updateFightCooldowns: AttackerID: %d - Failed to create attacker timeout: %v", attacker.ID, err)
				return fmt.Errorf("failed to create attacker timeout: %w", err)
			}
		} else {
			log.Printf("[FIGHT] [ERROR] updateFightCooldowns: AttackerID: %d - Failed to get attacker timeout: %v", attacker.ID, err)
			return fmt.Errorf("failed to get attacker timeout: %w", err)
		}
	} else {
		// Update attacker's cooldown
		nowPtr := now
		attackerTimeout.LastAttackedAt = &nowPtr
		if err := tx.Save(&attackerTimeout).Error; err != nil {
			log.Printf("[FIGHT] [ERROR] updateFightCooldowns: AttackerID: %d - Failed to update attacker timeout: %v", attacker.ID, err)
			return fmt.Errorf("failed to update attacker timeout: %w", err)
		}
	}

	// Get or create defender timeout
	if err := tx.Where("user_id = ?", defender.ID).First(&defenderTimeout).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Printf("[FIGHT] [INFO] updateFightCooldowns: DefenderID: %d - No timeout record found, creating new one.", defender.ID)
			// Create a new timeout record with proper initialization
			nowPtr := now // Create a copy of now for each pointer
			defenderTimeout = models.UserTimeout{
					UserID:               defender.ID,
					RelocationCooldown:   &nowPtr,
					MissionCooldown:      &nowPtr,
					LastAttackedAt:       &nowPtr,
					LastAttackReceivedAt: &nowPtr,
				}
			if err := tx.Create(&defenderTimeout).Error; err != nil {
				log.Printf("[FIGHT] [ERROR] updateFightCooldowns: DefenderID: %d - Failed to create defender timeout: %v", defender.ID, err)
				return fmt.Errorf("failed to create defender timeout: %w", err)
			}
		} else {
			log.Printf("[FIGHT] [ERROR] updateFightCooldowns: DefenderID: %d - Failed to get defender timeout: %v", defender.ID, err)
			return fmt.Errorf("failed to get defender timeout: %w", err)
		}
	} else {
		// Update defender's cooldown
		nowPtr := now
		defenderTimeout.LastAttackReceivedAt = &nowPtr
		if err := tx.Save(&defenderTimeout).Error; err != nil {
			log.Printf("[FIGHT] [ERROR] updateFightCooldowns: DefenderID: %d - Failed to update defender timeout: %v", defender.ID, err)
			return fmt.Errorf("failed to update defender timeout: %w", err)
		}
	}
	log.Printf("[FIGHT] [INFO] updateFightCooldowns: Successfully updated cooldowns for AttackerID: %d and DefenderID: %d", attacker.ID, defender.ID)

	return nil
}

// CalculateHospitalizationChance determines the chance of a user being hospitalized
// based on the percentage of health lost during the fight
func CalculateHospitalizationChance(initialHealth, finalHealth, maxHealth float64) float64 {
	// If health didn't change or went up, no chance of hospitalization
	if finalHealth >= initialHealth {
		return 0.0
	}

	// Calculate the percentage of health lost during the fight
	healthLostPercentage := (initialHealth - finalHealth) / maxHealth

	// Base chance starts at 0 and increases as more health is lost
	// 50% health loss = 15% chance, 100% health loss = 50% chance
	baseChance := 0.0
	if healthLostPercentage > 0.5 {
		// Above 50% health loss, chance increases more rapidly
		baseChance = 0.15 + ((healthLostPercentage - 0.5) * 0.7)
	} else if healthLostPercentage > 0.3 {
		// Between 30-50% health loss, moderate chance
		baseChance = 0.05 + ((healthLostPercentage - 0.3) * 0.5)
	} else if healthLostPercentage > 0.1 {
		// Between 10-30% health loss, small chance
		baseChance = ((healthLostPercentage - 0.1) * 0.25)
	}

	// Ensure the chance never exceeds 50%
	return math.Min(baseChance, 0.5)
}

// CalculateHospitalizationDuration determines how long a user should be hospitalized
// based on their level and the severity of their health loss
func CalculateHospitalizationDuration(level uint16, healthLostPercentage float64) int {
	// Base duration in seconds (5 minutes)
	baseDuration := 300

	// Duration increases with level
	// Each level adds 30 seconds
	levelMultiplier := int(level) * 30
	
	// Health loss percentage also affects duration
	// 100% health loss can double the base duration
	healthLossMultiplier := 1.0 + healthLostPercentage

	// Calculate total duration
	totalDuration := float64(baseDuration + levelMultiplier) * healthLossMultiplier

	// Round to the nearest minute (60 seconds)
	roundedDuration := math.Round(totalDuration/60) * 60

	// Cap maximum duration at 1 hour (3600 seconds)
	return int(math.Min(roundedDuration, 3600))
}

// CheckAndProcessHospitalization determines if a user should be hospitalized
// based on health loss and processes the hospitalization if needed
func CheckAndProcessHospitalization(tx *gorm.DB, user *models.User, initialHealth, finalHealth, maxHealth float64) (bool, error) {
	log.Printf("[FIGHT] [INFO] CheckAndProcessHospitalization: UserID: %d - InitialHealth: %.1f, FinalHealth: %.1f, MaxHealth: %.1f", user.ID, initialHealth, finalHealth, maxHealth)
	
	// Calculate chance of hospitalization
	hospitalizationChance := CalculateHospitalizationChance(initialHealth, finalHealth, maxHealth)
	log.Printf("[FIGHT] [DEBUG] CheckAndProcessHospitalization: UserID: %d - Calculated hospitalization chance: %.2f", user.ID, hospitalizationChance)
	
	// Roll to determine if user should be hospitalized
	roll := rand.Float64()
	if roll > hospitalizationChance {
		log.Printf("[FIGHT] [INFO] CheckAndProcessHospitalization: UserID: %d - Avoided hospitalization (roll: %.2f > chance: %.2f).", user.ID, roll, hospitalizationChance)
		// User got lucky and avoided hospitalization
		return false, nil
	}
	log.Printf("[FIGHT] [INFO] CheckAndProcessHospitalization: UserID: %d - To be hospitalized (roll: %.2f <= chance: %.2f).", user.ID, roll, hospitalizationChance)
	
	// Calculate the percentage of health lost
	healthLostPercentage := (initialHealth - finalHealth) / maxHealth
	
	// Calculate hospitalization duration
	duration := CalculateHospitalizationDuration(user.Level, healthLostPercentage)
	log.Printf("[FIGHT] [INFO] CheckAndProcessHospitalization: UserID: %d - Calculated hospitalization duration: %d seconds (HealthLostPct: %.2f)", user.ID, duration, healthLostPercentage)
	
	// Process the hospitalization
	success, message, err := HospitalizeUser(tx, user, duration)
	if err != nil {
		log.Printf("[FIGHT] [ERROR] CheckAndProcessHospitalization: UserID: %d - Failed to hospitalize user: %v", user.ID, err)
		return false, fmt.Errorf("failed to hospitalize user: %w", err)
	}
	
	if success {
		// Log the hospitalization
		log.Printf("[FIGHT] [INFO] CheckAndProcessHospitalization: UserID: %d (Name: %s) has been hospitalized: %s", user.ID, user.Name, message)
		
		// Format duration for the message
		durationFormatted := FormatDuration(duration, user.Lang)
		
		// Send a message to the user using language keys
		messageTitle := GetLocalizedMessageFromUser(user.Lang, "hospital.notification.title")
		messageContent := fmt.Sprintf(
			GetLocalizedMessageFromUser(user.Lang, "hospital.notification.message"),
			durationFormatted,
		)
		
		messageErr := SendMessageToUser(tx, user.ID, 
			messageTitle, 
			messageContent,
			constants.SYSTEM_USER_ID, "Hospital")
		
		if messageErr != nil {
			log.Printf("[FIGHT] [WARN] CheckAndProcessHospitalization: UserID: %d - Failed to send hospitalization message: %v", user.ID, messageErr)
		}
	}
	
	return success, nil
}

// GetFightMechanics returns all fight mechanics data as a structured map
// This can be exposed via an API endpoint to explain game rules to players
func GetFightMechanics() map[string]interface{} {
	return map[string]interface{}{
		"result_types": map[string]int{
			"defender_charisma_dodge": constants.RESULT_TYPE_DEFENDER_CHARISMA_DODGE,
			"defender_win":            constants.RESULT_TYPE_DEFENDER_WIN,
			"attacker_win":            constants.RESULT_TYPE_ATTACKER_WIN,
			"end_after_turns":         constants.RESULT_TYPE_END_AFTER_TURNS,
			"system_error":            constants.RESULT_TYPE_UNEXPECTED_SYSTEM_ERROR,
		},
		"yield_and_bounty": map[string]float64{
			"base_yield_percentage":   constants.BASE_YIELD_PERCENTAGE * 100, // Convert to percentage
			"safe_level_boundary":     float64(constants.SAFE_LEVEL_BOUNDARY),
			"max_bounty_multiplier":   constants.MAX_BOUNTY_MULTIPLIER,
			"bounty_points_per_level": constants.BOUNTY_POINTS_PER_LEVEL,
		},
		"level_bonus": map[string]float64{
			"bonus_per_level_over_boundary":    constants.BONUS_PER_LEVEL_OVER_BOUNDARY * 100, // Convert to percentage
			"penalty_per_level_under_boundary": constants.PENALTY_PER_LEVEL_UNDER_BOUNDARY * 100, // Convert to percentage
			"min_yield_percentage":             constants.MIN_YIELD_PERCENTAGE * 100, // Convert to percentage
		},
		"bullying": map[string]float64{
			"multiplier":          constants.BULLYING_MULTIPLIER,
			"max_bullying_points": constants.MAX_BULLYING_POINTS,
			"reduction_factor": constants.BULLING_REDUCTION_FACTOR_FOR_LOWER_LEVEL_ATTACKER,
		},
		"attack_mechanics": map[string]float64{
			"min_damage":               constants.MIN_DAMAGE,
			"critical_hit_multiplier":  constants.CRITICAL_HIT_MULTIPLIER,
			"base_dodge_chance":        constants.BASE_DODGE_CHANCE * 100, // Convert to percentage
			"max_dodge_chance":         constants.MAX_DODGE_CHANCE * 100, // Convert to percentage
			"base_crit_chance":         constants.BASE_CRIT_CHANCE * 100, // Convert to percentage
			"max_crit_chance":          constants.MAX_CRIT_CHANCE * 100, // Convert to percentage
			"min_crit_chance":          constants.MIN_CRIT_CHANCE * 100, // Convert to percentage
		},
		"charisma_dodge": map[string]float64{
			"base_chance":      constants.BASE_CHARISMA_DODGE_CHANCE * 100, // Convert to percentage
			"max_chance":       constants.MAX_CHARISMA_DODGE_CHANCE * 100, // Convert to percentage
			"min_ratio":        constants.MIN_CHARISMA_RATIO,
			"max_ratio":        constants.MAX_CHARISMA_RATIO,
		},
		"stat_weights": map[string]map[string]float64{
			"damage": {
				"strength":     constants.STRENGTH_DMG_WEIGHT * 100, // Convert to percentage
				"dexterity":    constants.DEXTERITY_DMG_WEIGHT * 100, // Convert to percentage
				"intelligence": constants.INTELLIGENCE_DMG_WEIGHT * 100, // Convert to percentage
			},
			"defense": {
				"strength":     constants.STRENGTH_DEF_WEIGHT * 100, // Convert to percentage
				"dexterity":    constants.DEXTERITY_DEF_WEIGHT * 100, // Convert to percentage
				"intelligence": constants.INTELLIGENCE_DEF_WEIGHT * 100, // Convert to percentage
			},
		},
		"cooldowns": map[string]int{
			"attacker": constants.NEXT_ATTACK_COOLDOWN,
			"target":   constants.NEXT_ATTACK_COOLDOWN_FOR_TARGET,
		},
		"hospital": map[string]int{
			"base_duration":        constants.HOSPITAL_BASE_DURATION,
			"duration_per_level":   constants.HOSPITAL_DURATION_PER_LEVEL,
			"max_duration":         constants.HOSPITAL_MAX_DURATION,
			"round_to_minutes":     constants.HOSPITAL_ROUND_TO_MINUTES,
		},
	}
}
