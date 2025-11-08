package models

import (
	"time"

	"gorm.io/datatypes"
)

// SpecialOperation represents a story-based mission template
type SpecialOperation struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"size:100;not null"`
	Description string    `json:"description" gorm:"size:500"`
	Difficulty  uint8     `json:"difficulty" gorm:"not null"` // 1=SHORT, 2=MEDIUM, 3=LONG
	StartNodeID uint      `json:"start_node_id" gorm:"not null"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	Category    uint8     `json:"category"` // 1=heist, 2=infiltration, 3=negotiation, etc.
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SpecialOperationNode represents a single story node with choices
type SpecialOperationNode struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	OperationID     uint      `json:"operation_id" gorm:"not null"`
	NodeID          uint      `json:"node_id" gorm:"not null"` // unique within operation
	Title           string    `json:"title" gorm:"size:200"`
	StoryText       string    `json:"story_text" gorm:"type:text;not null"`
	IsEndNode       bool      `json:"is_end_node" gorm:"default:false"`
	UsesPlayerNames bool      `json:"uses_player_names" gorm:"default:false"` // If true, inject real player names
	PlayerNameSlots int       `json:"player_name_slots" gorm:"default:0"` // How many player names to inject
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SpecialOperationChoice represents a choice the player can make
type SpecialOperationChoice struct {
	ID                  uint      `json:"id" gorm:"primaryKey"`
	NodeID              uint      `json:"node_id" gorm:"not null"`
	ChoiceID            uint8     `json:"choice_id" gorm:"not null"` // 1, 2, 3, etc.
	ChoiceText          string    `json:"choice_text" gorm:"type:text;not null"`
	NextNodeID          uint      `json:"next_node_id" gorm:"default:0"` // 0 if end choice
	
	// Stat Requirements (user's stat must be >= required value for optimal outcome)
	RequiredStrength    uint      `json:"required_strength" gorm:"default:0"`
	RequiredDexterity   uint      `json:"required_dexterity" gorm:"default:0"`
	RequiredIntelligence uint     `json:"required_intelligence" gorm:"default:0"`
	RequiredCharisma    uint      `json:"required_charisma" gorm:"default:0"`
	RequiredLevel       uint16    `json:"required_level" gorm:"default:0"`
	RequiredMoney       uint      `json:"required_money" gorm:"default:0"`
	
	// Combat Requirements
	RequiredDamage      uint      `json:"required_damage" gorm:"default:0"` // Total weapon damage
	RequiredDefence     uint      `json:"required_defence" gorm:"default:0"` // Total armor defence
	
	RiskLevel           uint8     `json:"risk_level" gorm:"default:1"` // 1=low, 2=medium, 3=high
	FlavorText          string    `json:"flavor_text" gorm:"size:300"` // Additional description
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// SpecialOperationNodeEffect represents effects that happen when entering a node
type SpecialOperationNodeEffect struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	NodeID          uint      `json:"node_id" gorm:"not null"`
	EffectTypes     []uint8   `json:"effect_types" gorm:"type:json"` // Array of effect types [1,2,3]
	EffectValues    []float64 `json:"effect_values" gorm:"type:json"` // Array of effect values [10.5,20.0,30.0]
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SpecialOperationChoiceEffect represents effects that happen when making a choice
type SpecialOperationChoiceEffect struct {
	ID                  uint      `json:"id" gorm:"primaryKey"`
	ChoiceID            uint      `json:"choice_id" gorm:"not null"`
	EffectTypes         []uint8   `json:"effect_types" gorm:"type:json"` // Array of effect types [1,2,3]
	EffectValues        []float64 `json:"effect_values" gorm:"type:json"` // Array of effect values [10.5,20.0,30.0]
	StatCheckBonusTypes []uint8   `json:"stat_check_bonus_types" gorm:"type:json"` // Array of bonus effect types
	StatCheckBonusValues []float64 `json:"stat_check_bonus_values" gorm:"type:json"` // Array of bonus effect values
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// UserSpecialRunSession tracks an active operation session
type UserSpecialRunSession struct {
	ID                  uint                           `json:"id" gorm:"primaryKey"`
	UserID              uint                           `json:"user_id" gorm:"not null"`
	OperationID         uint                           `json:"operation_id" gorm:"not null"`
	Name                string                         `json:"name" gorm:"size:200;not null"` // Name of the operation
	Difficulty          uint8                          `json:"difficulty" gorm:"not null"` // 1=SHORT, 2=MEDIUM, 3=LONG
	Category            uint8                          `json:"category" gorm:"not null"`   // 1=Heist, 2=Infiltration, etc.
	CurrentNodeID       uint                           `json:"current_node_id" gorm:"not null"`
	InjectedPlayerNames string                         `json:"injected_player_names" gorm:"type:json"` // Store player names used in this session
	IsCompleted         bool                           `json:"is_completed" gorm:"default:false"`
	
	// Related records that will be deleted when this session is deleted
	Effects             []UserSpecialRunSessionEffect  `json:"effects" gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	Nodes               []UserSpecialRunSessionNode    `json:"nodes" gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	Choices             []UserSpecialRunSessionChoice  `json:"choices" gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE"`
	
	CreatedAt           time.Time                      `json:"created_at"`
	UpdatedAt           time.Time                      `json:"updated_at"`
}

// UserSpecialRunSessionEffect stores accumulated effects for a session
type UserSpecialRunSessionEffect struct {
	ID                 uint      `json:"id" gorm:"primaryKey"`
	SessionID          uint      `json:"session_id" gorm:"not null"`
	PrisonChance       float64   `json:"prison_chance" gorm:"type:decimal(5,2);default:0"`
	HospitalChance     float64   `json:"hospital_chance" gorm:"type:decimal(5,2);default:0"`
	TakenDamage        uint      `json:"taken_damage" gorm:"default:0"`
	GainedExperience   uint      `json:"gained_experience" gorm:"default:0"`
	GainedStrength     float64   `json:"gained_strength" gorm:"type:decimal(5,2);default:0"`
	GainedDexterity    float64   `json:"gained_dexterity" gorm:"type:decimal(5,2);default:0"`
	GainedIntelligence float64   `json:"gained_intelligence" gorm:"type:decimal(5,2);default:0"`
	GainedCharisma     float64   `json:"gained_charisma" gorm:"type:decimal(5,2);default:0"`
	GainedMoney        int       `json:"gained_money" gorm:"default:0"` // Can be negative
	GainedShadowCoin   uint8     `json:"gained_shadow_coin" gorm:"default:0"`
	
	// Item drops - JSON array of dropped items for UI display
	DroppedItems       datatypes.JSON `json:"dropped_items" gorm:"type:json"` // Array of DroppedItem objects
	
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// UserSpecialRunSessionNode stores the actual node data for a session (stable content)
type UserSpecialRunSessionNode struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	SessionID uint      `json:"session_id" gorm:"not null"`
	NodeID    uint      `json:"node_id" gorm:"not null"` // The node ID within this session
	Title     string    `json:"title" gorm:"size:200"`
	StoryText string    `json:"story_text" gorm:"type:text;not null"` // Already processed with player names
	IsEndNode bool      `json:"is_end_node" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserSpecialRunSessionChoice stores the actual choice data for a session (stable content)
type UserSpecialRunSessionChoice struct {
	ID                  uint      `json:"id" gorm:"primaryKey"`
	SessionID           uint      `json:"session_id" gorm:"not null"`
	NodeID              uint      `json:"node_id" gorm:"not null"` // Which node this choice belongs to
	ChoiceID            uint8     `json:"choice_id" gorm:"not null"` // 1, 2, 3, etc.
	ChoiceText          string    `json:"choice_text" gorm:"type:text;not null"`
	NextNodeID          uint      `json:"next_node_id" gorm:"default:0"` // 0 if end choice
	
	// Stat Requirements (already determined when session created)
	RequiredStrength    uint      `json:"required_strength" gorm:"default:0"`
	RequiredDexterity   uint      `json:"required_dexterity" gorm:"default:0"`
	RequiredIntelligence uint     `json:"required_intelligence" gorm:"default:0"`
	RequiredCharisma    uint      `json:"required_charisma" gorm:"default:0"`
	RequiredLevel       uint16    `json:"required_level" gorm:"default:0"`
	RequiredMoney       uint      `json:"required_money" gorm:"default:0"`
	RequiredDamage      uint      `json:"required_damage" gorm:"default:0"`
	RequiredDefence     uint      `json:"required_defence" gorm:"default:0"`
	
	RiskLevel           uint8     `json:"risk_level" gorm:"default:1"`
	FlavorText          string    `json:"flavor_text" gorm:"size:300"`
	
	// Pre-calculated effects (stored as JSON using datatypes.JSON to avoid GORM binary encoding issues)
	EffectTypes              datatypes.JSON `json:"effect_types" gorm:"type:json"`
	EffectValues             datatypes.JSON `json:"effect_values" gorm:"type:json"`
	StatCheckBonusTypes      datatypes.JSON `json:"stat_check_bonus_types" gorm:"type:json"`
	StatCheckBonusValues     datatypes.JSON `json:"stat_check_bonus_values" gorm:"type:json"`
	
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// DroppedItem represents a single item drop from special operations
type DroppedItem struct {
	ItemID   uint  `json:"item_id"`   // The actual item ID that was dropped
	ItemType uint8 `json:"item_type"` // Item type (1=weapon, 2=armor, 3=consumable, etc.)
	Amount   uint  `json:"amount"`    // Quantity dropped (usually 1 for weapons/armor, more for consumables)
}

// AccumulatedEffects represents the running total of effects during an operation
type AccumulatedEffects struct {
	PrisonChance       float64 `json:"prison_chance"`
	HospitalChance     float64 `json:"hospital_chance"`
	TakenDamage        uint    `json:"taken_damage"`
	GainedExperience   uint    `json:"gained_experience"`
	GainedStrength     float64 `json:"gained_strength"`
	GainedDexterity    float64 `json:"gained_dexterity"`
	GainedIntelligence float64 `json:"gained_intelligence"`
	GainedCharisma     float64 `json:"gained_charisma"`
	GainedMoney        int     `json:"gained_money"` // Can be negative
	GainedShadowCoin   uint8   `json:"gained_shadow_coin"`
}

// Effect Types (numeric enums)
const (
	EFFECT_PRISON_CHANCE   uint8 = 1
	EFFECT_HOSPITAL_CHANCE uint8 = 2
	EFFECT_DAMAGE          uint8 = 3
	EFFECT_EXPERIENCE      uint8 = 4
	EFFECT_STRENGTH        uint8 = 5
	EFFECT_DEXTERITY       uint8 = 6
	EFFECT_INTELLIGENCE    uint8 = 7
	EFFECT_CHARISMA        uint8 = 8
	EFFECT_MONEY           uint8 = 9
	EFFECT_SHADOW_COIN     uint8 = 10
	EFFECT_ITEM_DROP       uint8 = 11  // For future item drop system
)

// Operation Difficulties
const (
	DIFFICULTY_SHORT  uint8 = 1
	DIFFICULTY_MEDIUM uint8 = 2
	DIFFICULTY_LONG   uint8 = 3
)

// Risk Levels
const (
	RISK_LOW    uint8 = 1
	RISK_MEDIUM uint8 = 2
	RISK_HIGH   uint8 = 3
)

// Operation categories (3 focused categories with specialized bonuses)
const (
	CATEGORY_TRAINING uint8 = 1 // Stat bonuses (+50% strength, dexterity, intelligence, charisma)
	CATEGORY_HEIST    uint8 = 2 // Money bonuses (+50% money and shadow coin rewards)
	CATEGORY_RAID     uint8 = 3 // Item bonuses (+50% item drop chance and quality)
) 