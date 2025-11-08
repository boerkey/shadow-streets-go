package controllers

import (
	"net/http"
	"time"

	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetDistrictDetails(c *gin.Context, db *gorm.DB) {
	var req struct {
		DistrictID uint `json:"district_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Validate DistrictID
	var targetStreet *models.StreetData
	for _, street := range constants.Streets {
		if street.ID == req.DistrictID {
			targetStreet = &street
			break
		}
	}

	if targetStreet == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "district.notFound")})
		return
	}

	// Fetch active users in the district (excluding bots)
	fortyEightHoursAgo := time.Now().Add(-48 * time.Hour)
	var activeUsers []models.User

	if err := db.Where("location_x = ? AND location_y = ? AND last_activity > ? AND role != ? AND role != ?", 
					 		targetStreet.LocationX, targetStreet.LocationY, fortyEightHoursAgo, constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT).
				 Find(&activeUsers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	// Prepare response data
	responseData := []gin.H{}
	for _, user := range activeUsers {
		responseData = append(responseData, gin.H{
			"id": user.ID,
			"name": user.Name,
			"level": user.Level,
			"gang_id": user.GangID,
			"last_activity": user.LastActivity,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"district_id": req.DistrictID,
		"active_member_count": len(activeUsers),
		"active_members": responseData,
	})
}

func ChangeDistrict(c *gin.Context, db *gorm.DB) {
	user, _ := helpers.GetUser(c, db)

	var req struct {
		LocationX int8 `json:"location_x"`
		LocationY int8 `json:"location_y"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.relocation.invalidRequest")})
		return
	}

	var timeout models.UserTimeout
	if err := db.Where("user_id = ?", user.ID).First(&timeout).Error; err == nil {
		if timeout.RelocationCooldown != nil && time.Now().Before(*timeout.RelocationCooldown) {
			c.JSON(http.StatusOK, gin.H{
				"message":      helpers.GetLocalizedMessage(c, "relocation.cooldownActive"),
				"cooldown_end": timeout.RelocationCooldown,
			})
			return
		}
	}

	if err := db.Model(&user).Updates(models.User{
		LocationX: req.LocationX,
		LocationY: req.LocationY,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if err := db.Where("user_id = ?", user.ID).First(&timeout).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			cooldownTime := time.Now().Add(time.Minute * constants.RELOCATION_COOLDOWN)
			timeout = models.UserTimeout{
				UserID:             user.ID,
				RelocationCooldown: &cooldownTime,
			}
			db.Create(&timeout)
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
			return
		}
	} else {
		cooldownTime := time.Now().Add(time.Minute * constants.RELOCATION_COOLDOWN)
		timeout.RelocationCooldown = &cooldownTime
		db.Save(&timeout)
	}

	helpers.UpdateDailyQuest(db, constants.DAILY_QUEST_TYPE_TRAVEL, user.ID)
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "relocation.success")})
}

func GetDistrictFightPhase(c *gin.Context, db *gorm.DB) {
	var currentPhase models.DistrictFightPhase
	var userDistrictTarget *models.DistrictFightTarget // Use a pointer to handle not found case
	isGangOwner := false

	// Define a new struct for detailed district owner information
	type DistrictOwnerDetails struct {
		models.DistrictOwner
		OwnerGangName string `json:"owner_gang_name"`
		OwnerGangImgURL string `json:"owner_gang_img_url"`
	}
	var detailedDistrictOwners []DistrictOwnerDetails

	// Attempt to get the current user and check gang ownership
	user, err := helpers.GetUser(c, db)
	if err == nil && user.GangID != 0 {
		var gang models.Gang
		if errDb := db.First(&gang, user.GangID).Error; errDb == nil { // Renamed err to errDb to avoid conflict
			if gang.OwnerID == uint64(user.ID) {
				isGangOwner = true
			}
		}
		// If gang not found or other error, isGangOwner remains false, which is acceptable

		// Fetch user's gang's district fight target
		var target models.DistrictFightTarget
		if errDbTarget := db.Where("gang_id = ?", user.GangID).First(&target).Error; errDbTarget == nil {
			userDistrictTarget = &target
		} else if !errors.Is(errDbTarget, gorm.ErrRecordNotFound) {
			// Log error if it's not ErrRecordNotFound, but don't fail the request
			// c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
			// return
		}
	}
	// If user not found (err != nil), isGangOwner remains false and userDistrictTarget will be nil

	err = db.Order("created_at desc").First(&currentPhase).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If no phase record is found, default to PREPARING phase
			// No specific NextPhaseAt, so seconds will be 0
			c.JSON(http.StatusOK, gin.H{
				"phase":                   constants.DISTRICT_FIGHT_PHASE_PREPARING,
				"next_phase_at":           nil,
				"next_phase_at_as_seconds": 0,
				"current_server_time":     time.Now(),
				"district_owners":         detailedDistrictOwners, // Will be empty []DistrictOwnerDetails
				"is_gang_owner":           isGangOwner,
				"user_gang_district_target":    userDistrictTarget,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	// Calculate remaining seconds until next phase
	var remainingSeconds int64
	if !currentPhase.NextPhaseAt.IsZero() { // Check if NextPhaseAt is set
		remainingDuration := time.Until(currentPhase.NextPhaseAt) // No indirection needed
		if remainingDuration > 0 {
			remainingSeconds = int64(remainingDuration.Seconds())
		} else {
			remainingSeconds = 0 // Phase has passed or is current
		}
	} else {
		remainingSeconds = 0 // No next phase defined
	}

	// Fetch detailed district owners
	if err := db.Table("district_owners").
		Select("district_owners.*, gangs.name as owner_gang_name, gangs.img_url as owner_gang_img_url").
		Joins("left join gangs on gangs.id = district_owners.owner_gang_id").
		Where("district_owners.owning_ends_at > ?", time.Now()).
		Scan(&detailedDistrictOwners).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
			return
		}
		// If no owners found, detailedDistrictOwners will remain an empty slice, which is fine.
	}

	c.JSON(http.StatusOK, gin.H{
		"phase":                   currentPhase.Phase,
		"next_phase_at":           currentPhase.NextPhaseAt,
		"next_phase_at_as_seconds": remainingSeconds,
		"current_server_time":     time.Now(),
		"district_owners":         detailedDistrictOwners,
		"is_gang_owner":           isGangOwner,
		"user_gang_district_target":    userDistrictTarget,
	})
}

func CreateOrUpdateTargetDistrict(c *gin.Context, db *gorm.DB) {
	var req struct {
		DistrictID uint `json:"district_id" binding:"required"`
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// 1. Validate User's Gang Status & Ownership
	if user.GangID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.noGang")})
		return
	}

	var gang models.Gang
	if err := db.First(&gang, user.GangID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.notFound")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	if gang.OwnerID != uint64(user.ID) { // Ensure types match for comparison
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.youAreNotOwner")})
		return
	}

	// 2. Check Current Fight Phase
	var currentPhase models.DistrictFightPhase
	if err := db.Order("created_at desc").First(&currentPhase).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If no phase record, assume it's not preparing phase or system not initialized for fights
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "districtFight.notInPreparationPhase")}) // Add this new lang key
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	if currentPhase.Phase != constants.DISTRICT_FIGHT_PHASE_PREPARING {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "districtFight.notInPreparationPhase")})
		return
	}

	// 3. Validate DistrictID
	isValidDistrict := false
	for _, street := range constants.Streets {
		if street.ID == req.DistrictID {
			isValidDistrict = true
			break
		}
	}
	if !isValidDistrict {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "districtFight.invalidDistrict")}) // Add this new lang key
		return
	}

	// 4. Create or Update Target
	var districtTarget models.DistrictFightTarget
	err = db.Where("gang_id = ?", user.GangID).First(&districtTarget).Error

	messageKey := "districtFight.targetSet"

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		// Real DB error other than not found
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Target not found, create new
		districtTarget = models.DistrictFightTarget{
			GangID:     uint(user.GangID), // Ensure type matches model field if it's uint
			DistrictID: req.DistrictID,
		}
		if errCreate := db.Create(&districtTarget).Error; errCreate != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
			return
		}
	} else {
		// Target found, update it
		if districtTarget.DistrictID == req.DistrictID {
			// No change needed, but still send a success message perhaps?
			messageKey = "districtFight.targetAlreadySetToThis"
		} else {
			districtTarget.DistrictID = req.DistrictID
			if errUpdate := db.Save(&districtTarget).Error; errUpdate != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
				return
			}
			messageKey = "districtFight.targetUpdated"
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, messageKey)})
}

func GetGangsByTargetDistrict(c *gin.Context, db *gorm.DB) {
	var req struct {
		DistrictID uint `json:"district_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Validate DistrictID
	isValidDistrict := false
	for _, street := range constants.Streets {
		if street.ID == req.DistrictID {
			isValidDistrict = true
			break
		}
	}
	if !isValidDistrict {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "district.notFound")})
		return
	}

	// Fetch DistrictFightTargets for the given DistrictID
	var fightTargets []models.DistrictFightTarget
	if err := db.Where("district_id = ?", req.DistrictID).Find(&fightTargets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	if len(fightTargets) == 0 {
		c.JSON(http.StatusOK, gin.H{"gangs": []interface{}{}}) // Return empty array if no targets
		return
	}

	// Extract GangIDs
	gangIDs := make([]uint, len(fightTargets))
	for i, target := range fightTargets {
		gangIDs[i] = target.GangID
	}

	// Fetch Gangs based on GangIDs
	var gangs []models.Gang
	if err := db.Where("id IN ?", gangIDs).Find(&gangs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "error.serverError")})
		return
	}

	// Define response structures
	type MemberFightDetails struct {
		UserID       uint    `json:"user_id"`
		MemberName   string  `json:"member_name"`
		MemberImgURL string  `json:"member_img_url"`
		Points       uint16  `json:"point"`
		Contribution float64 `json:"contribution"` // Percentage
	}

	type GangWithMembersResponse struct {
		models.Gang
		Members     []MemberFightDetails `json:"members"`
		TotalPoints uint64               `json:"total_points"` // Total points of the gang in this district
	}

	var responseGangs []GangWithMembersResponse

	for _, gang := range gangs {
		var districtFights []models.DistrictFight
		// Fetch all fight records for this gang in this district
		if err := db.Where("gang_id = ?", gang.ID).Find(&districtFights).Error; err != nil {
			// Log error or handle, but continue for other gangs
			// Consider logging: log.Printf("Error fetching district fights for gang %d: %v", gang.ID, err)
			continue
		}

		gangTotalPointsInDistrict := uint64(0)
		participatingUserIDs := []uint{}
		memberFightPoints := make(map[uint]uint16) // UserID -> Points

		for _, fight := range districtFights {
			if fight.Points > 0 {
				gangTotalPointsInDistrict += uint64(fight.Points)
				memberFightPoints[fight.UserID] += fight.Points // Accumulate points for the user
				// Add UserID only if not already present to avoid duplicates if a user somehow has multiple DistrictFight entries (should not happen with current logic)
				isAlreadyAdded := false
				for _, uid := range participatingUserIDs {
					if uid == fight.UserID {
						isAlreadyAdded = true
						break
					}
				}
				if !isAlreadyAdded {
					participatingUserIDs = append(participatingUserIDs, fight.UserID)
				}
			}
		}

		var memberDetailsList []MemberFightDetails
		if len(participatingUserIDs) > 0 {
			var participatingUsers []models.User
			if err := db.Where("id IN ?", participatingUserIDs).Find(&participatingUsers).Error; err != nil {
				// Log error or handle
				// Consider logging: log.Printf("Error fetching participating users for gang %d: %v", gang.ID, err)
				// Continue to process other gangs, this gang will have an empty members list
			} else {
				participatingUserMap := make(map[uint]models.User)
				for _, u := range participatingUsers {
					participatingUserMap[u.ID] = u
				}

				for _, userID := range participatingUserIDs { 
					user, ok := participatingUserMap[userID]
					points, pointsOk := memberFightPoints[userID]
					
					if ok && pointsOk && points > 0 { // Double check points > 0 here
						contribution := 0.0
						if gangTotalPointsInDistrict > 0 { // Avoid division by zero
							contribution = (float64(points) / float64(gangTotalPointsInDistrict)) * 100
						}
						memberDetailsList = append(memberDetailsList, MemberFightDetails{
							UserID:       user.ID,
							MemberName:   user.Name,
							MemberImgURL: user.ImgURL,
							Points:       points,
							Contribution: contribution,
						})
					}
				}
			}
		}

		responseGangs = append(responseGangs, GangWithMembersResponse{
			Gang:        gang,
			Members:     memberDetailsList, // Will be empty if no one scored or error fetching users
			TotalPoints: gangTotalPointsInDistrict,
		})
	}

	c.JSON(http.StatusOK, gin.H{"gangs": responseGangs})
}
