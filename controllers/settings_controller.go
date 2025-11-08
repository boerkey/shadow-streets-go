package controllers

import (
	"fmt"
	"net/http"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UpdateUserLang(c *gin.Context, db *gorm.DB) {
	var req struct {
		Lang string `json:"lang" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}
	userID := user.ID

	// Start a transaction to ensure all language updates succeed or fail together
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. Update language in Users table
	if err := tx.Model(&models.User{}).Where("id = ?", userID).Update("lang", req.Lang).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}

	// 2. Update story quests with localized names and descriptions
	storyQuests := helpers.GetAllStoryQuests(c)
	for _, quest := range storyQuests {
		if err := tx.Model(&models.UserStoryQuest{}).
			Where("user_id = ? AND quest_id = ?", userID, quest.QuestID).
				Updates(map[string]interface{}{
					"name":        helpers.GetLocalizedMessageFromUser(req.Lang, fmt.Sprintf("story_quest.%d.name", quest.QuestID)),
					"description": helpers.GetLocalizedMessageFromUser(req.Lang, fmt.Sprintf("story_quest.%d.description", quest.QuestID)),
			}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
			return
		}
	}

	// 3. Update daily quests with localized names and descriptions
	dailyQuests, err := helpers.GetAllDailyQuestsForUser(tx, userID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}
	
	// Update each daily quest
	for _, quest := range dailyQuests {
		if err := tx.Model(&models.UserDailyQuest{}).
			Where("user_id = ? AND type = ?", userID, quest.Type).
			Updates(map[string]interface{}{
				"name":        helpers.GetLocalizedMessageFromUser(req.Lang, fmt.Sprintf("daily_quest.%d.name", quest.Type)),
				"description": helpers.GetLocalizedMessageFromUser(req.Lang, fmt.Sprintf("daily_quest.%d.description", quest.Type)),
			}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
			return
		}
	}

	// 4. Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "success.languageUpdated")})
}

func UpdateAutoEat(c *gin.Context, db *gorm.DB) {
	var req struct {
		AutoEat uint `json:"auto_eat"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "s")})
		return
	}

	userID := c.GetHeader("uid")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.missingUserID")})
		return
	}

	// Ensure AutoEat is either 0 or a positive number
	if req.AutoEat < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.invalidAutoEatValue")})
		return
	}

	// Update AutoEat in UserSettings table
	if err := db.Model(&models.UserSetting{}).Where("user_id = ?", userID).Update("auto_eat", req.AutoEat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func UpdateAutoHeal(c *gin.Context, db *gorm.DB) {
	var req struct {
		AutoHeal uint8 `json:"auto_heal"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}
	userID := user.ID
	
	// Update AutoHeal in UserSettings table
	if err := db.Model(&models.UserSetting{}).Where("user_id = ?", userID).Update("auto_heal", req.AutoHeal).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func getMaxAutoJobAmount(level uint) uint {
	maxAutoJobAmount := 1 + level / 10
	if maxAutoJobAmount > 5 {
		maxAutoJobAmount = 5
	}
	return maxAutoJobAmount
}

func GetUserSettings(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}
	userID := user.ID

	var settings models.UserSetting
	if err := db.Where("user_id = ?", userID).First(&settings).Error; err != nil && err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "error.dataNotFound")})
		return
	}

	maxAutoJobAmount := getMaxAutoJobAmount(uint(user.Level))
	country := helpers.GetUserCountry(db, userID)

	c.JSON(http.StatusOK, gin.H{"settings": settings, "max_auto_job_amount": maxAutoJobAmount, "country": country})
}

func UpdateAutoJob(c *gin.Context, db *gorm.DB) {
	var req struct {
		AutoJobID uint8 `json:"auto_job_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}
	userID := user.ID
	
	// Update AutoJob in UserSettings table
	if err := db.Model(&models.UserSetting{}).Where("user_id = ?", userID).Update("auto_job_id", req.AutoJobID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}

	message := helpers.GetLocalizedMessage(c, "settings.autoJobUpdated")
	if req.AutoJobID == 0 {
		message = helpers.GetLocalizedMessage(c, "settings.deselectedSuccessfully")
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}

func UpdateAutoJobAmount(c *gin.Context, db *gorm.DB) {
	var req struct {
		AutoJobAmount uint8 `json:"auto_job_amount"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}
	userID := user.ID

	
	maxAutoJobAmount := getMaxAutoJobAmount(uint(user.Level))
	if req.AutoJobAmount > uint8(maxAutoJobAmount) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.invalidAutoJobAmount")})
		return
	}

	// Update AutoJobAmount in UserSettings table
	if err := db.Model(&models.UserSetting{}).Where("user_id = ?", userID).Update("auto_job_amount", req.AutoJobAmount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "settings.autoJobAmountUpdated")})
}

func UpdateAutoPartyJob(c *gin.Context, db *gorm.DB) {
	var req struct {
		AutoPartyJobID uint8 `json:"auto_party_job_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "error.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}
	userID := user.ID

	// Update AutoPartyJob in UserSettings table
	if err := db.Model(&models.UserSetting{}).Where("user_id = ?", userID).Update("auto_party_job_id", req.AutoPartyJobID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.updateFailed")})
		return
	}

	message := helpers.GetLocalizedMessage(c, "settings.autoPartyJobUpdated")
	if req.AutoPartyJobID == 0 {
		message = helpers.GetLocalizedMessage(c, "settings.deselectedSuccessfully")
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}