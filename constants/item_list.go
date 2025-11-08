package constants

import "shadow-streets/models"

// Material ID Constants
const (
	Material_1_ScrapMetal         = 1
	Material_2_WoodPlanks         = 2
	Material_3_PlasticBits        = 3
	Material_4_Wires              = 4
	Material_5_MetalSheets        = 5
	Material_6_HardwoodPanels     = 6
	Material_7_ReinforcedPlastic  = 7
	Material_8_InsulatedCable     = 8
	Material_9_CarbonFiber        = 9
	Material_10_CircuitBoard      = 10
	Material_11_SmallGear         = 11
	Material_12_PowerCell         = 12
	Material_13_BasicMechanism    = 13
	Material_14_HydraulicPiston   = 14
	Material_15_SensorArray       = 15
	Material_16_EngineCore        = 16
	Material_17_ControlModule     = 17
	Material_18_Wheel             = 18
	Material_19_AdvancedSuspension = 19
)

var Consumables = []models.DbConsumableItem{
	// Energy and Health Items
	{ID: 1, Name: "Bread", Type: ITEM_TYPE_CONSUMABLE, Energy: 5, Health: 0, Price: 27.50, ProductionCost: 9.17, PricePerEnergy: 5.50, PricePerHealth: 0, LegalRiskChance: 0, RequiredLevel: 0, Grade: 1},
	{ID: 2, Name: "Apple", Type: ITEM_TYPE_CONSUMABLE, Energy: 7, Health: 0, Price: 38.50, ProductionCost: 12.83, PricePerEnergy: 5.50, PricePerHealth: 0, LegalRiskChance: 0, RequiredLevel: 1, Grade: 1},
	{ID: 3, Name: "Sandwich", Type: ITEM_TYPE_CONSUMABLE, Energy: 9, Health: 0, Price: 49.50, ProductionCost: 16.50, PricePerEnergy: 5.50, PricePerHealth: 0, LegalRiskChance: 0, RequiredLevel: 2, Grade: 1},
	{ID: 4, Name: "Steak", Type: ITEM_TYPE_CONSUMABLE, Energy: 12, Health: 0, Price: 64.80, ProductionCost: 21.60, PricePerEnergy: 5.40, PricePerHealth: 0, LegalRiskChance: 0, RequiredLevel: 3, Grade: 2},
	{ID: 5, Name: "Canned Food", Type: ITEM_TYPE_CONSUMABLE, Energy: 15, Health: 0, Price: 81.00, ProductionCost: 27.00, PricePerEnergy: 5.40, PricePerHealth: 0, LegalRiskChance: 0, RequiredLevel: 4, Grade: 2},
	{ID: 6, Name: "Vitamin Pills", Type: ITEM_TYPE_CONSUMABLE, Energy: 18, Health: 1, Price: 112.20, ProductionCost: 37.40, PricePerEnergy: 5.40, PricePerHealth: 25.00, LegalRiskChance: 0, RequiredLevel: 5, Grade: 2},
	{ID: 7, Name: "Energy Drink", Type: ITEM_TYPE_CONSUMABLE, Energy: 23, Health: 1.5, Price: 147.45, ProductionCost: 49.15, PricePerEnergy: 5.30, PricePerHealth: 25.00, LegalRiskChance: 0, RequiredLevel: 6, Grade: 3},
	{ID: 8, Name: "Beer", Type: ITEM_TYPE_CONSUMABLE, Energy: 28, Health: 2, Price: 174.40, ProductionCost: 58.13, PricePerEnergy: 5.30, PricePerHealth: 25.00, LegalRiskChance: 5, RequiredLevel: 7, Grade: 3},
	{ID: 9, Name: "Whiskey", Type: ITEM_TYPE_CONSUMABLE, Energy: 33, Health: 2, Price: 200.90, ProductionCost: 66.97, PricePerEnergy: 5.30, PricePerHealth: 25.00, LegalRiskChance: 7, RequiredLevel: 8, Grade: 3},
	{ID: 10, Name: "Vodka", Type: ITEM_TYPE_CONSUMABLE, Energy: 41, Health: 3, Price: 246.20, ProductionCost: 82.07, PricePerEnergy: 5.20, PricePerHealth: 25.00, LegalRiskChance: 7, RequiredLevel: 9, Grade: 4},
	{ID: 11, Name: "Marijuana", Type: ITEM_TYPE_CONSUMABLE, Energy: 49, Health: 4, Price: 291.80, ProductionCost: 97.27, PricePerEnergy: 5.20, PricePerHealth: 25.00, LegalRiskChance: 12, RequiredLevel: 10, Grade: 4},
	{ID: 12, Name: "Cocaine", Type: ITEM_TYPE_CONSUMABLE, Energy: 57, Health: 5, Price: 337.80, ProductionCost: 112.60, PricePerEnergy: 5.20, PricePerHealth: 25.00, LegalRiskChance: 25, RequiredLevel: 15, Grade: 4},
	{ID: 13, Name: "LSD", Type: ITEM_TYPE_CONSUMABLE, Energy: 70, Health: 6, Price: 397.00, ProductionCost: 132.33, PricePerEnergy: 5.10, PricePerHealth: 25.00, LegalRiskChance: 30, RequiredLevel: 20, Grade: 5},
	{ID: 14, Name: "Methamphetamine", Type: ITEM_TYPE_CONSUMABLE, Energy: 83, Health: 7, Price: 456.30, ProductionCost: 152.10, PricePerEnergy: 5.10, PricePerHealth: 25.00, LegalRiskChance: 37, RequiredLevel: 25, Grade: 5},
	{ID: 15, Name: "Heroin", Type: ITEM_TYPE_CONSUMABLE, Energy: 96, Health: 8, Price: 515.60, ProductionCost: 171.87, PricePerEnergy: 5.10, PricePerHealth: 25.00, LegalRiskChance: 45, RequiredLevel: 35, Grade: 5},

	// Health-Only Items
	{ID: 16, Name: "Bandage", Type: ITEM_TYPE_CONSUMABLE, Energy: 0, Health: 5, Price: 125.00, ProductionCost: 41.67, PricePerEnergy: 0, PricePerHealth: 25.00, LegalRiskChance: 0, RequiredLevel: 5, Grade: 1},
	{ID: 17, Name: "First Aid Kit", Type: ITEM_TYPE_CONSUMABLE, Energy: 0, Health: 20, Price: 500.00, ProductionCost: 166.67, PricePerEnergy: 0, PricePerHealth: 25.00, LegalRiskChance: 0, RequiredLevel: 10, Grade: 3},
	{ID: 18, Name: "Medical Pack", Type: ITEM_TYPE_CONSUMABLE, Energy: 0, Health: 50, Price: 1250.00, ProductionCost: 416.67, PricePerEnergy: 0, PricePerHealth: 25.00, LegalRiskChance: 0, RequiredLevel: 20, Grade: 5},
}

var Goods = []models.DbGoodsItem{
	{ID: 1, Name: "Cigarettes", Type: ITEM_TYPE_GOODS, LegalRiskChance: 5, Price: 10, RequiredLevel: 1, Grade: 1,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 1}},
	},
	{ID: 2, Name: "Alcohol", Type: ITEM_TYPE_GOODS, LegalRiskChance: 8, Price: 25, RequiredLevel: 3, Grade: 1,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_2_WoodPlanks, Amount: 1}},
	},
	{ID: 3, Name: "Counterfeit Goods", Type: ITEM_TYPE_GOODS, LegalRiskChance: 12, Price: 40, RequiredLevel: 5, Grade: 2,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 2}, {ItemID: Material_1_ScrapMetal, Amount: 1}},
	},
	{ID: 4, Name: "Luxury Perfumes", Type: ITEM_TYPE_GOODS, LegalRiskChance: 18, Price: 60, RequiredLevel: 7, Grade: 2,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 2}, {ItemID: Material_7_ReinforcedPlastic, Amount: 1}},
	},
	{ID: 5, Name: "Stolen Electronics", Type: ITEM_TYPE_GOODS, LegalRiskChance: 30, Price: 100, RequiredLevel: 10, Grade: 3,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_4_Wires, Amount: 2}, {ItemID: Material_8_InsulatedCable, Amount: 1}, {ItemID: Material_1_ScrapMetal, Amount: 1}},
	},
	{ID: 6, Name: "Drugs", Type: ITEM_TYPE_GOODS, LegalRiskChance: 50, Price: 200, RequiredLevel: 15, Grade: 3,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_7_ReinforcedPlastic, Amount: 2}, {ItemID: Material_9_CarbonFiber, Amount: 1}},
	},
	{ID: 7, Name: "Smuggled Jewelry", Type: ITEM_TYPE_GOODS, LegalRiskChance: 65, Price: 350, RequiredLevel: 25, Grade: 4,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 2}, {ItemID: Material_9_CarbonFiber, Amount: 2}, {ItemID: Material_10_CircuitBoard, Amount: 1}},
	},
	{ID: 8, Name: "Rare Artifacts", Type: ITEM_TYPE_GOODS, LegalRiskChance: 80, Price: 800, RequiredLevel: 35, Grade: 4,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_6_HardwoodPanels, Amount: 2}, {ItemID: Material_11_SmallGear, Amount: 1}},
	},
	{ID: 9, Name: "Gold Bars", Type: ITEM_TYPE_GOODS, LegalRiskChance: 90, Price: 1500, RequiredLevel: 40, Grade: 5,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_9_CarbonFiber, Amount: 2}, {ItemID: Material_12_PowerCell, Amount: 1}},
	},
}

var Weapons = []models.DbWeaponItem{	
	{ID: 1, Name: "Pocket Knife", Type: ITEM_TYPE_WEAPON, Damage: 6.0, Price: 30, RequiredLevel: 0,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_1_ScrapMetal, Amount: 1}},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_1_ScrapMetal, Amount: 2}},
	},
	{ID: 2, Name: "Baseball Bat", Type: ITEM_TYPE_WEAPON, Damage: 12.0, Price: 100, RequiredLevel: 4,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_2_WoodPlanks, Amount: 1}, {ItemID: Material_3_PlasticBits, Amount: 1}}, // Wood Planks, Plastic Bits
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 2}, {ItemID: Material_2_WoodPlanks, Amount: 1}, {ItemID: Material_3_PlasticBits, Amount: 1}}, // Metal Sheets, Wood Planks, Plastic Bits
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_2_WoodPlanks, Amount: 3}, {ItemID: Material_1_ScrapMetal, Amount: 2}},
	},
	{ID: 3, Name: "Machete", Type: ITEM_TYPE_WEAPON, Damage: 20.0, Price: 300, RequiredLevel: 8,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 1}, {ItemID: Material_4_Wires, Amount: 1}}, // Metal Sheets, Wires
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 2}, {ItemID: Material_6_HardwoodPanels, Amount: 1}, {ItemID: Material_8_InsulatedCable, Amount: 1}}, // Metal Sheets, Hardwood Panels, Insulated Cable
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_4_Wires, Amount: 2}, {ItemID: Material_2_WoodPlanks, Amount: 1}},
	},
	{ID: 4, Name: "Handgun", Type: ITEM_TYPE_WEAPON, Damage: 35.0, Price: 800, RequiredLevel: 13,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_8_InsulatedCable, Amount: 1}, {ItemID: Material_9_CarbonFiber, Amount: 1}}, // Insulated Cable, Carbon Fiber
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_11_SmallGear, Amount: 1}, {ItemID: Material_10_CircuitBoard, Amount: 1}, {ItemID: Material_9_CarbonFiber, Amount: 2}}, // Small Gear, Circuit Board, Carbon Fiber
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_8_InsulatedCable, Amount: 2}, {ItemID: Material_9_CarbonFiber, Amount: 2}},
	},
	{ID: 5, Name: "Submachine Gun", Type: ITEM_TYPE_WEAPON, Damage: 50.0, Price: 2500, RequiredLevel: 20,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_10_CircuitBoard, Amount: 1}, {ItemID: Material_11_SmallGear, Amount: 1}}, // Circuit Board, Small Gear
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_12_PowerCell, Amount: 1}, {ItemID: Material_13_BasicMechanism, Amount: 1}, {ItemID: Material_10_CircuitBoard, Amount: 2}}, // Power Cell, Basic Mechanism, Circuit Board
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_9_CarbonFiber, Amount: 3}, {ItemID: Material_10_CircuitBoard, Amount: 2}},
	},
	{ID: 6, Name: "Assault Rifle", Type: ITEM_TYPE_WEAPON, Damage: 70.0, Price: 6000, RequiredLevel: 30,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_15_SensorArray, Amount: 1}, {ItemID: Material_16_EngineCore, Amount: 1}}, // Sensor Array, Engine Core
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_17_ControlModule, Amount: 1}, {ItemID: Material_16_EngineCore, Amount: 1}, {ItemID: Material_15_SensorArray, Amount: 2}}, // Control Module, Engine Core, Sensor Array
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_9_CarbonFiber, Amount: 3}, {ItemID: Material_10_CircuitBoard, Amount: 3}},
	},
	{ID: 7, Name: "Shotgun", Type: ITEM_TYPE_WEAPON, Damage: 90.0, Price: 9500, RequiredLevel: 40,
	RequiredMaterialsToRepair:  []models.DbMaterialToCraft{
		{ItemID: Material_10_CircuitBoard, Amount: 1},
		{ItemID: Material_11_SmallGear, Amount: 1},
	},
	RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{
		{ItemID: Material_15_SensorArray, Amount: 2},
		{ItemID: Material_16_EngineCore, Amount: 1},
		{ItemID: Material_13_BasicMechanism, Amount: 1},
	},
	MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{
		{ItemID: Material_5_MetalSheets, Amount: 3},
		{ItemID: Material_11_SmallGear, Amount: 2},
		{ItemID: Material_13_BasicMechanism, Amount: 1},
	},
},
{ID: 8, Name: "Pulse Gun", Type: ITEM_TYPE_WEAPON, Damage: 115.0, Price: 16000, RequiredLevel: 50,
	RequiredMaterialsToRepair:  []models.DbMaterialToCraft{
		{ItemID: Material_16_EngineCore, Amount: 1},
		{ItemID: Material_17_ControlModule, Amount: 1},
	},
	RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{
		{ItemID: Material_17_ControlModule, Amount: 1},
		{ItemID: Material_19_AdvancedSuspension, Amount: 1},
		{ItemID: Material_15_SensorArray, Amount: 2},
	},
	MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{
		{ItemID: Material_5_MetalSheets, Amount: 3},
		{ItemID: Material_9_CarbonFiber, Amount: 3},
		{ItemID: Material_10_CircuitBoard, Amount: 3},
	},
},
}

var Armors = []models.DbArmorItem{
	{ID: 1, Name: "Leather Jacket", Type: ITEM_TYPE_ARMOR, Defence: 4, Price: 50, RequiredLevel: 0,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 1}},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 2}, {ItemID: Material_1_ScrapMetal, Amount: 1}},
	},
	{ID: 2, Name: "Padded Vest", Type: ITEM_TYPE_ARMOR, Defence: 9, Price: 150, RequiredLevel: 4,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_2_WoodPlanks, Amount: 1}, {ItemID: Material_4_Wires, Amount: 1}}, // Wood Planks, Wires
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_7_ReinforcedPlastic, Amount: 2}, {ItemID: Material_6_HardwoodPanels, Amount: 1}, {ItemID: Material_9_CarbonFiber, Amount: 1}}, // Reinforced Plastic, Hardwood Panels, Carbon Fiber
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_2_WoodPlanks, Amount: 3}, {ItemID: Material_4_Wires, Amount: 2}, {ItemID: Material_7_ReinforcedPlastic, Amount: 1}},
	},
	{ID: 3, Name: "Kevlar Vest", Type: ITEM_TYPE_ARMOR, Defence: 16, Price: 400, RequiredLevel: 8,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_7_ReinforcedPlastic, Amount: 1}, {ItemID: Material_9_CarbonFiber, Amount: 1}}, // Reinforced Plastic, Carbon Fiber
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 2}, {ItemID: Material_5_MetalSheets, Amount: 1}, {ItemID: Material_8_InsulatedCable, Amount: 1}}, // Carbon Fiber, Metal Sheets, Insulated Cable
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_7_ReinforcedPlastic, Amount: 3}, {ItemID: Material_9_CarbonFiber, Amount: 2}, {ItemID: Material_5_MetalSheets, Amount: 1}},
	},
	{ID: 4, Name: "Tactical Armor", Type: ITEM_TYPE_ARMOR, Defence: 28, Price: 1000, RequiredLevel: 13,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 1}, {ItemID: Material_10_CircuitBoard, Amount: 1}}, // Carbon Fiber, Circuit Board
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_14_HydraulicPiston, Amount: 1}, {ItemID: Material_10_CircuitBoard, Amount: 1}, {ItemID: Material_12_PowerCell, Amount: 2}}, // Hydraulic Piston, Circuit Board, Power Cell
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 3}, {ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_10_CircuitBoard, Amount: 2}},
	},
	{ID: 5, Name: "Riot Gear", Type: ITEM_TYPE_ARMOR, Defence: 40, Price: 3000, RequiredLevel: 20,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_12_PowerCell, Amount: 1}, {ItemID: Material_14_HydraulicPiston, Amount: 1}}, // Power Cell, Hydraulic Piston
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_16_EngineCore, Amount: 1}, {ItemID: Material_17_ControlModule, Amount: 1}, {ItemID: Material_14_HydraulicPiston, Amount: 2}}, // Engine Core, Control Module, Hydraulic Piston
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 3}, {ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_10_CircuitBoard, Amount: 2}},
	},
	{ID: 6, Name: "Military-Grade Armor", Type: ITEM_TYPE_ARMOR, Defence: 56, Price: 7500, RequiredLevel: 30,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_17_ControlModule, Amount: 1}, {ItemID: Material_19_AdvancedSuspension, Amount: 1}}, // Control Module, Advanced Suspension
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_17_ControlModule, Amount: 1}, {ItemID: Material_15_SensorArray, Amount: 1}, {ItemID: Material_16_EngineCore, Amount: 2}}, // Control Module, Sensor Array, Engine Core
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 3}, {ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_10_CircuitBoard, Amount: 3}},
	},{ID: 7, Name: "Body Harness", Type: ITEM_TYPE_ARMOR, Defence: 70, Price: 10000, RequiredLevel: 40,
	RequiredMaterialsToRepair:  []models.DbMaterialToCraft{
		{ItemID: Material_14_HydraulicPiston, Amount: 1},
		{ItemID: Material_16_EngineCore, Amount: 1},
	},
	RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{
		{ItemID: Material_17_ControlModule, Amount: 1},
		{ItemID: Material_15_SensorArray, Amount: 1},
		{ItemID: Material_12_PowerCell, Amount: 2},
	},
	MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{
		{ItemID: Material_9_CarbonFiber, Amount: 3},
		{ItemID: Material_5_MetalSheets, Amount: 3},
		{ItemID: Material_10_CircuitBoard, Amount: 2},
	},
},
	{ID: 8, Name: "Bulletproof Duster", Type: ITEM_TYPE_ARMOR, Defence: 90, Price: 17000, RequiredLevel: 50,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{
			{ItemID: Material_17_ControlModule, Amount: 1},
			{ItemID: Material_19_AdvancedSuspension, Amount: 1},
		},
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{
			{ItemID: Material_17_ControlModule, Amount: 1},
			{ItemID: Material_19_AdvancedSuspension, Amount: 1},
			{ItemID: Material_15_SensorArray, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{
			{ItemID: Material_9_CarbonFiber, Amount: 3},
			{ItemID: Material_10_CircuitBoard, Amount: 3},
			{ItemID: Material_5_MetalSheets, Amount: 3},
		},
},
}

var Helmets = []models.DbHelmetItem{
	{ID: 1, Name: "Cloth Cap", Type: ITEM_TYPE_HELMET, Health: 20, Price: 40, RequiredLevel: 0,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 1}},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 2}, {ItemID: Material_2_WoodPlanks, Amount: 1}},
	},
	{ID: 2, Name: "Padded Hat", Type: ITEM_TYPE_HELMET, Health: 50, Price: 120, RequiredLevel: 4,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_2_WoodPlanks, Amount: 1}, {ItemID: Material_3_PlasticBits, Amount: 1}}, // Wood Planks, Plastic Bits
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_7_ReinforcedPlastic, Amount: 2}, {ItemID: Material_2_WoodPlanks, Amount: 1}, {ItemID: Material_4_Wires, Amount: 1}}, // Reinforced Plastic, Wood Planks, Wires
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_2_WoodPlanks, Amount: 3}, {ItemID: Material_3_PlasticBits, Amount: 2}, {ItemID: Material_1_ScrapMetal, Amount: 1}},
	},
	{ID: 3, Name: "Hard Hat", Type: ITEM_TYPE_HELMET, Health: 90, Price: 320, RequiredLevel: 8,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_7_ReinforcedPlastic, Amount: 1}, {ItemID: Material_5_MetalSheets, Amount: 1}}, // Reinforced Plastic, Metal Sheets
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 2}, {ItemID: Material_7_ReinforcedPlastic, Amount: 1}, {ItemID: Material_8_InsulatedCable, Amount: 1}}, // Metal Sheets, Reinforced Plastic, Insulated Cable
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_7_ReinforcedPlastic, Amount: 3}, {ItemID: Material_5_MetalSheets, Amount: 2}, {ItemID: Material_3_PlasticBits, Amount: 1}},
	},
	{ID: 4, Name: "Tac Helmet", Type: ITEM_TYPE_HELMET, Health: 140, Price: 800, RequiredLevel: 13,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 1}, {ItemID: Material_8_InsulatedCable, Amount: 1}}, // Carbon Fiber, Insulated Cable
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_10_CircuitBoard, Amount: 1}, {ItemID: Material_9_CarbonFiber, Amount: 1}, {ItemID: Material_11_SmallGear, Amount: 2}}, // Circuit Board, Carbon Fiber, Small Gear
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 3}, {ItemID: Material_5_MetalSheets, Amount: 2}, {ItemID: Material_8_InsulatedCable, Amount: 2}},
	},
	{ID: 5, Name: "War Helmet", Type: ITEM_TYPE_HELMET, Health: 200, Price: 2400, RequiredLevel: 20,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_10_CircuitBoard, Amount: 1}, {ItemID: Material_12_PowerCell, Amount: 1}}, // Circuit Board, Power Cell
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_13_BasicMechanism, Amount: 1}, {ItemID: Material_14_HydraulicPiston, Amount: 1}, {ItemID: Material_10_CircuitBoard, Amount: 2}}, // Basic Mechanism, Hydraulic Piston, Circuit Board
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 3}, {ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_10_CircuitBoard, Amount: 2}},
	},
	{ID: 6, Name: "Battle Helm", Type: ITEM_TYPE_HELMET, Health: 280, Price: 6000, RequiredLevel: 30,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{{ItemID: Material_15_SensorArray, Amount: 1}, {ItemID: Material_14_HydraulicPiston, Amount: 1}}, // Sensor Array, Hydraulic Piston
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{{ItemID: Material_16_EngineCore, Amount: 1}, {ItemID: Material_17_ControlModule, Amount: 1}, {ItemID: Material_15_SensorArray, Amount: 2}}, // Engine Core, Control Module, Sensor Array
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_9_CarbonFiber, Amount: 3}, {ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_10_CircuitBoard, Amount: 3}},
	},
	{ID: 7, Name: "Exo Helmet", Type: ITEM_TYPE_HELMET, Health: 380, Price: 8500, RequiredLevel: 40,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{
			{ItemID: Material_16_EngineCore, Amount: 1},
			{ItemID: Material_17_ControlModule, Amount: 1},
		},
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{
			{ItemID: Material_17_ControlModule, Amount: 1},
			{ItemID: Material_19_AdvancedSuspension, Amount: 1},
			{ItemID: Material_15_SensorArray, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{
			{ItemID: Material_9_CarbonFiber, Amount: 3},
			{ItemID: Material_5_MetalSheets, Amount: 3},
			{ItemID: Material_10_CircuitBoard, Amount: 2},
		},
	},
	{ID: 8, Name: "Neural Helm", Type: ITEM_TYPE_HELMET, Health: 500, Price: 14000, RequiredLevel: 50,
		RequiredMaterialsToRepair:  []models.DbMaterialToCraft{
			{ItemID: Material_17_ControlModule, Amount: 1},
			{ItemID: Material_19_AdvancedSuspension, Amount: 1},
		},
		RequiredMaterialsToUpgrade: []models.DbMaterialToCraft{
			{ItemID: Material_17_ControlModule, Amount: 1},
			{ItemID: Material_19_AdvancedSuspension, Amount: 1},
			{ItemID: Material_15_SensorArray, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{
			{ItemID: Material_9_CarbonFiber, Amount: 3},
			{ItemID: Material_10_CircuitBoard, Amount: 3},
			{ItemID: Material_5_MetalSheets, Amount: 3},
		},
	},
}

var Materials = []models.DbMaterialItem{
	// Grade 1 – Base materials
	{ID: Material_1_ScrapMetal, Type: ITEM_TYPE_MATERIAL, Name: "Scrap Metal", Grade: 1, RequiredLevel: 0, CraftingCost: 0, Price: 20,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{}, // Base materials yield nothing when destroyed
	},
	{ID: Material_2_WoodPlanks, Type: ITEM_TYPE_MATERIAL, Name: "Wood Planks", Grade: 1, RequiredLevel: 0, CraftingCost: 0, Price: 16,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{}, // Base materials yield nothing when destroyed
	},
	{ID: Material_3_PlasticBits, Type: ITEM_TYPE_MATERIAL, Name: "Plastic Bits", Grade: 1, RequiredLevel: 0, CraftingCost: 0, Price: 12,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{}, // Base materials yield nothing when destroyed
	},
	{ID: Material_4_Wires, Type: ITEM_TYPE_MATERIAL, Name: "Wires", Grade: 1, RequiredLevel: 1, CraftingCost: 0, Price: 24,
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{}, // Base materials yield nothing when destroyed
	},

	// Grade 2 – Refined materials
	{
		ID: Material_5_MetalSheets, Type: ITEM_TYPE_MATERIAL, Name: "Metal Sheets", Grade: 2, RequiredLevel: 10, CraftingCost: 100, Price: 240,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_1_ScrapMetal, Amount: 5},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_1_ScrapMetal, Amount: 2}}, // 40% return
	},
	{
		ID: Material_6_HardwoodPanels, Type: ITEM_TYPE_MATERIAL, Name: "Hardwood Panels", Grade: 2, RequiredLevel: 10, CraftingCost: 88, Price: 202,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_2_WoodPlanks, Amount: 5},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_2_WoodPlanks, Amount: 2}}, // 40% return
	},
	{
		ID: Material_7_ReinforcedPlastic, Type: ITEM_TYPE_MATERIAL, Name: "Reinforced Plastic", Grade: 2, RequiredLevel: 10, CraftingCost: 80, Price: 168,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_3_PlasticBits, Amount: 5},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 2}}, // 40% return
	},
	{
		ID: Material_8_InsulatedCable, Type: ITEM_TYPE_MATERIAL, Name: "Insulated Cable", Grade: 2, RequiredLevel: 10, CraftingCost: 112, Price: 264,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_4_Wires, Amount: 3},
			{ItemID: Material_3_PlasticBits, Amount: 3},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_4_Wires, Amount: 1}, {ItemID: Material_3_PlasticBits, Amount: 1}}, // ~33% return
	},
	{
		ID: Material_9_CarbonFiber, Type: ITEM_TYPE_MATERIAL, Name: "Carbon Fiber", Grade: 2, RequiredLevel: 10, CraftingCost: 120, Price: 248,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_3_PlasticBits, Amount: 4},
			{ItemID: Material_1_ScrapMetal, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_3_PlasticBits, Amount: 2}, {ItemID: Material_1_ScrapMetal, Amount: 1}}, // 50% return
	},

	// Grade 3 – Complex Components
	{
		ID: Material_10_CircuitBoard, Type: ITEM_TYPE_MATERIAL, Name: "Circuit Board", Grade: 3, RequiredLevel: 25, CraftingCost: 320, Price: 2280,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_8_InsulatedCable, Amount: 3},
			{ItemID: Material_7_ReinforcedPlastic, Amount: 3},
			{ItemID: Material_9_CarbonFiber, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_8_InsulatedCable, Amount: 1}, {ItemID: Material_7_ReinforcedPlastic, Amount: 1}}, // ~30% return
	},
	{
		ID: Material_11_SmallGear, Type: ITEM_TYPE_MATERIAL, Name: "Small Gear", Grade: 3, RequiredLevel: 25, CraftingCost: 300, Price: 2288,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_5_MetalSheets, Amount: 3},
			{ItemID: Material_6_HardwoodPanels, Amount: 3},
			{ItemID: Material_9_CarbonFiber, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 1}, {ItemID: Material_6_HardwoodPanels, Amount: 1}}, // ~30% return
	},
	{
		ID: Material_12_PowerCell, Type: ITEM_TYPE_MATERIAL, Name: "Power Cell", Grade: 3, RequiredLevel: 25, CraftingCost: 340, Price: 2506,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_8_InsulatedCable, Amount: 4},
			{ItemID: Material_7_ReinforcedPlastic, Amount: 2},
			{ItemID: Material_9_CarbonFiber, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_8_InsulatedCable, Amount: 1}, {ItemID: Material_7_ReinforcedPlastic, Amount: 1}}, // ~30% return
	},
	{
		ID: Material_13_BasicMechanism, Type: ITEM_TYPE_MATERIAL, Name: "Basic Mechanism", Grade: 3, RequiredLevel: 25, CraftingCost: 280, Price: 1882,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_5_MetalSheets, Amount: 3},
			{ItemID: Material_7_ReinforcedPlastic, Amount: 2},
			{ItemID: Material_6_HardwoodPanels, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 1}, {ItemID: Material_7_ReinforcedPlastic, Amount: 1}}, // ~30% return
	},
	{
		ID: Material_14_HydraulicPiston, Type: ITEM_TYPE_MATERIAL, Name: "Hydraulic Piston", Grade: 3, RequiredLevel: 25, CraftingCost: 360, Price: 2480,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_5_MetalSheets, Amount: 4},
			{ItemID: Material_9_CarbonFiber, Amount: 2},
			{ItemID: Material_6_HardwoodPanels, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 1}, {ItemID: Material_9_CarbonFiber, Amount: 1}}, // ~30% return
	},

	// Grade 4 – Advanced Systems (yield only grade 2-3 materials as per requirement)
	{
		ID: Material_15_SensorArray, Type: ITEM_TYPE_MATERIAL, Name: "Sensor Array", Grade: 4, RequiredLevel: 40, CraftingCost: 880, Price: 19808,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_10_CircuitBoard, Amount: 3},
			{ItemID: Material_12_PowerCell, Amount: 2},
			{ItemID: Material_14_HydraulicPiston, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_8_InsulatedCable, Amount: 2}, {ItemID: Material_9_CarbonFiber, Amount: 2}}, // Yield grade 2 materials
	},
	{
		ID: Material_16_EngineCore, Type: ITEM_TYPE_MATERIAL, Name: "Engine Core", Grade: 4, RequiredLevel: 40, CraftingCost: 960, Price: 22954,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_11_SmallGear, Amount: 3},
			{ItemID: Material_12_PowerCell, Amount: 3},
			{ItemID: Material_14_HydraulicPiston, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 2}, {ItemID: Material_7_ReinforcedPlastic, Amount: 2}}, // Yield grade 2 materials
	},
	{
		ID: Material_17_ControlModule, Type: ITEM_TYPE_MATERIAL, Name: "Control Module", Grade: 4, RequiredLevel: 40, CraftingCost: 1040, Price: 19688,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_10_CircuitBoard, Amount: 3},
			{ItemID: Material_13_BasicMechanism, Amount: 2},
			{ItemID: Material_14_HydraulicPiston, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_8_InsulatedCable, Amount: 2}, {ItemID: Material_5_MetalSheets, Amount: 2}}, // Yield grade 2 materials
	},
	{
		ID: Material_18_Wheel, Type: ITEM_TYPE_MATERIAL, Name: "Wheel", Grade: 4, RequiredLevel: 40, CraftingCost: 1020, Price: 22726,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_11_SmallGear, Amount: 3},
			{ItemID: Material_13_BasicMechanism, Amount: 2},
			{ItemID: Material_14_HydraulicPiston, Amount: 3},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_6_HardwoodPanels, Amount: 1}}, // Yield grade 2 materials
	},
	{
		ID: Material_19_AdvancedSuspension, Type: ITEM_TYPE_MATERIAL, Name: "Advanced Suspension", Grade: 4, RequiredLevel: 40, CraftingCost: 1120, Price: 22772,
		RequiredMaterialsToCraft: []models.DbMaterialToCraft{
			{ItemID: Material_14_HydraulicPiston, Amount: 3},
			{ItemID: Material_11_SmallGear, Amount: 3},
			{ItemID: Material_13_BasicMechanism, Amount: 2},
		},
		MaterialsToYieldOnDestroy: []models.DbMaterialToCraft{{ItemID: Material_5_MetalSheets, Amount: 3}, {ItemID: Material_9_CarbonFiber, Amount: 1}}, // Yield grade 2 materials
	},
}