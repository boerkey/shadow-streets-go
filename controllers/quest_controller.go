package controllers

import (
	"fmt"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetUserQuests(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	helpers.UpdateDailyQuest(db, constants.DAILY_QUEST_TYPE_LOGIN, user.ID)

	// Story quest logic
	storyQuests, err := helpers.GetAllStoryQuestsForUser(db, user.ID) // Example questId: 1
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	// Daily quest logic
	dailyQuests, err := helpers.GetAllDailyQuestsForUser(db, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	now := time.Now()
	timeUntilResetStr := "00:00"
	
	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		if timeout.DailyQuestsResetAt != nil && now.Before(*timeout.DailyQuestsResetAt) {
			duration := time.Until(*timeout.DailyQuestsResetAt)
			hours := int(duration.Hours())
			minutes := int(duration.Minutes()) % 60
			timeUntilResetStr = fmt.Sprintf("%02d:%02d", hours, minutes)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"story_quests": storyQuests,
		"daily_quests": dailyQuests,
		"time_until_reset": timeUntilResetStr,
	})
}

func ClaimQuestRewards(c *gin.Context, db *gorm.DB) {
	var req struct {
		QuestID   uint  `json:"quest_id"`
		QuestType uint8 `json:"quest_type"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	err = helpers.ClaimQuestReward(db, req.QuestID, req.QuestType, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "quests.questRewardsClaimed")})
}
