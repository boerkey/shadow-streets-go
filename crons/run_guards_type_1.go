package crons

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"shadow-streets/constants"
	"shadow-streets/controllers"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Constants for guard automation
const (
	GUARD_PRISON_CHANCE_ON_FAILURE        = 0.05  // 99.4% chance for guard imprisonment on job failure (testing value)
	GUARD_MIN_PRISON_DURATION_SECONDS     = 30    // Minimum prison duration in seconds
	GUARD_PRISON_DURATION_MULTIPLIER       = 45    // Prison duration = job_level * this multiplier
	GUARD_EXPERIENCE_REDUCTION_ON_FAILURE = 5     // Divisor for experience reduction on job failure
	DEFAULT_AUTO_EAT_PERCENTAGE           = 50    // Default auto-eat percentage when settings are missing
	SOLO_JOB_EXPERIENCE_MULTIPLIER        = 1.0   // Experience multiplier for solo jobs
	MAX_GUARD_LEVEL                       = 99    // Maximum level a guard can reach
	PARTY_JOB_TASK_ID                     = 2     // Task ID for party jobs
	SOLO_JOB_TASK_ID                      = 1     // Task ID for solo jobs
	MONEY_YIELD_UPGRADE_ID                = 1     // Upgrade ID for money yield enhancement
	EXPERIENCE_YIELD_UPGRADE_ID           = 2     // Upgrade ID for experience yield enhancement
	ITEM_YIELD_UPGRADE_ID                 = 3     // Upgrade ID for item yield enhancement
	FREQUENCY_UPGRADE_ID                  = 4     // Upgrade ID for job frequency enhancement
)

func RunGuardsType1(db *gorm.DB) {
	// Start a transaction to ensure we get the latest guard status
	tx := db.Begin()
	if tx.Error != nil {
		return
	}
	defer tx.Rollback() // Will be a no-op if already committed

	// Fetch all guards with their tasks and upgrades (only type 1)
	var guards []models.UserGuard
	if err := tx.Preload("Tasks").Preload("Upgrades").Where("type = ?", 1).Find(&guards).Error; err != nil {
		return
	}

	// Commit transaction after fetching guards to release locks
	if err := tx.Commit().Error; err != nil {
		return
	}

	for _, guard := range guards {
		// Check if guard owner was online in the last 12 hours before processing
		var user models.User
		if err := db.First(&user, guard.UserID).Error; err != nil {
			continue
		}

		// Check if user was active in the last 12 hours
		twelveHoursAgo := time.Now().Add(-12 * time.Hour)
		if user.LastActivity.IsZero() || user.LastActivity.Before(twelveHoursAgo) {
			continue
		}
		
		// Start a new transaction for each guard to verify current status
		tx := db.Begin()
		if tx.Error != nil {
			continue
		}

		// Verify guard's current status
		var currentGuard models.UserGuard
		if err := tx.Where("id = ?", guard.ID).First(&currentGuard).Error; err != nil {
			tx.Rollback()
			continue
		}

		// Skip if status is not FREE
		if currentGuard.Status != constants.USER_STATUS_FREE {
			tx.Rollback()
			continue
		}
		tx.Rollback() // Release lock before proceeding with automation

		// Check if guard has party job task (task_id = 2)
		var hasPartyJobTask bool
		
		for _, task := range guard.Tasks {
			if task.TaskID == PARTY_JOB_TASK_ID { // Party job task
				hasPartyJobTask = true
				break
			}
		}

		// Check if guard has solo job task (task_id = 1)
		var hasSoloJobTask bool
		var soloJobTaskValue uint32
		
		for _, task := range guard.Tasks {
			if task.TaskID == SOLO_JOB_TASK_ID { // Solo job task
				hasSoloJobTask = true
				soloJobTaskValue = task.TaskValue
				break
			}
		}

		// Process party jobs if available (allow even when partyJobTaskValue is 0 for passive mode)
		if hasPartyJobTask {
			// Check if guard has enough energy for party jobs
			if guard.Energy >= constants.GUARD_TYPE_1_DEFAULT_PARTY_JOB_ENERGY_COST {
				// CRITICAL FIX: Check if user is in group fight before running party jobs
				// Party jobs give experience to ALL participants, which can cause level ups during group fights
				isInGroupFight, err := helpers.IsUserInActiveGroupFight(db, user.ID)
				if err != nil {
					isInGroupFight = true // Assume in group fight for safety
				}
				
				if !isInGroupFight {
					// CRITICAL FIX: Reload user before party jobs to get fresh health state
					var freshUserForParty models.User
					if err := db.First(&freshUserForParty, user.ID).Error; err == nil {
						user = freshUserForParty
					}
					
					// Run party jobs for this guard
					if err := runPartyJobsForGuard(db, &guard, &user); err == nil {
						// Reload user state after party job since DoPartyJob modifies the user in the database
						// This ensures solo jobs (if any) work with correct user data
						var updatedUser models.User
						if err := db.First(&updatedUser, user.ID).Error; err == nil {
							user = updatedUser // Update user object for subsequent processing
						}
					}
				}
			}
		}

		// Process solo jobs if available
		if hasSoloJobTask && soloJobTaskValue > 0 {
			// Run solo jobs for this guard (auto-eating will happen in runSoloJobsForGuard)
			runSoloJobsForGuard(db, &guard, &user)
		}
	}
}

func runPartyJobsForGuard(db *gorm.DB, guard *models.UserGuard, user *models.User) error {
	// Check if user is in a party
	if user.PartyID == 0 {
		return nil
	}

	// Get party details
	var party models.Party
	if err := db.Where("id = ?", user.PartyID).First(&party).Error; err != nil {
		return nil
	}

	// Check if user is the party owner (only party owner can initiate party jobs)
	if party.OwnerID != int(user.ID) {
		return nil
	}

	// Get party crew members
	var crewMembers []models.PartyCrew
	if err := db.Where("party_id = ?", party.ID).Find(&crewMembers).Error; err != nil {
		return err
	}

	// Get all crew member user IDs
	var userIDs []uint
	for _, member := range crewMembers {
		userIDs = append(userIDs, uint(member.UserID))
	}

	// Check cooldown
	if user.LastPartyJobCompletedAt != nil {
		nextAllowedTime := user.LastPartyJobCompletedAt.Add(constants.PARTY_JOB_COOLDOWN)
		if time.Now().Before(nextAllowedTime) {
			return nil
		}
	}

	// Execute party job using the existing function
	if err := executePartyJobForGuard(db, user, uint8(party.JobID), userIDs); err != nil {
		return err
	}
	
	// Deduct energy from guard
	helpers.SpendGuardEnergy(db, guard, constants.GUARD_TYPE_1_DEFAULT_PARTY_JOB_ENERGY_COST)
	
	// Update guard statistics for triggered party job
	helpers.UpdateGuardStatistics(db, guard.ID, 0, 1, 0, 0, constants.GUARD_TYPE_1_DEFAULT_PARTY_JOB_ENERGY_COST, 0)
	
	// Try to auto-eat after party job to restore guard's energy for future jobs
	helpers.AutoEatFoodForGuard(db, guard, user)

	return nil
}

func executePartyJobForGuard(db *gorm.DB, leader *models.User, jobID uint8, userIDs []uint) error {
	// Create a mock gin.Context for the DoPartyJob function
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create the request body
	requestBody := map[string]interface{}{
		"job_id":   jobID,
		"user_ids": userIDs,
	}
	
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	// Set up the request
	req, err := http.NewRequest("POST", "/do_party_job", bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Language", leader.Lang) // Set user's language
	req.Header.Set("uid", fmt.Sprintf("%d", leader.ID)) // Set user ID in header as expected by GetUser
	req.Header.Set("version", "8") // Set version to avoid version check failure
	req.Header.Set("X-Internal-Cron", "true") // Special header to allow internal cron access
	
	c.Request = req

	// Call the existing DoPartyJob function
	controllers.DoPartyJob(c, db)

	// Check if the request was successful
	if w.Code != http.StatusOK {
		return errors.New("party job failed")
	}

	return nil
}

func runSoloJobsForGuard(db *gorm.DB, guard *models.UserGuard, user *models.User) error {
	// Try to auto-eat first if guard needs energy
	helpers.AutoEatFoodForGuard(db, guard, user)

	// Check if guard has solo job task (task_id = 1)
	var hasSoloJobTask bool
	var soloJobTaskValue uint32
	
	for _, task := range guard.Tasks {
		if task.TaskID == SOLO_JOB_TASK_ID { // Solo job task
			hasSoloJobTask = true
			soloJobTaskValue = task.TaskValue
			break
		}
	}

	if !hasSoloJobTask || soloJobTaskValue == 0 {
		return nil
	}

	// Calculate how many jobs the guard can do per minute
	// Base frequency + upgrades
	jobsPerMinute := float64(constants.GUARD_TYPE_1_DEFAULT_SOLO_JOB_PER_MINUTE)
	
	// Check for frequency upgrade (upgrade_id = 4)
	for _, upgrade := range guard.Upgrades {
		if upgrade.UpgradeID == FREQUENCY_UPGRADE_ID { // Solo job frequency upgrade
			// Get upgrade bonus from guard list
			if len(constants.GuardList) > 0 {
				guardData := constants.GuardList[0] // Guard type 1
				for _, upgradeInfo := range guardData.Upgrades {
					if upgradeInfo.ID == uint16(FREQUENCY_UPGRADE_ID) {
						if int(upgrade.Level) <= len(upgradeInfo.Bonus) && upgrade.Level > 0 {
							bonus := upgradeInfo.Bonus[upgrade.Level-1]
							jobsPerMinute += bonus
						}
						break
					}
				}
			}
			break
		}
	}

	// Execute multiple jobs based on frequency
	for i := 0; i < int(jobsPerMinute); i++ {
		// Execute one solo job
		executeSoloJobForGuard(db, guard, user, uint8(soloJobTaskValue))
	}

	return nil
}

func executeSoloJobForGuard(db *gorm.DB, guard *models.UserGuard, user *models.User, taskValue uint8) error {
	// Verify guard's current status before proceeding
	var currentGuard models.UserGuard
	if err := db.Where("id = ?", guard.ID).First(&currentGuard).Error; err != nil {
		return err
	}

	// Skip if status has changed (e.g., to SALARY_NOT_PAID)
	if currentGuard.Status != constants.USER_STATUS_FREE {
		return fmt.Errorf("guard status is not FREE")
	}
	
	// Create a properly initialized gin context to avoid nil pointer issues
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	
	// Set up a basic request with the user's language
	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("Accept-Language", user.Lang)
	ctx.Request = req
	
	jobs := helpers.GetUserJobs(user.Class, ctx)
	
	var selectedJob *models.Job
	for _, job := range jobs {
		if job.ID == taskValue {
			selectedJob = &job
			break
		}
	}
	
	if selectedJob == nil {
		return fmt.Errorf("job with ID %d not found for user class %d", taskValue, user.Class)
	}
	
	// Check if guard has enough energy for this specific job
	if guard.Energy < selectedJob.RequiredEnergy {
		// Try to auto-eat to restore energy
		if err := helpers.AutoEatFoodForGuard(db, guard, user); err != nil {
			return fmt.Errorf("insufficient energy and auto-eat failed: %w", err)
		}
		
		// Check again after eating
		if guard.Energy < selectedJob.RequiredEnergy {
			return fmt.Errorf("insufficient energy even after auto-eat")
		}
	}

	// Calculate job outcome for the user (to get base values)
	outcome, err := helpers.CalculateJobOutcome(selectedJob, user, db)
	if err != nil {
		return fmt.Errorf("failed to calculate job outcome: %w", err)
	}
	
	// Calculate experience yield properly using the exported function
	expYield := helpers.CalculateExperienceYield(selectedJob.RequiredLevel, SOLO_JOB_EXPERIENCE_MULTIPLIER) // multiplier = 1 for solo jobs
	
	// Skip if job failed (guards can't go to prison)
	if !outcome.Succeeded {
		// Generate random number for prison chance
		randomValue := rand.Float64()
		
		// Check for imprisonment chance on job failure
		if randomValue < GUARD_PRISON_CHANCE_ON_FAILURE {
			// Calculate prison duration (same as users, based on job level)
			prisonDuration := selectedJob.RequiredLevel * GUARD_PRISON_DURATION_MULTIPLIER
			if prisonDuration < GUARD_MIN_PRISON_DURATION_SECONDS {
				prisonDuration = GUARD_MIN_PRISON_DURATION_SECONDS
			}
			
			// Put guard in prison
			if err := helpers.PutGuardToPrison(db, guard, int(prisonDuration)); err == nil {
				// Still deduct energy and add reduced experience
				if err := helpers.SpendGuardEnergy(db, guard, selectedJob.RequiredEnergy); err != nil {
					return err
				}
				
				// Add reduced experience to guard even on failure (like in CalculateJobOutcome)
				if err := helpers.AddExperienceToGuard(db, guard, expYield / GUARD_EXPERIENCE_REDUCTION_ON_FAILURE); err != nil {
					return err
				}
				
				return nil
			}
		}
		
		// Still deduct energy from guard (guard tried the job)
		if err := helpers.SpendGuardEnergy(db, guard, selectedJob.RequiredEnergy); err != nil {
			return err
		}
		
		// Add reduced experience to guard even on failure (like in CalculateJobOutcome)
		if err := helpers.AddExperienceToGuard(db, guard, expYield / GUARD_EXPERIENCE_REDUCTION_ON_FAILURE); err != nil {
			return err
		}
		
		return nil
	}

	// Calculate proportional gains for guard based on upgrades
	moneyYield := calculateGuardSoloJobGain(guard, outcome.MoneyYield, MONEY_YIELD_UPGRADE_ID) // Money yield upgrade (ID=1)
	experienceYield := calculateGuardSoloJobGain(guard, outcome.ExperienceYield, EXPERIENCE_YIELD_UPGRADE_ID) // Experience yield upgrade (ID=2)
	itemYieldChance := calculateGuardSoloJobGain(guard, 1.0, ITEM_YIELD_UPGRADE_ID) // Item yield upgrade (ID=3) - base chance modifier
	
	// CRITICAL FIX: Reload user from database before applying rewards to prevent race condition
	// This ensures we have the latest health state after any combat damage sync
	var freshUser models.User
	if err := db.First(&freshUser, user.ID).Error; err != nil {
		return fmt.Errorf("failed to reload user before applying rewards: %w", err)
	}
	
	// Use the fresh user object for all reward applications
	user = &freshUser
	
	// Apply gains to user (all rewards go to user except experience which goes to both)
	
	// CRITICAL FIX: Check if user is in group fight before applying experience (prevents level up issues)
	isInGroupFight, err := helpers.IsUserInActiveGroupFight(db, user.ID)
	if err != nil {
		// On error, assume user IS in group fight to be safe and prevent potential health sync issues
		isInGroupFight = true
	}
	
	// Apply money and stats (safe during group fights)
	helpers.AddMoneyToUser(user, moneyYield, db)
	helpers.AddStatToUser(user, outcome.StatsGain, db)
	
	// Only apply experience if NOT in group fight (prevents level ups that could affect health calculations)
	if !isInGroupFight {
		helpers.AddExperienceToUser(user, experienceYield, db)
	}
	
	// Add experience to guard as well (using the calculated experience yield)
	helpers.AddExperienceToGuard(db, guard, expYield)
	
	// Update guard statistics for completed solo job
	helpers.UpdateGuardStatistics(db, guard.ID, 1, 0, moneyYield, expYield, selectedJob.RequiredEnergy, 0)
	
	// Apply guard's item yield chance to each item the user would have gotten
	// Simple approach: loop through each potential item and roll 1-100 vs guard's itemYieldChance
	lastItemAmount := 0
	
	for i := 0; i < outcome.ItemsDropped; i++ {
		// Roll 1-100 and compare with guard's itemYieldChance (converted to percentage)
		roll := helpers.GetRandomNumber(1, 100, false)
		if float64(roll) <= itemYieldChance * 100 { // Convert decimal chance to percentage for comparison
			lastItemAmount++
		}
	}
	
	// Generate the final amount of items
	if lastItemAmount > 0 {
		for i := 0; i < lastItemAmount; i++ {
			generatedItemInfo, found := helpers.GetRandomItemWithRandomType(selectedJob.RequiredLevel)
			if found {
				helpers.DecideAndAddItemToUser(db, user, selectedJob.RequiredLevel, generatedItemInfo.Item)
			}
		}
	}
	
	// Deduct actual job energy from guard and update activity time
	helpers.SpendGuardEnergy(db, guard, selectedJob.RequiredEnergy)
	
	// Save user state
	db.Save(user)

	return nil
}

func calculateGuardSoloJobGain(guard *models.UserGuard, baseGain float64, upgradeID uint8) float64 {
	// Start with the default base multiplier from constants
	var baseMultiplier float64
	switch upgradeID {
	case MONEY_YIELD_UPGRADE_ID: // Money yield
		baseMultiplier = constants.GUARD_TYPE_1_DEFAULT_SOLO_JOB_MONEY_YIELD
	case EXPERIENCE_YIELD_UPGRADE_ID: // Experience yield  
		baseMultiplier = constants.GUARD_TYPE_1_DEFAULT_SOLO_JOB_EXPERIENCE_YIELD
	case ITEM_YIELD_UPGRADE_ID: // Item yield
		baseMultiplier = constants.GUARD_TYPE_1_DEFAULT_SOLO_JOB_ITEM_YIELD
	default:
		baseMultiplier = 1.0
	}
	
	// Apply base multiplier
	result := baseGain * baseMultiplier
	
	// Check for specific upgrade and apply bonus
	for _, upgrade := range guard.Upgrades {
		if upgrade.UpgradeID == upgradeID {
			// Get upgrade bonus from guard list
			guardData := constants.GuardList[0] // Guard type 1
			for _, upgradeInfo := range guardData.Upgrades {
				if upgradeInfo.ID == uint16(upgradeID) {
					if int(upgrade.Level) <= len(upgradeInfo.Bonus) {
						bonus := upgradeInfo.Bonus[upgrade.Level-1]
						result += baseGain * bonus
					}
					break
				}
			}
			break
		}
	}
	
	return result
}

