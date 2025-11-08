package models

import (
	"time"

	"gorm.io/datatypes"
)

type Stats struct {
	Strength     float64 `json:"strength" gorm:"type:decimal(10,2)"`
	Dexterity    float64 `json:"dexterity" gorm:"type:decimal(10,2)"`
	Intelligence float64 `json:"intelligence" gorm:"type:decimal(10,2)"`
	Charisma     float64 `json:"charisma" gorm:"type:decimal(10,2)"`
}

type Job struct {
	ID               uint8   `json:"id"`
	Name             string  `json:"name"`
	RequiredLevel    uint16  `json:"required_level"`
	RequiredEnergy   float64 `json:"required_energy"`
	RecommendedStats Stats   `json:"recommended_stats"`
}

type PartyJob struct {
	ID               uint8   `json:"id"`
	Name             string  `json:"name"`
	Description      string  `json:"description"`
	RequiredLevel    uint16  `json:"required_level"`
	RequiredEnergy   float64 `json:"required_energy" gorm:"type:decimal(10,2)"`
	RecommendedStats Stats   `json:"recommended_stats"`
	RequiredCrew     uint16  `json:"required_crew"`
}

type Mission struct {
	ID             uint8   `json:"id"`
	Name           string  `json:"name"`
	RequiredLevel  uint16  `json:"required_level"`
	RequiredEnergy float64 `json:"required_energy" gorm:"type:decimal(10,2)"`
	Rounds         uint8   `json:"rounds"`
	DamagePerRound float64 `json:"damage_per_round" gorm:"type:decimal(10,2)"`
	TotalHealth    float64 `json:"total_health" gorm:"type:decimal(10,2)"`
}

type JobOutcome struct {
	Succeeded           bool              `json:"succeeded"`
	MoneyYield          float64           `json:"money_yield"` // Could be money or some resource
	ShadowCoinYield     float64           `json:"shadow_coin_yield"`
	StatusYield         uint8             `json:"status_yield"` // e.g., "FREE", "PRISON"
	StatusYieldDuration uint16            `json:"status_yield_duration"`
	ExperienceYield     float64           `json:"experience_yield"`
	ItemYield           datatypes.JSONMap `json:"item_yield" gorm:"type:json"`
	Message             string            `json:"message"`
	StatsGain           Stats             `json:"stats_gain"`
	HealthDamage        float64           `json:"health_damage" gorm:"type:decimal(10,2)"`
	ItemsDropped        int               `json:"items_dropped"` // Number of items dropped (0 if none)
}

// MissionStaticData contains only the non-localized, static data for a mission.
type MissionStaticData struct {
	ID             uint8
	Rounds         uint8
	RequiredLevel  uint16
	RequiredEnergy uint16
	DamagePerRound float64
	TotalHealth    float64
}

// Party represents a group formed for party jobs
type Party struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name"`
	OwnerID      int       `json:"owner_id"`
	JobID        int       `json:"job_id"`
	RequiredCrew int       `json:"required_crew"`
	Status       int       `json:"status"`
	Message      string    `json:"message"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	PartyCrew []PartyCrew `gorm:"foreignKey:PartyID;constraint:OnDelete:CASCADE;" json:"party_crew"`
	PartyResult []PartyResult `gorm:"foreignKey:PartyID;constraint:OnDelete:CASCADE;" json:"party_result"`
}

// PartyCrew represents a user in a party
type PartyCrew struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement:true"`
	PartyID   uint      `json:"party_id"`
	UserID    int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PartyResult represents the result of a completed party job
type PartyResult struct {
	ID              int       `json:"id" gorm:"primaryKey;autoIncrement:true"`
	PartyID         uint      `json:"party_id"`
	Succeeded       bool      `json:"succeeded"`
	MoneyYield      float64   `json:"money_yield"`
	ExperienceYield float64   `json:"experience_yield"`
	ShadowCoinYield float64   `json:"shadow_coin_yield"`
	StatusYield     uint8     `json:"status_yield"`
	StatusYieldDuration uint16 `json:"status_yield_duration"`
	StrengthYield     float64   `json:"strength_yield"`
	DexterityYield    float64   `json:"dexterity_yield"`
	IntelligenceYield float64   `json:"intelligence_yield"`
	CharismaYield     float64   `json:"charisma_yield"`
	ItemsYield        datatypes.JSON `json:"items_yield"`
	HealthDamage    float64   `json:"health_damage"`
	CreatedAt       time.Time `json:"created_at"`
}


// PartyStatusEnum defines possible party statuses
const (
	PartyStatusFree  = 0
	PartyStatusReady = 1
)

// CrewMemberResponse represents a party member with their stats
type CrewMemberResponse struct {
	ID           uint    `json:"id"`
	Name         string  `json:"name"`
	ImgURL       string  `json:"img_url"`
	Strength     float64 `json:"strength"`
	Dexterity    float64 `json:"dexterity"`
	Intelligence float64 `json:"intelligence"`
	Charisma     float64 `json:"charisma"`
	Level        uint16  `json:"level"`
	Energy       float64 `json:"energy"`
}

// PartyResponse is the API response format for party data
type PartyResponse struct {
	ID           uint                 `json:"id"`
	Name         string               `json:"name"`
	OwnerID      int                  `json:"owner_id"`
	JobID        int                  `json:"job_id"`
	Crew         []CrewMemberResponse `json:"crew"`
	RequiredCrew int                  `json:"required_crew"`
	Status       int                  `json:"status"`
	Message      string               `json:"message,omitempty"`
	Result       *PartyResultResponse `json:"result,omitempty"`
}

// PartyResultResponse is the response format for job results
type PartyResultResponse struct {
	Succeeded           bool              `json:"succeeded"`
	MoneyYield          float64           `json:"money_yield"`
	ExperienceYield     float64           `json:"experience_yield"`
	ShadowCoinYield     float64           `json:"shadow_coin_yield,omitempty"`
	StatusYield         uint8             `json:"status_yield,omitempty"`
	StatusYieldDuration uint16            `json:"status_yield_duration,omitempty"`
	StrengthYield       float64           `json:"strength_yield,omitempty"`
	DexterityYield      float64           `json:"dexterity_yield,omitempty"`
	IntelligenceYield   float64           `json:"intelligence_yield,omitempty"`
	CharismaYield       float64           `json:"charisma_yield,omitempty"`
	ItemsYield          []map[string]interface{} `json:"items_yield,omitempty"`
	HealthDamage        float64           `json:"health_damage,omitempty"`
	ResultCreatedAt     time.Time         `json:"result_created_at"`
}
