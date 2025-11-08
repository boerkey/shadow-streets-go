package middlewares

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var lastActivityCache sync.Map

var userActionCooldowns = make(map[uint]time.Time)
var actionMu sync.Mutex // Separate mutex for user action cooldowns

// Configuration for bot detection
const (
	blockedAttemptThreshold      = 10
	warningMessageToUserKey      = "system.botWarning"           // Localization key for the warning message
	warningMessageDefault        = "System Warning: Suspicious activity has been detected on your account. Continued violations may lead to further action. Please ensure you are not using automated tools or macros."
	warningTitleKey              = "system.warning.title" // Localization key for warning title
	warningTitleDefault          = "System Warning"

	// Define the API paths to monitor
	pathDoJob      = "/api/character/do_job"         // Please verify this path
	pathDoPartyJob = "/api/character/do_party_job" // Please verify this path
)

// getAdminEmailAddress retrieves the admin email address from environment variables
func getAdminEmailAddress() string {
	email := os.Getenv("ADMIN_EMAIL_ADDRESS")
	if email == "" {
		return "admin@example.com" // Default fallback, should be set via env var
	}
	return email
}

// getWarnLinkBaseURL retrieves the base URL for warning links from environment variables
func getWarnLinkBaseURL() string {
	url := os.Getenv("WARN_LINK_BASE_URL")
	if url == "" {
		return "https://example.com/" // Default fallback, should be set via env var
	}
	return url
}

// Global state for bot detection (in-memory)
var (
	// Stores userID -> count of blocked attempts for monitored paths
	blockedActionAttempts = make(map[uint]int)
	// Stores userID -> bool (true if an email has been sent for the current threshold crossing streak)
	emailedUsersForThreshold = make(map[uint]bool)
	// Mutex to protect access to the global maps
	botDetectionMutex sync.Mutex
)

func AuthMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		// Validate the token (this could be JWT or a session token)
		userID, err := validateToken(token, db)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token, try restarting the app."})
			c.Abort()
			return
		}

		// Fetch the user from the database using the userID from the token
		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			c.Abort()
			return
		}

		// Update user's last activity time only if more than 1 minute passed
		now := time.Now()
		if lastVal, ok := lastActivityCache.Load(user.ID); !ok || time.Since(lastVal.(time.Time)) > time.Minute {
			db.Model(&models.User{}).Where("id = ?", user.ID).Update("last_activity", now)
			lastActivityCache.Store(user.ID, now)
			helpers.AddToUserStatistic(db, user.ID, constants.STATISTIC_PLAY_TIME)
			helpers.UpdateDailyQuest(db, constants.DAILY_QUEST_TYPE_PLAY_TIME, user.ID)
		}

		// Proceed to the next middleware or handler
		c.Next()
	}
}

func validateToken(token string, db *gorm.DB) (uint, error) {
	var user models.UserAuth

	// Query the database to check if the token exists and is valid
	if err := db.Where("login_token = ?", token).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, errors.New("invalid token")
		}
		return 0, errors.New("database error")
	}

	// Return the user ID if the token is valid
	return user.UserID, nil
}

// A simple in-memory rate limiter (per IP)
var requestCounts = make(map[string]int)
var mu sync.Mutex

// ThrottleMiddleware limits requests to maxRequests per windowDuration per IP
func ThrottleMiddleware(maxRequests int, windowDuration time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP() // Get client's IP address

		mu.Lock()
		count, exists := requestCounts[clientIP]
		if !exists {
			// If it's a new IP, initialize its request count
			requestCounts[clientIP] = 1
			mu.Unlock()

			// Schedule removal of the IP after the window duration
			go func(ip string) {
				time.Sleep(windowDuration)
				mu.Lock()
				delete(requestCounts, ip)
				mu.Unlock()
			}(clientIP)
		} else {
			// Increment the request count
			if count >= maxRequests {
				mu.Unlock()
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
				c.Abort()
				return
			}
			requestCounts[clientIP]++
			mu.Unlock()
		}

		// Proceed to the next handler
		c.Next()
	}
}

// Middleware to set language in context
func LanguageMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := c.GetHeader("Accept-Language")
		if lang == "" {
			lang = "en" // Default language
		}

		// Add language to context
		ctx := context.WithValue(c.Request.Context(), "lang", lang)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// StatusBlockCheckMiddleware checks if a user is trying to perform actions while in hospital or prison.
func StatusBlockCheckMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := helpers.GetUser(c, db)
		if err != nil {
			// Added detailed logging for user fetch failure
			log.Printf("ERROR_BOT: StatusBlockCheckMiddleware - Failed to get user: %v", err)
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			c.Abort()
			return
		}

		helpers.CheckAndReleaseUser(db, user.ID)
		
		var reloadedUser models.User
		if err := db.First(&reloadedUser, user.ID).Error; err != nil {
			// Added detailed logging for reloaded user fetch failure
			log.Printf("ERROR_BOT: StatusBlockCheckMiddleware - Failed to reload user ID %d: %v", user.ID, err)
			if !c.IsAborted() {
				c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessageFromUser(user.Lang, "error.userNotFound")})
				c.Abort()
			}
			return
		}

		requestPath := c.Request.URL.Path
		isMonitoredPath := (requestPath == pathDoJob || requestPath == pathDoPartyJob)
		isBlocked := reloadedUser.StatusBlockUntil != nil && time.Now().Before(*reloadedUser.StatusBlockUntil)

		log.Printf("DEBUG_BOT: Path: %s. User ID %d (%s). isBlocked: %t, isMonitoredPath: %t", requestPath, reloadedUser.ID, reloadedUser.Name, isBlocked, isMonitoredPath)

		if isBlocked {
			if isMonitoredPath {
				log.Printf("DEBUG_BOT: User ID %d (%s) - Blocked and on monitored path %s.", reloadedUser.ID, reloadedUser.Name, requestPath)
				
				botDetectionMutex.Lock()
				blockedActionAttempts[reloadedUser.ID]++
				currentAttempts := blockedActionAttempts[reloadedUser.ID]
				// Prefixed existing log
				log.Printf("DEBUG_BOT: User ID %d (%s) attempted monitored path '%s' while blocked. Total attempts for this block cycle: %d",
					reloadedUser.ID, reloadedUser.Name, requestPath, currentAttempts)
				
                emailedStatus := emailedUsersForThreshold[reloadedUser.ID]
                log.Printf("DEBUG_BOT: User ID %d: Eval email. currentAttempts: %d (Threshold: %d). emailedAlreadyPreCheck: %t", reloadedUser.ID, currentAttempts, blockedAttemptThreshold, emailedStatus)

				shouldSendEmail := false
				if currentAttempts > blockedAttemptThreshold && !emailedStatus {
					shouldSendEmail = true
				}
				botDetectionMutex.Unlock()

                log.Printf("DEBUG_BOT: User ID %d: Decision made. shouldSendEmail: %t", reloadedUser.ID, shouldSendEmail)

				if shouldSendEmail {
					// Prefixed existing log
					log.Printf("DEBUG_BOT: Threshold exceeded for User ID %d (%s). Triggering warning email.", reloadedUser.ID, reloadedUser.Name)
					go func(uid uint, uName string, att int, urlBase, adminMail string) {
                        log.Printf("DEBUG_BOT: Goroutine User ID %d: Attempting SendBotSuspicionEmailToAdmin with adminMail: %s, urlBase: %s", uid, adminMail, urlBase)
						err := helpers.SendBotSuspicionEmailToAdmin(uid, uName, att, adminMail, urlBase)
						if err != nil {
							log.Printf("ERROR_BOT: Goroutine User ID %d: Failed to send email: %v", uid, err)
						} else {
							log.Printf("SUCCESS_BOT: Goroutine User ID %d: Email send logged. Updating emailedUsersForThreshold=true.", uid)
							botDetectionMutex.Lock()
							emailedUsersForThreshold[uid] = true
							botDetectionMutex.Unlock()
						}
					}(reloadedUser.ID, reloadedUser.Name, currentAttempts, getWarnLinkBaseURL(), getAdminEmailAddress())
				}
			} else {
				log.Printf("DEBUG_BOT: User ID %d (%s) - Blocked, but path %s is NOT monitored. No bot detection logic triggered.", reloadedUser.ID, reloadedUser.Name, requestPath)
			}
			// This part sends the "you are blocked" message to the user.
			secondsUntilUnblock := int(time.Until(*reloadedUser.StatusBlockUntil).Seconds())
			waitTime := helpers.FormatDuration(secondsUntilUnblock, reloadedUser.Lang)
			errorMessageKey := "errors.cantDoActionWait"
			if reloadedUser.Status == constants.USER_STATUS_BOT_RESTRICTED {
				errorMessageKey = "errors.cantDoActionCuzOfBotRestriction"
			}	
			fullErrorMessage := helpers.GetLocalizedMessageFromUser(reloadedUser.Lang, errorMessageKey) + waitTime
			c.JSON(http.StatusForbidden, gin.H{"error": fullErrorMessage})
			c.Abort()
			return
		} else { // Not blocked
			if isMonitoredPath {
                log.Printf("DEBUG_BOT: User ID %d (%s) - Path %s is monitored. User NOT blocked. Checking for attempt reset.", reloadedUser.ID, reloadedUser.Name, requestPath)
				botDetectionMutex.Lock()
				currentStoredAttempts, attemptsExist := blockedActionAttempts[reloadedUser.ID]
				emailFlagStatus := emailedUsersForThreshold[reloadedUser.ID] // Check current flag status for logging

				if attemptsExist && currentStoredAttempts > 0 {
					log.Printf("DEBUG_BOT: User ID %d (%s) successfully accessed monitored path '%s'. Resetting attempts from %d to 0 and email flag from %t to false.",
						reloadedUser.ID, reloadedUser.Name, requestPath, currentStoredAttempts, emailFlagStatus)
					blockedActionAttempts[reloadedUser.ID] = 0
					emailedUsersForThreshold[reloadedUser.ID] = false
				} else {
					// Log even if no reset occurs, to show current state
					log.Printf("DEBUG_BOT: User ID %d (%s) accessed monitored path '%s'. No attempts to reset (currentStoredAttempts: %d, attemptsExist: %t). Current emailFlagStatus: %t.", 
						reloadedUser.ID, reloadedUser.Name, requestPath, currentStoredAttempts, attemptsExist, emailFlagStatus)
				}
				botDetectionMutex.Unlock()
			}
		}
		c.Next()
	}
}

// HandleAdminWarnUser handles the admin clicking the 'WARN' link from an email.
// It now expects userID directly as a query parameter and returns an HTML page.
func HandleAdminWarnUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.Query("userID")
		if userIDStr == "" {
			c.HTML(http.StatusBadRequest, "admin_action_status.html", gin.H{
				"Title":       "Action Failed",
				"Message":     "User ID is required in the link.",
				"StatusClass": "error",
			})
			return
		}

		uid64, err := strconv.ParseUint(userIDStr, 10, 32)
		if err != nil {
			c.HTML(http.StatusBadRequest, "admin_action_status.html", gin.H{
				"Title":       "Action Failed",
				"Message":     "Invalid User ID format in the link.",
				"StatusClass": "error",
			})
			return
		}
		userID := uint(uid64)

		userToWarn, err := helpers.GetUserByID(userID, db)
		if err := db.First(&userToWarn, userID).Error; err != nil {
			log.Printf("Admin warn: User ID %d from query not found in DB: %v", userID, err)
			c.HTML(http.StatusNotFound, "admin_action_status.html", gin.H{
				"Title":       "Action Failed",
				"Message":     fmt.Sprintf("User with ID %d not found.", userID),
				"StatusClass": "error",
			})
			return
		}

		title := helpers.GetLocalizedMessageFromUser(userToWarn.Lang, warningTitleKey)
		if title == "" || title == warningTitleKey {
			title = warningTitleDefault
		}
		messageBody := helpers.GetLocalizedMessageFromUser(userToWarn.Lang, warningMessageToUserKey)
		if messageBody == "" || messageBody == warningMessageToUserKey {
			messageBody = warningMessageDefault
		}
		
		// Create or update restricted user record
		var restrictedUser models.RestrictedUser
		if err := db.Where("user_id = ?", userToWarn.ID).First(&restrictedUser).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				restrictedUser = models.RestrictedUser{
					UserID:            userToWarn.ID,
					Type:              constants.USER_STATUS_BOT_RESTRICTED,
					RestrictionEndsAt: time.Now().Add(time.Hour * 24 * 2),
				}
				db.Create(&restrictedUser)
			} else {
				log.Printf("DB error while checking restricted user: %v", err)
			}
		} else {
			// Update existing restriction
			restrictedUser.Type = constants.USER_STATUS_BOT_RESTRICTED
			restrictedUser.RestrictionEndsAt = time.Now().Add(time.Hour * 24 * 2)
			db.Save(&restrictedUser)
		}

		helpers.PutUserToPrison(db, userToWarn, 1800, userToWarn.Lang)

		err = helpers.SendMessageToUserWithNotification(db, userToWarn.ID, title, messageBody)
		if err != nil {
			log.Printf("Admin warn: Failed to send warning message to user ID %d (Name: %s): %v", userToWarn.ID, userToWarn.Name, err)
			c.HTML(http.StatusInternalServerError, "admin_action_status.html", gin.H{
				"Title":       "Action Failed",
				"Message":     "Failed to send in-game warning message. Please check server logs.",
				"StatusClass": "error",
			})
			return
		}

		log.Printf("Admin successfully triggered in-game warning for user ID %d (Name: %s).", userToWarn.ID, userToWarn.Name)
		c.HTML(http.StatusOK, "admin_action_status.html", gin.H{
			"Title":       "Action Successful",
			"Message":     fmt.Sprintf("Warning successfully sent to user %s (ID: %d).", userToWarn.Name, userToWarn.ID),
			"StatusClass": "success",
		})
	}
}

// ActionCooldownMiddleware enforces a minimum time duration between requests for a specific action per user.
// It expects the user ID to be set in the Gin context (e.g., by an auth middleware as "userID").
func ActionCooldownMiddleware(db *gorm.DB, cooldown time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		// --- 1. Get User ID ---
		// Validate the token (this could be JWT or a session token)
		userID, err := validateToken(token, db)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}


		// --- 2. Check Cooldown ---
		actionMu.Lock()
		lastActionTime, userExists := userActionCooldowns[userID]

		// Check if the user exists and if the cooldown period hasn't passed
		if userExists && time.Since(lastActionTime) < cooldown {
			actionMu.Unlock()
			remaining := cooldown - time.Since(lastActionTime)
			errorMsg := fmt.Sprintf(helpers.GetLocalizedMessage(c, "error.actionTooSoon"), math.Ceil(remaining.Seconds()))
			c.JSON(http.StatusTooManyRequests, gin.H{"error": errorMsg})
			c.Abort()
			return
		}

		// --- 3. Update Timestamp ---
		// If cooldown passed or user is new, update their last action time
		userActionCooldowns[userID] = time.Now()
		actionMu.Unlock()

		// --- 4. Proceed ---
		c.Next()
	}
}


func CustomLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Log request details

		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = c.GetRawData()

			// Reset the request body so it can be read again later
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// Continue to next middleware or handler
		c.Next()
	}
}
