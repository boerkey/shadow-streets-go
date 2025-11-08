package helpers

import (
	"errors"
	"fmt"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GetUserByDeviceId(deviceID string, db *gorm.DB) (*models.User, error) {
	var user models.User

	// Query User by joining with UserAuth and preload Auth relationship
	err := db.Preload("Auth").
		Joins("JOIN user_auths ON user_auths.user_id = users.id").
		Where("user_auths.device_id = ?", deviceID).
		First(&user).Error

	if err != nil {
		return nil, err // Return nil and the error if user not found
	}

	return &user, nil
}

func GetUserByID(userID uint, db *gorm.DB) (*models.User, error) {
	var user models.User

	// Query user by ID
	err := db.Where("id = ?", userID).First(&user).Error

	if err != nil {
		return nil, err // Return nil and the error if user not found
	}

	return &user, nil
}

func GetUser(c *gin.Context, db *gorm.DB) (*models.User, error) {
	// Get the user ID from the request header
	userId := c.GetHeader("uid")
	if userId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing user ID"})
		return nil, errors.New("missing user ID")
	}

	// Fetch the user from the database
	var user models.User
	if err := db.First(&user, "id = ?", userId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
		}
		return nil, errors.New("missing user ID")
	}

	// Return the user and no error
	return &user, nil
}

func CreateUser(deviceID string, lang string, db *gorm.DB, c *gin.Context) (*models.User, error) {
	// Start a new transaction
	tx := db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var randomStreet models.StreetData
	shuffledStreets := ShuffleSlice(constants.Streets)
	randomStreet = shuffledStreets[0]

	// Create a new user
	user := models.User{
		Name:      GenerateRandomUsername(12), // Default name
		Class:     constants.NO_CLASS,         // Default class
		Lang:      lang,                       // Default language (can be changed later)
		LocationX: randomStreet.LocationX,
		LocationY: randomStreet.LocationY,
	}

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		return nil, err
	}


	// Create associated UserAuth record
	userAuth := models.UserAuth{
		UserID:   user.ID,
		DeviceID: deviceID,
		Email:    "",
		Password: "",
	}

	if err := tx.Create(&userAuth).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	userStatistics := models.UserStatistic{
		UserID: user.ID,
	}

	if err := tx.Create(&userStatistics).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	userSettings := models.UserSetting{
		UserID: user.ID,
	}

	if err := tx.Create(&userSettings).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	userTimeout := models.UserTimeout{
		UserID: user.ID,
	}

	if err := tx.Create(&userTimeout).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	userBan := models.UserBan{
		UserID: user.ID,
	}

	if err := tx.Create(&userBan).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	CalculateUserBonuses(tx, &user)
	CreateAllStoryQuests(c, tx, user.ID)
	CreateOrResetDailyQuests(tx, user.Lang, user.ID)

	// Assign initial items
	err := AddDefaultItemToUser(tx, user.ID, user.Lang, constants.ITEM_TYPE_CONSUMABLE, constants.Consumables[0].ID, 10) // First Consumable (Bread)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	err = AddDefaultItemToUser(tx, user.ID, user.Lang, constants.ITEM_TYPE_WEAPON, constants.Weapons[0].ID, 1) // First Weapon (Pocket Knife)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	fullUser, _ := GetFullUserByDeviceID(deviceID, db)
	return fullUser, nil
}

func FindUserByDeviceID(db *gorm.DB, deviceID string) (*models.User, error) {
	var user models.User
	err := db.Preload("Auth").Joins("JOIN user_auths ON user_auths.user_id = users.id").
		Where("user_auths.device_id = ?", deviceID).First(&user).Error
	return &user, err
}

func GetFullUser(c *gin.Context, db *gorm.DB) (*models.User, error) {
	// Get the user ID from the request header
	userIdStr := c.GetHeader("uid")
	if userIdStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing user ID"})
		return nil, errors.New("missing user ID")
	}
	userIdUint64, convErr := strconv.ParseUint(userIdStr, 10, 64)
	if convErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format"})
		return nil, fmt.Errorf("invalid user ID format: %w", convErr)
	}
	userId := uint(userIdUint64)

	var user models.User
	err := db.
		Preload("Statistic").
		Preload("ConsumableItem").
		Preload("GoodsItem").
		Preload("WeaponItem").
		Preload("ArmorItem").
		Preload("HelmetItem").
		Preload("MaterialItem").
		Where("id = ?", userId).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
		}
		return nil, err
	}

	var userAuth models.UserAuth
	if errAuth := db.Where("user_id = ?", user.ID).First(&userAuth).Error; errAuth != nil {
		fmt.Printf("Warning: Failed to fetch UserAuth for UserID %d: %v\n", user.ID, errAuth)
	} else {
		user.Auth = userAuth
	}

	var unreadEncounters int64
	if err := db.Model(&models.UserEncounter{}).Where("user_id = ? AND is_read = ?", user.ID, false).Count(&unreadEncounters).Error; err != nil {
		fmt.Printf("Error counting unread encounters: %v\n", err)
		unreadEncounters = 0
	}

	var unreadMessages int64
	if err := db.Model(&models.UserMessage{}).Where("user_id = ? AND is_read = ?", user.ID, false).Count(&unreadMessages).Error; err != nil {
		fmt.Printf("Error counting unread messages: %v\n", err)
		unreadMessages = 0
	}

	user.UnreadEncounters = int(unreadEncounters)
	user.UnreadMessages = int(unreadMessages)

	// Check for unread announcements
	var userTimeout models.UserTimeout
	db.Where("user_id = ?", user.ID).First(&userTimeout)
	var unreadAnnouncements int64
	if err := db.Model(&models.Announcement{}).Where("id > ?", userTimeout.LastReadAnnouncementID).Count(&unreadAnnouncements).Error; err != nil {
		unreadAnnouncements = 0
	}
	if unreadAnnouncements > 0 {
		user.HasUnreadAnnouncements = true
	}

	// Check for claimable quests
	var canClaim bool = false

	// 1. Check Daily Quests (Any completed & unclaimed is enough)
	var claimableDaily int64
	db.Model(&models.UserDailyQuest{}).Where("user_id = ? AND is_claimed = ? AND completed_amount >= required_amount", user.ID, false).Count(&claimableDaily)
	if claimableDaily > 0 {
		canClaim = true
	}

	// 2. Check Story Quests (Only the *first* active one matters)
	if !canClaim { // Only check story if no daily quests are claimable yet
		var firstActiveStoryQuest models.UserStoryQuest
		result := db.Where("user_id = ? AND is_claimed = ?", user.ID, false).Order("quest_id asc").First(&firstActiveStoryQuest)

		if result.Error == nil {
			// Found the first active story quest, check if it's completed
			if firstActiveStoryQuest.CompletedAmount >= firstActiveStoryQuest.RequiredAmount {
				canClaim = true
			}
		} else if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// Handle potential DB errors, except for not found
			fmt.Printf("Error fetching first active story quest for user %d: %v\n", user.ID, result.Error)
		}
		// If ErrRecordNotFound, it means all story quests are claimed, so canClaim remains false.
	}

	user.CanClaimQuestReward = canClaim

	return &user, nil
}

func GetFullUserByDeviceID(deviceID string, db *gorm.DB) (*models.User, error) {
	var user models.User
	err := db.
		Preload("ConsumableItem").
		Preload("GoodsItem").
		Preload("WeaponItem").
		Preload("ArmorItem").
		Preload("HelmetItem").
		Preload("MaterialItem").
		Joins("JOIN user_auths ON user_auths.user_id = users.id").
		Where("user_auths.device_id = ?", deviceID).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	var userAuth models.UserAuth
	if err := db.Where("user_id = ?", user.ID).First(&userAuth).Error; err != nil {
		fmt.Printf("Warning: Failed to fetch UserAuth for UserID %d via device ID: %v\n", user.ID, err)
	} else {
		user.Auth = userAuth
	}

	return &user, nil
}
func UpdateUserMarketingInfo(db *gorm.DB, userID uint, key string) error {
	return db.Model(&models.UserMarketingInfo{}).Where("user_id = ?", userID).Update(key, gorm.Expr(key+" + ?", 1)).Error
}

func IsUserBotRestricted(db *gorm.DB, userID uint) (bool) {
	var restrictedUser models.RestrictedUser
	err := db.Where("user_id = ? AND type = ?", userID, constants.USER_STATUS_BOT_RESTRICTED).First(&restrictedUser).Error
	return err == nil
}
