package controllers

import (
	"net/http"
	"time"

	"gorm.io/gorm"

	"shadow-streets/helpers"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
)

func GetUserTimeout(c *gin.Context, db *gorm.DB) {
	user, _ := helpers.GetUser(c, db)

	var timeout models.UserTimeout
	if err := db.Where("user_id = ?", user.ID).First(&timeout).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"relocation_cooldown_seconds": 0,
		})
		return
	}

	now := time.Now()
	secondsRemaining := int64(0)
	
	if timeout.RelocationCooldown != nil {
		cooldownTime := *timeout.RelocationCooldown
		remaining := cooldownTime.Sub(now).Seconds()
		if remaining > 0 {
			secondsRemaining = int64(remaining)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"relocation_cooldown_seconds": secondsRemaining,
	})
}
