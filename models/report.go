package models

import (
	"time"

	"gorm.io/datatypes"
)

type DailyReport struct {	
	ID        uint      `json:"id" gorm:"primaryKey"`
	ActivePlayers int `json:"active_players"`
	ActiveHours datatypes.JSON `json:"active_hours" gorm:"type:json"`
	
	// Enhanced metrics - easy to implement
	TotalRegistrations    int     `json:"total_registrations"`
	TotalFights          int     `json:"total_fights"`
	TotalGroupFights     int     `json:"total_group_fights"`
	TotalJobs            int     `json:"total_jobs"`
	TotalMissions        int     `json:"total_missions"`
	TotalDeaths          int     `json:"total_deaths"`
	PropertyTransactions int     `json:"property_transactions"`
	MoneyFlowTotal       float64 `gorm:"type:decimal(15,2)" json:"money_flow_total"`
	ShadowCoinFlow       float64 `gorm:"type:decimal(15,2)" json:"shadow_coin_flow"`
	
	// Enhanced metrics - medium difficulty  
	PeakConcurrentPlayers int    `json:"peak_concurrent_players"`
	TopDistricts         datatypes.JSON `json:"top_districts" gorm:"type:json"`
	EconomicMetrics      datatypes.JSON `json:"economic_metrics" gorm:"type:json"`
	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type HourlyReport struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ActivePlayers int `json:"active_players"`
	
	// Enhanced metrics - easy to implement
	NewRegistrations     int     `json:"new_registrations"`
	TotalFights         int     `json:"total_fights"`
	TotalGroupFights    int     `json:"total_group_fights"`
	TotalJobs           int     `json:"total_jobs"`
	TotalMissions       int     `json:"total_missions"`
	TotalDeaths         int     `json:"total_deaths"`
	PropertyTransactions int    `json:"property_transactions"`
	MoneyFlowHourly     float64 `gorm:"type:decimal(15,2)" json:"money_flow_hourly"`
	ShadowCoinFlow      float64 `gorm:"type:decimal(15,2)" json:"shadow_coin_flow"`
	
	// Enhanced metrics - medium difficulty
	PeakConcurrent      int    `json:"peak_concurrent"`
	TopDistricts        datatypes.JSON `json:"top_districts" gorm:"type:json"`
	EconomicMetrics     datatypes.JSON `json:"economic_metrics" gorm:"type:json"`
	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}