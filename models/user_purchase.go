package models

import (
	"time"

	"gorm.io/gorm"
)

// UserPurchase stores a record of a completed purchase.
type UserPurchase struct {
	ID                  uint      `gorm:"primarykey" json:"id"`
	UserID              uint      `gorm:"index;not null" json:"user_id"` // Foreign key to User
	RevenueCatProductID string    `gorm:"type:varchar(255);not null" json:"revenue_cat_product_id"`
	RevenueCatEventID   string    `gorm:"type:varchar(255);index;not null" json:"revenue_cat_event_id"`   // Unique ID for the RevenueCat event
	RevenueCatTransID   string    `gorm:"type:varchar(255);index;not null" json:"revenue_cat_trans_id"` // Original transaction ID from the store
	CoinAmount          uint32    `gorm:"not null" json:"coin_amount"`                                  // How many shadow_coins were granted
	PurchaseDate        time.Time `gorm:"not null" json:"purchase_date"`                                // Time the event occurred according to RevenueCat
	ProcessedAt         time.Time `gorm:"autoCreateTime" json:"processed_at"`                           // Time the webhook processed this event
	CreatedAt           time.Time `json:"-"`
	UpdatedAt           time.Time `json:"-"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`
}

// You might want to add table name specification if needed
// func (UserPurchase) TableName() string {
//  return "user_purchases"
// } 

