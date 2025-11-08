package crons

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"shadow-streets/constants"
	"shadow-streets/controllers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func DoSoloJobs(db *gorm.DB) {
	
	
	// Calculate 12 hours ago
	oneHourAgo := time.Now().Add(-1 * time.Hour)
	
	// Get users with auto job settings enabled who were active in the last 12 hours
	var results []struct {
		models.User
		AutoJobID     uint8 `gorm:"column:auto_job_id"`
		AutoJobAmount uint8 `gorm:"column:auto_job_amount"`
	}
	
	if err := db.Table("users").
		Select("users.*, user_settings.auto_job_id, user_settings.auto_job_amount").
		Joins("INNER JOIN user_settings ON users.id = user_settings.user_id").
		Where("user_settings.auto_job_id != 0 AND users.last_activity > ?", oneHourAgo).
		Find(&results).Error; err != nil {
		return
	}
	
	if len(results) == 0 {
		return
	}
	
	successCount := 0
	errorCount := 0
	totalJobsExecuted := 0
	
	for _, result := range results {
		user := result.User
		baseJobAmount := result.AutoJobAmount
		
		// Check if user has Job Speed Boost (ID 3) active
		finalJobAmount := baseJobAmount
		var userBoost models.UserBoost
		if err := db.Where("user_id = ? AND boost_id = ? AND ends_at > ?", user.ID, 3, time.Now()).First(&userBoost).Error; err == nil {
			// User has active Job Speed Boost, get the multiplier from boost configuration
			for _, boost := range constants.BoostList {
				if boost.ID == 3 { // Job Speed Boost
					if len(boost.BonusValues) > 0 {
						multiplier := boost.BonusValues[0] // Should be 2.0
						finalJobAmount = uint8(float64(baseJobAmount) * multiplier)
					}
					break
				}
			}
		}
		
		userSuccessCount := 0
		userErrorCount := 0
		
		// Execute finalJobAmount number of jobs for this user
		for i := uint8(0); i < finalJobAmount; i++ {
			if err := executeSoloJob(db, &user, result.AutoJobID); err != nil {
				userErrorCount++
				errorCount++
			} else {
				userSuccessCount++
				successCount++
			}
			totalJobsExecuted++
		}
		
	}
}

func DoPartyJobs(db *gorm.DB) {
	
	oneHourAgo := time.Now().Add(-1 * time.Hour)
	
	// Get users with auto party job settings enabled who were active in the last 12 hours
	// AND are party owners (to prevent duplicate executions from party members)
	// EXCLUDE users who have active guards with party job tasks (since guards do it faster)
	var results []struct {
		models.User
		AutoPartyJobID uint8 `gorm:"column:auto_party_job_id"`
	}
	
	if err := db.Table("users").
		Select("users.*, user_settings.auto_party_job_id").
		Joins("INNER JOIN user_settings ON users.id = user_settings.user_id").
		Joins("INNER JOIN parties ON users.party_id = parties.id AND parties.owner_id = users.id").
		Joins("LEFT JOIN user_guards ON users.id = user_guards.user_id AND user_guards.status = 0"). // status 0 = FREE
		Joins("LEFT JOIN user_guard_tasks ON user_guards.id = user_guard_tasks.guard_id AND user_guard_tasks.task_id = 2 AND user_guard_tasks.task_value > 0"). // task_id 2 = party jobs
		Where("user_settings.auto_party_job_id != 0 AND users.last_activity > ? AND user_guard_tasks.id IS NULL", oneHourAgo). // Exclude users with guard party job tasks
		Find(&results).Error; err != nil {
		return
	}
	
	if len(results) == 0 {
		return
	}
	
	successCount := 0
	errorCount := 0
	skippedCount := 0
	
	for _, result := range results {
		user := result.User
		// Since we already filtered for party owners in the query, we can skip the ownership check
		// But let's keep a basic party validation
		if user.PartyID == 0 {
			skippedCount++
			continue
		}
		
		// Get party crew members
		var crewMembers []models.PartyCrew
		if err := db.Where("party_id = ?", user.PartyID).Find(&crewMembers).Error; err != nil {
			errorCount++
			continue
		}
		
		// Get all crew member user IDs
		var userIDs []uint
		for _, member := range crewMembers {
			userIDs = append(userIDs, uint(member.UserID))
		}
		
		// Check cooldown (30 seconds as defined in DoPartyJob)
		if user.LastPartyJobCompletedAt != nil {
			nextAllowedTime := user.LastPartyJobCompletedAt.Add(constants.PARTY_JOB_COOLDOWN)
			if time.Now().Before(nextAllowedTime) {
				// 	remainingTime := time.Until(nextAllowedTime)
				skippedCount++
				continue
			}
		}
		
		// Execute the party job
		if err := executePartyJob(db, &user, result.AutoPartyJobID, userIDs); err != nil {
			errorCount++
		} else {
			successCount++
		}
	}
	
}

// executeSoloJob simulates calling the DoJob API endpoint
func executeSoloJob(db *gorm.DB, user *models.User, jobID uint8) error {
	// Create a mock gin.Context for the DoJob function
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	// Create the request body
	requestBody := map[string]interface{}{
		"job_id": jobID,
	}
	
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}
	
	// Set up the request
	req, err := http.NewRequest("POST", "/do_job", bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Language", user.Lang) // Set user's language
	req.Header.Set("uid", fmt.Sprintf("%d", user.ID)) // Set user ID in header as expected by GetUser
	req.Header.Set("version", "8") // Set version to avoid version check failure
	
	c.Request = req
	
	// Call the existing DoJob function
	controllers.DoJob(c, db)
	
	// Check if the request was successful
	if w.Code != http.StatusOK {
		log.Printf("[WARN] executeSoloJob: UserID %d - Solo job failed with status: %d, response: %s", 
			user.ID, w.Code, w.Body.String())
		return fmt.Errorf("solo job failed with status: %d", w.Code)
	}
	
	return nil
}

// executePartyJob simulates calling the DoPartyJob API endpoint
func executePartyJob(db *gorm.DB, leader *models.User, jobID uint8, userIDs []uint) error {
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
		return fmt.Errorf("failed to marshal request body: %w", err)
	}
	
	// Set up the request
	req, err := http.NewRequest("POST", "/do_party_job", bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Language", leader.Lang) // Set user's language
	req.Header.Set("uid", fmt.Sprintf("%d", leader.ID)) // Set user ID in header as expected by GetUser
	req.Header.Set("version", "8") // Set version to avoid version check failure
	
	c.Request = req
	
	// Call the existing DoPartyJob function
	controllers.DoPartyJob(c, db)
	
	// Check if the request was successful
	if w.Code != http.StatusOK {
		log.Printf("[WARN] executePartyJob: UserID %d - Party job failed with status: %d, response: %s", 
			leader.ID, w.Code, w.Body.String())
		return fmt.Errorf("party job failed with status: %d", w.Code)
	}
	
	return nil
}