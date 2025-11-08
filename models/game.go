package models

import (
	"time"

	"gorm.io/datatypes"
)

type BuildingPropertyInfo struct {
	Type       uint8  `json:"type"`
	Name       string `json:"name"`
	BuildingID uint8  `json:"building_id"`
	LocationX  int8   `json:"location_x"`
	LocationY  int8   `json:"location_y"`
}

type GameStats struct {
	ID                  uint    `gorm:"primaryKey" json:"id"`
	AverageStrength     float32 `json:"average_strength" gorm:"type:decimal(12,2)"`
	AverageDexterity    float32 `json:"average_dexterity" gorm:"type:decimal(12,2)"`
	AverageIntelligence float32 `json:"average_intelligence" gorm:"type:decimal(12,2)"`
	AverageCharisma     float32 `json:"average_charisma" gorm:"type:decimal(12,2)"`
	AverageLevel        float32 `json:"average_level" gorm:"type:decimal(10,2)"`
	AverageMoney        float32 `json:"average_money" gorm:"type:decimal(12,2)"`
	ActivePlayers       uint    `json:"active_players" gorm:"type:uint"`
	TotalPlayers        uint    `json:"total_players" gorm:"type:uint"`
	CreatedAt           time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type GameTimeout struct {
	ID uint `gorm:"primaryKey" json:"id"`
	DailyQuestsResetAt *time.Time `json:"daily_quests_reset_at"`
	DailyAdsResetAt *time.Time `json:"daily_ads_reset_at"`
	DailyPacksResetAt *time.Time `json:"daily_packs_reset_at"`
	PropertyMaintenancesResetAt *time.Time `json:"property_maintenances_reset_at"`
	GameBotsResetAt *time.Time `json:"game_bots_reset_at"`
	HourlyReportResetAt *time.Time `json:"hourly_reports_reset_at"`
	DailyReportResetAt *time.Time `json:"daily_reports_reset_at"`
	BuyStuffFromUserPropertiesResetAt *time.Time `json:"buy_stuff_from_user_properties_reset_at"`
}

type StreetData struct {
	ID             uint    `gorm:"primaryKey" json:"id"`
	Name           string  `json:"name"`
	Description    string  `gorm:"size:300" json:"description"`
	EconomicBonus  float32 `json:"economic_bonus" gorm:"type:decimal(10,2)"`
	MoneyGainBonus float32 `json:"money_gain_bonus" gorm:"type:decimal(10,2)"`
	StatGainBonus  float32 `json:"stat_gain_bonus" gorm:"type:decimal(10,2)"`
	LocationX      int8    `json:"location_x"`
	LocationY      int8    `json:"location_y"`
}

type PropertyUpgradeData struct {
	ID                           uint                 `gorm:"primaryKey" json:"id"`
	Name                         string               `json:"name"`
	Description                  string               `gorm:"size:300" json:"description"`
	Type                         uint8                `json:"type"`
	Cost                         []uint               `json:"cost"`
	Bonus                        []float64            `json:"bonus"`
	Bonuses                      []map[string]float64 `gorm:"type:json" json:"bonuses"`
	BonusType                    []string             `gorm:"type:json" json:"bonus_type,omitempty"`
	RequiredMaterialsToUpgrade [][]DbMaterialToCraft `gorm:"type:json" json:"required_materials_to_upgrade"`
	NormalizerMultiplier         float32              `json:"normalizer_multiplier" gorm:"type:decimal(10,2); default:1"`
	BonusIndicatorStartCharacter string               `json:"bonus_indicator_start_character" gorm:"type:json; default:''"`
	BonusIndicatorEndCharacter   string               `json:"bonus_indicator_end_character" gorm:"type:json default ''"`
	MaxLevel                     uint8                `json:"max_level"`
}

type BoostData struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Description string `json:"description"`
	Name string `json:"name"`
	Price uint `json:"price"` // shadow coin
	BonusKeys []string `gorm:"type:json" json:"bonus_keys"`
	BonusValues []float64 `gorm:"type:json" json:"bonus_values"`
	BonusMultiplier float64 `json:"bonus_multiplier"`
	Duration uint `json:"duration"` // as hours
	ImageID uint `json:"image_id" gorm:"default:0"`
}

type Pack struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Name string `json:"name"`
	Type uint8 `json:"type"`
	ImageID uint8 `json:"image_id" gorm:"default:0"`
	Description string `json:"description"`
	Price uint `json:"price"` // shadow coin
	Content datatypes.JSONMap `gorm:"type:json" json:"content"`
	DailyLimit uint `json:"daily_limit" gorm:"default:0"`
}

type Report struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Status uint8 `json:"status"`
	UserID uint `json:"user_id"`
	ReportingUserID uint `json:"reporting_user_id"`
	Type uint8 `json:"type"`	
	Content string `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Announcement struct {
	ID uint `gorm:"primary_key" json:"id"`
	Title string `gorm:"not null" json:"title"`
	Description string `gorm:"not null" json:"description"`
	ViewAmount uint `gorm:"not null" json:"view_amount"`
	Vote int `gorm:"-" json:"vote"` // Virtual field for vote sum, can be negative, not stored in database
	CreatedAt *time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt *time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedAgo string `gorm:"-" json:"created_ago"`
}

type AnnouncementVote struct {
	ID uint `gorm:"primary_key" json:"id"`
	AnnouncementID uint `gorm:"not null" json:"announcement_id"`
	UserID uint `gorm:"not null" json:"user_id"`
	Vote int8 `gorm:"default:0" json:"vote"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}