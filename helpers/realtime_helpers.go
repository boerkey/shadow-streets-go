package helpers

import (
	"encoding/json"
	"time"

	"shadow-streets/models"

	"gorm.io/gorm"
)

// MessageService handles operations on chat messages
type MessageService struct {
	db *gorm.DB
}

// MessagePayload represents the structure of incoming WebSocket messages
type MessagePayload struct {
	Message  string `json:"message"`
	UserName string `json:"user_name"`
	UserID   int    `json:"user_id"`
	ImgURL   string `json:"img_url"`
	AvatarFrameID  uint8  `json:"avatar_frame_id"`
}

// NewMessageService creates a new instance of MessageService
func NewMessageService(db *gorm.DB) *MessageService {
	return &MessageService{db: db}
}

// CreateMessage creates a new message from WebSocket data
func (s *MessageService) CreateMessage(chatPath string, data []byte) (*models.ChatMessage, error) {
	var payload MessagePayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	message := &models.ChatMessage{
		ChatPath:  chatPath,
		Message:   payload.Message,
		UserName:  payload.UserName,
		UserID:    payload.UserID,
		ImgURL:    payload.ImgURL,
		AvatarFrameID:   payload.AvatarFrameID,
	}

	if err := s.db.Create(message).Error; err != nil {
		return nil, err
	}

	return message, nil
}

// GetMessages retrieves the most recent messages for a chat path
func (s *MessageService) GetMessages(chatPath string, limit int) ([]models.ChatMessage, error) {
	var messages []models.ChatMessage

	err := s.db.Where("chat_path = ?", chatPath).
		Order("created_at desc").
		Limit(limit).
		Find(&messages).Error

	if err != nil {
		return nil, err
	}

	// Reverse the messages to show oldest first
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// MarkAsRead marks messages as read (can be implemented if needed)
func (s *MessageService) MarkAsRead(chatPath string, userID string) error {
	// Implementation for marking messages as read
	// This would depend on your specific needs
	return nil
}

// GetActiveUsers returns a list of all active users in the game
func GetActiveUsers(db *gorm.DB, hours int64) ([]models.User, error) {
	var users []models.User
	// Get users who were active in the last hour
	err := db.Where("last_activity > ?", time.Now().Add(-time.Duration(hours)*time.Hour)).Find(&users).Error
	return users, err
}
