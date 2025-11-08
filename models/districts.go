package models

import (
	"time"
)

type DistrictFightPhase struct {
	ID uint `gorm:"primary_key" json:"id"`
	Phase uint8 `gorm:"not null" json:"phase"`
	NextPhaseAt time.Time `gorm:"not null" json:"next_phase_at"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type DistrictOwner struct {
	ID uint `gorm:"primary_key" json:"id"`
	DistrictID uint `gorm:"not null" json:"district_id"` // comes from StreetData
	OwnerGangID uint `gorm:"not null" json:"owner_gang_id"`
	CollectedTributeAmount uint `gorm:"not null" json:"collected_tribute_amount"` // as money, later 50% will be converted to shadow coin
	OwningEndsAt *time.Time `gorm:"not null" json:"owning_ends_at"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type DistrictFightTarget struct {
	ID uint `gorm:"primary_key" json:"id"`
	DistrictID uint `gorm:"not null" json:"district_id"` // comes from StreetData
	GangID uint `gorm:"not null" json:"gang_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type DistrictFight struct {
	ID uint `gorm:"primary_key" json:"id"`
	DistrictID uint `gorm:"not null" json:"district_id"` // comes from StreetData
	UserID uint `gorm:"not null" json:"user_id"`
	GangID uint `gorm:"not null" json:"gang_id"`
	Points uint16 `gorm:"not null" json:"points"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}