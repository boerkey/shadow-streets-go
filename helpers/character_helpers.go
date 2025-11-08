package helpers

import (
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"shadow-streets/constants"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)


func GetMaxHealth(db *gorm.DB, user *models.User) uint16 {
	return uint16(GetEffectiveMaxHealth(db, user))
}

func GetMaxEnergy(db *gorm.DB, user *models.User) uint16 {
	return uint16(GetEffectiveMaxEnergy(db, user))
}

func GetHealthRegen(db *gorm.DB, user *models.User) float64 {
	return GetEffectiveHealthRegen(db, user)
}

func GetEnergyRegen(db *gorm.DB, user *models.User) float64 {
	return GetEffectiveEnergyRegen(db, user)
}

func SelectUserJob(jobId uint8, user *models.User, db *gorm.DB, c *gin.Context) (*models.Job, error) {
	jobs := GetUserJobs(user.Class, c)

	var selectedJob *models.Job
	for _, job := range jobs {
		if job.ID == jobId {
			selectedJob = &job
			break
		}
	}

	fmt.Println(selectedJob)

	if selectedJob == nil {
		return nil, errors.New(GetLocalizedMessage(c, "jobNotFound"))
	}

	if user.Level < selectedJob.RequiredLevel {
		return nil, errors.New(GetLocalizedMessage(c, "insufficientLevel"))
	}

	if user.Energy < selectedJob.RequiredEnergy {
		return nil, errors.New(GetLocalizedMessage(c, "notEnoughEnergy"))
	}

	// Remove the recommended stats block or comment it out
	// for _, reqStats := range selectedJob.RecommendedStats {
	//   if user.Strength < reqStats.Strength ...
	//       return nil, errors.New(GetLocalizedMessage(c, "insufficientStats"))
	// }

	return selectedJob, nil
}

func SelectPartyJob(jobId uint8, c *gin.Context) (*models.PartyJob, error) {
	jobs := GetPartyJobs(c)

	var selectedJob *models.PartyJob
	for _, job := range jobs {
		if job.ID == jobId {
			selectedJob = &job
			break
		}
	}

	return selectedJob, nil
}

type JobOutcome struct {
	Succeeded           bool              `json:"succeeded"`
	MoneyYield          float64           `json:"money_yield"`  
	StatusYield         uint8             `json:"status_yield"` 
	StatusYieldDuration uint16            `json:"status_yield_duration"`
	ExperienceYield     float64           `json:"experience_yield"`
	ItemYield           datatypes.JSONMap `json:"item_yield" gorm:"type:json"`
	Message             string            `json:"message"`
	StatsGain           models.Stats      `json:"stats_gain"`
	HealthDamage        float64           `json:"health_damage" gorm:"type:decimal(10,2)"`
	ItemsDropped        int               `json:"items_dropped"` // Number of items dropped (0 if none)
}

// calculateHealthRatioMultiplier returns a multiplier based on health ratio
// Max gain (100%) at 80% health or higher
// Min gain (25%) at 10% health or lower
// Proportional scaling between 10% and 80% health
func calculateHealthRatioMultiplier(currentHealth float64, maxHealth uint16) float64 {
	healthRatio := currentHealth / float64(maxHealth)
	
	// Clamp health ratio between min and max thresholds
	const (
		minThreshold = 0.1  // 10% health
		maxThreshold = 0.8  // 80% health
		minMultiplier = 0.25  // 25% rewards at minimum health
		maxMultiplier = 1.0   // 100% rewards at maximum health
	)
	
	if healthRatio >= maxThreshold {
		return maxMultiplier
	}
	
	if healthRatio <= minThreshold {
		return minMultiplier
	}
	
	// Linear interpolation between min and max multipliers
	normalizedRatio := (healthRatio - minThreshold) / (maxThreshold - minThreshold)
	return minMultiplier + normalizedRatio * (maxMultiplier - minMultiplier)
}

// applyHealthMultiplierToStats applies the health ratio multiplier to all stats
func applyHealthMultiplierToStats(stats models.Stats, multiplier float64) models.Stats {
	stats.Strength *= multiplier
	stats.Dexterity *= multiplier
	stats.Intelligence *= multiplier
	stats.Charisma *= multiplier
	return stats
}

func CalculateJobOutcome(job *models.Job, user *models.User, db *gorm.DB) (models.JobOutcome, error) {
	// Fetch user bonuses once
	userBonuses := GetUserBonuses(db, user.ID)

	// 1) Determine success chance
	successChance := calculateSuccessChance(job, user)

	roll := rand.Float64()

	expYield := CalculateExperienceYield(job.RequiredLevel, 1)
	healthDamage := calculateHealthDamage(job.RequiredLevel)

	if roll <= successChance {
		// SUCCESS
		moneyYield := calculateMoneyYield(job, user)
		// Apply money gain bonus
		moneyYield = ApplyBonusToValue(db, moneyYield, user, constants.USER_BONUS_TYPE_MONEY_GAIN)
		
		statGain := CalculateStatsGainForDominants(job, user.Class)
		// Apply stat gain bonus to all positive stats
		if statGain.Strength > 0 {
			statGain.Strength = ApplyBonusToValue(db, statGain.Strength, user, constants.USER_BONUS_TYPE_STAT_GAIN)
		}
		if statGain.Dexterity > 0 {
			statGain.Dexterity = ApplyBonusToValue(db, statGain.Dexterity, user, constants.USER_BONUS_TYPE_STAT_GAIN)
		}
		if statGain.Intelligence > 0 {
			statGain.Intelligence = ApplyBonusToValue(db, statGain.Intelligence, user, constants.USER_BONUS_TYPE_STAT_GAIN)
		}
		if statGain.Charisma > 0 {
			statGain.Charisma = ApplyBonusToValue(db, statGain.Charisma, user, constants.USER_BONUS_TYPE_STAT_GAIN)
		}

		// Detective class bonus: +20% stats gain in solo jobs
		if user.Class == constants.DETECTIVE {
			statGain.Strength *= 1.20 // +20% stats gain
			statGain.Dexterity *= 1.20
			statGain.Intelligence *= 1.20
			statGain.Charisma *= 1.20
		}

		// Apply health ratio multiplier to money and stat gains
		healthMultiplier := calculateHealthRatioMultiplier(user.Health, GetMaxHealth(db, user))
		
		// Apply health multiplier to money and stats
		moneyYield *= healthMultiplier
		statGain = applyHealthMultiplierToStats(statGain, healthMultiplier)

		// Check if an item will be found
		itemDropChance := userBonuses.ItemDropChance
		
		droppedItems := CanYieldItemDrop(job.RequiredLevel, itemDropChance)
		messageKey := "jobSuccess"
		if droppedItems > 0 {
			messageKey = "jobSuccessWithItem"
		}

		return models.JobOutcome{
			Succeeded:       true,
			MoneyYield:      moneyYield,
			StatusYield:     constants.USER_STATUS_FREE, // remain free
			ExperienceYield: expYield,
			Message:         GetLocalizedMessageFromUser(user.Lang, messageKey),
			StatsGain:       statGain,
			HealthDamage:    healthDamage,
			ItemsDropped:    droppedItems,
		}, nil
	}

	// FAILURE => compute prison or not for SOLO job
	statusAfterFail, statusDuration, key := computeFailureOutcome(db, user, job.RequiredLevel)

	return models.JobOutcome{
		Succeeded:           false,
		MoneyYield:          0,
		StatusYield:         statusAfterFail,
		StatusYieldDuration: statusDuration,
		ExperienceYield:     expYield / 5,
		Message:             GetLocalizedMessageFromUser(user.Lang, key),
		StatsGain:           models.Stats{},
		HealthDamage:        healthDamage * 2,
		ItemsDropped:        0,
	}, nil
}

func CalculatePartyJobOutcome(db *gorm.DB, job *models.PartyJob, users []*models.User) ([]models.JobOutcome, error) {
	// Calculate total stats from all users
	totalStats := models.Stats{}
	for _, user := range users {
		totalStats.Strength += user.Strength
		totalStats.Dexterity += user.Dexterity
		totalStats.Intelligence += user.Intelligence
		totalStats.Charisma += user.Charisma
	}

	rec := job.RecommendedStats
	var ratioSum float64
	var count float64

	if rec.Strength > 0 {
		ratioSum += math.Sqrt((totalStats.Strength) / (rec.Strength))
		count++
	}
	if rec.Dexterity > 0 {
		ratioSum += math.Sqrt((totalStats.Dexterity) / (rec.Dexterity))
		count++
	}
	if rec.Intelligence > 0 {
		ratioSum += math.Sqrt((totalStats.Intelligence) / (rec.Intelligence))
		count++
	}
	if rec.Charisma > 0 {
		ratioSum += math.Sqrt((totalStats.Charisma) / (rec.Charisma))
		count++
	}

	synergy := 1.0
	if count > 0 {
		synergy = ratioSum / count
	}

	baseChance := 0.70
	successChance := baseChance * synergy
	if successChance < 0.05 {
		successChance = 0.05
	} else if successChance > 0.95 {
		successChance = 0.95
	}

	roll := rand.Float64()

	multiplier := float64(len(users)) * constants.PARTY_JOB_ITEM_DROP_MULTIPLIER
	expYield := CalculateExperienceYield(job.RequiredLevel, multiplier)
	moneyYield := calculateMoneyYieldFromLevel(job.RequiredLevel, multiplier)
	statGain := calculateStatsGainForPartyJob(job.RequiredLevel)
	healthDamage := calculateHealthDamage(job.RequiredLevel)

	var outcomes []models.JobOutcome
	success := roll <= successChance

	// For party jobs, determine the failure outcome (prison or not, duration, message key) ONCE for the whole party if the job fails.
	var partyFailureStatus uint8 = constants.USER_STATUS_FREE
	var partyPrisonDuration uint16 = 0
	var partyFailureMessageKey string = "jobFailedNoArrest" // Default to no arrest

	if !success && len(users) > 0 { // Need at least one user to determine level-based failure outcome
		// We can use any user (e.g., users[0]) for computePartyJobFailureOutcome 
		// as class modifiers are not used by it, and it primarily needs the requiredLevel.
		// The outcome (prison or not) is for the party as a whole.
		var tempStatus uint8
		tempStatus, partyPrisonDuration, partyFailureMessageKey = computePartyJobFailureOutcome(db, users[0], job.RequiredLevel)
		if tempStatus == constants.USER_STATUS_JAIL {
			partyFailureStatus = constants.USER_STATUS_JAIL
		}
		// If tempStatus is USER_STATUS_FREE, partyFailureStatus remains USER_STATUS_FREE (its default)
		// and partyFailureMessageKey will be "jobFailedNoArrest" from the call.
	}

	for _, user := range users {
		// Fetch user bonuses once per user in the loop
		userBonuses := GetUserBonuses(db, user.ID)

		// Calculate individual user's share of rewards
		userMoneyYield := moneyYield * multiplier / float64(len(users))
		userExpYield := expYield * multiplier / float64(len(users))
		userStatGain := statGain
		
		// If successful, apply bonuses for this specific user 
		if success {
			// Apply money gain bonus
			userMoneyYield = ApplyBonusToValue(db, userMoneyYield, user, constants.USER_BONUS_TYPE_MONEY_GAIN)
			
			// Apply stat gain bonus to all positive stats
			if userStatGain.Strength > 0 {
				userStatGain.Strength = ApplyBonusToValue(db, userStatGain.Strength, user, constants.USER_BONUS_TYPE_STAT_GAIN)
			}
			if userStatGain.Dexterity > 0 {
				userStatGain.Dexterity = ApplyBonusToValue(db, userStatGain.Dexterity, user, constants.USER_BONUS_TYPE_STAT_GAIN)
			}
			if userStatGain.Intelligence > 0 {
				userStatGain.Intelligence = ApplyBonusToValue(db, userStatGain.Intelligence, user, constants.USER_BONUS_TYPE_STAT_GAIN)
			}
			if userStatGain.Charisma > 0 {
				userStatGain.Charisma = ApplyBonusToValue(db, userStatGain.Charisma, user, constants.USER_BONUS_TYPE_STAT_GAIN)
			}
			
			// Apply health ratio multiplier to money and stat gains
			healthMultiplier := calculateHealthRatioMultiplier(user.Health, GetMaxHealth(db, user))
			
			// Apply health multiplier to money and stats
			userMoneyYield *= healthMultiplier
			userStatGain = applyHealthMultiplierToStats(userStatGain, healthMultiplier)
		}

		// Check if an item can be found (for successful jobs only)
		droppedItems := 0
		if success {
			droppedItems = CanYieldItemDrop(job.RequiredLevel, userBonuses.ItemDropChance, constants.PARTY_JOB_ITEM_DROP_MULTIPLIER)
		}
		
		var message string
		var statusYield uint8 = constants.USER_STATUS_FREE
		var statusYieldDuration uint16 = 0
		currentHealthDamage := healthDamage // Store original health damage

		if success {
			messageKey := "jobSuccess"
			if droppedItems > 0 {
				messageKey = "jobSuccessWithItem"
			}
			message = GetLocalizedMessageFromUser(user.Lang, messageKey)
		} else {
			// FAILURE: Apply the pre-determined party failure outcome to all users
			statusYield = partyFailureStatus
			statusYieldDuration = partyPrisonDuration
			message = GetLocalizedMessageFromUser(user.Lang, partyFailureMessageKey) // Use the party-wide message key
			currentHealthDamage = healthDamage * 2 
		}

		outcome := models.JobOutcome{
			Succeeded: success,
			StatusYield: statusYield,
			StatusYieldDuration: statusYieldDuration,
			Message: message,
			HealthDamage: currentHealthDamage,
			ExperienceYield: userExpYield,
			MoneyYield: userMoneyYield,
			StatsGain: models.Stats{},
			ItemsDropped: droppedItems,
		}

		if success {
			outcome.StatsGain = userStatGain
		} else {
			outcome.ExperienceYield = userExpYield / 5
			// Money and stats are already zero by default if not successful
		}

		outcomes = append(outcomes, outcome)
	}

	return outcomes, nil
}

func calculateMoneyYieldFromLevel(requiredLevel uint16, multiplier float64) float64 {
	baseReward := int(requiredLevel * 2.0)
	finalReward := GetRandomNumber(baseReward, baseReward*3, true)
	return finalReward * multiplier
}

func calculateStatsGainForPartyJob(level uint16) models.Stats {
	// Use logarithmic scaling with a higher multiplier for party jobs
	// Original had a multiplier of 4, so we'll use a higher scaling factor than solo jobs
	levelMultiplier := math.Log10(float64(level) + 1) * 9.0
	
	return models.Stats{
		Strength:     RandomBetween(0.04, 0.09) * levelMultiplier,
		Dexterity:    RandomBetween(0.04, 0.09) * levelMultiplier,
		Intelligence: RandomBetween(0.04, 0.09) * levelMultiplier,
		Charisma:     RandomBetween(0.04, 0.09) * levelMultiplier,
	}
}

func computeStatSynergy(user *models.User, job *models.Job) float64 {
	rec := job.RecommendedStats

	var ratioSum float64
	var count float64

	if rec.Strength > 0 {
		ratioSum += math.Sqrt(user.Strength / rec.Strength)
		count++
	}
	if rec.Dexterity > 0 {
		ratioSum += math.Sqrt(user.Dexterity / rec.Dexterity)
		count++
	}
	if rec.Intelligence > 0 {
		ratioSum += math.Sqrt(user.Intelligence / rec.Intelligence)
		count++
	}
	if rec.Charisma > 0 {
		ratioSum += math.Sqrt(user.Charisma / rec.Charisma)
		count++
	}

	if count == 0 {
		return 1.0
	}

	// Average adjusted ratio
	synergy := ratioSum / count

	fmt.Println("Adjusted synergy: ", synergy)
	return synergy
}

func calculateSuccessChance(job *models.Job, user *models.User) float64 {
	baseChance := 0.80 // 80% default
	synergy := computeStatSynergy(user, job)

	// Class factor:
	classFactor := 1.0
	switch user.Class {
	case constants.GANGSTER:
		classFactor = 0.6
	case constants.DETECTIVE:
		classFactor = 0.85
	case constants.BUSINESSMAN:
		classFactor = 0.95
	}

	successChance := baseChance * synergy * classFactor

	// clamp to [0.05, 0.95] for sanity
	if successChance < 0.05 {
		successChance = 0.05
	} else if successChance > 0.95 {
		successChance = 0.95
	}

	return successChance
}

func calculateMoneyYield(job *models.Job, user *models.User) float64 {
	baseReward := int(job.RequiredLevel * 1.0)
	finalReward := GetRandomNumber(baseReward, baseReward*3, true)

	// Class multiplier
	classMultiplier := 1.0
	switch user.Class {
	case constants.GANGSTER:
		classMultiplier = 2
	case constants.DETECTIVE:
		classMultiplier = 1.5
	case constants.BUSINESSMAN:
		classMultiplier = 1
	}

	total := finalReward * classMultiplier
	return total
}

func CalculateExperienceYield(requiredLevel uint16, multiplier float64) float64 {
	gap := int(requiredLevel / 2) // Integer division
	if gap < 1 {
		gap = 1 // Ensure at least a gap of 1
	}
	lower := int(requiredLevel)
	upper := lower + gap
	return GetRandomNumber(lower, upper, true) * multiplier
}

func calculateHealthDamage(requiredLevel uint16) float64 {
	roll := GetRandomNumber(1, 100, false)
	healthDamageChance := requiredLevel / 2
	healthDamageAmount := GetRandomNumber(int(requiredLevel/2), int(requiredLevel), true)
	if float64(healthDamageChance) > roll {
		return healthDamageAmount
	}
	return 0
}

// computeFailureOutcome calculates the outcome of a failed SOLO job for a single user.
// It APPLIES class modifiers for prison chance or duration.
// It now also checks for prison cooldown using helpers.IsPrisonCooldownActive.
func computeFailureOutcome(db *gorm.DB, user *models.User, requiredLevel uint16) (uint8, uint16, string) {
	// Check for prison cooldown first
	cooldownActive, err := IsPrisonCooldownActive(db, user.ID)
	if err != nil {
		// Log the error from IsPrisonCooldownActive but proceed as if cooldown is not active.
		// The IsPrisonCooldownActive function itself logs a warning if DB fails.
		LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "computeFailureOutcome: Error checking prison cooldown for UserID", map[string]interface{}{
			"user_id": user.ID,
			"error": err.Error(),
		})
	}

	if cooldownActive {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "computeFailureOutcome: UserID is on prison cooldown. Escaped arrest.", map[string]interface{}{
			"user_id": user.ID,
		})
		return constants.USER_STATUS_FREE, 0, "jobFailedNoArrest" // Escaped due to cooldown
	}

	// Define constants for prison chance calculation
	const MaxBasePrisonChance = 0.40
	const PrisonChanceDecayFactor = 50.0 

	// Calculate base prison chance using a formula that increases at a diminishing rate
	basePrisonChance := MaxBasePrisonChance * (1 - math.Exp(-float64(requiredLevel)/PrisonChanceDecayFactor))

	// Apply class-based modifiers
	classModifiers := map[uint8]float64{
		constants.GANGSTER:    1.33, // More likely to be jailed
		constants.DETECTIVE:   1.16, // Moderate chance
		constants.BUSINESSMAN: 1.05, // Less likely to be jailed
	}

	prisonChance := basePrisonChance
	basePrisonDuration := float64(requiredLevel * 30) // Base duration
	finalPrisonDuration := basePrisonDuration

	// Apply class-based modifiers
	if modifier, ok := classModifiers[user.Class]; ok {
		prisonChance = basePrisonChance * modifier
		finalPrisonDuration = basePrisonDuration * modifier
	} else {
		LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "computeFailureOutcome: Class modifier not found for UserID", map[string]interface{}{
			"user_id": user.ID,
			"class": user.Class,
		})
	}

	// Detective class bonus: -50% chance of being arrested  
	if user.Class == constants.DETECTIVE {
		prisonChance *= 0.50 // -50% arrest chance
	}

	// Ensure a minimum chance
	if prisonChance <= 0 {
		prisonChance = 0.01
	}

	// Randomized prison duration based on the potentially modified finalPrisonDuration
	randomizedPrisonDuration := uint16(GetRandomNumber(int(finalPrisonDuration), int(finalPrisonDuration)*2, false))

	// Roll to determine if user is arrested
	r := rand.Float64()
	LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Solo Job Prison Chance", map[string]interface{}{
		"prison_chance": prisonChance,
		"roll": r,
		"class": user.Class,
		"required_level": requiredLevel,
	})

	if r <= prisonChance {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "🚔 User Jailed (Solo Job)", map[string]interface{}{
			"user_id": user.ID,
			"duration": randomizedPrisonDuration,
		})
		return constants.USER_STATUS_JAIL, randomizedPrisonDuration, "jobFailedArrested"
	}

	LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "✅ User Not Arrested (Solo Job)", map[string]interface{}{
		"user_id": user.ID,
	})
	return constants.USER_STATUS_FREE, 0, "jobFailedNoArrest"
}

// computePartyJobFailureOutcome calculates the outcome of a failed party job for a single user.
// It does NOT apply class modifiers for prison chance or duration.
// It now also checks for prison cooldown using helpers.IsPrisonCooldownActive.
func computePartyJobFailureOutcome(db *gorm.DB, user *models.User, requiredLevel uint16) (uint8, uint16, string) {
	// Check for prison cooldown first
	cooldownActive, err := IsPrisonCooldownActive(db, user.ID)
	if err != nil {
		LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "computePartyJobFailureOutcome: Error checking prison cooldown for UserID", map[string]interface{}{
			"user_id": user.ID,
			"error": err.Error(),
		})
	}

	if cooldownActive {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "computePartyJobFailureOutcome: UserID is on prison cooldown. Party member escaped arrest individually.", map[string]interface{}{
			"user_id": user.ID,
		})
		// For party jobs, if the *party* fails and the *party* gets a prison outcome,
		// this individual check might mean this specific user doesn't go, while others do.
		// However, the current overall party logic is that if partyFailureStatus is JAIL, all go.
		// This function is called to determine if *anyone* would go to prison to set the partyFailureStatus.
		// So, if this user is on cooldown, they wouldn't trigger the prison outcome for the party at this step.
		return constants.USER_STATUS_FREE, 0, "jobFailedNoArrest"
	}

	// Define constants for prison chance calculation
	const MaxBasePrisonChance = 0.40
	const PrisonChanceDecayFactor = 50.0 // Using the agreed decay factor

	// Calculate base prison chance using a formula that increases at a diminishing rate
	basePrisonChance := MaxBasePrisonChance * (1 - math.Exp(-float64(requiredLevel)/PrisonChanceDecayFactor))

	prisonChance := basePrisonChance
	// Ensure a minimum chance
	if prisonChance <= 0 {
		prisonChance = 0.01
	}

	// Base prison duration (not modified by class for party jobs)
	basePrisonDuration := float64(requiredLevel * 20)
	randomizedPrisonDuration := uint16(GetRandomNumber(int(basePrisonDuration), int(basePrisonDuration)*2, false))

	// Roll to determine if user is arrested
	r := rand.Float64()
	// Using user.ID in the log as user.Class is not relevant here
	LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "Party Job Prison Chance", map[string]interface{}{
		"prison_chance": prisonChance,
		"roll": r,
		"user_id": user.ID,
		"required_level": requiredLevel,
	})

	if r <= prisonChance {
		LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "🚔 User Jailed (Party Job)", map[string]interface{}{
			"user_id": user.ID,
			"duration": randomizedPrisonDuration,
		})
		return constants.USER_STATUS_JAIL, randomizedPrisonDuration, "jobFailedArrested"
	}

	LogInfo(db, constants.LOG_CATEGORY_CRON_JOB, "✅ User Not Arrested (Party Job)", map[string]interface{}{
		"user_id": user.ID,
	})
	return constants.USER_STATUS_FREE, 0, "jobFailedNoArrest"
}

func CalculateStatsGainForDominants(job *models.Job, userClass uint8) models.Stats {
	// We assume you seeded once at app start or will seed prior to calling this

	dominantStats, ok := constants.ClassDominantStats[userClass]
	if !ok || len(dominantStats) == 0 {
		// Fallback => no dominants => no gains
		return models.Stats{}
	}

	// Use logarithmic scaling for level multiplier
	// Add 1 to avoid log(0) and ensure minimum level has positive gains
	levelMultiplier := math.Log10(float64(job.RequiredLevel) + 1) * 2.0

	// For each dominant stat, we do: gain = random(0.02, 0.04) * logarithmic scale
	baseGain1 := RandomBetween(0.02, 0.04) * levelMultiplier
	baseGain2 := RandomBetween(0.02, 0.04) * levelMultiplier

	// Create a map to track which stats are dominant
	dominantStatMap := make(map[string]bool)
	for _, stat := range dominantStats {
		dominantStatMap[stat] = true
	}

	// Initialize stat gains
	statGain := models.Stats{}

	// Calculate gains for dominant stats
	for i, statName := range dominantStats {
		var gain float64
		if i == 0 {
			gain = baseGain1
		} else {
			gain = baseGain2
		}

		switch statName {
		case constants.STAT_STR:
			statGain.Strength = gain
		case constants.STAT_DEX:
			statGain.Dexterity = gain
		case constants.STAT_INT:
			statGain.Intelligence = gain
		case constants.STAT_CHAR:
			statGain.Charisma = gain
		}
	}

	// Calculate gains for non-dominant stats with logarithmic scaling (half the value)
	nonDominantGain := RandomBetween(0.01, 0.02) * levelMultiplier

	// Apply gains to non-dominant stats
	if !dominantStatMap[constants.STAT_STR] {
		statGain.Strength = nonDominantGain
	}
	if !dominantStatMap[constants.STAT_DEX] {
		statGain.Dexterity = nonDominantGain
	}
	if !dominantStatMap[constants.STAT_INT] {
		statGain.Intelligence = nonDominantGain
	}
	if !dominantStatMap[constants.STAT_CHAR] {
		statGain.Charisma = nonDominantGain
	}

	return statGain
}

// GenerateExperienceList generates a list of required experience points based on level ranges and growth factors.
// Required Experiences: [100 160 256 409 655 1048 1677 2683 4293 6010 8414 11779 16491 21438 27869 36229 47098 61126 79463 103302]
func GenerateExperienceList(startValue, maxLevel int) []int {
	experiences := make([]int, maxLevel)

	// Define the growth factors for different level ranges
	getFactor := func(level int) float64 {
		switch {
		case level >= 1 && level <= 9:
			return 1.6
		case level >= 10 && level <= 24:
			return 1.4
		case level >= 25 && level <= 49:
			return 1.3
		case level >= 50 && level <= 99:
			return 1.2
		default:
			return 1.0 // Default growth factor (optional)
		}
	}

	// Calculate experience for each level
	experiences[0] = startValue // Level 1 starts with the base value
	for i := 1; i < maxLevel; i++ {
		factor := getFactor(i + 1) // Get the factor for the current level
		experiences[i] = int(float64(experiences[i-1]) * factor)
	}

	return experiences
}

func CalculateNextLevelExperience(level uint16) float64 {
	if level < 1 || level > 99 {
		panic("Level must be between 1 and 99") // Ensure valid level input
	}

	startValue := 100 // Initial experience value for level 1
	maxLevel := 99    // Maximum level
	experiences := GenerateExperienceList(startValue, maxLevel)

	return float64(experiences[level-1]) // Return experience for the given level
}

func AddExperienceToUser(user *models.User, experienceGained float64, db *gorm.DB) error {
	if user.Level < 1 || user.Level >= 99 {
		return errors.New("invalid user level")
	}

	// Apply experience gain bonus from equipment/bonuses
	finalExperienceGained := ApplyBonusToValue(db, experienceGained, user, constants.USER_BONUS_TYPE_EXPERIENCE_GAIN)

	user.Experience += finalExperienceGained // Add gained experience (with bonus applied)

	// Level-up logic
	levelIncreased := false
	
	for user.Experience >= user.RequiredExperience && user.Level < 99 {
		user.Experience = user.Experience - user.RequiredExperience // Carry over excess experience
		user.Level++ // Increase level
		user.RequiredExperience = CalculateNextLevelExperience(user.Level) // Update next level requirement
		levelIncreased = true
	}

	// Save updated user data
	if err := db.Save(user).Error; err != nil {
		return err
	}

	// If level increased, recalculate user bonuses to update max health and energy
	if levelIncreased {
		// Recalculate user bonuses to update max health/energy with the new level
		CalculateUserBonuses(db, user)
		
		// Quest 5: Reach Level 3
		if user.Level >= 3 {
			// Update quest progress to match the level goal
			if err := UpdateStoryQuest(db, constants.Story_Quest6_ReachLevel3, user.ID, 3); err != nil { // Pass level goal as amount
				LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to update Story_Quest6_ReachLevel3", map[string]interface{}{
					"user_id": user.ID,
					"error": err.Error(),
				})
			}
		}
		// Quest 9: Reach Level 5
		if user.Level >= 5 {
			// Update quest progress to match the level goal
			if err := UpdateStoryQuest(db, constants.Story_Quest10_ReachLevel5, user.ID, 5); err != nil { // Pass level goal as amount
				LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to update Story_Quest10_ReachLevel5", map[string]interface{}{
					"user_id": user.ID,
					"error": err.Error(),
				})
			}
		}
		// Quest 12: Reach Level 7
		if user.Level >= 7 {
			// Update quest progress to match the level goal
			if err := UpdateStoryQuest(db, constants.Story_Quest13_ReachLevel7, user.ID, 7); err != nil { // Pass level goal as amount
				LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to update Story_Quest13_ReachLevel7", map[string]interface{}{
					"user_id": user.ID,
					"error": err.Error(),
				})
			}
		}
		// Quest 13: Reach Level 10
		if user.Level >= 10 {
			// Update quest progress to match the level goal
			if err := UpdateStoryQuest(db, constants.Story_Quest14_ReachLevel10, user.ID, 10); err != nil { // Pass level goal as amount
				LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to update Story_Quest14_ReachLevel10", map[string]interface{}{
					"user_id": user.ID,
					"error": err.Error(),
				})
			}
		}
		// Quest 19: Reach Level 15
		if user.Level >= 15 {
			// Update quest progress to match the level goal
			if err := UpdateStoryQuest(db, constants.Story_Quest18_ReachLevel15, user.ID, 15); err != nil { // Pass level goal as amount
				LogWarn(db, constants.LOG_CATEGORY_CRON_JOB, "Failed to update Story_Quest18_ReachLevel15", map[string]interface{}{
					"user_id": user.ID,
					"error": err.Error(),
				})
			}
		}	
	}
	

	return nil
}

func AddMoneyToUser(user *models.User, amount float64, db *gorm.DB) error {
	if amount <= 0 {
		return fmt.Errorf("invalid subtraction amount: must be positive")
	}
	user.Money += amount
	log.Printf("[DEBUG] user.Money: %v, moneyGained: %v", user.Money, amount)
	return db.Save(user).Error
}

func SubtractMoneyFromUser(user *models.User, amount float64, db *gorm.DB) error {
	if amount <= 0 {
		return fmt.Errorf("invalid subtraction amount: must be positive")
	}
	if user.Money < amount {
		return fmt.Errorf("user has insufficient funds: has %.2f, needs %.2f", user.Money, amount)
	}

	user.Money -= amount
	return db.Save(user).Error
}

func AddStatToUser(user *models.User, stat models.Stats, db *gorm.DB) error {
	user.Strength += stat.Strength
	user.Dexterity += stat.Dexterity
	user.Intelligence += stat.Intelligence
	user.Charisma += stat.Charisma
	if err := db.Save(user).Error; err != nil {
		return err
	}
	return nil
}

func CalculatePrestigeGained(moneyGained uint64, actionType uint8) float64 {
	// Define prestige multipliers for each activity type
	var multiplier float64
	divider := 0.001
	
	switch actionType {
	case constants.PRESTIGE_ACTIVITY_JOB:
		// Solo jobs - basic earning method
		multiplier = 1.0
	case constants.PRESTIGE_ACTIVITY_PARTY_JOB:
		// Party jobs - requires coordination but distributes risk
		multiplier = 1.5
	case constants.PRESTIGE_ACTIVITY_GAMBLING:
		// Gambling - higher risk but luck-based
		multiplier = 2.0
	case constants.PRESTIGE_ACTIVITY_TRADE:
		// Trading - requires market knowledge and timing
		multiplier = 2.0
	case constants.PRESTIGE_ACTIVITY_PRODUCTION:
		// Production - requires investment and planning
		multiplier = 2.0
	case constants.PRESTIGE_ACTIVITY_PVP:
		// PVP - highest risk with direct player competition
		multiplier = 4.0
	case constants.PRESTIGE_ACTIVITY_CONFINED:
		// Confinement - highest risk with direct player competition
		multiplier = 100
	default:
		// Default case for undefined activity types
		multiplier = 0.5
	}
	
	// Calculate prestige gained by multiplying money gained with the appropriate multiplier
	// Converting uint16 to float64 for calculation
	prestigeGained := float64(moneyGained) * multiplier
	
	// Optional: Round to 2 decimal places for consistency
	prestigeGained = math.Round(prestigeGained*100) / 100
	
	return prestigeGained * divider
}

func AddPrestigeToUser(user *models.User, prestigeGained float64, db *gorm.DB) error {
	user.Prestige += prestigeGained
	if err := db.Save(user).Error; err != nil {
		return err
	}
	return nil
}

func AddShadowCoinsToUser(user *models.User, shadowCoinsGained float64, db *gorm.DB) error {
	user.ShadowCoin += shadowCoinsGained
	if err := db.Save(user).Error; err != nil {
		return err
	}
	return nil
}

func SubtractShadowCoinFromUser(user *models.User, shadowCoinsToSubtract float64, db *gorm.DB) error {
	if user.ShadowCoin < shadowCoinsToSubtract {
		return fmt.Errorf("insufficient shadow coins: has %.2f, needs %.2f", user.ShadowCoin, shadowCoinsToSubtract)
	}
	user.ShadowCoin -= shadowCoinsToSubtract
	if err := db.Save(user).Error; err != nil {
		return err
	}
	return nil
}

func AutoEatFood(c *gin.Context, db *gorm.DB, userID uint) (*models.User, error) {
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		return nil, err // User not found
	}

	// Check if the user is in a group fight before attempting to use any item
	isInFight, err := IsUserInActiveGroupFight(db, user.ID)
	if err != nil {
		return &user, fmt.Errorf("failed to check group fight status: %v", err)
	}
	if isInFight {
		return &user, nil
	}

	var settings models.UserSetting
	if err := db.Where("user_id = ?", userID).First(&settings).Error; err != nil {
		// Handle case where settings might not exist gracefully, perhaps default AutoEat to 0
		// log.Printf("[WARN] AutoEatFood: Could not find settings for user %d: %v. Defaulting AutoEat to off.", userID, err)
		settings.AutoEat = 0 // Default to off if settings are missing
	}

	// Calculate the energy threshold
	maxEnergy := GetMaxEnergy(db, &user)
	if maxEnergy <= 0 {
		maxEnergy = 100 // Default max energy
	}
	energyThreshold := float64(maxEnergy) * (float64(settings.AutoEat) / 100.0)

	// --- Initial Check: Exit early if already above threshold or auto-eat is off ---
	if settings.AutoEat == 0 || float64(user.Energy) >= energyThreshold {
		return &user, nil // No need to eat
	}

	// Fetch consumable items that give energy, ordered by LOWEST energy first
	var consumableItems []models.UserConsumableItem
	if err := db.Where("user_id = ? AND amount > 0 AND energy > 0", userID).Order("energy ASC").Find(&consumableItems).Error; err != nil {
		// log.Printf("[ERROR] AutoEatFood: Failed to query consumable items for user %d: %v", userID, err)
		return &user, nil // Return current user state, as we can't query items
	}

	if len(consumableItems) == 0 {
		return &user, nil // No suitable items to eat
	}

	// log.Printf("[INFO] AutoEatFood: User %d starting auto-eat. Energy: %.2f, Threshold: %.2f", userID, user.Energy, energyThreshold)

OuterLoop: // Label for breaking out of nested loops
	// Loop through item types (lowest energy first)
	for _, itemTypeInfo := range consumableItems {
		itemToUseID := itemTypeInfo.ID
		// log.Printf("[DEBUG] AutoEatFood: User %d considering item type with ID %d (Energy: %.2f)", userID, itemToUseID, itemTypeInfo.Energy)

		// Inner loop: Keep using this item type until it runs out or threshold is met
		for {
			// --- Check 1: Is energy threshold already met? ---
			if float64(user.Energy) >= energyThreshold {
				// log.Printf("[INFO] AutoEatFood: User %d reached energy threshold %.2f with item %d. Stopping.", userID, energyThreshold, itemToUseID)
				break OuterLoop // Exit both loops
			}

			// --- Check 2: Does the user still have this item? ---
			// We must check the current amount *before* attempting to use it,
			// as UseItem might fail or another process might consume it.
			var currentItemState models.UserConsumableItem
			err := db.Where("id = ? AND amount > 0", itemToUseID).First(&currentItemState).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// log.Printf("[DEBUG] AutoEatFood: User %d ran out of item ID %d. Trying next item type.", userID, itemToUseID)
					break // Exit inner loop, move to the next item type in OuterLoop
				} else {
					// log.Printf("[ERROR] AutoEatFood: DB error checking state for item ID %d for user %d: %v", itemToUseID, userID, err)
					db.First(&user, userID) // Get latest known state before returning
					return &user, fmt.Errorf("error checking item %d state: %w", itemToUseID, err)
				}
			}

			// --- Step 3: Use the item --- 
			// log.Printf("[DEBUG] AutoEatFood: User %d using item ID %d (Amount Available: %d)", userID, itemToUseID, currentItemState.Amount)
			_, _, err = UseItem(c, db, itemToUseID, constants.ITEM_TYPE_CONSUMABLE)
			if err != nil {
				// log.Printf("[ERROR] AutoEatFood: Error using item ID %d for user %d: %v", itemToUseID, userID, err)
				// Decide whether to continue trying other items or stop. Stopping seems safer.
				db.First(&user, userID) // Get latest known state before returning
				return &user, fmt.Errorf("error using item %d: %w", itemToUseID, err)
			}

			// --- Step 4: Re-fetch user state AFTER using the item ---
			if err := db.First(&user, userID).Error; err != nil {
				// log.Printf("[ERROR] AutoEatFood: Failed to re-fetch user %d after using item %d: %v", userID, itemToUseID, err)
				return nil, err // Return error as state is uncertain
			}
			// log.Printf("[DEBUG] AutoEatFood: User %d energy after using item %d: %.2f", userID, itemToUseID, user.Energy)

			// Inner loop continues to use the SAME item ID if threshold not met and item still available
		} // End inner loop (item depleted or error)
	} // End outer loop (iterating through item types)

	// Return the final user state (already up-to-date from the loop)
	return &user, nil
}

func AutoHeal(c *gin.Context, db *gorm.DB, user *models.User) (*models.User, error) {
	// Check if the user is in a group fight before attempting to use any item
	isInFight, err := IsUserInActiveGroupFight(db, user.ID)
	if err != nil {
		return user, fmt.Errorf("failed to check group fight status: %v", err)
	}
	if isInFight {
		return user, nil
	}

	var settings models.UserSetting
	if err := db.Where("user_id = ?", user.ID).First(&settings).Error; err != nil {
		// Handle case where settings might not exist gracefully, perhaps default AutoHeal to 0
		// log.Printf("[WARN] AutoHeal: Could not find settings for user %d: %v. Defaulting AutoHeal to off.", user.ID, err)
		settings.AutoHeal = 0 // Default to off if settings are missing
	}

	// Calculate the health threshold
	maxHealth := GetMaxHealth(db, user)
	if maxHealth <= 0 {
		maxHealth = 100 // Default max health
	}
	healthThreshold := float64(maxHealth) * (float64(settings.AutoHeal) / 100.0)

	// --- Initial Check: Exit early if already above threshold or auto-heal is off ---
	if settings.AutoHeal == 0 || user.Health >= healthThreshold {
		return user, nil // No need to heal
	}

	// Only allow specific health consumable items (IDs 16, 17, 18)
	validHealthItemIDs := []uint{16, 17, 18} // Bandage, First Aid Kit, Medical Pack
	
	// Fetch consumable items that give health, ordered by LOWEST health first
	var consumableItems []models.UserConsumableItem
	if err := db.Where("user_id = ? AND amount > 0 AND item_id IN ? AND health > 0", user.ID, validHealthItemIDs).Order("health ASC").Find(&consumableItems).Error; err != nil {
		// log.Printf("[ERROR] AutoHeal: Failed to query consumable items for user %d: %v", user.ID, err)
		return user, nil // Return current user state, as we can't query items
	}

	if len(consumableItems) == 0 {
		return user, nil // No suitable items to heal
	}

	// log.Printf("[INFO] AutoHeal: User %d starting auto-heal. Health: %.2f, Threshold: %.2f", user.ID, user.Health, healthThreshold)

OuterLoop: // Label for breaking out of nested loops
	// Loop through item types (lowest health first)
	for _, itemTypeInfo := range consumableItems {
		itemToUseID := itemTypeInfo.ID
		// log.Printf("[DEBUG] AutoHeal: User %d considering item type with ID %d (Health: %.2f)", user.ID, itemToUseID, itemTypeInfo.Health)

		// Inner loop: Keep using this item type until it runs out or threshold is met
		for {
			// --- Check 1: Is health threshold already met? ---
			if user.Health >= healthThreshold {
				// log.Printf("[INFO] AutoHeal: User %d reached health threshold %.2f with item %d. Stopping.", user.ID, healthThreshold, itemToUseID)
				break OuterLoop // Exit both loops
			}

			// --- Check 2: Does the user still have this item? ---
			// We must check the current amount *before* attempting to use it,
			// as UseItem might fail or another process might consume it.
			var currentItemState models.UserConsumableItem
			err := db.Where("id = ? AND amount > 0", itemToUseID).First(&currentItemState).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// log.Printf("[DEBUG] AutoHeal: User %d ran out of item ID %d. Trying next item type.", user.ID, itemToUseID)
					break // Exit inner loop, move to the next item type in OuterLoop
				} else {
					// log.Printf("[ERROR] AutoHeal: DB error checking state for item ID %d for user %d: %v", itemToUseID, user.ID, err)
					db.First(user, user.ID) // Get latest known state before returning
					return user, fmt.Errorf("error checking item %d state: %w", itemToUseID, err)
				}
			}

			// --- Step 3: Use the item --- 
			// log.Printf("[DEBUG] AutoHeal: User %d using item ID %d (Amount Available: %d)", user.ID, itemToUseID, currentItemState.Amount)
			_, _, err = UseItem(c, db, itemToUseID, constants.ITEM_TYPE_CONSUMABLE)
			if err != nil {
				// log.Printf("[ERROR] AutoHeal: Error using item ID %d for user %d: %v", itemToUseID, user.ID, err)
				// Decide whether to continue trying other items or stop. Stopping seems safer.
				db.First(user, user.ID) // Get latest known state before returning
				return user, fmt.Errorf("error using item %d: %w", itemToUseID, err)
			}

			// --- Step 4: Re-fetch user state AFTER using the item ---
			if err := db.First(user, user.ID).Error; err != nil {
				// log.Printf("[ERROR] AutoHeal: Failed to re-fetch user %d after using item %d: %v", user.ID, itemToUseID, err)
				return nil, err // Return error as state is uncertain
			}
			// log.Printf("[DEBUG] AutoHeal: User %d health after using item %d: %.2f", user.ID, itemToUseID, user.Health)

			// Inner loop continues to use the SAME item ID if threshold not met and item still available
		} // End inner loop (item depleted or error)
	} // End outer loop (iterating through item types)

	// Return the final user state (already up-to-date from the loop)
	return user, nil
}

func GetUserBonuses(db *gorm.DB, userID uint) models.UserBonuses {
	var bonuses models.UserBonuses
	if err := db.Where("user_id = ?", userID).First(&bonuses).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.UserBonuses{UserID: userID} // Return default struct if not found
		}
		log.Printf("Error fetching user bonuses for user %d: %v", userID, err)
		return models.UserBonuses{UserID: userID}
	}
	return bonuses
}

// GetEffectivePropertyLimit calculates the maximum number of properties a user can own
// based on their class. Businessmen get +1 extra property slot.
func GetEffectivePropertyLimit(user *models.User) int64 {
	baseLimit := int64(constants.MAX_PROPERTY_AMOUNT)
	
	// Businessman class bonus: +1 max property limit
	if user.Class == constants.BUSINESSMAN {
		return baseLimit + 1
	}
	
	return baseLimit
}