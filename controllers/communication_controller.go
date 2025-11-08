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

func GetMessages(c *gin.Context, db *gorm.DB) {
	user, _ := helpers.GetUser(c, db)

	var messages []models.UserMessage
	db.Where("user_id = ?", user.ID).
		Order("created_at DESC").
		Find(&messages)

	// Add time_ago to each message
	for i := range messages {
		messages[i].TimeAgo = helpers.GetTimeAgo(c, messages[i].CreatedAt, false)
	}
	
	// Mark all messages as read
	if len(messages) > 0 {
		if err := db.Model(&models.UserMessage{}).Where("user_id = ? AND is_read = ?", user.ID, false).Update("is_read", true).Error; err != nil {
			fmt.Printf("Error marking messages as read: %v\n", err)
		}
		
		// Update is_read status for response
		for i := range messages {
			messages[i].IsRead = true
		}
	}

	helpers.UpdateStoryQuest(db, constants.Story_Quest7_CheckChat, user.ID)

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
	})
}

func DeleteMessage(c *gin.Context, db *gorm.DB) {
	user, _ := helpers.GetUser(c, db)

	var message models.UserMessage
	db.Where("id = ? AND user_id = ?", c.Param("id"), user.ID).First(&message)
	
	if message.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Message not found"})
		return
	}

	db.Delete(&message)
}	

func ReadMessage(c *gin.Context, db *gorm.DB) {
	user, _ := helpers.GetUser(c, db)

	var message models.UserMessage
	db.Where("id = ? AND user_id = ?", c.Param("id"), user.ID).First(&message)

	if message.ID == 0  {
		c.JSON(http.StatusNotFound, gin.H{"error": "Message not found"})
		return
	}	

	message.IsRead = true
	db.Save(&message)

	c.JSON(http.StatusOK, gin.H{
		"message": message,
	})
}

func ApplyBotRestriction(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)

	if err != nil {
		return
	}

	now := time.Now()
	var timeout models.UserTimeout
	db.Where("user_id = ?", user.ID).First(&timeout)

	cooldownTime := now.Add(time.Hour * 4)
	user.Status = constants.USER_STATUS_BOT_RESTRICTED
	user.StatusBlockUntil = &cooldownTime
	db.Save(&user)

	c.JSON(http.StatusOK, gin.H{
		"message": "User access restricted to jobs",
	})
}