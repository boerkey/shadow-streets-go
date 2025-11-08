package models

import (
	"time"

	"gorm.io/datatypes"
)

type DbConsumableItem struct {
	ID              uint16  `json:"id"`
	Type            uint8   `json:"type"`
	Name            string  `json:"name"`
	Energy          int     `json:"energy"`
	Health          float64 `json:"health"`
	Price           float64 `json:"price"`
	ProductionCost  float64 `json:"production_cost"`
	PricePerEnergy  float64 `json:"price_per_energy"`
	PricePerHealth  float64 `json:"price_per_health"`
	LegalRiskChance int     `json:"legal_risk_chance"`
	RequiredLevel   uint16  `json:"required_level"`
	Grade           uint8   `json:"grade"`
}

type DbGoodsItem struct {
	ID              uint16  `json:"id"`
	Type            uint8   `json:"type"`
	Name            string  `json:"name"`
	LegalRiskChance int     `json:"legal_risk_chance"`
	Price           float64 `json:"price"`
	RequiredLevel   uint16  `json:"required_level"`
	Grade           uint8   `json:"grade"`
	MaterialsToYieldOnDestroy []DbMaterialToCraft `json:"materials_to_yield_on_destroy"`
}

type DbWeaponItem struct {
	ID            uint16  `json:"id"`
	Type          uint8   `json:"type"`
	Name          string  `json:"name"`
	Damage        float32 `json:"damage"`
	Price         float64 `json:"price"`
	RequiredLevel uint16  `json:"required_level"`
	RequiredMaterialsToRepair []DbMaterialToCraft `json:"required_materials_to_repair"`
	RequiredMaterialsToUpgrade []DbMaterialToCraft `json:"required_materials_to_upgrade"`
	MaterialsToYieldOnDestroy []DbMaterialToCraft `json:"materials_to_yield_on_destroy"`
}

type DbArmorItem struct {
	ID            uint16  `json:"id"`
	Type          uint8   `json:"type"`
	Name          string  `json:"name"`
	Defence       float32 `json:"defence"`
	Price         int     `json:"price"`
	RequiredLevel uint16  `json:"required_level"`
	RequiredMaterialsToRepair []DbMaterialToCraft `json:"required_materials_to_repair"`
	RequiredMaterialsToUpgrade []DbMaterialToCraft `json:"required_materials_to_upgrade"`
	MaterialsToYieldOnDestroy []DbMaterialToCraft `json:"materials_to_yield_on_destroy"`
}

type DbHelmetItem struct {
	ID            uint16  `json:"id"`
	Type          uint8   `json:"type"`
	Name          string  `json:"name"`
	Health       float32 `json:"health"`
	Price         int     `json:"price"`
	RequiredLevel uint16  `json:"required_level"`
	RequiredMaterialsToRepair []DbMaterialToCraft `json:"required_materials_to_repair"`
	RequiredMaterialsToUpgrade []DbMaterialToCraft `json:"required_materials_to_upgrade"`
	MaterialsToYieldOnDestroy []DbMaterialToCraft `json:"materials_to_yield_on_destroy"`
}

type DbMaterialItem struct {
	ID                  uint16  `json:"id"`
	Type                uint8   `json:"type"`
	Name                string  `json:"name"`
	Grade               uint8   `json:"grade"`
	RequiredLevel       uint16  `json:"required_level"`
	RequiredMaterialsToCraft []DbMaterialToCraft `json:"required_materials_to_craft"`
	CraftingCost        float64 `json:"crafting_cost" gorm:"default:0"`
	Price               float64 `json:"price"`
	MaterialsToYieldOnDestroy []DbMaterialToCraft `json:"materials_to_yield_on_destroy"`
}

type DbProperty struct {
	ID          uint16  `json:"id"`
	Type        uint8   `json:"type"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	OS          string  `json:"os"`
}

type DbMaterialToCraft struct {
	ItemID uint16 `json:"item_id"`
	Amount     uint16 `json:"amount"`
}

type DbGuard struct {
	ID uint16 `json:"id"`
	Type uint8 `json:"type"`
	Name string `json:"name"`
	Description string `json:"description"`
	Cost uint16 `json:"cost"` // shadow coin
	Salary float64 `json:"salary"`
	Upgrades []DbGuardUpgrade `json:"upgrades"`
}

type DbGuardUpgrade struct {
	ID uint16 `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	Cost         []uint16               `json:"cost"`
	Bonus         []float64            `json:"bonus"`
	RequiredLevel []uint16 `json:"required_level"`
	RequiredMaterialsToUpgrade [][]DbMaterialToCraft `json:"required_materials_to_upgrade"`
	BaseValue float64 `json:"base_value"`
	NormalizerMultiplier float64 `json:"normalizer_multiplier"`
}

// SystemLog stores application logs in the database for better tracking and analysis
type SystemLog struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Level     string    `json:"level" gorm:"size:10;not null;index"` // INFO, WARN, ERROR, DEBUG
	Category  string    `json:"category" gorm:"size:50;not null;index"` // HOURLY_REPORT, GROUP_FIGHT, etc.
	Message   string    `json:"message" gorm:"type:text;not null"`
	Data      datatypes.JSON `json:"data" gorm:"type:json"` // Optional structured data
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime;index"`
}