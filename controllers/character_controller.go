package controllers

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ChooseClassRequest struct {
	Class uint8 `json:"class" binding:"required"`
}

func ChooseClass(c *gin.Context, db *gorm.DB) {
	var req ChooseClassRequest

	// Bind and validate the incoming request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}

	// Fetch the user from the context or database
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "unauthorized")})
		return
	}

	// Check if the user has already chosen a class
	if user.Class != constants.NO_CLASS {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "classAlreadyChosen")})
		return
	}

	// Fetch or create UserTimeout record
	var userTimeout models.UserTimeout
	userTimeoutErr := db.FirstOrCreate(&userTimeout, models.UserTimeout{UserID: user.ID}).Error
	if userTimeoutErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Check class change cooldown - Though this is ChooseClass, a user might have changed class previously
	// and then had their class reset somehow (admin action, bug), then try to choose again.
	// This check prevents bypassing the cooldown in such edge cases.
	if userTimeout.ClassChangedAt != nil {
		cooldownDuration := 3 * 24 * time.Hour // 3 days
		nextChangeAllowedAt := userTimeout.ClassChangedAt.Add(cooldownDuration)
		if time.Now().Before(nextChangeAllowedAt) {
			remainingCooldown := time.Until(nextChangeAllowedAt)
			hours := int(remainingCooldown.Hours())
			minutes := int(remainingCooldown.Minutes()) % 60
			seconds := int(remainingCooldown.Seconds()) % 60
			
			formattedCooldown := fmt.Sprintf("%dh %dm", hours, minutes)
			if hours == 0 && minutes == 0 && seconds > 0 {
			    formattedCooldown = fmt.Sprintf("%ds", seconds)
			} else if hours == 0 && minutes == 0 && seconds == 0 {
			    formattedCooldown = helpers.GetLocalizedMessage(c, "cooldown.tryAgainSoon")
			}

			c.JSON(http.StatusForbidden, gin.H{
				"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "common.cooldownActive"), formattedCooldown),
				"next_change_allowed_at": nextChangeAllowedAt,
			})
			return
		}
	}
	
	// Start a transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	// Defer rollback in case of panic
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update the user's class
	user.Class = req.Class

	// Define base stats for each class
	// TODO: Move this to a more appropriate location (e.g., constants or a helper) if used elsewhere
	type ClassStats struct {
		Strength     float64
		Dexterity    float64
		Intelligence float64
		Charisma     float64
	}

	var baseStats ClassStats
	switch req.Class {
	case constants.GANGSTER: // Dominant: STR, INT
		baseStats = ClassStats{Strength: 7, Dexterity: 3, Intelligence: 7, Charisma: 3}
	case constants.DETECTIVE: // Dominant: DEX, INT
		baseStats = ClassStats{Strength: 3, Dexterity: 7, Intelligence: 7, Charisma: 3}
	case constants.BUSINESSMAN: // Dominant: INT, CHAR
		baseStats = ClassStats{Strength: 3, Dexterity: 3, Intelligence: 7, Charisma: 7}
	case constants.NO_CLASS:
		baseStats = ClassStats{Strength: 5, Dexterity: 5, Intelligence: 5, Charisma: 5}
	default: // Fallback to NO_CLASS stats if class is unrecognized
		baseStats = ClassStats{Strength: 5, Dexterity: 5, Intelligence: 5, Charisma: 5}
	}

	user.Strength = baseStats.Strength
	user.Dexterity = baseStats.Dexterity
	user.Intelligence = baseStats.Intelligence
	user.Charisma = baseStats.Charisma

	// Update ClassChangedAt timestamp in UserTimeout
	now := time.Now()
	userTimeout.ClassChangedAt = &now

	// Save user and userTimeout within the transaction
	if err := tx.Save(user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save user class and stats"})
		return
	}

	if err := tx.Save(&userTimeout).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save user timeout"})
		return
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		// Rollback already deferred
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionCommitError")})
		return
	}

	// Respond with success
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "classChosen")})
}

func ChangeClass(c *gin.Context, db *gorm.DB) {
	var req struct {
		Class uint8 `json:"class" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "unauthorized")})
		return
	}

	// Fetch or create UserTimeout record
	var userTimeout models.UserTimeout
	userTimeoutErr := db.FirstOrCreate(&userTimeout, models.UserTimeout{UserID: user.ID}).Error
	if userTimeoutErr != nil || user.Level < 3 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Check class change cooldown
	if userTimeout.ClassChangedAt != nil {
		cooldownDuration := 3 * 24 * time.Hour // 3 days
		nextChangeAllowedAt := userTimeout.ClassChangedAt.Add(cooldownDuration)
		if time.Now().Before(nextChangeAllowedAt) {
			remainingCooldown := time.Until(nextChangeAllowedAt)
			hours := int(remainingCooldown.Hours())
			minutes := int(remainingCooldown.Minutes()) % 60
			
			formattedCooldown := fmt.Sprintf("%dh %dm", hours, minutes)

			c.JSON(http.StatusForbidden, gin.H{
				"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "common.cooldownActive"), formattedCooldown),
				"next_change_allowed_at": nextChangeAllowedAt,
			})
			return
		}
	}

	// Check property limit restriction when changing away from Businessman
	if user.Class == constants.BUSINESSMAN && req.Class != constants.BUSINESSMAN {
		var propertyCount int64
		if err := db.Model(&models.UserProperty{}).Where("user_id = ?", user.ID).Count(&propertyCount).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		
		basePropertyLimit := int64(constants.MAX_PROPERTY_AMOUNT)
		if propertyCount > basePropertyLimit {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.cannotChangeClassTooManyProperties")})
			return
		}
	}

	// Start a transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	// Defer rollback in case of panic
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Calculate total current stat points
	totalCurrentStats := user.Strength + user.Dexterity + user.Intelligence + user.Charisma

	user.Class = req.Class

	// Define stat proportions for each class
	// These proportions should sum to 1.0 for each class
	type StatProportions struct {
		Strength     float64
		Dexterity    float64
		Intelligence float64
		Charisma     float64
	}

	var proportions StatProportions

	switch req.Class {
	case constants.GANGSTER: // Dominant: STR, INT (e.g., 35% STR, 15% DEX, 35% INT, 15% CHA)
		proportions = StatProportions{Strength: 0.35, Dexterity: 0.15, Intelligence: 0.35, Charisma: 0.15}
	case constants.DETECTIVE: // Dominant: DEX, INT (e.g., 15% STR, 35% DEX, 35% INT, 15% CHA)
		proportions = StatProportions{Strength: 0.15, Dexterity: 0.35, Intelligence: 0.35, Charisma: 0.15}
	case constants.BUSINESSMAN: // Dominant: INT, CHAR (e.g., 15% STR, 15% DEX, 35% INT, 35% CHA)
		proportions = StatProportions{Strength: 0.15, Dexterity: 0.15, Intelligence: 0.35, Charisma: 0.35}
	case constants.NO_CLASS: // Balanced
		proportions = StatProportions{Strength: 0.25, Dexterity: 0.25, Intelligence: 0.25, Charisma: 0.25}
	default: // Fallback to NO_CLASS proportions if class is unrecognized
		proportions = StatProportions{Strength: 0.25, Dexterity: 0.25, Intelligence: 0.25, Charisma: 0.25}
	}

	// Redistribute total stat points according to new class proportions
	user.Strength = totalCurrentStats * proportions.Strength
	user.Dexterity = totalCurrentStats * proportions.Dexterity
	user.Intelligence = totalCurrentStats * proportions.Intelligence
	user.Charisma = totalCurrentStats * proportions.Charisma

	// Update ClassChangedAt timestamp in UserTimeout
	now := time.Now()
	userTimeout.ClassChangedAt = &now

	// Recalculate bonuses and dependent stats like health/energy
	helpers.CalculateUserBonuses(tx, user) // Pass transaction to helpers

	if err := tx.Save(user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save user class and stats"})
		return
	}

	if err := tx.Save(&userTimeout).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save user timeout"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		// Rollback already deferred, but good to log commit error specifically
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionCommitError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Class changed!"})
}

// GetUserJobs returns the list of available jobs for a user based on their class
func GetUserJobs(c *gin.Context, db *gorm.DB) {
	user, _ := helpers.GetUser(c, db)
	c.JSON(http.StatusOK, gin.H{"jobs": helpers.GetUserJobs(user.Class, c), "party_jobs": helpers.GetPartyJobs(c)})
}

type DoJobRequest struct {
	JobId uint8 `json:"job_id"`
}

func DoJob(c *gin.Context, db *gorm.DB) {
	var req DoJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}

	version := c.GetHeader("version")
	if version != "8" {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "common.pleaseUpdateGameToDoThisAction")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "unauthorized")})
		return
	}

	// if user is already in prison, block
	if user.Status == constants.USER_STATUS_JAIL {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "alreadyInPrison")})
		return
	}

	// check user meets job requirements (energy, level, etc.)
	selectedJob, err := helpers.SelectUserJob(req.JobId, user, db, c)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	// now we calculate job outcome
	outcome, calcErr := helpers.CalculateJobOutcome(selectedJob, user, db)
	if calcErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate job outcome"})
		return
	}
	helpers.UpdateStoryQuest(db, constants.Story_Quest5_GetUsedToJobs, user.ID)

	user.Health -= outcome.HealthDamage
	
	// Businessman class bonus: 15% chance to not use energy in solo jobs
	useEnergy := true
	if user.Class == constants.BUSINESSMAN {
		if rand.Float64() < 0.15 { // 15% chance
			useEnergy = false
		}
	}
	
	if useEnergy {
		user.Energy -= selectedJob.RequiredEnergy
	}

	helpers.AddExperienceToUser(user, outcome.ExperienceYield, db)
	helpers.UpdateDailyQuest(db, constants.DAILY_QUEST_TYPE_DO_JOB, user.ID)
	// apply the outcome to user
	if outcome.Succeeded {
		
		netMoneyForUser, _ := helpers.GetTributeCutFromMoney(db, user, int(outcome.MoneyYield), constants.TRIBUTE_SOURCE_TYPE_JOB)
		helpers.AddMoneyToUser(user, float64(netMoneyForUser), db)
		
		helpers.AddPrestigeToUser(user, helpers.CalculatePrestigeGained(uint64(netMoneyForUser), constants.PRESTIGE_ACTIVITY_JOB), db)
		helpers.AddToUserStatistic(db, user.ID, constants.STATISTIC_MONEY_GAIN, float64(netMoneyForUser))
		helpers.UpdateStoryQuest(db, constants.Story_Quest3_GainSomeMoney, user.ID, uint32(netMoneyForUser))

		// apply StatsGain
		helpers.AddStatToUser(user, outcome.StatsGain, db)
		if outcome.ItemsDropped > 0 {
			for i := 0; i < outcome.ItemsDropped; i++ {
				generatedItemInfo, found := helpers.GetRandomItemWithRandomType(selectedJob.RequiredLevel)
				if found {
					helpers.DecideAndAddItemToUser(db, user, selectedJob.RequiredLevel, generatedItemInfo.Item)
				}
			}
		}
	}

	if outcome.StatusYield == 0 {
		updatedUser, err := helpers.AutoEatFood(c, db, user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Auto-eat failed"})
			return
		}
		user.Health = updatedUser.Health
		user.Energy = updatedUser.Energy
	}
	if outcome.StatusYield > 0 {
		// Update the user object directly in memory. The final save persists it.
		helpers.PutUserToPrison(db, user, int(outcome.StatusYieldDuration), user.Lang)
	}

	helpers.AddToUserStatistic(db, user.ID, constants.STATISTIC_JOBS)

	// Save user
	if saveErr := db.Save(user).Error; saveErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user data"})
		return
	}

	// respond with the outcome
	c.JSON(http.StatusOK, gin.H{
		"outcome": outcome, // contains everything: Succeeded, MoneyYield, StatusYield, ExperienceYield, Message
		"user":    user,    // updated user
	})
}

type DoPartyJobRequest struct {
	JobId   uint8  `json:"job_id"`
	UserIds []uint `json:"user_ids"`
}

// Define cooldown outside the check so it can be reused in the response
const partyJobCooldown = constants.PARTY_JOB_COOLDOWN

func DoPartyJob(c *gin.Context, db *gorm.DB) {
	var req DoPartyJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	if len(req.UserIds) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "partyJob.error.noUserIds")})
		return
	}


	version := c.GetHeader("version")
	if version != "8" {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "common.pleaseUpdateGameToDoThisAction")})
		return
	}

	// ✅ Get the leader (caller)
	leader, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}

	// Cooldown Check using the constant defined above
	if leader.LastPartyJobCompletedAt != nil {
		nextAllowedTime := leader.LastPartyJobCompletedAt.Add(partyJobCooldown)
		if time.Now().Before(nextAllowedTime) {
			remainingTime := time.Until(nextAllowedTime).Round(time.Second)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":             fmt.Sprintf(helpers.GetLocalizedMessage(c, "partyJob.error.cooldown"), remainingTime),
				"remaining_seconds": int(remainingTime.Seconds()),
			})
			return
		}
	}

	// ✅ Fetch users
	var users []models.User
	if err := db.Where("id IN ?", req.UserIds).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}
	if len(users) != len(req.UserIds) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "partyJob.error.usersNotFound")})
		return
	}

	// ✅ Location check
	var wrongLocationUsers []string
	for _, user := range users {
		if user.ID == leader.ID {
			continue
		}
		if user.LocationX != leader.LocationX && user.LocationY != leader.LocationY {
			wrongLocationUsers = append(wrongLocationUsers, user.Name)
		}
	}
	if len(wrongLocationUsers) > 0 {
		helpers.UpdatePartyMessage(db, uint(leader.PartyID), helpers.GetLocalizedMessage(c, "partyJob.error.locationMismatch"))
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": fmt.Sprintf(
				helpers.GetLocalizedMessage(c, "partyJob.error.locationMismatch"),
				strings.Join(wrongLocationUsers, ", "),
			),
		})
		return
	}

	// ✅ Load party job
	selectedJob, err := helpers.SelectPartyJob(req.JobId, c)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	// ✅ Validate crew size
	if len(req.UserIds) != int(selectedJob.RequiredCrew) {
		helpers.UpdatePartyMessage(db, uint(leader.PartyID), helpers.GetLocalizedMessage(c, "partyJob.error.crewSizeMismatch"))
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": helpers.GetLocalizedMessage(c, "partyJob.error.crewSizeMismatch"),
		})
		return
	}

	// ✅ Validate each user's level
	var lowLevelUsers []gin.H
	for _, user := range users { // users slice is already populated and checked for length
		if user.Level < selectedJob.RequiredLevel {
			lowLevelUsers = append(lowLevelUsers, gin.H{
				"user_id":        user.ID,
				"username":       user.Name,
				"current_level":  user.Level,
				"required_level": selectedJob.RequiredLevel,
			})
		}
	}
	if len(lowLevelUsers) > 0 {
		helpers.UpdatePartyMessage(db, uint(leader.PartyID), helpers.GetLocalizedMessage(c, "partyJob.error.levelTooLow"))
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": helpers.GetLocalizedMessage(c, "partyJob.error.levelTooLow"),
			"users": lowLevelUsers,
		})
		return
	}

	// ✅ Energy check
	var lowEnergyUsers []gin.H
	var confinedUsers []gin.H
	for _, user := range users {
		if user.Energy < selectedJob.RequiredEnergy {
			lowEnergyUsers = append(lowEnergyUsers, gin.H{
				"user_id":         user.ID,
				"username":        user.Name,
				"current_energy":  user.Energy,
				"required_energy": selectedJob.RequiredEnergy,
			})
		}
		confined, err := helpers.CheckIsUserConfined(db, user.ID)
		isInFight, err2 := helpers.IsUserInActiveGroupFight(db, user.ID)
		if err != nil || err2 != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		if confined || isInFight {
			confinedUsers = append(confinedUsers, gin.H{
				"user_id":  user.ID,
				"username": user.Name,
			})
		}
	}
	if len(lowEnergyUsers) > 0 {
		helpers.UpdatePartyMessage(db, uint(leader.PartyID), helpers.GetLocalizedMessage(c, "partyJob.error.lowEnergy"))
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": helpers.GetLocalizedMessage(c, "partyJob.error.lowEnergy"),
			"users": lowEnergyUsers,
		})
		return
	}
	if len(confinedUsers) > 0 {
		helpers.UpdatePartyMessage(db, uint(leader.PartyID), helpers.GetLocalizedMessage(c, "partyJob.error.confined"))
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": helpers.GetLocalizedMessage(c, "partyJob.error.confined"),
			"users": confinedUsers,
		})
		return
	}
	// NOTE: Energy deduction moved to after outcome processing to avoid auto-eat interference

	// ✅ Calculate outcome
	userPtrs := []*models.User{}
	for i := range users {
		userPtrs = append(userPtrs, &users[i])
	}

	// === Restore Original Transaction and Processing Logic ===

	// Start Transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Calculate outcome, passing the transaction (tx)
	outcomes, calcErr := helpers.CalculatePartyJobOutcome(tx, selectedJob, userPtrs)
	if calcErr != nil {
		tx.Rollback() // Rollback if calculation fails
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "jobOutcomeError")})
		return
	}

	// Check for empty outcomes slice after calculation
	if len(outcomes) == 0 {
		tx.Rollback() // Rollback as this is unexpected
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "jobOutcomeUnexpectedEmpty")})
		return
	}

	var processedUserIDs []uint // Slice to collect IDs for post-commit fetch
	var droppedItems []gin.H    // Initialize slice to store dropped item details

	for i, outcome := range outcomes {
		user := userPtrs[i]

		// Apply outcome results to user object
		user.Health -= outcome.HealthDamage
		helpers.AddExperienceToUser(user, outcome.ExperienceYield, tx) // Use tx
		helpers.AddMoneyToUser(user, outcome.MoneyYield, tx)           // Use tx

		if outcome.Succeeded {
			helpers.AddStatToUser(user, outcome.StatsGain, tx) // Use tx
		}

		// Restore AutoEatFood block (assuming it's needed)
		if outcome.StatusYield == 0 {
			updatedUser, err := helpers.AutoEatFood(c, tx, user.ID)
			if err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Auto-eat failed"})
				return
			}
			user.Money = updatedUser.Money
			user.Health = updatedUser.Health
			user.Energy = updatedUser.Energy
		} else {
			// If StatusYield is not 0, it means there's a status to apply (e.g., prison)
			// The outcome.Message should already reflect this (e.g., "jobFailedArrested")
			// We call PutUserToPrison to update the user's status and StatusBlockUntil in memory.
			// These changes will be saved when userPtrs are saved later in the transaction.
			if outcome.StatusYield == constants.USER_STATUS_JAIL { // Explicitly check for JAIL status
				helpers.PutUserToPrison(db, user, int(outcome.StatusYieldDuration), user.Lang)
			} else if outcome.StatusYield > 0 {
				// Handle other potential status yields if any exist in the future
			}
		}

		// Item generation logic (only if ItemsDropped > 0)
		if outcome.ItemsDropped > 0 {
			for i := 0; i < outcome.ItemsDropped; i++ {
				generatedItemInfo, found := helpers.GetRandomItemWithRandomType(selectedJob.RequiredLevel)
				if found {
					droppedItems = append(droppedItems, gin.H{
						"user_id":   user.ID,
						"item_id":   generatedItemInfo.ItemID,
						"item_type": generatedItemInfo.ItemType,
					})
					if err := helpers.DecideAndAddItemToUser(tx, user, selectedJob.RequiredLevel, generatedItemInfo.Item); err != nil { // Use tx
						tx.Rollback()
						c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToAddItem")})
						return
					}
				}
			}
		}

		processedUserIDs = append(processedUserIDs, user.ID) // Collect user ID for post-commit fetch

		// Update statistics
		helpers.AddToUserStatistic(tx, user.ID, constants.STATISTIC_PARTY_JOBS)                                                                 
		helpers.AddToUserStatistic(tx, user.ID, constants.STATISTIC_PARTY_MONEY_GAIN, outcome.MoneyYield)                                       
		helpers.UpdateDailyQuest(tx, constants.DAILY_QUEST_TYPE_DO_PARTY_JOB, user.ID)                                                          
		helpers.AddPrestigeToUser(user, helpers.CalculatePrestigeGained(uint64(outcome.MoneyYield), constants.PRESTIGE_ACTIVITY_PARTY_JOB), tx) 
	}

	// Update Leader's LastPartyJobCompletedAt timestamp
	now := time.Now()
	leader.LastPartyJobCompletedAt = &now // Update the leader specifically

	// ✅ Subtract energy from each user - MOVED HERE to avoid auto-eat interference
	for i := range userPtrs {
		userPtrs[i].Energy -= selectedJob.RequiredEnergy
	}

	// Save all users *after* the loop, before committing
	for _, userToSave := range userPtrs {
		// Make sure the leader's timestamp update is included if leader is in userPtrs
		if userToSave.ID == leader.ID {
			userToSave.LastPartyJobCompletedAt = leader.LastPartyJobCompletedAt
		}
		if err := tx.Save(userToSave).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
			return
		}
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionCommitError")})
		return
	}

	// After successful commit, fetch the final state of users for the response
	var finalUsers []models.User
	if err := db.Where("id IN ?", processedUserIDs).Find(&finalUsers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToFetchPostJobState")})
		return
	}

	// Build responseUsers from the committed data
	responseUsers := []gin.H{}
	for _, finalUser := range finalUsers {
		responseUsers = append(responseUsers, gin.H{
			"id":           finalUser.ID,
			"name":         finalUser.Name,
			"level":        finalUser.Level,
			"strength":     finalUser.Strength,
			"dexterity":    finalUser.Dexterity,
			"intelligence": finalUser.Intelligence,
			"charisma":     finalUser.Charisma,
			"energy":       finalUser.Energy,
			"health":       finalUser.Health,
		})
	}

	// Create the final result map for the response leader outcome
	leaderOutcome := outcomes[0] // Safe now due to the length check above

	// Prepare params for RecordPartyJobOutcome
	// Convert droppedItems ( []gin.H ) to []map[string]interface{}
	itemsToYieldForHelper := make([]map[string]interface{}, len(droppedItems))
	for i, itemGinH := range droppedItems { // droppedItems is []gin.H
		// gin.H is map[string]interface{}, so direct assignment is okay if types are compatible
		// However, to be safe and explicit with the structure expected by PartyJobOutcomeParams:
		itemsToYieldForHelper[i] = map[string]interface{}{
			"user_id":   itemGinH["user_id"],   // Keep as is from gin.H
			"item_id":   itemGinH["item_id"],   // Keep as is from gin.H
			"item_type": itemGinH["item_type"], // Keep as is from gin.H
		}
	}

	outcomeParams := helpers.PartyJobOutcomeParams{
		PartyID:             uint(leader.PartyID), 
		Succeeded:           leaderOutcome.Succeeded,
		MoneyYield:          leaderOutcome.MoneyYield,
		ExperienceYield:     leaderOutcome.ExperienceYield,
		ShadowCoinYield:     leaderOutcome.ShadowCoinYield, 
		StatusYield:         leaderOutcome.StatusYield,
		StatusYieldDuration: leaderOutcome.StatusYieldDuration,
		StatsGained:         leaderOutcome.StatsGain,
		ItemsToYield:        itemsToYieldForHelper, // Corrected field name and value
		HealthDamage:        leaderOutcome.HealthDamage,
	}

	if err := helpers.RecordPartyJobOutcome(db, outcomeParams); err != nil {
		// Decide if this is a critical error that should halt response or just be logged
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToRecordPartyOutcome")})
		return
	}

	// Determine party message and status based on outcome
	finalPartyMessage := ""
	if leaderOutcome.Succeeded {
		finalPartyMessage = helpers.GetLocalizedMessage(c, "partyJob.result.success") 
	} else {
		finalPartyMessage = helpers.GetLocalizedMessage(c, "partyJob.result.failure") 
	}
	// If there's a specific status yield from the job, it might override PartyStatusFree
	// For now, we assume jobs always make the party 'Free' unless a status effect is applied to users.
	// The Party.Status might represent something different (e.g. if it can be 'in progress' vs 'completed')
	// This part might need more specific logic based on game design for party status post-job.

	helpers.UpdatePartyMessage(db, uint(leader.PartyID), finalPartyMessage)

	// Result map for the client response
	resultMap := gin.H{
		"succeeded":             leaderOutcome.Succeeded,
		"money_yield":           leaderOutcome.MoneyYield,
		"status_yield":          leaderOutcome.StatusYield,
		"status_yield_duration": leaderOutcome.StatusYieldDuration,
		"experience_yield":      leaderOutcome.ExperienceYield,
		"message":               finalPartyMessage, // Use the message determined above
		"stats_gain":            leaderOutcome.StatsGain,
		"health_damage":         leaderOutcome.HealthDamage,
		"items_dropped":         leaderOutcome.ItemsDropped, 
	}

	// Send the final, complete response
	c.JSON(http.StatusOK, gin.H{
		"users":                      responseUsers,
		"result":                     resultMap,
		"dropped_items":              droppedItems, 
		"remaining_cooldown_seconds": int(partyJobCooldown.Seconds()),
		"party_message":              finalPartyMessage, 
	})
}

func GetUserBonuses(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "unauthorized")})
		return
	}

	var bonuses models.UserBonuses
	if err := db.Where("user_id = ?", user.ID).First(&bonuses).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, gin.H{"bonuses": nil})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Normalize percentage values by multiplying them by 100 for client display
	bonuses.TradeEfficiency *= 100
	bonuses.ProductionEfficiency *= 100
	bonuses.UpgradeChance *= 100
	bonuses.StatGain *= 100
	bonuses.MoneyGain *= 100
	bonuses.PrisonAvoidChance *= 100
	bonuses.HospitalAvoidChance *= 100
	bonuses.ItemDropChance *= 100
	bonuses.ProductionSpeed *= 100
	bonuses.CriticalChance *= 100
	bonuses.ExperienceGain *= 100

	c.JSON(http.StatusOK, gin.H{
		"bonuses": bonuses,
	})
}
