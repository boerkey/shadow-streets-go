package models

import (
	"time"
)

type GroupFight struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Type uint8 `gorm:"default:1" json:"type"` // 1 Bot fight, 2 Player fight
	Goal uint8 `gorm:"default:1" json:"goal"` // 1 means to blockage, later can be more specific goals
	Grade uint8 `gorm:"default:0" json:"grade"` // 0: Normal, 1: Weak, 2: Middle, 3: Strong
	Status uint8 `gorm:"default:0" json:"status"`
	Round uint8 `gorm:"default:0" json:"round"`
	EndRound uint8 `gorm:"default:0" json:"end_round"`
	PropertyID uint `gorm:"default:0" json:"property_id"` // If 0 means, property is not target
	LocationName string `gorm:"default:''" json:"location_name"`
	WinnerSide uint8 `gorm:"default:0" json:"winner_side"`
	LocationX int8 `gorm:"default:0" json:"location_x"`
	LocationY int8 `gorm:"default:0" json:"location_y"`
	LocationB uint8 `gorm:"default:0" json:"location_b"` // If 0 means, street is the target
	AverageDamage float64 `gorm:"default:0" json:"average_damage"`
	AverageDefence float64 `gorm:"default:0" json:"average_defence"`
	AverageHealth float64 `gorm:"default:0" json:"average_health"`
	AverageStrength float64 `gorm:"default:0" json:"average_strength"`
	AverageDexterity float64 `gorm:"default:0" json:"average_dexterity"`
	AverageIntelligence float64 `gorm:"default:0" json:"average_intelligence"`
	AverageCharisma float64 `gorm:"default:0" json:"average_charisma"`
	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	StartsAt *time.Time `gorm:"default:null" json:"starts_at"`

	GroupFightSides []GroupFightSide `gorm:"foreignKey:GroupFightID;constraint:OnDelete:CASCADE;" json:"group_fight_sides"`
	GroupFightUsers []GroupFightUser `gorm:"foreignKey:GroupFightID;constraint:OnDelete:CASCADE;" json:"group_fight_users"`
}

type GroupFightSide struct {
	ID uint `gorm:"primaryKey" json:"id"`
	GroupFightID uint `gorm:"index" json:"group_fight_id"`
	SideID uint `gorm:"default:1" json:"side_id"` // 1 attacker, 2 defender
	Name string `gorm:"default:''" json:"name"`
	ImgURL             string  `gorm:"type:varchar(300);default:''" json:"img_url"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type GroupFightUser struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Status uint8 `gorm:"default:1" json:"status"` // 0 - not in fight, 1 - in fight, 2 - dead
	Role uint8 `gorm:"default:1" json:"role"` // 1 - user, 2 - bot
	UserID uint `gorm:"index" json:"user_id"`
	SideID uint `gorm:"default:1" json:"side_id"` // 1 attacker, 2 defender
	GroupFightID uint `gorm:"index" json:"group_fight_id"`

	Strength float64 `gorm:"default:0" json:"strength"`
	Dexterity float64 `gorm:"default:0" json:"dexterity"`
	Intelligence float64 `gorm:"default:0" json:"intelligence"`
	Charisma float64 `gorm:"default:0" json:"charisma"`

	Damage float64 `gorm:"type:decimal(8,2)" json:"damage"` // Current damage (affected by health)
	Defence float64 `gorm:"type:decimal(8,2)" json:"defence"` // Current defence (affected by health)
	InitialDamage float64 `gorm:"type:decimal(8,2)" json:"initial_damage"` // Original damage at fight start
	InitialDefence float64 `gorm:"type:decimal(8,2)" json:"initial_defence"` // Original defence at fight start
	Health float64 `gorm:"type:decimal(8,2)" json:"health"`
	MaxHealth float64 `gorm:"type:decimal(8,2)" json:"max_health"`

	GainedMoney float64 `gorm:"type:decimal(8,2)" json:"gained_money"`
	GainedShadowCoin float64 `gorm:"type:decimal(8,2)" json:"gained_shadow_coin"`
	GainedExperience float64 `gorm:"type:decimal(8,2)" json:"gained_experience"`
	GainedPrestige float64 `gorm:"type:decimal(8,2)" json:"gained_prestige"`

	TotalDealtDamage float64 `gorm:"type:decimal(8,2)" json:"total_dealt_damage"`
	TotalReceivedDamage float64 `gorm:"type:decimal(8,2)" json:"total_received_damage"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

