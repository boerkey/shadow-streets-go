package controllers

import (
	"net/http"

	"shadow-streets/helpers"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AccountVerified(c *gin.Context) {
	title := c.DefaultQuery("title", "Notification")
	message := c.DefaultQuery("message", "Your action was successful.")

	c.HTML(http.StatusOK, "account_verified.html", gin.H{
		"Title":   title,
		"Message": message,
	})
}

func VerifyEmail(c *gin.Context, db *gorm.DB) {
	token := c.Param("token")

	if token == "" {
		c.HTML(http.StatusBadRequest, "verify_email.html", gin.H{
			"success": false,
			"message": "Missing verification token",
		})
		return
	}

	// Find user by email verification token
	var user models.User
	err := db.Joins("JOIN user_auths ON user_auths.user_id = users.id").
		Where("user_auths.email_verification_token = ?", token).
		Preload("Auth").
		First(&user).Error

	if err != nil {
		c.HTML(http.StatusNotFound, "verify_email.html", gin.H{
			"success": false,
			"message": "Invalid verification token or user not found",
		})
		return
	}


	// Mark email as verified by setting a verified flag or timestamp
	// Assuming we have an EmailVerified field in the UserAuth model
	tx := db.Begin()

	// Update the user's email verification status
	if err := tx.Model(&user.Auth).Updates(map[string]interface{}{
		"email_verified":           true,
		"email_verification_token": "", // Clear the token after use
	}).Error; err != nil {
		tx.Rollback()
		c.HTML(http.StatusInternalServerError, "verify_email.html", gin.H{
			"success": false,
			"message": "Failed to verify email",
		})
		return
	}
	
	// Add 50 shadow coins to the user's account as a reward
	if err := helpers.AddShadowCoinsToUser(&user, 50, tx); err != nil {
		tx.Rollback()
		c.HTML(http.StatusInternalServerError, "verify_email.html", gin.H{
			"success": false,
			"message": "Failed to add reward for email verification",
		})
		return
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		c.HTML(http.StatusInternalServerError, "verify_email.html", gin.H{
			"success": false,
			"message": "Failed to complete verification",
		})
		return
	}

	// Send success response
	c.HTML(http.StatusOK, "verify_email.html", gin.H{
		"success": true,
		"message": "Email verified successfully! You've received 50 shadow coins as a reward. You can now close this page and continue using Shadow Streets.",
	})
}

func Faq(c *gin.Context) {
	c.HTML(http.StatusOK, "faq.html", gin.H{})
}

func Gallery(c *gin.Context) {
	c.HTML(http.StatusOK, "gallery.html", gin.H{})
}

func PrivacyPolicy(c *gin.Context) {
	c.HTML(http.StatusOK, "privacy_policy.html", gin.H{})
}

func Eula(c *gin.Context) {
	c.HTML(http.StatusOK, "eula.html", gin.H{})
}
