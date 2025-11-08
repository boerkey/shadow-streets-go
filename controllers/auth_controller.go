package controllers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthRequest struct {
	Lang     string `json:"lang"`      // Maps the JSON "lang" field
	DeviceID string `json:"device_id"` // Maps the JSON "device_id" field
}

func SilentAuth(c *gin.Context, db *gorm.DB) {
	// Debug: Log the raw request body
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	deviceID := req.DeviceID
	lang := req.Lang

	// Call the helper function and handle both return values
	user, err := helpers.GetFullUserByDeviceID(deviceID, db)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user, err = helpers.CreateUser(deviceID, lang, db, c)
			// ---> Send System Chat Message <--- Use background context
			welcomeMessage := fmt.Sprintf("'%s' joined the game! Welcome aboard!", user.Name)
			go helpers.SendSystemMessageToAllChats(context.Background(), db, welcomeMessage) 
			// ---> End System Chat Message <---
						
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "User creation failed"})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
	}

	// Generate a new login token
	newLoginToken, tokenErr := helpers.GenerateLoginToken()
	if tokenErr != nil {
		log.Println("Error generating login token:", tokenErr)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate login token"})
		return
	}

	// Update the user's auth with the new login token
	user.Auth.LoginToken = newLoginToken
	if err := db.Model(&user.Auth).Update("login_token", newLoginToken).Error; err != nil {
		log.Println("Error updating login token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update login token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user, "login_token": user.Auth.LoginToken})
}

func GetUser(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetFullUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

type LoginRequest struct {
	EmailOrUsername  string `json:"email_or_username" binding:"required_without=GoogleLoginToken"`
	Password         string `json:"password" binding:"required_without=GoogleLoginToken"`
	GoogleLoginToken string `json:"google_login_token" binding:"required_without_all=EmailOrUsername Password"`
}

// Login handles user authentication
func Login(c *gin.Context, db *gorm.DB) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": helpers.GetLocalizedMessage(c, "auth.invalidCredentials"),
		})
		return
	}

	var user models.User

	// Check if the login is via Google token or email/username
	if req.GoogleLoginToken != "" {
		// Use a join so that the google_token column is available in the query.
		err := db.Joins("JOIN user_auths ON user_auths.user_id = users.id").
			Where("user_auths.google_token = ?", req.GoogleLoginToken).
			Preload("Auth"). // Still preload the association if needed
			First(&user).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": helpers.GetLocalizedMessage(c, "auth.googleAuthFailed"),
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": helpers.GetLocalizedMessage(c, "errors.internalServerError"),
			})
			return
		}
	} else {
		// For email/username login, join the auth table so that we can filter on email.
		err := db.Joins("JOIN user_auths ON user_auths.user_id = users.id").
			Where("user_auths.email = ? OR users.name = ?", req.EmailOrUsername, req.EmailOrUsername).
			Preload("Auth"). // Preload the related auth data
			First(&user).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": helpers.GetLocalizedMessage(c, "auth.invalidCredentials"),
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": helpers.GetLocalizedMessage(c, "errors.internalServerError"),
			})
			return
		}

		// Check that the password exists
		if user.Auth.Password == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": helpers.GetLocalizedMessage(c, "auth.invalidCredentials"),
			})
			return
		}

		// Compare the provided password with the stored hash using bcrypt
		if err := bcrypt.CompareHashAndPassword([]byte(user.Auth.Password), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": helpers.GetLocalizedMessage(c, "auth.invalidCredentials"),
			})
			return
		}
	}

	// Clear sensitive data before sending the response
	user.Auth.Password = ""
	c.JSON(http.StatusOK, gin.H{
		"user":        user,
		"login_token": user.Auth.LoginToken,
	})
}

type RegisterRequest struct {
	Username         string `json:"username"`
	Password         string `json:"password"`
	Email            string `json:"email"`
	DeviceID         string `json:"device_id"`
}

func Register(c *gin.Context, db *gorm.DB) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest"), "details": err.Error()})
		return
	}

	// Retrieve user by DeviceID
	user, err := helpers.FindUserByDeviceID(db, req.DeviceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.silentAuthRequired")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.passwordHashFailed")})
		return
	}

	// Update user's email and password
	if err := db.Model(&user.Auth).Updates(map[string]interface{}{
		"email":    req.Email,
		"password": string(hashedPassword),
		"is_registered": true,
	}).Error; err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Update the user's username if provided
	if req.Username != "" {
		if err := db.Model(&user).Update("name", req.Username).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		user.Name = req.Username // Reflect the change in the response
	}

	// Return the user (excluding sensitive data like password)
	user.Auth.Password = ""
	helpers.SendWelcomeMail(db, user)
	c.JSON(http.StatusOK, gin.H{"user": user, "login_token": user.Auth.LoginToken})
}

// Request payload for updating profile picture
type UpdateUserPictureRequest struct {
	ImgURL string `json:"img_url" binding:"required,url"` // Using "img_url"
}

// UpdateUserPicture updates the user's profile picture
func UpdateUserPicture(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var userBan models.UserBan
	if err := db.Where("user_id = ?", user.ID).First(&userBan).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	if userBan.ProfileImageBanUntil != nil && userBan.ProfileImageBanUntil.After(time.Now()) {
		remainingHours := math.Ceil(time.Until(*userBan.ProfileImageBanUntil).Hours())
		message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "errors.banned"), remainingHours)
		c.JSON(http.StatusForbidden, gin.H{"error": message})
		return
	}

	// Parse JSON request body
	var req UpdateUserPictureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Invalid request data: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}

	// Update user picture
	user.ImgURL = req.ImgURL
	if err := db.Save(&user).Error; err != nil {
		log.Printf("Failed to update profile picture for user %d: %v", user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "updateFailed")})
		return
	}

	// Success response
	c.JSON(http.StatusOK, gin.H{
		"message":         helpers.GetLocalizedMessage(c, "profilePictureUpdated"),
		"profile_picture": user.ImgURL,
	})
}

// UpdateInformation updates the user's username and email
func UpdateInformation(c *gin.Context, db *gorm.DB) {
	type RequestBody struct {
		Username string `json:"username"`
		Email    string `json:"email"`
	}

	var req RequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}

	// Get the user from context (middleware already extracted it)
	user, _ := helpers.GetUser(c, db)

	// Ensure Auth relationship is loaded (prevents creating a new UserAuth)
	if err := db.Preload("Auth").First(&user, user.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbRelationError")})
		return
	}

	// Check if name or email actually changed
	if user.Name == req.Username && user.Auth.Email == req.Email {
		c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "auth.updateSuccess")})
		return
	}

	// Check for duplicate username
	if req.Username != user.Name {
		var existingUser models.User
		if err := db.Where("name = ?", req.Username).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.usernameIsTaken")})
			return
		}

		var userBan models.UserBan
		if err := db.Where("user_id = ?", user.ID).First(&userBan).Error; err != nil {
			if err != gorm.ErrRecordNotFound {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
				return
			}
		}

		if userBan.NicknameBanUntil != nil && userBan.NicknameBanUntil.After(time.Now()) {
			remainingHours := math.Ceil(time.Until(*userBan.NicknameBanUntil).Hours())
			message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "errors.banned"), remainingHours)
			c.JSON(http.StatusForbidden, gin.H{"error": message})
			return
		}
	}

	// Check for duplicate email
	if req.Email != user.Auth.Email {
		var existingAuth models.UserAuth
		if err := db.Where("email = ?", req.Email).First(&existingAuth).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.emailIsTaken")})
			return
		}
	}

	// Update user fields
	user.Name = req.Username
	if err := db.Model(&user).Update("name", req.Username).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.dbUpdateError")})
		return
	}

	// Update userAuth fields
	if err := db.Model(&user.Auth).Update("email", req.Email).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.dbUpdateError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "auth.updateSuccess")})
}

// ChangePassword updates the user's password
func ChangePassword(c *gin.Context, db *gorm.DB) {
	type RequestBody struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}

	var req RequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}

	// Get the user from context (middleware already extracted it)
	user, _ := helpers.GetUser(c, db)

	// Ensure Auth relationship is loaded (prevents issues with empty passwords)
	if err := db.Preload("Auth").First(&user, user.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// If the user has a password set, verify the old password
	if user.Auth.Password != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(user.Auth.Password), []byte(req.OldPassword)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.incorrectOldPassword")})
			return
		}
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.passwordUpdateFailed")})
		return
	}

	// Update password securely
	if err := db.Model(&user.Auth).Update("password", string(hashedPassword)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.dbUpdateError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "auth.passwordUpdateSuccess")})
}

func SavePushNotificationID(c *gin.Context, db *gorm.DB) {
	type RequestBody struct {
		PushNotificationID string `json:"push_notification_id"`
	}

	var requestBody RequestBody
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Get current user from session
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Update user's push notification ID
	result := db.Model(&models.User{}).
		Where("id = ?", user.ID).
		Update("push_notification_id", requestBody.PushNotificationID)
	
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update push notification ID"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Push notification ID updated successfully"})
}

func ResetPassword(c *gin.Context, db *gorm.DB) {
	type RequestBody struct {
		Email string `json:"email"`
	}

	var req RequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "invalidRequest")})
		return
	}
	
	var user models.User
	// Find the user by email, preloading the Auth relation
	if err := db.Joins("Auth").First(&user, "email = ?", req.Email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "auth.userNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "databaseError")})
		}
		return
	}

	// Send the password reset email
	if err := helpers.PasswordResetMail(db, &user); err != nil {
		// Log the internal error for debugging
		log.Printf("Failed to send password reset email: %v", err) 
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "auth.passwordResetEmailSent")})
}

func GetUserBans(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	var userBan models.UserBan
	if err := db.Where("user_id = ?", user.ID).First(&userBan).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Return empty bans if no ban record exists
			c.JSON(http.StatusOK, gin.H{
				"bans": map[string]int{
					"nickname":     0,
					"profile_image": 0,
					"communication": 0,
					"gang_image":    0,
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Calculate remaining time in minutes for each ban type
	bans := map[string]int{
		"nickname":      0,
		"profile_image": 0,
		"communication": 0,
		"gang_image":    0,
	}

	now := time.Now()

	if userBan.NicknameBanUntil != nil && userBan.NicknameBanUntil.After(now) {
		bans["nickname"] = int(math.Ceil(userBan.NicknameBanUntil.Sub(now).Minutes()))
	}

	if userBan.ProfileImageBanUntil != nil && userBan.ProfileImageBanUntil.After(now) {
		bans["profile_image"] = int(math.Ceil(userBan.ProfileImageBanUntil.Sub(now).Minutes()))
	}

	if userBan.CommunicationBanUntil != nil && userBan.CommunicationBanUntil.After(now) {
		bans["communication"] = int(math.Ceil(userBan.CommunicationBanUntil.Sub(now).Minutes()))
	}

	if userBan.GangImageBanUntil != nil && userBan.GangImageBanUntil.After(now) {
		bans["gang_image"] = int(math.Ceil(userBan.GangImageBanUntil.Sub(now).Minutes()))
	}

	c.JSON(http.StatusOK, gin.H{"bans": bans})
}

func DeleteMyAccount(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	// Schedule account for deletion in 14 days
	willBeDeletedAt := time.Now().AddDate(0, 0, 14)
	
	// Update userAuth directly by user_id to avoid duplicate records
	if err := db.Model(&models.UserAuth{}).Where("user_id = ?", user.ID).Update("will_be_deleted_at", willBeDeletedAt).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "auth.accountDeletionScheduled")})
}

func SaveMarketingInfo(c *gin.Context, db *gorm.DB) {
	var req struct {
		OS     string `json:"os"`
		UserID uint   `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	var info models.UserMarketingInfo
	result := db.Where("user_id = ?", req.UserID).First(&info)
	if result.Error == gorm.ErrRecordNotFound {
		info = models.UserMarketingInfo{
			OS:     req.OS,
			UserID: req.UserID,
		}
		if err := db.Create(&info).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save marketing info"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Marketing info saved (if new)"})
}
func GetBotRestriction(c *gin.Context, db *gorm.DB) {
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return
	}
	restricted := helpers.IsUserBotRestricted(db, user.ID)
	c.JSON(http.StatusOK, gin.H{"restricted": restricted})
}