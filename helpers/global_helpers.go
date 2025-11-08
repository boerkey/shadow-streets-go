package helpers

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"shadow-streets/assets"
	"shadow-streets/constants"
	"shadow-streets/models"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler to get localized messages
func GetLocalizedMessage(c *gin.Context, key string) string {
	// Retrieve language from the Accept-Language header
	lang := c.GetHeader("Accept-Language")

	// Fallback to English if missing or malformed
	if lang == "" {
		lang = "en"
	} else {
		if strings.Contains(lang, ",") {
			lang = strings.Split(lang, ",")[0]
		}
		if strings.Contains(lang, "-") {
			lang = strings.Split(lang, "-")[0]
		}
	}

	// Validate if language is supported
	validLang := false
	for _, supportedLang := range constants.LANGUAGES {
		if lang == supportedLang {
			validLang = true
			break
		}
	}
	if !validLang {
		lang = "en"
	}

	// Fetch the message based on language and ID
	if msg, exists := assets.Languages[lang][key]; exists {
		return msg
	} else {
		return "LANG MESSAGE NOT FOUND"
	}
}

// GetLocalizedMessageFromUser returns the localized text for the given key based on the user's language.
// If the language or key is not found, it falls back to English or returns a default error message.
func GetLocalizedMessageFromUser(userLang, key string) string {
	if userLang == "" {
		userLang = "en"
	}

	// Validate if language is supported
	validLang := false
	for _, supportedLang := range constants.LANGUAGES {
		if userLang == supportedLang {
			validLang = true
			break
		}
	}
	if !validLang {
		userLang = "en"
	}
	
	if messages, exists := assets.Languages[userLang]; exists {
		if msg, ok := messages[key]; ok {
			return msg
		}
	}
	// Optionally, you could try falling back to English here.
	if messages, exists := assets.Languages["en"]; exists {
		if msg, ok := messages[key]; ok {
			return msg
		}
	}
	return fmt.Sprintf("LANG MESSAGE NOT FOUND for key: %s", key)
}

func RandomBetween(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func IncreaseBounty(db *gorm.DB, userID uint, increment float64) error {
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		return err
	}

	// Increase bounty
	user.BountyLevel += increment

	// Save the updated user
	return db.Save(&user).Error
}

// GenerateRandomUsername generates a random username by combining a name and a number
func GenerateRandomUsername(maxLength int) string {
	// List of globally understandable names
	names := []string{
		"Alex", "Sam", "Chris", "Jordan", "Taylor",
		"Jamie", "Robin", "Casey", "Morgan", "Pat",
		"Jess", "Ryan", "Dana", "Drew", "Cody",
		"Kelly", "Shawn", "Lee", "Blake", "Sky",
		"Max", "Kim", "Riley", "Quinn", "Jay",
	}

	// Pick a random name
	name := names[rand.Intn(len(names))]

	// Generate a random number suffix
	number := rand.Intn(9999)                // Generate a random number between 0 and 9999
	numberStr := fmt.Sprintf("%04d", number) // Format it with leading zeros if needed

	// Combine the name and the number
	username := name + numberStr

	// Trim the username if it exceeds maxLength
	if len(username) > maxLength {
		// Ensure the name portion is trimmed if needed
		trimmedLength := maxLength - len(numberStr)
		username = name[:trimmedLength] + numberStr
	}

	return username
}

// GenerateLoginToken generates a cryptographically secure random token
func GenerateLoginToken() (string, error) {
	// Define the length of the token in bytes (e.g., 32 bytes = 256 bits)
	tokenLength := 32

	// Create a byte slice of the specified length
	tokenBytes := make([]byte, tokenLength)

	// Fill the slice with random bytes
	_, err := rand.Read(tokenBytes)
	if err != nil {
		return "", errors.New("failed to generate random token")
	}

	// Convert the bytes to a hex string
	return hex.EncodeToString(tokenBytes), nil
}

// GetRandomNumber generates a random float64 number between min and max.
// If isFloat is true, it returns a random float with decimals. Otherwise, it returns a random float without decimals.
func GetRandomNumber(min, max int, isFloat bool) float64 {
	if min > max {
		max = min
	}

	if isFloat {
		// Generate a random float between min and max
		return float64(min) + rand.Float64()*float64(max-min)
	} else {
		// Generate a random integer between min and max, but return it as a float
		return float64(min + rand.Intn(max-min+1))
	}
}

// GenerateRandomString generates a random string of the specified length using a default character set.
func GenerateRandomString(length int) string {
	const charSet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, length)
	for i := 0; i < length; i++ {
		result[i] = charSet[rand.Intn(len(charSet))]
	}

	return string(result)
}

func GetTimeDifferenceInSeconds(t1, t2 time.Time, absolute ...bool) float64 {
	diff := t2.Sub(t1).Seconds()

	// Check if the absolute flag is provided and true
	if len(absolute) > 0 && absolute[0] {
		return math.Abs(diff)
	}

	return diff
}

func GetTimeDifferenceWithNowAsSeconds(t time.Time, absolute ...bool) uint32 {
	now := time.Now()
	diff := t.Sub(now).Seconds()

	if len(absolute) > 0 && absolute[0] {
		return uint32(math.Abs(diff))
	}

	// If the time is in the future, return the positive difference
	// If the time is in the past, return 0
	if diff > 0 {
		return uint32(diff)
	}
	return 0
}

// GetTimeAgo returns a human-readable time difference string using localization
func GetTimeAgo(c *gin.Context, t time.Time, showOnline ...bool) string {
	duration := time.Since(t)

	// Check if showOnline parameter is provided and true
	if len(showOnline) > 0 && showOnline[0] && duration < 5*time.Minute {
		return GetLocalizedMessage(c, "time.online")
	}

	switch {
	case duration < time.Minute:
		return fmt.Sprintf(GetLocalizedMessage(c, "time.secondsAgo"), int(duration.Seconds()))
	case duration < time.Hour:
		return fmt.Sprintf(GetLocalizedMessage(c, "time.minutesAgo"), int(duration.Minutes()))
	case duration < 24*time.Hour:
		return fmt.Sprintf(GetLocalizedMessage(c, "time.hoursAgo"), int(duration.Hours()))
	default:
		return fmt.Sprintf(GetLocalizedMessage(c, "time.daysAgo"), int(duration.Hours()/24))
	}
}

func SendMessageToUser(db *gorm.DB, userID uint, title, message string, optionalSender ...interface{}) error {
	senderID := uint(constants.SYSTEM_USER_ID)
	senderName := "System"

	if len(optionalSender) >= 1 {
		if id, ok := optionalSender[0].(uint); ok {
			senderID = id
		}
	}

	if len(optionalSender) >= 2 {
		if name, ok := optionalSender[1].(string); ok {
			senderName = name
		}
	}

	userMessage := models.UserMessage{
		UserID:     userID,
		Title:      title,
		Message:    message,
		SenderID:   senderID,
		SenderName: senderName,
	}

	if err := db.Create(&userMessage).Error; err != nil {
		return err
	}
	return nil
}

func SendMessageToUserWithNotification(db *gorm.DB, userID uint, title, message string) error {
	// Create the message in the database
	userMessage := models.UserMessage{
		UserID:     userID,
		Title:      title,
		Message:    message,
		SenderID:   constants.SYSTEM_USER_ID,
		SenderName: "System",
	}

	if err := db.Create(&userMessage).Error; err != nil {
		return fmt.Errorf("error creating message: %w", err)
	}

	// Get user's push notification ID
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		return fmt.Errorf("error fetching user: %w", err)
	}

	// If user has a push notification ID, send push notification
	if user.PushNotificationID != "" {
		notification := OneSignalNotification{
			AppID: constants.GetOneSignalAppID(), // Will be set in SendOneSignalNotification if empty
			Contents: map[string]string{
				"en": message,
			},
			Headings: map[string]string{
				"en": title,
			},
			IncludePlayerIDs: []string{user.PushNotificationID},
		}

		if err := SendOneSignalNotification(notification); err != nil {
			// Log the error but don't return it, as the message was already saved
			log.Printf("Error sending push notification: %v", err)
		}
	}

	return nil
}

func SendMessageToAllUsersWithNotification(db *gorm.DB, titleKey, messageKey string, lastActivityHours uint16) error {
	var users []models.User

	if lastActivityHours > 0 {
		cutoffTime := time.Now().Add(-time.Duration(lastActivityHours) * time.Hour)
		db.Where("last_activity_at > ?", cutoffTime).Find(&users)
	} else {
		// If lastActivityHours is 0 or not provided, fetch all users (original behavior)
		db.Find(&users)
	}

	for _, user := range users {
		title := GetLocalizedMessageFromUser(user.Lang, titleKey)
		message := GetLocalizedMessageFromUser(user.Lang, messageKey)
		SendMessageToUserWithNotification(db, user.ID, title, message)
	}

	return nil
}

func SendMessageToModeratorsAndAdmins(db *gorm.DB, title, message string) error {
	var targetUsers []models.User

	// Find all users who are Admins or Moderators
	result := db.Where("role = ? OR role = ?", constants.ROLE_ADMIN, constants.ROLE_MODERATOR).Find(&targetUsers)
	if result.Error != nil {
		return fmt.Errorf("failed to find admin/moderator users: %w", result.Error)
	}

	// Check if any users were found
	if len(targetUsers) == 0 {
		// No admins or moderators found, maybe log this? For now, just return nil.
		return nil
	}

	// Send a message to each target user using the helper function
	for _, user := range targetUsers {
		SendMessageToUserWithNotification(db, user.ID, title, message)
	}

	return nil
}

func CheckAndReleaseUser(db *gorm.DB, userID uint) error {
	now := time.Now()

	// Fetch the user by ID
	var user models.User
	err := db.Where("id = ? AND status_block_until IS NOT NULL AND status_block_until <= ?", userID, now).
		First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// No update needed (user is not confined or hasn't reached expiry)
			return nil
		}
		return fmt.Errorf("error fetching user ID %d: %w", userID, err)
	}

	// Reset status to normal
	err = db.Model(&user).Updates(map[string]interface{}{
		"status":             0,   // Normal status
		"status_block_until": nil, // Remove block time
	}).Error

	if err != nil {
		return fmt.Errorf("failed to release user ID %d: %w", user.ID, err)
	}

	log.Printf("User ID %d has been released from confinement.", user.ID)
	return nil
}

// FormatDuration converts seconds into a readable localized string.
func FormatDuration(seconds int, lang string) string {
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60

	var timeParts []string

	if hours > 0 {
		timeParts = append(timeParts, fmt.Sprintf(GetLocalizedMessageFromUser(lang, "time.hours"), hours))
	}
	if minutes > 0 {
		timeParts = append(timeParts, fmt.Sprintf(GetLocalizedMessageFromUser(lang, "time.minutes"), minutes))
	}
	if secs > 0 || len(timeParts) == 0 { // Always show at least seconds if no hours/minutes
		timeParts = append(timeParts, fmt.Sprintf(GetLocalizedMessageFromUser(lang, "time.seconds"), secs))
	}

	// Format output correctly: "2 hours, 30 minutes and 10 seconds"
	if len(timeParts) > 1 {
		return strings.Join(timeParts[:len(timeParts)-1], ", ") + " " + GetLocalizedMessageFromUser(lang, "time.and") + " " + timeParts[len(timeParts)-1]
	}
	return timeParts[0]
}

func ShuffleSlice[T any](slice []T) []T {
	shuffled := make([]T, len(slice))
	copy(shuffled, slice)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	return shuffled
}

func GetRandomBuildingID() uint8 {
	return uint8(GetRandomNumber(1, 7, false))
}

// GetMessagesInAllLanguages returns a map of messages for a given key in all available languages
func GetMessagesInAllLanguages(key string) map[string]string {
	messages := make(map[string]string)

	// Iterate through all available languages
	for _, lang := range constants.LANGUAGES {
		messages[lang] = GetLocalizedMessageFromUser(lang, key)
	}

	return messages
}

// GetUserDistrict finds the district ID for a user based on their X and Y location.
// It returns the district ID and a boolean indicating if a district was found.
func GetUserDistrict(user *models.User) (uint, bool) {
	if user == nil {
		return 0, false
	}
	for _, street := range constants.Streets {
		if street.LocationX == user.LocationX && street.LocationY == user.LocationY {
			return street.ID, true
		}
	}
	return 0, false // No matching district found
}

// GetTributeCutFromMoney calculates the tribute amount for a district owner from a given sum of money,
// updates the owner's collected tribute, and returns the net amount for the user and the tribute paid. 
// sourceType is used to determine the applicable tribute rate (e.g., job, shop purchase). 
func GetTributeCutFromMoney(db *gorm.DB, user *models.User, money int, sourceType uint8) (int, int) {
	if user == nil || money <= 0 {
		return money, 0
	}

	districtID, foundDistrict := GetUserDistrict(user)
	if !foundDistrict {
		return money, 0 // Not in a recognized district, no tribute
	}

	var districtOwnerGang models.DistrictOwner
	err := db.Where("district_id = ? AND (owning_ends_at IS NULL OR owning_ends_at > ?)", districtID, time.Now()).
		First(&districtOwnerGang).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return money, 0 // No active owner for this district
		}
		// Log or handle other potential DB errors
		log.Printf("Error fetching district owner for district %d: %v", districtID, err)
		return money, 0 // Default to no tribute on other errors
	}

	// Check if the user is a member of the owning gang
	/* Disabled for now, as we want to collect tribute from the members as well.
	if user.GangID != 0 && uint(user.GangID) == districtOwnerGang.OwnerGangID { // Cast user.GangID to uint for comparison
		return money, 0 // User is a member of the owning gang, no tribute collected
	}
	*/

	var tributeRate float64
	switch sourceType {
	case constants.TRIBUTE_SOURCE_TYPE_JOB: // Example, assuming TRIBUTE_SOURCE_TYPE_JOB is defined
		tributeRate = constants.JOB_TRIBUTE_RATE
	case constants.TRIBUTE_SOURCE_TYPE_PARTY_JOB:  // Example
		tributeRate = constants.PARTY_TRIBUTE_RATE
	case constants.TRIBUTE_SOURCE_TYPE_SHOP: // Example
		tributeRate = constants.SHOP_TRIBUTE_RATE
	case constants.TRIBUTE_SOURCE_TYPE_PRODUCTION_SITE: // Example
		tributeRate = constants.PRODUCTION_SITE_TRIBUTE_RATE
	case constants.TRIBUTE_SOURCE_TYPE_CASINO: // Example
		tributeRate = constants.CASINO_TRIBUTE_RATE
	case constants.TRIBUTE_SOURCE_TYPE_GARAGE_CRAFTING:
		tributeRate = constants.GARAGE_TRIBUTE_RATE
	default:
		// Log or handle unknown source type, or default to no tribute
		log.Printf("Unknown tribute source type: %d for user %d, district %d", sourceType, user.ID, districtID)
		return money, 0
	}

	if tributeRate <= 0 {
		return money, 0 // No tribute if rate is zero or negative
	}

	tributeAmountCollected := int(math.Round(float64(money) * tributeRate))

	if tributeAmountCollected <= 0 {
		return money, 0 // No tribute if calculated amount is zero or negative
	}
	
	// Ensure tribute does not exceed the money
	if tributeAmountCollected > money {
		tributeAmountCollected = money
	}

	netMoneyForUser := money - tributeAmountCollected

	// Update DistrictOwner's CollectedTributeAmount
	if err := db.Model(&districtOwnerGang).Update("collected_tribute_amount", gorm.Expr("collected_tribute_amount + ?", tributeAmountCollected)).Error; err != nil {
		// Log or handle error updating owner's collected amount
		// Decide if this failure should revert the tribute (i.e., user gets full amount)
		// For now, we'll assume the tribute is "lost" if DB update fails here, but user still loses it.
		// Or, more safely, return full money to user and 0 tribute.
		log.Printf("Failed to update collected tribute for owner %d, district %d: %v", districtOwnerGang.OwnerGangID, districtID, err)
		return money, 0 // Safest: if we can't record the tribute, don't take it.
	}

	return netMoneyForUser, tributeAmountCollected
}

// FormatNumber formats a number to a nice readable string (12K, 1.2M, etc.)
func FormatNumber(num float64) string {
	if num < 1000 {
		return fmt.Sprintf("%.0f", num)
	} else if num < 1000000 {
		return fmt.Sprintf("%.1fK", num/1000)
	} else {
		return fmt.Sprintf("%.1fM", num/1000000)
	}
}

// FormatTimeRemaining formats a time duration into a human-readable string
func FormatTimeRemaining(endTime time.Time) string {
	duration := time.Until(endTime)
	
	if duration <= 0 {
		return "0 minutes"
	}
	
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	
	if hours >= 24 {
		days := hours / 24
		remainingHours := hours % 24
		if days == 1 && remainingHours == 0 {
			return "1 day"
		} else if days == 1 {
			return fmt.Sprintf("1 day %d hours", remainingHours)
		} else if remainingHours == 0 {
			return fmt.Sprintf("%d days", days)
		} else {
			return fmt.Sprintf("%d days %d hours", days, remainingHours)
		}
	} else if hours > 0 {
		if hours == 1 && minutes == 0 {
			return "1 hour"
		} else if minutes == 0 {
			return fmt.Sprintf("%d hours", hours)
		} else {
			return fmt.Sprintf("%d hours %d minutes", hours, minutes)
		}
	} else {
		if minutes == 1 {
			return "1 minute"
		} else {
			return fmt.Sprintf("%d minutes", minutes)
		}
	}
}

// IsBot checks if a user role is any type of bot (static or dynamic)
func IsBot(role uint8) bool {
	return role == constants.ROLE_STATIC_BOT || role == constants.ROLE_DYNAMIC_BOT
}

// GetEnhancedLocationName combines a street name with a random atmospheric suffix
// to create more immersive and varied fight locations
func GetEnhancedLocationName(streetName string) string {
	if len(constants.LOCATION_SUFFIXES) == 0 {
		return streetName // Fallback to original name if no suffixes available
	}
	
	// Select a random suffix
	randomSuffix := constants.LOCATION_SUFFIXES[rand.Intn(len(constants.LOCATION_SUFFIXES))]
	
	// Combine street name with suffix
	return fmt.Sprintf("%s - %s", streetName, randomSuffix)
}