package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
)

func StartMission(c *gin.Context, db *gorm.DB) {
	var req struct {
		MissionID uint `json:"mission_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		// helpers.GetUser already sends a JSON response on error
		return
	}

	missions := helpers.GetMissions(c)
	var selectedMission *models.Mission
	for i := range missions {
		if missions[i].ID == uint8(req.MissionID) {
			selectedMission = &missions[i]
			break
		}
	}

	if selectedMission == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "jobNotFound")})
		return
	}

	if user.Level < selectedMission.RequiredLevel {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "insufficientLevel")})
		return
	}

	if user.Energy < selectedMission.RequiredEnergy {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "notEnoughEnergy")})
		return
	}
	// --- Mission Cooldown Check ---
	var userTimeout models.UserTimeout
	err = db.Where("user_id = ?", user.ID).First(&userTimeout).Error
	now := time.Now()

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// No previous timeout record, create one
			userTimeout = models.UserTimeout{
				UserID:        user.ID,
				LastMissionAt: &now, // Set LastMissionAt as they are starting one now
			}
			if errCreate := db.Create(&userTimeout).Error; errCreate != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
				return
			}
			// Fall through to starting the mission as there's no prior cooldown
		} else {
			// Other database error
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
			return
		}
	} else {
		// Timeout record found, check cooldown
		if userTimeout.LastMissionAt != nil {
			cooldownEndTime := userTimeout.LastMissionAt.Add(time.Minute * time.Duration(constants.MISSION_COOLDOWN_MINUTES))
			if now.Before(cooldownEndTime) {
				// TODO: Add a specific localized message for mission cooldown
				remainingCooldown := time.Until(cooldownEndTime).Round(time.Second)
				c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "mission.cooldownActive") + " " + remainingCooldown.String()})
				return
			}
		}
		// Not on cooldown, or LastMissionAt was nil. Update LastMissionAt.
		userTimeout.LastMissionAt = &now
		if errSave := db.Save(&userTimeout).Error; errSave != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
			return
		}
	}

	user.Energy -= selectedMission.RequiredEnergy
	user.Status = constants.USER_STATUS_IN_MISSION
	// Save user energy and status change
	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	UserMission := models.UserMission{
		UserID:    user.ID,
		MissionID: selectedMission.ID,
	}
	db.Create(&UserMission)

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "mission.startedSuccessfully"), "mission": selectedMission})
}

func GetMyMissions(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		// helpers.GetUser already sends a JSON response on error
		return
	}

	// 1. Get Active Mission (Preparing or Active)
	var activeUserMission models.UserMission
	activeStatuses := []uint8{constants.MISSION_STATUS_PREPARING, constants.MISSION_STATUS_ACTIVE}
	errActive := db.Where("user_id = ? AND status IN (?)", user.ID, activeStatuses).Order("created_at DESC").First(&activeUserMission).Error
	foundActive := errActive == nil

	// 2. Get Last Completed or Failed Mission
	var lastCompletedUserMission models.UserMission
	finishedStatuses := []uint8{constants.MISSION_STATUS_COMPLETED, constants.MISSION_STATUS_FAILED}
	errLastCompleted := db.Where("user_id = ? AND status IN (?)", user.ID, finishedStatuses).Order("updated_at DESC").First(&lastCompletedUserMission).Error
	foundLastCompleted := errLastCompleted == nil

	// 4. Prepare Response Data
	var activeMissionResponse gin.H = nil
	var lastMissionResponse gin.H = nil

	// Populate Active Mission Response
	if foundActive {
		activeDef := helpers.GetMissionDefinition(c, activeUserMission.MissionID)
		if activeDef != nil {
			activeMissionResponse = gin.H{
				"id":              activeDef.ID,
				"name":            activeDef.Name,
				"status":          activeUserMission.Status,
				"round":           activeUserMission.Round,
				"max_rounds":      activeDef.Rounds,
				"damage_dealt":    activeUserMission.DamageDealt,
				"damage_received": activeUserMission.DamageReceived,
				"created_at":      activeUserMission.CreatedAt, // Start time of this active mission
			}
		}
	}

	// Populate Last Completed Mission Response
	if foundLastCompleted {
		lastDef := helpers.GetMissionDefinition(c, lastCompletedUserMission.MissionID)

		// Fetch the corresponding result for the last completed mission instance
		var lastMissionResult models.UserMissionResult
		// Query by UserID and MissionID, order by creation time descending to get the latest result for this mission type.
		// This assumes the latest result corresponds to the latest completion if multiple exist.
		errLastResult := db.Where("user_id = ? AND mission_id = ?", user.ID, lastCompletedUserMission.MissionID).Order("created_at DESC").First(&lastMissionResult).Error
		foundLastResult := errLastResult == nil

		var outcomeData datatypes.JSON = nil
		if foundLastResult {
			outcomeData = lastMissionResult.Outcome
		}

		if lastDef != nil {
			lastMissionResponse = gin.H{
				"id":               lastDef.ID,
				"name":             lastDef.Name,
				"status":           lastCompletedUserMission.Status, // Will be MISSION_STATUS_COMPLETED
				"round":            lastCompletedUserMission.Round,  // Final round reached
				"max_rounds":       lastDef.Rounds,
				"damage_dealt":     lastCompletedUserMission.DamageDealt,
				"damage_received":  lastCompletedUserMission.DamageReceived,
				"outcome":          outcomeData,                        // The marshaled JSON outcome (or nil)
				"completed_at":     lastCompletedUserMission.UpdatedAt, // Completion time
				"completed_at_ago": helpers.GetTimeAgo(c, lastCompletedUserMission.UpdatedAt, false),
			}
		}
	}

	var timeout models.UserTimeout
	if err := db.Where("user_id = ?", user.ID).First(&timeout).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"relocation_cooldown_seconds": 0,
		})
		return
	}

	now := time.Now()
	secondsRemaining := int64(0)

	if timeout.LastMissionAt != nil {
		cooldownEndTime := timeout.LastMissionAt.Add(time.Minute * time.Duration(constants.MISSION_COOLDOWN_MINUTES))
		if now.Before(cooldownEndTime) {
			secondsRemaining = int64(cooldownEndTime.Sub(now).Seconds())
		}
	}

	// 5. Return Response
	c.JSON(http.StatusOK, gin.H{
		"active_mission":                activeMissionResponse,
		"last_mission":                  lastMissionResponse,
		"next_mission_cooldown_seconds": secondsRemaining,
	})
}

// Helper function to get party member details
func getPartyMemberDetails(db *gorm.DB, userID int) (models.CrewMemberResponse, error) {
	var user models.User
	var result models.CrewMemberResponse

	if err := db.First(&user, userID).Error; err != nil {
		return result, err
	}

	result = models.CrewMemberResponse{
		ID:           user.ID,
		Name:         user.Name,
		ImgURL:       user.ImgURL,
		Strength:     user.Strength,
		Dexterity:    user.Dexterity,
		Intelligence: user.Intelligence,
		Charisma:     user.Charisma,
		Level:        user.Level,
		Energy:       user.Energy,
	}

	return result, nil
}

// CreateParty creates a new party for a job
func CreateParty(c *gin.Context, db *gorm.DB) {
	var req struct {
		JobID uint8 `json:"job_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}
	// Get user from context
	user, err := helpers.GetUser(c, db)
	if err != nil {
		// helpers.GetUser already sends a JSON response on error
		return
	}

	job, err := helpers.SelectPartyJob(req.JobID, c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	if user.PartyID != 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "partyJob.alreadyInParty")})
		return
	}

	// Create in transaction
	var partyResponse models.PartyResponse

	err = db.Transaction(func(tx *gorm.DB) error {
		// Create party record
		party := models.Party{
			Name:         fmt.Sprintf("%s's party", user.Name),
			OwnerID:      int(user.ID),
			JobID:        int(req.JobID),
			RequiredCrew: int(job.RequiredCrew),
			Status:       models.PartyStatusFree,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		// Create the party
		if err := tx.Create(&party).Error; err != nil {
			return err
		}

		// Add owner to the party
		partyCrew := models.PartyCrew{
			PartyID:   party.ID,
			UserID:    int(user.ID),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := tx.Create(&partyCrew).Error; err != nil {
			return err
		}

		// Get crew details for response
		crewMember, err := getPartyMemberDetails(tx, int(user.ID))
		if err != nil {
			return err
		}

		// Create response
		partyResponse = models.PartyResponse{
			ID:           party.ID,
			Name:         party.Name,
			OwnerID:      party.OwnerID,
			JobID:        party.JobID,
			RequiredCrew: party.RequiredCrew,
			Status:       party.Status,
			Crew:         []models.CrewMemberResponse{crewMember},
		}

		return nil
	})

	if err != nil {
		if err.Error() == "user_already_in_party" {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.userAlreadyInParty")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	user.PartyID = uint64(partyResponse.ID)
	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"party": partyResponse})
}

// JoinParty adds a user to an existing party
func JoinParty(c *gin.Context, db *gorm.DB) {
	// Get user from context
	user, err := helpers.GetUser(c, db)
	if err != nil || user.PartyID != 0 {
		c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "partyJob.alreadyInParty")})
		return
	}

	// Get party ID from request
	partyIDStr := c.Param("party_id")
	partyID, err := strconv.ParseUint(partyIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	var partyResponse models.PartyResponse

	err = db.Transaction(func(tx *gorm.DB) error {
		// Check if party exists
		var party models.Party
		if err := tx.First(&party, "id = ?", partyID).Error; err != nil {
			return err
		}

		// Check if party is full
		var crewCount int64
		if err := tx.Model(&models.PartyCrew{}).Where("party_id = ?", partyID).Count(&crewCount).Error; err != nil {
			return err
		}

		if int(crewCount) >= party.RequiredCrew {
			return errors.New("party_full")
		}

		// Ensure user isn't in another party
		var existingCrew models.PartyCrew
		if result := tx.Where("user_id = ?", user.ID).First(&existingCrew); result.Error == nil {
			// If already in this party, return success
			if existingCrew.PartyID == uint(partyID) {
				return nil
			}
			// Otherwise leave current party first
			if err := tx.Delete(&existingCrew).Error; err != nil {
				return err
			}
		} else if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// Unexpected error
			return result.Error
		}

		// Add user to party
		partyCrew := models.PartyCrew{
			PartyID:   uint(partyID),
			UserID:    int(user.ID),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := tx.Create(&partyCrew).Error; err != nil {
			return err
		}

		// Get updated party details
		var err2 error
		partyResponse, err2 = getPartyDetails(tx, uint(partyID))
		if err2 != nil {
			return err2
		}

		return nil
	})

	if err != nil {
		if err.Error() == "party_full" {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "partyJob.partyIsFull")})
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	user.PartyID = uint64(partyResponse.ID)
	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}
	
	helpers.SendMessageToUserWithNotification(db, uint(partyResponse.OwnerID), helpers.GetLocalizedMessage(c, "partyJob.joinedTitle"), helpers.GetLocalizedMessage(c, "partyJob.joinedMessage"))

	c.JSON(http.StatusOK, gin.H{"party": partyResponse})
}

// LeaveParty removes a user from a party
func LeaveParty(c *gin.Context, db *gorm.DB) {
	// Get user from context
	user, err := helpers.GetUser(c, db)
	if err != nil {
		// helpers.GetUser already sends a JSON response on error
		return
	}

	// Get party ID from request
	partyID := user.PartyID
	if partyID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "partyJob.notInParty")})
		return
	}

	party, err := getPartyDetails(db, uint(partyID))
	if err != nil {
		user.PartyID = 0
		if err := db.Save(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "partyJob.notInParty")})
		return
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		// Find the party crew record
		var partyCrew models.PartyCrew
		if err := tx.Where("party_id = ? AND user_id = ?", partyID, user.ID).First(&partyCrew).Error; err != nil {
			// If user is not in party crew but has PartyID, clean it up
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := tx.Model(&user).Update("party_id", 0).Error; err != nil {
					return fmt.Errorf("failed to reset user's party_id: %w", err)
				}
				return gorm.ErrRecordNotFound // Return this to handle gracefully outside
			}
			return err
		}

		// If user is owner, delete the whole party
		if party.OwnerID == int(user.ID) {
			// First update all party members' party_id to 0
			if err := tx.Model(&models.User{}).Where("party_id = ?", partyID).Update("party_id", 0).Error; err != nil {
				return fmt.Errorf("failed to update party members' party_id: %w", err)
			}
			// Then delete the party (PartyCrew and PartyResult will be deleted by CASCADE)
			if err := tx.Where("id = ?", partyID).Delete(&models.Party{}).Error; err != nil {
				return fmt.Errorf("failed to delete party: %w", err)
			}
		} else {
			// Remove the user from the party crew
			if err := tx.Delete(&partyCrew).Error; err != nil {
				return err
			}
			// Update user's party_id to 0 within the same transaction
			if err := tx.Model(&user).Update("party_id", 0).Error; err != nil {
				return fmt.Errorf("failed to update user's party_id: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// User was not in party crew but PartyID was reset - this is successful cleanup
			c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "party.leftSuccessfully")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "party.leftSuccessfully")})
}

// KickFromParty removes a user from a party (owner only)
func KickFromParty(c *gin.Context, db *gorm.DB) {
	var req struct {
		UserID uint `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get user from context (this is the party owner)
	owner, err := helpers.GetUser(c, db)
	if err != nil {
		// helpers.GetUser already sends a JSON response on error
		return
	}

	// Get party ID from owner and user to kick ID from request
	partyID := owner.PartyID
	userToKickID := req.UserID

	err = db.Transaction(func(tx *gorm.DB) error {
		// Verify that requestor is the party owner
		var party models.Party
		if err := tx.Where("id = ?", partyID).First(&party).Error; err != nil {
			return err // Party not found or DB error
		}

		if party.OwnerID != int(owner.ID) {
			return errors.New("not_party_owner")
		}

		// Remove the user from the PartyCrew table
		result := tx.Where("party_id = ? AND user_id = ?", partyID, userToKickID).Delete(&models.PartyCrew{})
		if result.Error != nil {
			return result.Error // Error deleting from PartyCrew
		}

		if result.RowsAffected == 0 {
			return errors.New("user_not_in_party") // User was not in this party's PartyCrew
		}

		// If PartyCrew deletion was successful, update the User's PartyID to 0
		if errUpdateUser := tx.Model(&models.User{}).Where("id = ?", userToKickID).Update("party_id", 0).Error; errUpdateUser != nil {
		    return fmt.Errorf("failed to update kicked user's party_id: %w", errUpdateUser)
		}

		return nil // All operations successful
	})

	if err != nil {
		if err.Error() == "not_party_owner" {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.onlyPartyOwnerCanKick")})
			return
		}
		if err.Error() == "user_not_in_party" {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.userNotInParty")})
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) { // This could be from the party check
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.partyNotFound")})
			return
		}
		// Check for the specific error from updating user's party_id
		if strings.Contains(err.Error(), "failed to update kicked user's party_id") {
		    log.Printf("[ERROR] KickFromParty: %v", err) // Log the detailed error
		    c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")}) // Generic db error to client
		    return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "party.userKicked")})
}

// Helper to get full party details
func getPartyDetails(db *gorm.DB, partyID uint) (models.PartyResponse, error) {
	var party models.Party
	var partyResponse models.PartyResponse

	if err := db.Where("id = ?", partyID).First(&party).Error; err != nil {
		return partyResponse, err
	}

	// Get crew members
	var crewMembers []models.PartyCrew
	if err := db.Where("party_id = ?", partyID).Find(&crewMembers).Error; err != nil {
		return partyResponse, err
	}

	// Get crew details
	var crew []models.CrewMemberResponse
	for _, member := range crewMembers {
		crewMember, err := getPartyMemberDetails(db, member.UserID)
		if err != nil {
			return partyResponse, err
		}
		crew = append(crew, crewMember)
	}

	// Initialize response
	partyResponse = models.PartyResponse{
		ID:           party.ID,
		Name:         party.Name,
		OwnerID:      party.OwnerID,
		JobID:        party.JobID,
		RequiredCrew: party.RequiredCrew,
		Status:       party.Status,
		Message:      party.Message,
		Crew:         crew,
	}

	// Get latest results if any
	var partyResult models.PartyResult
	if result := db.Where("party_id = ?", partyID).Order("created_at DESC").First(&partyResult); result.Error == nil {
		var itemsYieldForResponse []map[string]interface{}
		if partyResult.ItemsYield != nil && len(partyResult.ItemsYield) > 0 {
			if err := json.Unmarshal(partyResult.ItemsYield, &itemsYieldForResponse); err != nil {
				// Log error or handle, maybe return empty if unmarshalling fails
				// For now, let it be nil or empty if unmarshalling fails
				itemsYieldForResponse = []map[string]interface{}{}
			}
		}

		resultResponse := &models.PartyResultResponse{
			Succeeded:           partyResult.Succeeded,
			MoneyYield:          partyResult.MoneyYield,
			ExperienceYield:     partyResult.ExperienceYield,
			ShadowCoinYield:     partyResult.ShadowCoinYield,
			StatusYield:         partyResult.StatusYield,
			StatusYieldDuration: partyResult.StatusYieldDuration,
			StrengthYield:       partyResult.StrengthYield,
			DexterityYield:      partyResult.DexterityYield,
			IntelligenceYield:   partyResult.IntelligenceYield,
			CharismaYield:       partyResult.CharismaYield,
			ItemsYield:          itemsYieldForResponse, // Assign unmarshalled items
			HealthDamage:        partyResult.HealthDamage,
			ResultCreatedAt:     partyResult.CreatedAt,
		}

		partyResponse.Result = resultResponse
	}

	return partyResponse, nil
}

// GetPartyDetails retrieves details of a specific party
func GetPartyDetails(c *gin.Context, db *gorm.DB) {
	// Get party ID from request
	partyIDStr := c.Param("partyId")
	partyID, err := strconv.ParseUint(partyIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidPartyId")})
		return
	}

	// Get party details
	party, err := getPartyDetails(db, uint(partyID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.partyNotFound")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"party": party})
}

// GetPartiesByJobID lists all parties for a specific job
func GetPartiesByJobID(c *gin.Context, db *gorm.DB) {
	// Get job ID from request
	jobID, err := strconv.Atoi(c.Param("job_id"))
	fmt.Println("HEE")
	fmt.Println(c.Param("job_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get parties for this job
	var parties []models.Party
	if err := db.Where("job_id = ?", jobID).Find(&parties).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	// Get party details for each party
	var partyResponses []models.PartyResponse
	for _, party := range parties {
		partyResponse, err := getPartyDetails(db, party.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
			return
		}
		partyResponses = append(partyResponses, partyResponse)
	}

	c.JSON(http.StatusOK, gin.H{"parties": partyResponses})
}

// UpdatePartyMessage updates the message for a party
func UpdatePartyMessage(c *gin.Context, db *gorm.DB) {
	// Get user from context
	user, err := helpers.GetUser(c, db)
	if err != nil {
		// helpers.GetUser already sends a JSON response on error
		return
	}

	// Get party ID from request
	partyID := c.Param("partyId")
	if partyID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.partyIdRequired")})
		return
	}

	// Get message from request body
	var request struct {
		Message string `json:"message" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Check if user is party owner
	var party models.Party
	if err := db.Where("id = ?", partyID).First(&party).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.partyNotFound")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	if party.OwnerID != int(user.ID) {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.onlyPartyOwnerCanUpdateMessage")})
		return
	}

	// Update party message
	if err := db.Model(&models.Party{}).Where("id = ?", partyID).Update("message", request.Message).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.serverError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "party.messageUpdated")})
}

// GetUserCurrentParty finds the current party for a user
func GetMyParty(c *gin.Context, db *gorm.DB) {
	// Get user from context
	user, err := helpers.GetUser(c, db)
	if err != nil {
		// helpers.GetUser already sends a JSON response on error
		return
	}

	// Get party details
	party, err := getPartyDetails(db, uint(user.PartyID))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"party": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"party": party})
}
