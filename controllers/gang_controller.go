package controllers

import (
	"fmt"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"math"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type GangMemberResponse struct {
	UserID        uint   `json:"user_id"`
	Name          string `json:"name"`
	ImgURL        string `json:"img_url"`
	Prestige      float64    `json:"prestige"`
	Role          int    `json:"role"` // 0 for join request, 1 for member, 2 for owner
	LastActiveAgo string `json:"last_active_ago"`
	Level         int    `json:"level"`
	AvatarFrameID uint8 `json:"avatar_frame_id"`
}

func getGangMembers(db *gorm.DB, c *gin.Context, gang models.Gang) []GangMemberResponse {
	var members []GangMemberResponse
	if gang.ID == 0 {
		return members
	}

	var rawMembers []models.User
	db.Model(&models.User{}).Where("gang_id = ?", gang.ID).Find(&rawMembers)
	
	for _, member := range rawMembers {
		role := 1 // member
		if uint64(member.ID) == gang.OwnerID {
			role = 2 // owner
		}
		
		members = append(members, GangMemberResponse{
			UserID:        member.ID,
			Name:          member.Name,
			ImgURL:        member.ImgURL,
			Prestige:      member.Prestige,
			Role:          role,
			LastActiveAgo: helpers.GetTimeAgo(c, member.LastActivity, true),
			Level:         int(member.Level),
			AvatarFrameID: member.AvatarFrameID,
		})
	}
	return members
}

func GetMyGang(c *gin.Context, db *gorm.DB) {
	user, _ := helpers.GetUser(c, db)
 
	var gang models.Gang
	var allGangs []struct {
		models.Gang
		LeaderName string `json:"leader_name"`
	}
	var applications []models.GangApplication

	// Get user's gang
	if err := db.First(&gang, user.GangID).Error; err != nil {
		// Get all gangs with leader names even if user has no gang
		db.Model(&models.Gang{}).
			Select("gangs.*, users.name as leader_name").
			Joins("LEFT JOIN users ON users.id = gangs.owner_id").
			Where("users.last_activity >= ?", time.Now().AddDate(0, 0, -7)).
			Order("total_prestige desc").
			Find(&allGangs)

		c.JSON(http.StatusOK, gin.H{
			"gang":         nil,
			"all_gangs":    allGangs,
			"applications": []models.GangApplication{},
			"members":      []GangMemberResponse{},
		})
		return
	}

	// Get all gangs with leader names
	db.Model(&models.Gang{}).
		Select("gangs.*, users.name as leader_name").
		Joins("LEFT JOIN users ON users.id = gangs.owner_id").
		Where("users.last_activity >= ?", time.Now().AddDate(0, 0, -7)).
		Order("total_prestige desc").
		Find(&allGangs)

	// Get applications for the gang
	db.Where("gang_id = ?", gang.ID).Find(&applications)

	var upgrades []models.GangUpgrade
	db.Where("gang_id = ?", gang.ID).Find(&upgrades)

	helpers.UpdateStoryQuest(db, constants.Story_Quest17_NetworkOfShadows, user.ID)

	members := getGangMembers(db, c, gang)

	c.JSON(http.StatusOK, gin.H{
		"gang":         gang,
		"all_gangs":    allGangs,
		"members":      members,
		"applications": applications,
		"upgrades":     upgrades,
	})
}

func GetGangDetails(c *gin.Context, db *gorm.DB) {
	gangId := c.Param("id")
	
	var gang models.Gang
	if err := db.First(&gang, gangId).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"gang": nil,
		})
		return
	}

	// Fetch members first to calculate prestige manually
	members := getGangMembers(db, c, gang)

	// Calculate total prestige by iterating through members
	var totalPrestige float64 = 0
	for _, member := range members {
		totalPrestige += member.Prestige
	}

	// Save the calculated prestige back to the gang record in the database
	if err := db.Model(&gang).Update("total_prestige", totalPrestige).Error; err != nil {
		// Log the error, but don't necessarily fail the request
		fmt.Printf("Warning: Failed to update total_prestige for gang %d: %v\n", gang.ID, err)
	}

	// Add total prestige to gang object for the response
	gang.TotalPrestige = totalPrestige

	// Get gang upgrades
	var upgrades []models.GangUpgrade
	db.Where("gang_id = ?", gang.ID).Find(&upgrades)

	// Get upgrade data
	upgradeData := constants.GangUpgrades

	// Calculate max upgrade amount
	maxUpgradeAmount := helpers.CalculateMaxUpgradeAmount(upgrades, upgradeData)

	var applications []models.GangApplication
	db.Where("gang_id = ?", gang.ID).Find(&applications)

	c.JSON(http.StatusOK, gin.H{
		"gang":              gang,
		"members":           members,
		"applications":      applications,
		"upgrades":          upgrades,
		"max_upgrade_amount": maxUpgradeAmount,
	})
}

func CreateGang(c *gin.Context, db *gorm.DB) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, _ := helpers.GetUser(c, db)
	if user.GangID != 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": helpers.GetLocalizedMessage(c, "gang.youHaveGang"),
		})
		return
	}

	if user.Money < constants.GANG_CREATION_COST {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf(helpers.GetLocalizedMessage(c, "gang.notEnoughMoney"), constants.GANG_CREATION_COST),
		})
		return
	}

	user.Money -= constants.GANG_CREATION_COST

	gang := models.Gang{Name: req.Name, OwnerID: uint64(user.ID), MemberAmount: 1}
	if err := db.Create(&gang).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}
	user.GangID = gang.ID

	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Recalculate user bonuses since they now have gang benefits
	helpers.CalculateUserBonuses(db, user)

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "gang.created"),
	})
}

func ChangeGangImage(c *gin.Context, db *gorm.DB) {
	var req struct {
		ImgURL string `json:"img_url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, _ := helpers.GetUser(c, db)
	if user.GangID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.noGang")})
		return
	}

	var userBan models.UserBan
		if err := db.Where("user_id = ?", user.ID).First(&userBan).Error; err != nil {
			if err != gorm.ErrRecordNotFound {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}
		}

	if userBan.GangImageBanUntil != nil && userBan.GangImageBanUntil.After(time.Now()) {
		remainingHours := math.Ceil(time.Until(*userBan.GangImageBanUntil).Hours())
		message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "errors.banned"), remainingHours)
		c.JSON(http.StatusForbidden, gin.H{"error": message})
		return
	}

	var gang models.Gang
	if err := db.First(&gang, user.GangID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.notFound")})
		return
	}

	// Check if the user is the gang owner
	if uint64(user.ID) != gang.OwnerID {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.notGangOwner")})
		return
	}

	// Update the gang's image URL
	if err := db.Model(&gang).Update("img_url", req.ImgURL).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "gang.imageUpdated"),
		"gang": gang,
	})
}

func JoinGang(c *gin.Context, db *gorm.DB) {
	var req struct {
		GangID uint64 `json:"gang_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}
	var gang models.Gang
	if err := db.First(&gang, req.GangID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	var gangMemberCount int64
	if err := db.Model(&models.User{}).Where("gang_id = ?", gang.ID).Count(&gangMemberCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if gangMemberCount >= constants.GANG_MAX_MEMBER_AMOUNT {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.isFull")})
		return
	}

	user, _ := helpers.GetUser(c, db)

	if user.GangID != 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.youHaveGang")})
		return
	}

	var existingApplication models.GangApplication
	if err := db.Where("gang_id = ? AND user_id = ?", gang.ID, user.ID).First(&existingApplication).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.applicationExists")})
		return
	}

	application := models.GangApplication{
		GangID: gang.ID,
		UserID: uint64(user.ID),
		Name:   user.Name,
		Level:  uint64(user.Level),
	}

	if err := db.Create(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.applicationFailed")})
		return
	}

	gangOwner, _ := helpers.GetUserByID(uint(gang.OwnerID), db)

	// Send message to gang owner
	title := helpers.GetLocalizedMessageFromUser(gangOwner.Lang, "gang.newApplicationTitle")
	message := fmt.Sprintf(helpers.GetLocalizedMessageFromUser(gangOwner.Lang, "gang.newApplicationMessage"), user.Name, user.Level)
	helpers.SendMessageToUserWithNotification(db, uint(gang.OwnerID), title, message)

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "gang.applicationSubmitted"),
	})
}

func RespondGangApplication(c *gin.Context, db *gorm.DB) {
	var req struct {
		ApplicationID int `json:"application_id" binding:"required"`
		Decision      uint8  `json:"decision" binding:"required"` // 1 = accept, 2 = refuse
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	var application models.GangApplication
	if err := db.First(&application, req.ApplicationID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.applicationNotFound")})
		return
	}

	if req.Decision == 1 {
		// Accept application
		var user models.User
		if err := db.First(&user, application.UserID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Check if user already has a gang
		if user.GangID != 0 {
			// Delete the application and return
			db.Delete(&application)
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.userAlreadyInGang")})
			return
		}

		user.GangID = application.GangID
		if err := db.Save(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Update gang's member amount
		var gang models.Gang
		if err := db.First(&gang, application.GangID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		gang.MemberAmount++
		if err := db.Save(&gang).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Recalculate user bonuses since they now have gang benefits
		helpers.CalculateUserBonuses(db, &user)
	}

	// Remove application either way
	db.Delete(&application)

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "gang.applicationResponded"),
	})
}

func LeaveGang(c *gin.Context, db *gorm.DB) {
	user, _ := helpers.GetUser(c, db)

	if user.GangID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.noGang")})
		return
	}

	var gang models.Gang
	if err := db.First(&gang, user.GangID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "gang.notFound")})
		return
	}

	if uint64(user.ID) == gang.OwnerID {
		// Get all gang members before disbanding for bonus recalculation
		var allGangMembers []models.User
		db.Where("gang_id = ?", gang.ID).Find(&allGangMembers)

		// Disband gang if user is the owner by clearing gang_id of all members
		if err := db.Model(&models.User{}).Where("gang_id = ?", gang.ID).Update("gang_id", 0).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		if err := db.Delete(&gang).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Recalculate bonuses for all former gang members since they lost gang benefits
		for i := range allGangMembers {
			allGangMembers[i].GangID = 0 // Update local copy for bonus calculation
			helpers.CalculateUserBonuses(db, &allGangMembers[i])
		}
	} else {
		// Just leave the gang
		user.GangID = 0
		if err := db.Save(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Update gang's member amount
		gang.MemberAmount--
		if err := db.Save(&gang).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}

		// Recalculate user bonuses since they lost gang benefits
		helpers.CalculateUserBonuses(db, user)
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "gang.leftGang")})
}

func KickMemberFromGang(c *gin.Context, db *gorm.DB) {
	var req struct {
		UserID uint `json:"user_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	requester, _ := helpers.GetUser(c, db)

	// Check if requester has a gang
	if requester.GangID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	var gang models.Gang
	if err := db.First(&gang, requester.GangID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Only owner can kick
	if uint64(requester.ID) != gang.OwnerID {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Fetch target user
	var targetUser models.User
	if err := db.First(&targetUser, req.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Ensure target is in the same gang
	if targetUser.GangID != gang.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Kick member
	targetUser.GangID = 0
	if err := db.Save(&targetUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Update gang's member amount
	gang.MemberAmount--
	if err := db.Save(&gang).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Recalculate kicked user's bonuses since they lost gang benefits
	helpers.CalculateUserBonuses(db, &targetUser)

	title := helpers.GetLocalizedMessageFromUser(targetUser.Lang, "gang.memberKickedMessageTitle")
	message := helpers.GetLocalizedMessageFromUser(targetUser.Lang, "gang.memberKickedMessage")
	helpers.SendMessageToUser(db, targetUser.ID, title, message)

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "gang.memberKicked")})
}

func UpgradeGang(c *gin.Context, db *gorm.DB) {
	var req struct {
		GangUpgradeID uint `json:"gang_upgrade_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}


	user, _ := helpers.GetUser(c, db)

	// Get user's gang
	var gang models.Gang
	if err := db.Where("owner_id = ?", user.ID).First(&gang).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.notGangOwner")})
		return
	}

	// Get current upgrade level
	var currentUpgrade models.GangUpgrade
	if err := db.Where("gang_id = ? AND upgrade_id = ?", gang.ID, req.GangUpgradeID).First(&currentUpgrade).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
			return
		}
		currentUpgrade.Level = 0
	}

	// Check if max level reached
	if currentUpgrade.Level >= uint64(constants.GangUpgrades[req.GangUpgradeID-1].MaxLevel) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.maxLevelReached")})
		return
	}

	// Get upgrade data
	upgradeData := constants.GangUpgrades[req.GangUpgradeID-1]
	nextLevel := currentUpgrade.Level + 1

	// Check if gang has enough money and bounty points
	if float64(gang.Money) < upgradeData.Cost[nextLevel-1] || float64(gang.BountyPoint) < upgradeData.BountyPointCost[nextLevel-1] {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.insufficientResources")})
		return
	}

	// Start transaction
	tx := db.Begin()

	// Update gang resources
	if err := tx.Model(&gang).Updates(map[string]interface{}{
		"money": float64(gang.Money) - upgradeData.Cost[nextLevel-1],
		"bounty_point": float64(gang.BountyPoint) - upgradeData.BountyPointCost[nextLevel-1],
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	// Create or update upgrade
	if currentUpgrade.ID == 0 {
		currentUpgrade = models.GangUpgrade{
			GangID:    gang.ID,
			UpgradeID: uint64(req.GangUpgradeID),
			Level:     nextLevel,
		}
		if err := tx.Create(&currentUpgrade).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
			return
		}
	} else {
		if err := tx.Model(&currentUpgrade).Update("level", nextLevel).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
			return
		}
	}

	tx.Commit()

	// Recalculate bonuses for all gang members since gang upgrades affect them
	var gangMembers []models.User
	if err := db.Where("gang_id = ?", gang.ID).Find(&gangMembers).Error; err == nil {
		for i := range gangMembers {
			helpers.CalculateUserBonuses(db, &gangMembers[i])
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "success.upgradeCompleted"),
		"upgrade": currentUpgrade,
	})
}

func DonateMoneyToGang(c *gin.Context, db *gorm.DB) {
	var req struct {
		Amount uint64 `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, _ := helpers.GetUser(c, db)
	if user.GangID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.notGangOwner")})
		return
	}

	// Check for positive, non-zero amount
	if req.Amount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Check user has enough money
	if user.Money < float64(req.Amount) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.insufficientFunds")})
		return
	}

	var gang models.Gang
	if err := db.First(&gang, user.GangID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Subtract money from user
	if err := helpers.SubtractMoneyFromUser(user, float64(req.Amount), db); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToAddMoney")})
		return
	}

	// Add money to gang
	gang.Money += req.Amount
	if err := db.Save(&gang).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	// Send System Chat Message
	message := fmt.Sprintf("'%s' donated %d money to the gang!", user.Name, req.Amount)
	go helpers.SendSystemMessageToGangChat(db, uint(gang.ID), message)

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "gang.donationSuccess"),
	})
}

func ChangeGangLeader(c *gin.Context, db *gorm.DB) {
	var req struct {
		NewLeaderID uint64 `json:"new_leader_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}
	
	user, _ := helpers.GetUser(c, db)

	var gang models.Gang
	if err := db.First(&gang, user.GangID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Only owner can kick
	if uint64(user.ID) != gang.OwnerID {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Check if new leader is in the gang
	var newLeader models.User
	if err := db.First(&newLeader, req.NewLeaderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Check if new leader is in the gang
	if newLeader.GangID != gang.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}
	
	gang.OwnerID = req.NewLeaderID
	if err := db.Save(&gang).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	title := helpers.GetLocalizedMessageFromUser(newLeader.Lang, "gang.newLeaderTitle")
	message := helpers.GetLocalizedMessageFromUser(newLeader.Lang, "gang.newLeaderMessage")

	helpers.SendMessageToUserWithNotification(db, newLeader.ID, title, message)

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "gang.newLeaderTitle"),
	})
}