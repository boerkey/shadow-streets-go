package models

import (
	"time"
)

// Message represents a chat message in the system
type ChatMessage struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	ChatPath  string    `json:"chatPath" gorm:"index"`
	Message   string    `json:"message"`
	UserName  string    `json:"user_name"`
	UserID    int       `json:"user_id"`
	ImgURL    string    `json:"img_url"`
	AvatarFrameID   uint8      `json:"avatar_frame_id"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
