package controllers

import (
	"fmt"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"strconv" // Import strconv for string-to-uint conversion

	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetUserProfile retrieves user profile, full gang details, and statistics
func GetUserProfile(c *gin.Context, db *gorm.DB) {
	userIDStr := c.Query("user_id") // Get user ID from query params

	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.missingUserID")})
		return
	}

	// Convert userID to uint
	userID64, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidUserID")})
		return
	}
	userID := uint(userID64) // Convert uint64 to uint

	// Fetch user
	user, err := helpers.GetUserByID(userID, db)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}

	// Fetch gang details (if user has a gang)
	var gang *models.Gang
	if user.GangID > 0 {
		gang, err = fetchGang(db, user.GangID)
		if err != nil {
			gang = nil // Gang not found, return empty
		}
	}

	// Fetch user statistics
	stats, err := fetchUserStatistics(db, user.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dataNotFound")})
		return
	}

	// Calculate user rank by prestige
	var rank int64
	if err := db.Model(&models.User{}).Where("prestige > ?", user.Prestige).Count(&rank).Error; err != nil {
		log.Printf("Error calculating rank for UserID %d: %v", userID, err)
		// Default to 0 or handle error appropriately if rank is critical
		rank = 0 
	} else {
		rank++ // Increment count to get 1-based rank
	}

	country := helpers.GetUserCountry(db, user.ID)

	// Return combined user profile
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"name":     user.Name,
			"prestige": user.Prestige,
			"level":    user.Level,
			"gang":     gang,
			"img_url":  user.ImgURL,
			"bounty_level": user.BountyLevel,
			"lang": user.Lang,
			"last_activity_ago": helpers.GetTimeAgo(c, user.LastActivity, true),
			"avatar_frame_id": user.AvatarFrameID,
			"rank": rank,
			"country": country,
		},
		"stats": stats,
	})
}

// fetchGang retrieves the full gang details by ID
func fetchGang(db *gorm.DB, gangID uint64) (*models.Gang, error) {
	var gang models.Gang
	if err := db.First(&gang, "id = ?", gangID).Error; err != nil {
		return nil, err
	}
	return &gang, nil
}

// fetchUserStatistics retrieves the user statistics
func fetchUserStatistics(db *gorm.DB, userID uint) (*models.UserStatistic, error) {
	var stats models.UserStatistic
	if err := db.Where("user_id = ?", userID).First(&stats).Error; err != nil {
		return nil, err
	}
	return &stats, nil
}

// UserRankingResponse represents the structure of user rankings response
type UserRankingResponse struct {
	ID         uint    `json:"id"`
	Name       string  `json:"name"`
	Lang       string  `json:"lang"`
	Level      uint16  `json:"level"`
	Prestige   float64 `json:"prestige"`
	ImgURL     string  `json:"img_url"`
	GangImgURL string  `json:"gang_img_url,omitempty"` // Omit if empty
	AvatarFrameID uint8 `json:"avatar_frame_id"`
	Country      string `json:"country"`
	GuardCount   int    `json:"guard_count,omitempty"` // For guard rankings
}

// GuardRankingResponse represents the structure of guard rankings response
type GuardRankingResponse struct {
	ID         uint    `json:"id"`
	UserID     uint    `json:"user_id"`
	Name       string  `json:"name"`
	Level      uint16  `json:"level"`
	ImgURL     string  `json:"img_url"`
	OwnerName  string  `json:"owner_name"`
	Country    string  `json:"country"`
}

// GetUserRankings retrieves user rankings based on filters
func GetUserRankings(c *gin.Context, db *gorm.DB) {
	// Get filter parameters
	orderBy := c.DefaultQuery("orderBy", "prestige") // Default order by prestige
	lang := c.Query("lang")                          // Optional filter by language
	userIDStr := c.Query("userID")                   // Optional: Include current user if exists

	fmt.Println("orderBy", orderBy)

	// Handle guard rankings separately
	if orderBy == "guard_rank" {
		getGuardRankings(c, db, lang, userIDStr)
		return
	}

	var users []models.User
	query := db.Table("users").Select("id, name, level, prestige, img_url, gang_id, lang, avatar_frame_id")

	// Exclude bots from rankings
	query = query.Where("role != ? AND role != ?", constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT)

	// Apply filtering by language if provided
	if orderBy == "lang" {
		query = query.Where("lang = ?", lang)
	}

	// Order by the requested criteria
	switch orderBy {
	case "level":
		query = query.Order("level DESC")
	default: // prestige
		query = query.Order("prestige DESC")
	}

	// Get the top 100 users
	if err := query.Limit(100).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Process rankings response
	rankings := buildUserRankingResponse(db, users)

	// If userID is provided, check if the current user is outside the top 100
	if userIDStr != "" {
		userID, err := strconv.ParseUint(userIDStr, 10, 32)
		if err == nil {
			currentUser, _ := fetchUserWithRanking(db, uint(userID), orderBy, lang)
			if currentUser != nil && !isUserInList(users, currentUser.ID) {
				rankings = append(rankings, buildSingleUserRankingResponse(db, *currentUser))
			}
		}
	}

	// Return rankings
	c.JSON(http.StatusOK, gin.H{"rankings": rankings})
}

// getGuardRankings handles guard-specific rankings
func getGuardRankings(c *gin.Context, db *gorm.DB, lang, userIDStr string) {
	var guards []models.UserGuard
	
	// Query guards with user information
	query := db.Table("user_guards").
		Select("user_guards.id, user_guards.user_id, user_guards.name, user_guards.level, user_guards.img_url").
		Joins("LEFT JOIN users ON user_guards.user_id = users.id").
		Where("users.role != ? AND users.role != ?", constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT) // Exclude guards owned by bots

	// Apply language filter if provided
	if lang != "" {
		query = query.Where("users.lang = ?", lang)
	}

	// Order by guard level descending
	query = query.Order("user_guards.level DESC")

	// Get the top 100 guards
	if err := query.Limit(100).Find(&guards).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Process guard rankings response
	rankings := buildGuardRankingResponse(db, guards)

	// If userID is provided, include current user's guards if they're outside top 100
	if userIDStr != "" {
		userID, err := strconv.ParseUint(userIDStr, 10, 32)
		if err == nil {
			userGuards, _ := fetchUserGuards(db, uint(userID))
			for _, guard := range userGuards {
				if !isGuardInList(guards, guard.ID) {
					rankings = append(rankings, buildSingleGuardRankingResponse(db, guard))
				}
			}
		}
	}

	// Return guard rankings
	c.JSON(http.StatusOK, gin.H{"rankings": rankings})
}

// buildUserRankingResponse converts User models to the required response format
func buildUserRankingResponse(db *gorm.DB, users []models.User) []UserRankingResponse {
	var rankings []UserRankingResponse
	for _, user := range users {
		rankings = append(rankings, buildSingleUserRankingResponse(db, user))
	}
	return rankings
}

// buildSingleUserRankingResponse processes a single user's data
func buildSingleUserRankingResponse(db *gorm.DB, user models.User) UserRankingResponse {
	gangImgURL := ""
	if user.GangID > 0 {
		gangImgURL = fetchGangImgURL(db, user.GangID)
	}

	country := helpers.GetUserCountry(db, user.ID)

	// Get guard count for this user
	guardCount := fetchUserGuardCount(db, user.ID)

	return UserRankingResponse{
		ID:         user.ID,
		Name:       user.Name,
		Lang:       user.Lang,
		Level:      user.Level,
		Prestige:   user.Prestige,
		ImgURL:     user.ImgURL,
		GangImgURL: gangImgURL,
		AvatarFrameID: user.AvatarFrameID,
		Country: country,
		GuardCount: guardCount,
	}
}

// fetchUserGuardCount gets the number of guards a user has
func fetchUserGuardCount(db *gorm.DB, userID uint) int {
	var count int64
	if err := db.Model(&models.UserGuard{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0
	}
	return int(count)
}

// fetchUserWithRanking retrieves the user with their ranking
func fetchUserWithRanking(db *gorm.DB, userID uint, orderBy, lang string) (*models.User, error) {
	var user models.User
	query := db.Table("users").Select("id, name, level, prestige, img_url, gang_id, lang, avatar_frame_id")

	// Exclude bots from rankings
	query = query.Where("role != ? AND role != ?", constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT)

	// Apply language filter if necessary
	if lang != "" {
		query = query.Where("lang = ?", lang)
	}

	// Order by requested field
	switch orderBy {
	case "level":
		query = query.Order("level DESC")
	default: // prestige
		query = query.Order("prestige DESC")
	}

	// Find the user
	if err := query.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// fetchGangImgURL retrieves the gang's image URL by gang ID
func fetchGangImgURL(db *gorm.DB, gangID uint64) string {
	var gang models.Gang
	if err := db.Select("img_url").Where("id = ?", gangID).First(&gang).Error; err != nil {
		return ""
	}
	return gang.ImgURL
}

// isUserInList checks if a user is already in the rankings
func isUserInList(users []models.User, userID uint) bool {
	for _, u := range users {
		if u.ID == userID {
			return true
		}
	}
	return false
}

// buildGuardRankingResponse converts UserGuard models to the required response format
func buildGuardRankingResponse(db *gorm.DB, guards []models.UserGuard) []GuardRankingResponse {
	var rankings []GuardRankingResponse
	for _, guard := range guards {
		rankings = append(rankings, buildSingleGuardRankingResponse(db, guard))
	}
	return rankings
}

// buildSingleGuardRankingResponse processes a single guard's data
func buildSingleGuardRankingResponse(db *gorm.DB, guard models.UserGuard) GuardRankingResponse {
	// Get owner information
	var user models.User
	ownerName := "Unknown"
	country := ""
	if err := db.Select("name, id").First(&user, guard.UserID).Error; err == nil {
		ownerName = user.Name
		country = helpers.GetUserCountry(db, user.ID)
	}

	return GuardRankingResponse{
		ID:         guard.ID,
		UserID:     guard.UserID,
		Name:       guard.Name,
		Level:      guard.Level,
		ImgURL:     guard.ImgURL,
		OwnerName:  ownerName,
		Country:    country,
	}
}

// fetchUserGuards gets all guards for a specific user
func fetchUserGuards(db *gorm.DB, userID uint) ([]models.UserGuard, error) {
	var guards []models.UserGuard
	if err := db.Where("user_id = ?", userID).Find(&guards).Error; err != nil {
		return nil, err
	}
	return guards, nil
}

// isGuardInList checks if a guard is already in the rankings
func isGuardInList(guards []models.UserGuard, guardID uint) bool {
	for _, g := range guards {
		if g.ID == guardID {
			return true
		}
	}
	return false
}

func UpdateUserCountry(c *gin.Context, db *gorm.DB) {
	var req struct {
		Country string `json:"country" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToGetUser")})
		return
	}

	userMarketingInfo := models.UserMarketingInfo{
		UserID: user.ID,
		Country: req.Country,
	}

	if err := db.Model(&userMarketingInfo).Where("user_id = ?", user.ID).Updates(userMarketingInfo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToUpdateUserCountry")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "profile.countryUpdated")})
}