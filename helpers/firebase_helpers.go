package helpers

import (
	"context"
	"fmt"
	"log"
	"shadow-streets/config"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// ChatMessage defines the structure for messages stored in Firebase RTDB.
// Tags match the fields shown in the user's image.
type ChatMessage struct {
	Date     int64  `json:"date"`
	ImgURL   string `json:"img_url,omitempty"`
	Message  string `json:"message"`
	UserID   uint   `json:"user_id"`
	UserName string `json:"user_name"`
}

// PushMessageToChatPath pushes a new message object to a specific path in Firebase RTDB.
func PushMessageToChatPath(ctx context.Context, path string, msg ChatMessage) error {
	if config.FirebaseApp == nil {
		return fmt.Errorf("firebase app not initialized")
	}
	// Get a database client from the Firebase app instance.
	client, err := config.FirebaseApp.Database(ctx)
	if err != nil {
		return fmt.Errorf("error getting Realtime Database client: %v", err)
	}

	// Get a reference to the specified path.
	ref := client.NewRef(path)

	// Push the new message to the location. Push generates a unique key.
	_, err = ref.Push(ctx, &msg)
	if err != nil {
		return fmt.Errorf("error pushing message to Firebase path '%s': %v", path, err)
	}

	// Optional: Log success for debugging - consider removing in production if too verbose
	log.Printf("Message sent to Firebase RTDB path: %s by user %d", path, msg.UserID)

	return nil
}

// SendSystemMessageToAllChats sends a message from the System user to all chat channels.
// If a database is provided in the context, it will also store the message in the database.
func SendSystemMessageToAllChats(ctx context.Context, db *gorm.DB, messageContent string) {
	if config.FirebaseApp == nil {
		log.Printf("[ERROR] Cannot send system message: Firebase app not initialized")
		return
	}

	// Define all chat paths
	chatPaths := []string{
		"Chat/global",
		"Chat/en",
		"Chat/tr",
	}

	// Create the Firebase message (maintaining backward compatibility)
	firebaseMessage := ChatMessage{
		Date:     time.Now().UnixMilli(),
		ImgURL:   "",
		Message:  messageContent,
		UserID:   constants.SYSTEM_USER_ID,
		UserName: "System",
	}


	// Send to each chat path
	for _, path := range chatPaths {
		// Run each send in a separate goroutine to avoid blocking
		go func(p string) {
			// Store in database if available
			if db != nil {
				dbMessage := models.ChatMessage{
					ChatPath:  p,
					Message:   messageContent,
					UserName:  "System",
					UserID:    int(constants.SYSTEM_USER_ID),
						ImgURL:    "",
				}
				if err := db.Create(&dbMessage).Error; err != nil {
					log.Printf("[ERROR] Failed to store system message in database for path '%s': %v", p, err)
				}
			}

			// Send to Firebase (maintaining backward compatibility)
			if err := PushMessageToChatPath(ctx, p, firebaseMessage); err != nil {
				log.Printf("[ERROR] Failed to send system message to Firebase path '%s': %v", p, err)
			}
		}(path)
	}
}

// SendSystemMessageToGangChat saves a system message to the database for a specific gang chat.
func SendSystemMessageToGangChat(db *gorm.DB, gangID uint, messageContent string) {
	// FirebaseApp check might be removable if Firebase is fully replaced for this.
	// if config.FirebaseApp == nil {
	// 	log.Printf("[ERROR] Cannot send gang system message: Firebase app not initialized")
	// 	return
	// }

	chatPath := fmt.Sprintf("Chat/gang/%d", gangID)

	dbMessage := models.ChatMessage{
		ChatPath:  chatPath,
		Message:   messageContent,
		UserName:  "System", // Consistent with other system messages
		UserID:    constants.SYSTEM_USER_ID, // Ensure SYSTEM_USER_ID is int or cast appropriately
		ImgURL:    "", // No image for system messages
		// Date:      time.Now().UnixMilli(), // Removed - GORM handles CreatedAt automatically
		// Add any other required fields from models.ChatMessage (e.g., ReadBy, IsSystemMessage)
	}

	// Save to primary database. This is a blocking operation.
	// If non-blocking is desired, this could be wrapped in a goroutine,
	// but error handling becomes more complex (e.g., need a channel or callback).
	if err := db.Create(&dbMessage).Error; err != nil {
		log.Printf("[ERROR] Failed to save system message to database for gang chat path '%s': %v", chatPath, err)
		// Depending on requirements, you might want to return the error or handle it further.
	}

}