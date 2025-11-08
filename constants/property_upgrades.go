package constants

import (
	"shadow-streets/models"
)

// FlatUpgrade1 Increases Max HP & Energy
var FlatUpgrade1 = models.PropertyUpgradeData{
	ID:                           1,
	Name:                         "Living Comfort",
	Type:                         PROPERTY_TYPE_FLAT,
	Cost:                         []uint{20000, 30000, 50000, 100000, 250000},
	Bonus:                        []float64{25, 50, 80, 110, 150},
	BonusType:                    []string{USER_BONUS_TYPE_MAX_HEALTH, USER_BONUS_TYPE_MAX_ENERGY},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (2 materials) - +50%
		{
			{ItemID: Material_1_ScrapMetal, Amount: 150},
			{ItemID: Material_2_WoodPlanks, Amount: 120},
		},
		// Level 2 (3 materials) - +45%
		{
			{ItemID: Material_3_PlasticBits, Amount: 75},
			{ItemID: Material_4_Wires, Amount: 60},
			{ItemID: Material_5_MetalSheets, Amount: 45},
		},
		// Level 3 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_6_HardwoodPanels, Amount: 16},
			{ItemID: Material_7_ReinforcedPlastic, Amount: 12},
			{ItemID: Material_8_InsulatedCable, Amount: 10},
		},
		// Level 4 (3 materials) - +55% + higher grades
		{
			{ItemID: Material_9_CarbonFiber, Amount: 6},
			{ItemID: Material_10_CircuitBoard, Amount: 5},
			{ItemID: Material_11_SmallGear, Amount: 4},
		},
		// Level 5 (2 materials) - +50% + highest grades
		{
			{ItemID: Material_12_PowerCell, Amount: 3},
			{ItemID: Material_13_BasicMechanism, Amount: 2},
		},
	},
	BonusIndicatorStartCharacter: "",
	NormalizerMultiplier:         1,
	MaxLevel:                     5,
}

// FlatUpgrade2 Increases HP & Energy Regen
var FlatUpgrade2 = models.PropertyUpgradeData{
	ID:    2,
	Name:  "Luxury Amenities",
	Type:  PROPERTY_TYPE_FLAT,
	Cost:  []uint{50000, 150000, 400000},
	Bonus: []float64{},
	Bonuses: []map[string]float64{
		{USER_BONUS_TYPE_HEALTH_REGEN: 0.2, USER_BONUS_TYPE_ENERGY_REGEN: 2},
		{USER_BONUS_TYPE_HEALTH_REGEN: 0.5, USER_BONUS_TYPE_ENERGY_REGEN: 5},
		{USER_BONUS_TYPE_HEALTH_REGEN: 1.0, USER_BONUS_TYPE_ENERGY_REGEN: 10},
	},
	BonusType:                    []string{USER_BONUS_TYPE_HEALTH_REGEN, USER_BONUS_TYPE_ENERGY_REGEN},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (2 materials) - +40%
		{
			{ItemID: Material_3_PlasticBits, Amount: 140},
			{ItemID: Material_4_Wires, Amount: 112},
		},
		// Level 2 (3 materials) - +50% + higher grades
		{
			{ItemID: Material_7_ReinforcedPlastic, Amount: 75},
			{ItemID: Material_8_InsulatedCable, Amount: 45},
			{ItemID: Material_9_CarbonFiber, Amount: 60},
		},
		// Level 3 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_11_SmallGear, Amount: 16},
			{ItemID: Material_12_PowerCell, Amount: 13},
			{ItemID: Material_13_BasicMechanism, Amount: 10},
		},
	},
	BonusIndicatorStartCharacter: "",
	NormalizerMultiplier:         1,
	MaxLevel:                     3,
}

// FlatUpgrade3 Increases Deposit Amount to Flat
var FlatUpgrade3 = models.PropertyUpgradeData{
	ID:                           3,
	Name:                         "Secure Vault",
	Type:                         PROPERTY_TYPE_FLAT,
	Cost:                         []uint{10000, 25000, 50000, 100000, 250000},
	Bonus:                        []float64{20000, 50000, 100000, 200000, 500000},
	BonusType:                    []string{"deposit_capacity"},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (2 materials) - +50%
		{
			{ItemID: Material_1_ScrapMetal, Amount: 150},
			{ItemID: Material_4_Wires, Amount: 105},
		},
		// Level 2 (3 materials) - +45%
		{
			{ItemID: Material_5_MetalSheets, Amount: 75},
			{ItemID: Material_8_InsulatedCable, Amount: 50},
			{ItemID: Material_6_HardwoodPanels, Amount: 85},
		},
		// Level 3 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_10_CircuitBoard, Amount: 16},
			{ItemID: Material_11_SmallGear, Amount: 13},
			{ItemID: Material_12_PowerCell, Amount: 10},
		},
		// Level 4 (3 materials) - +55% + higher grades
		{
			{ItemID: Material_13_BasicMechanism, Amount: 6},
			{ItemID: Material_14_HydraulicPiston, Amount: 5},
			{ItemID: Material_15_SensorArray, Amount: 8},
		},
		// Level 5 (2 materials) - +50% + highest grades
		{
			{ItemID: Material_16_EngineCore, Amount: 2},
			{ItemID: Material_17_ControlModule, Amount: 3},
		},
	},
	BonusIndicatorStartCharacter: "",
	NormalizerMultiplier:         1,
	MaxLevel:                     5,
}

// ShopUpgrade1 Increases max sale amount
var ShopUpgrade1 = models.PropertyUpgradeData{
	ID:                           6,
	Name:                         "Max Sale",
	Type:                         PROPERTY_TYPE_SHOP,
	Cost:                         []uint{100000, 250000, 750000},
	Bonus:                        []float64{2, 4, 7},
	BonusType:                    []string{"max_sale_amount"},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (3 materials) - +40%
		{
			{ItemID: Material_2_WoodPlanks, Amount: 140},
			{ItemID: Material_3_PlasticBits, Amount: 112},
			{ItemID: Material_4_Wires, Amount: 84},
		},
		// Level 2 (3 materials) - +50% + higher grades
		{
			{ItemID: Material_6_HardwoodPanels, Amount: 75},
			{ItemID: Material_7_ReinforcedPlastic, Amount: 60},
			{ItemID: Material_8_InsulatedCable, Amount: 45},
		},
		// Level 3 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_10_CircuitBoard, Amount: 16},
			{ItemID: Material_11_SmallGear, Amount: 13},
			{ItemID: Material_12_PowerCell, Amount: 10},
		},
	},
	BonusIndicatorStartCharacter: "",
	NormalizerMultiplier:         1,
	MaxLevel:                     3,
}

// ShopUpgrade2 Allows purchasing of items
var ShopUpgrade2 = models.PropertyUpgradeData{
	ID:                   7,
	Name:                 "Buying",
	Type:                 PROPERTY_TYPE_SHOP,
	Cost:                 []uint{100000},
	Bonus:                []float64{1},
	BonusType:            []string{"buying_enabled"},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (2 materials) - +40%
		{
			{ItemID: Material_4_Wires, Amount: 140},
			{ItemID: Material_5_MetalSheets, Amount: 112},
		},
	},
	NormalizerMultiplier: 1,
	MaxLevel:             1,
}

// ShopUpgrade2 Allows purchasing of items
var ShopUpgrade3 = models.PropertyUpgradeData{
	ID:                   8,
	Name:                 "Auction",
	Type:                 PROPERTY_TYPE_SHOP,
	Cost:                 []uint{250000},
	Bonus:                []float64{1},
	BonusType:            []string{"auction"},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (2 materials) - +40%
		{
			{ItemID: Material_4_Wires, Amount: 140},
			{ItemID: Material_5_MetalSheets, Amount: 112},
		},
	},
	NormalizerMultiplier: 1,
	MaxLevel:             1,
}


// ProductionUpgrade1 Allows production of more advanced consumables
var ProductionUpgrade1 = models.PropertyUpgradeData{
	ID:                   11,
	Name:                 "Production Techniques",
	Type:                 PROPERTY_TYPE_PRODUCTION,
	Cost:                 []uint{200000, 300000, 450000, 600000},
	Bonus:                []float64{2, 3, 4, 5}, // Grade of items
	BonusType:            []string{"production_grade"},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (3 materials) - +45%
		{
			{ItemID: Material_3_PlasticBits, Amount: 145},
			{ItemID: Material_4_Wires, Amount: 116},
			{ItemID: Material_5_MetalSheets, Amount: 175},
		},
		// Level 2 (3 materials) - +50% + higher grades
		{
			{ItemID: Material_7_ReinforcedPlastic, Amount: 75},
			{ItemID: Material_8_InsulatedCable, Amount: 60},
			{ItemID: Material_9_CarbonFiber, Amount: 90},
		},
		// Level 3 (3 materials) - +55% + higher grades
		{
			{ItemID: Material_11_SmallGear, Amount: 19},
			{ItemID: Material_12_PowerCell, Amount: 16},
			{ItemID: Material_13_BasicMechanism, Amount: 12},
		},
		// Level 4 (3 materials) - +60% + highest grades
		{
			{ItemID: Material_14_HydraulicPiston, Amount: 8},
			{ItemID: Material_15_SensorArray, Amount: 6},
			{ItemID: Material_16_EngineCore, Amount: 10},
		},
	},
	NormalizerMultiplier: 1,
	MaxLevel:             4,
}

// ProductionUpgrade2 Reduces the cost by % rate
var ProductionUpgrade2 = models.PropertyUpgradeData{
	ID:                         12,
	Name:                       "Cost Reduction",
	Type:                       PROPERTY_TYPE_PRODUCTION,
	Cost:                       []uint{50000, 100000, 250000, 400000, 750000},
	Bonus:                      []float64{0.05, 0.10, 0.15, 0.20, 0.25},
	BonusType:                  []string{USER_BONUS_TYPE_PRODUCTION_EFFICIENCY},
	RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
		// Level 1 (2 materials) - +50%
		{
			{ItemID: Material_4_Wires, Amount: 150},
			{ItemID: Material_5_MetalSheets, Amount: 135},
		},
		// Level 2 (3 materials) - +45% + higher grades
		{
			{ItemID: Material_8_InsulatedCable, Amount: 75},
			{ItemID: Material_9_CarbonFiber, Amount: 65},
			{ItemID: Material_10_CircuitBoard, Amount: 58},
		},
		// Level 3 (3 materials) - +55% + higher grades
		{
			{ItemID: Material_11_SmallGear, Amount: 16},
			{ItemID: Material_12_PowerCell, Amount: 14},
			{ItemID: Material_13_BasicMechanism, Amount: 12},
		},
		// Level 4 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_14_HydraulicPiston, Amount: 6},
			{ItemID: Material_15_SensorArray, Amount: 8},
			{ItemID: Material_16_EngineCore, Amount: 10},
		},
		// Level 5 (2 materials) - +50% + highest grades
		{
			{ItemID: Material_17_ControlModule, Amount: 3},
			{ItemID: Material_18_Wheel, Amount: 5},
		},
	},
	NormalizerMultiplier:       100,
	BonusIndicatorEndCharacter: "%",
	MaxLevel:                   5,
}

// ProductionUpgrade3 Enlarges the storage space of each production item
var ProductionUpgrade3 = models.PropertyUpgradeData{
	ID:                           13,
	Name:                         "More Space",
	Type:                         PROPERTY_TYPE_PRODUCTION,
	Cost:                         []uint{50000, 100000, 150000, 200000, 300000},
	Bonus:                        []float64{20, 40, 60, 80, 120},
	BonusType:                    []string{"storage_capacity"},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (3 materials) - +40%
		{
			{ItemID: Material_2_WoodPlanks, Amount: 140},
			{ItemID: Material_3_PlasticBits, Amount: 112},
			{ItemID: Material_4_Wires, Amount: 84},
		},
		// Level 2 (3 materials) - +50% + higher grades
		{
			{ItemID: Material_6_HardwoodPanels, Amount: 75},
			{ItemID: Material_7_ReinforcedPlastic, Amount: 60},
			{ItemID: Material_8_InsulatedCable, Amount: 45},
		},
		// Level 3 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_10_CircuitBoard, Amount: 16},
			{ItemID: Material_11_SmallGear, Amount: 13},
			{ItemID: Material_12_PowerCell, Amount: 10},
		},
		// Level 4 (3 materials) - +55% + higher grades
		{
			{ItemID: Material_13_BasicMechanism, Amount: 6},
			{ItemID: Material_14_HydraulicPiston, Amount: 8},
			{ItemID: Material_15_SensorArray, Amount: 5},
		},
		// Level 5 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_13_BasicMechanism, Amount: 6},
			{ItemID: Material_14_HydraulicPiston, Amount: 8},
			{ItemID: Material_15_SensorArray, Amount: 5},
		},
	},
	BonusIndicatorStartCharacter: "",
	NormalizerMultiplier:         1,
	MaxLevel:                     5,
}

// ProductionUpgrade4 Improves the production total production limit of items
var ProductionUpgrade4 = models.PropertyUpgradeData{
	ID:                           14,
	Name:                         "Production Groups",
	Type:                         PROPERTY_TYPE_PRODUCTION,
	Cost:                         []uint{100000, 250000, 500000},
	Bonus:                        []float64{2, 4, 6},
	BonusType:                    []string{"production_limit"},
	RequiredMaterialsToUpgrade:   [][]models.DbMaterialToCraft{
		// Level 1 (3 materials) - +45%
		{
			{ItemID: Material_3_PlasticBits, Amount: 145},
			{ItemID: Material_4_Wires, Amount: 100},
			{ItemID: Material_5_MetalSheets, Amount: 130},
		},
		// Level 2 (3 materials) - +50% + higher grades
		{
			{ItemID: Material_7_ReinforcedPlastic, Amount: 75},
			{ItemID: Material_8_InsulatedCable, Amount: 52},
			{ItemID: Material_9_CarbonFiber, Amount: 68},
		},
		// Level 3 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_11_SmallGear, Amount: 16},
			{ItemID: Material_12_PowerCell, Amount: 13},
			{ItemID: Material_13_BasicMechanism, Amount: 10},
		},
	},
	BonusIndicatorStartCharacter: "",
	NormalizerMultiplier:         1,
	MaxLevel:                     3,
}

// CasinoUpgrade1 Adds bonus rate to default gain rate
var CasinoUpgrade1 = models.PropertyUpgradeData{
	ID:                         16,
	Name:                       "Max bet amount",
	Type:                       PROPERTY_TYPE_CASINO,
	Cost:                       []uint{100000, 100000},
	Bonus:                      []float64{5000, 10000},
	BonusType:                  []string{"max_bet_amount"},
	RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
		// Level 1 (3 materials) - +40%
		{
			{ItemID: Material_4_Wires, Amount: 140},
			{ItemID: Material_5_MetalSheets, Amount: 112},
			{ItemID: Material_6_HardwoodPanels, Amount: 84},
		},
		// Level 2 (3 materials) - +60% + higher grades
		{
			{ItemID: Material_8_InsulatedCable, Amount: 80},
			{ItemID: Material_9_CarbonFiber, Amount: 64},
			{ItemID: Material_10_CircuitBoard, Amount: 48},
		},
	},
	BonusIndicatorEndCharacter: "+",
	NormalizerMultiplier:       1,
	MaxLevel:                   5,
}

// GarageUpgrade1 Crafting Grade
var GarageUpgrade1 = models.PropertyUpgradeData{
	ID:                         20,
	Name:                       "Crafting Grade",
	Type:                       PROPERTY_TYPE_GARAGE,
	Cost:                 		[]uint{400000, 800000},
	Bonus:                		[]float64{3, 4}, 
	BonusType:            		[]string{"production_grade"},
	RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
		// Level 1 (3 materials) - +50% + higher grades for grade 3 crafting
		{
			{ItemID: Material_2_WoodPlanks, Amount: 150},
			{ItemID: Material_3_PlasticBits, Amount: 120},
			{ItemID: Material_5_MetalSheets, Amount: 90},
		},
		// Level 2 (3 materials) - +60% + higher grades for grade 4 crafting
		{
			{ItemID: Material_6_HardwoodPanels, Amount: 80},
			{ItemID: Material_7_ReinforcedPlastic, Amount: 64},
			{ItemID: Material_8_InsulatedCable, Amount: 48},
		},
	},
	BonusIndicatorStartCharacter: "",
	NormalizerMultiplier:         1,
	MaxLevel:                     2,
}	

var PropertyUpgrades = []models.PropertyUpgradeData{
	FlatUpgrade1,
	FlatUpgrade2,
	FlatUpgrade3,
	ShopUpgrade1,
	ShopUpgrade2,
	ShopUpgrade3,
	ProductionUpgrade1,
	ProductionUpgrade2,
	ProductionUpgrade3,
	ProductionUpgrade4,
	CasinoUpgrade1,
	GarageUpgrade1,
}
