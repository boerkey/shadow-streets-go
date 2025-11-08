package models

import "time"

type Gang struct {
	ID          uint64 `gorm:"primary_key" json:"id"`
	Name        string `gorm:"size:255" json:"name"`
	OwnerID     uint64 `json:"owner_id"`
	ImgURL      string `json:"img_url"`
	BountyPoint uint64 `json:"bounty_point"`
	Money       uint64 `json:"money"`
	MemberAmount int    `json:"member_amount"`
	TotalPrestige float64 `json:"total_prestige"`
	Applications []GangApplication `gorm:"foreignKey:GangID;constraint:OnDelete:CASCADE;" json:"applications"`
	CreatedAt    *time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type GangApplication struct {
	ID     uint64 `gorm:"primary_key" json:"id"`
	GangID uint64 `json:"gang_id"`
	UserID uint64 `json:"user_id"`
	Name   string `gorm:"size:255" json:"name"`
	Level  uint64 `json:"level"`
}

type GangUpgrade struct {
	ID        uint64 `gorm:"primary_key" json:"id"`
	GangID    uint64 `json:"gang_id"`
	UpgradeID uint64 `json:"upgrade_id"`
	Level     uint64 `json:"level"`
}

type GangUpgradeData struct {
	ID              uint64    `gorm:"primary_key" json:"id"`
	Name            string    `gorm:"size:255" json:"name"`
	Description     string    `gorm:"size:255" json:"description"`
	Cost            []float64 `gorm:"type:json" json:"cost"`
	BountyPointCost []float64 `gorm:"type:json" json:"bounty_point_cost"`
	Bonus           []float64 `gorm:"type:json" json:"bonus"`
	BonusType       []string  `gorm:"type:json" json:"bonus_type,omitempty"`
	NormalizerMultiplier         float32    `json:"normalizer_multiplier" gorm:"type:decimal(10,2); default:1"`
	BonusIndicatorStartCharacter string     `json:"bonus_indicator_start_character" gorm:"type:json"`
	BonusIndicatorEndCharacter   string     `json:"bonus_indicator_end_character" gorm:"type:json"`
	MaxLevel        uint8     `json:"max_level"`
}
