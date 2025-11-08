package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/datatypes"
)

type UserProperty struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	PrivateUserID uint   `gorm:"default:0" json:"private_user_id"`
	UserID        uint   `gorm:"not null" json:"user_id"`
	Status        uint8  `gorm:"default:1" json:"status"`
	Health        uint8  `gorm:"default:100" json:"health"`
	Name          string `json:"name"`

	Type            uint8  `json:"type"`
	UsageFee        float64 `gorm:"type:decimal(4,2);default: 0" json:"usage_fee"`
	LocationX       int8   `gorm:"default:0" json:"location_x"`
	LocationY       int8   `gorm:"default:0" json:"location_y"`
	LocationB       uint8  `gorm:"default:1" json:"location_b"`
	LocationF       int16  `gorm:"default:0" json:"location_f"`
	SalePrice       uint   `gorm:"default:0" json:"sale_price"`
	MaintenanceCost uint32 `gorm:"default:0" json:"maintenance_cost"`
	Money           uint32 `gorm:"default:0" json:"money"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	PrivateItems      []PropertyPrivateItem      `gorm:"foreignKey:PropertyID;references:ID;constraint:OnDelete:CASCADE" json:"private_items"`
	PublicItems       []PropertyPublicItem       `gorm:"foreignKey:PropertyID;references:ID;constraint:OnDelete:CASCADE" json:"public_items"`
	UserSpecificItems []PropertyUserSpecificItem `gorm:"foreignKey:PropertyID;references:ID;constraint:OnDelete:CASCADE" json:"user_specific_items"`
	Upgrades          []PropertyUpgrade          `gorm:"foreignKey:PropertyID;references:ID;constraint:OnDelete:CASCADE" json:"upgrades"`
	Visitors          []PropertyVisitor          `gorm:"foreignKey:PropertyID;references:ID;constraint:OnDelete:CASCADE" json:"visitors"`
}

type PropertyPrivateItem struct {
	ID         uint              `gorm:"primaryKey" json:"id"`
	PropertyID uint              `gorm:"not null" json:"property_id"` // Foreign key to UserProperty
	Name       string            `json:"name"`
	Amount     int               `json:"amount"`
	Type       uint8             `json:"type"`
	ItemID     uint16            `json:"item_id"`
	Energy     uint8             `json:"energy"`  // Retained for backward compatibility
	Health     uint8             `json:"health"`  // Retained for backward compatibility
	Damage        float64           `gorm:"type:decimal(5,2)" json:"damage"`
	Defence       float64           `gorm:"type:decimal(5,2)" json:"defence"`
	Properties datatypes.JSONMap `gorm:"type:json" json:"properties,omitempty"` // Retained for backward compatibility

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type PropertyPublicItem struct {
	ID            uint              `gorm:"primaryKey" json:"id"`
	PropertyID    uint              `gorm:"not null" json:"property_id"`
	Name          string            `json:"name"`
	Amount        int               `json:"amount"`
	Type          uint8             `json:"type"`
	ItemID        uint16            `json:"item_id"`
	Price         float64           `gorm:"type:decimal(10,2)" json:"price"`
	BuyPrice      float64           `gorm:"type:decimal(10,2);default:0" json:"buy_price"`
	AuctionEntrancePrice float64           `gorm:"type:decimal(10,2);default:0" json:"auction_entrance_price"`
	PriceModifier float64           `gorm:"type:decimal(10,2);default:0" json:"price_modifier"`
	Energy        uint8             `json:"energy"`  // Retained for backward compatibility
	Health        float64           `gorm:"type:decimal(8,2);default:100" json:"health"`	
	Damage        float64           `gorm:"type:decimal(8,2)" json:"damage"`
	Defence       float64           `gorm:"type:decimal(8,2)" json:"defence"`
	Properties    datatypes.JSONMap `gorm:"type:json" json:"properties,omitempty"` // Retained for backward compatibility

	BaseMainStats datatypes.JSONMap `gorm:"type:json" json:"base_main_stats,omitempty"`
	BaseSubStats  datatypes.JSONMap `gorm:"type:json" json:"base_sub_stats,omitempty"`

	Quality       uint8             `gorm:"default:0" json:"quality"`
	RequiredLevel uint16            `gorm:"default:0" json:"required_level"`
	Grade         uint8             `gorm:"default:0" json:"grade"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	AuctionEndAt *time.Time `json:"auction_end_at"`
}

type PropertyAuctionBid struct {
	ID         uint  `gorm:"primaryKey" json:"id"`
	PublicItemID uint  `gorm:"not null" json:"public_item_id"`
	PropertyID uint  `gorm:"not null" json:"property_id"`
	UserID     uint  `gorm:"not null" json:"user_id"`
	BidAmount  float64 `gorm:"type:decimal(10,2)" json:"bid_amount"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}

type PropertyUserSpecificItem struct {
	ID            uint              `gorm:"primaryKey" json:"id"`
	PropertyID    uint              `gorm:"not null" json:"property_id"`
	UserID        uint              `gorm:"not null" json:"user_id"`
	Name          string            `json:"name"`
	Amount        int               `json:"amount"`
	Type          uint8             `json:"type"`
	ItemID        uint16            `json:"item_id"`
	Price         float64           `gorm:"type:decimal(10,2)" json:"price"`
	BuyPrice      float64           `gorm:"type:decimal(10,2);default:0" json:"buy_price"`
	PriceModifier float64           `gorm:"type:decimal(10,2);default:0" json:"price_modifier"`
	Energy        uint8             `json:"energy"`  // Retained for backward compatibility
	Health        uint8             `json:"health"`  // Retained for backward compatibility
	Damage        float64           `gorm:"type:decimal(5,2)" json:"damage"`
	Defence       float64           `gorm:"type:decimal(5,2)" json:"defence"`
	Properties    datatypes.JSONMap `gorm:"type:json" json:"properties,omitempty"` // Retained for backward compatibility

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type PropertyUpgrade struct {
	ID         uint  `gorm:"primaryKey" json:"id"`
	PropertyID uint  `gorm:"not null" json:"property_id"`
	Type       uint8 `json:"type"`
	UpgradeID  uint  `json:"upgrade_id"`
	Level      uint8 `json:"level"`
}

type PropertyVisitor struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	PropertyID     uint      `gorm:"not null" json:"property_id"`
	UserID         uint      `gorm:"not null" json:"user_id"`
	Name           string    `json:"name"`
	ImgUrl         string    `json:"img_url"`
	Message        string    `json:"message"`
	NumberOfVisits uint      `gorm:"default:0" json:"number_of_visits"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type PropertyUserSpecificItemGeneration struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	PropertyID  uint      `gorm:"not null" json:"property_id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	GeneratedAt time.Time `gorm:"autoCreateTime" json:"generated_at"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type PropertyItemProduction struct {
	ID             uint   `gorm:"primaryKey" json:"id"`
	Status         uint8  `gorm:"default:0" json:"status"`
	PropertyID     uint   `gorm:"not null;index" json:"property_id"`
	ItemType       uint8  `json:"item_type"`
	ItemID         uint16 `json:"item_id"`
	ProducedAmount uint16 `json:"produced_amount"`

	ProductionEndAt time.Time `gorm:"autoCreateTime" json:"production_end_at"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type CardArray []uint16

func (ca *CardArray) Scan(value interface{}) error {
	if value == nil {
		*ca = CardArray{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("invalid type for CardArray")
	}
	return json.Unmarshal(bytes, ca)
}

func (ca CardArray) Value() (driver.Value, error) {
	if ca == nil {
		return nil, nil
	}
	return json.Marshal(ca)
}

type PropertyCasinoBet struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Status       uint8     `gorm:"default:0" json:"status"`
	PropertyID   uint      `gorm:"not null" json:"property_id"`
	UserID       uint      `gorm:"not null" json:"user_id"`
	GameID       uint8     `json:"game_id"`
	BetAmount    uint      `json:"bet_amount"`
	ResultAmount int       `json:"result_amount"`
	PlayerCards  CardArray `gorm:"type:json" json:"player_cards"`
	DealerCards  CardArray `gorm:"type:json" json:"dealer_cards"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// AuctionNotification contains data needed for auction notifications
type AuctionNotification struct {
	PropertyID uint
	PropertyName string
	StreetName string
	ItemName string
	AuctionEndAt time.Time
	EntrancePrice float64
}
