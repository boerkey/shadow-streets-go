package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"shadow-streets/models"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Define product IDs and corresponding coin amounts
const (
	Product150Coins  = "com.shadowstreets.150.coin"
	Product300Coins  = "com.shadowstreets.300.coin"
	Product1000Coins = "com.shadowstreets.1000.coin"
	Product3000Coins = "com.shadowstreets.3000.coin"
)

// CoinAmounts maps RevenueCat product IDs to the number of shadow coins they grant.
var CoinAmounts = map[string]uint32{
	Product150Coins:  150,
	Product300Coins:  300,
	Product1000Coins: 1000,
	Product3000Coins: 3000,
}

// --- RevenueCat Webhook Structs ---

// RevenueCatEvent represents the nested 'event' object in the webhook payload.
type RevenueCatEvent struct {
	AppUserID         string `json:"app_user_id"`         // Your custom user ID
	ProductID         string `json:"product_id"`          // RevenueCat Product ID
	ID                string `json:"id"`                 // Event unique ID
	Type              string `json:"type"`               // Event type (e.g., NON_RENEWING_PURCHASE)
	TransactionID     string `json:"transaction_id"`      // Store transaction ID (most reliable for idempotency)
	OriginalTransID   string `json:"original_transaction_id"` // Original Store transaction ID
	PurchasedAtMs     int64  `json:"purchased_at_ms"`     // Purchase timestamp in milliseconds
	Environment       string `json:"environment"`        // SANDBOX or PRODUCTION
	StoreID           string `json:"store"`               // e.g., "APP_STORE", "PLAY_STORE"
	IsSandbox         bool   `json:"is_sandbox"`        // Explicit boolean for sandbox check if needed
	// Add other fields like currency, price if needed for logging or validation
}

// RevenueCatWebhookPayload represents the top-level structure of the webhook payload.
type RevenueCatWebhookPayload struct {
	Event       RevenueCatEvent `json:"event"`
	APIVersion  string          `json:"api_version"`
}

// --- Authentication Middleware ---

// RevenueCatAuthMiddleware verifies the Authorization header from RevenueCat.
func RevenueCatAuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		expectedAuth := "Bearer " + secret

		if authHeader == "" {
			fmt.Println("[Webhook Auth Error] Missing Authorization header")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		if !strings.EqualFold(authHeader, expectedAuth) { // Use case-insensitive compare just in case
			fmt.Printf("[Webhook Auth Error] Invalid Authorization header. Got: %s, Expected: %s\n", authHeader, expectedAuth)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Invalid authorization token"})
			return
		}

		c.Next()
	}
}

// --- Webhook Handler ---

// HandleRevenueCatWebhook processes incoming webhooks from RevenueCat for coin purchases.
func HandleRevenueCatWebhook(c *gin.Context, db *gorm.DB) {
	var payload RevenueCatWebhookPayload

	// 1. Bind JSON payload
	if err := c.ShouldBindJSON(&payload); err != nil {
		fmt.Printf("[Webhook Error] Failed to bind JSON: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	event := payload.Event
	fmt.Printf("[Webhook Received] Type: %s, UserID: %s, Product: %s, EventID: %s, TransID: %s, Env: %s\n",
		event.Type, event.AppUserID, event.ProductID, event.ID, event.TransactionID, event.Environment)

	// 2. Check Event Type (Focus on consumable purchases)
	// RevenueCat typically uses NON_RENEWING_PURCHASE for consumables.
	// INITIAL_PURCHASE might be used if it's the first time for *any* product for that user,
	// but NON_RENEWING_PURCHASE is more specific to the product type.
	if event.Type != "NON_RENEWING_PURCHASE" {
		fmt.Printf("[Webhook Info] Skipping event type '%s' for UserID: %s\n", event.Type, event.AppUserID)
		c.JSON(http.StatusOK, gin.H{"message": "Event type not relevant for coin grant"})
		return
	}

	// 3. Validate Input
	if event.AppUserID == "" || event.ProductID == "" || event.TransactionID == "" || event.ID == "" {
		fmt.Printf("[Webhook Error] Missing required fields in event payload for EventID: %s\n", event.ID)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required event fields"})
		return
	}

	// Convert AppUserID from string to uint
	userIDInt, err := strconv.ParseUint(event.AppUserID, 10, 64)
	if err != nil {
		fmt.Printf("[Webhook Error] Invalid AppUserID format '%s': %v\n", event.AppUserID, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format"})
		return
	}
	userID := uint(userIDInt)

	// 4. Determine Coin Amount
	coinAmount, ok := CoinAmounts[event.ProductID]
	if !ok {
		fmt.Printf("[Webhook Info] ProductID '%s' not configured for coins. EventID: %s\n", event.ProductID, event.ID)
		// Respond OK because we received and understood the event, even if we didn't act.
		c.JSON(http.StatusOK, gin.H{"message": "Product not configured for coin grant"})
		return
	}

	purchaseTime := time.UnixMilli(event.PurchasedAtMs)

	// 5. Process Purchase within Transaction
	err = db.Transaction(func(tx *gorm.DB) error {
		// 5a. Idempotency Check: Use TransactionID
		var existingPurchaseCount int64
		if err := tx.Model(&models.UserPurchase{}).Where("revenue_cat_trans_id = ?", event.TransactionID).Count(&existingPurchaseCount).Error; err != nil {
			// Allow not found errors, but report others
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				fmt.Printf("[Webhook Error] DB error checking existing purchase for TransID %s: %v\n", event.TransactionID, err)
				return fmt.Errorf("db error checking existing purchase: %w", err)
			}
			// Reset count if record not found specifically
			existingPurchaseCount = 0
		}

		if existingPurchaseCount > 0 {
			// Already processed, success (idempotency)
			fmt.Printf("[Webhook Info] TransactionID '%s' already processed. EventID: %s\n", event.TransactionID, event.ID)
			// Set a flag or return a specific error type if needed outside the transaction, otherwise just return nil
			return nil // Commit transaction (no changes made)
		}

		// 5b. Find the User
		var user models.User
		if err := tx.Where("id = ?", userID).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				fmt.Printf("[Webhook Error] User not found for AppUserID: %d. EventID: %s\n", userID, event.ID)
				// Specific error to handle outside the transaction
				return fmt.Errorf("user_not_found: %d", userID)
			}
			fmt.Printf("[Webhook Error] DB error finding user %d: %v\n", userID, err)
			return fmt.Errorf("db error finding user: %w", err) // Propagate DB error
		}

		// 5c. Create UserPurchase Record
		purchase := models.UserPurchase{
			UserID:              userID,
			RevenueCatProductID: event.ProductID,
			RevenueCatEventID:   event.ID,          // Store the ID of the specific webhook event processed
			RevenueCatTransID:   event.TransactionID, // Store the store's transaction ID
			CoinAmount:          coinAmount,
			PurchaseDate:        purchaseTime,
			// ProcessedAt, CreatedAt, UpdatedAt are handled by GORM or default Go time
		}
		if err := tx.Create(&purchase).Error; err != nil {
			fmt.Printf("[Webhook Error] Failed to create UserPurchase record for UserID %d, EventID %s: %v\n", userID, event.ID, err)
			return fmt.Errorf("failed to create purchase record: %w", err)
		}

		// 5d. Update User's Coin Balance (Atomic Update)
		if err := tx.Model(&user).UpdateColumn("shadow_coin", gorm.Expr("shadow_coin + ?", coinAmount)).Error; err != nil {
			fmt.Printf("[Webhook Error] Failed to update user %d coin balance: %v\n", userID, err)
			return fmt.Errorf("failed to update user balance: %w", err)
		}

		fmt.Printf("[Webhook Success] Processed event %s for user %d. Granted %d coins for product %s.\n", event.ID, userID, coinAmount, event.ProductID)
		return nil // Commit transaction
	})

	// Handle Transaction Results
	if err != nil {
		// Check for the specific 'user not found' error set earlier
		if strings.HasPrefix(err.Error(), "user_not_found:") {
			c.JSON(http.StatusNotFound, gin.H{"error": "User specified in webhook not found"})
			return
		}
		// Other transaction errors
		fmt.Printf("[Webhook Error] Transaction failed for EventID %s: %v\n", event.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process purchase transaction"})
		return
	}

	// If transaction was successful (or idempotent and did nothing)
	c.JSON(http.StatusOK, gin.H{"message": "Webhook processed successfully"})
}

// GetRevenueCatSecret retrieves the webhook secret from environment variables.
func GetRevenueCatSecret() string {
	return os.Getenv("REVENUECAT_WEBHOOK_SECRET")
}