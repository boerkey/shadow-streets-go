package constants

import (
	"shadow-streets/models"
)

var GuardList = []models.DbGuard{
	{
		ID: 1,
		Type: 1,
		Name: "Bob the Bouncer",
		Description: "Big, friendly, and surprisingly efficient. Bob might not say much, but he gets the solo and party jobs done — with a grunt and a sandwich break.",
		Cost: 500,
		Salary: GUARD_TYPE_1_BASE_SALARY,
		Upgrades: []models.DbGuardUpgrade{
			{
				ID: 1,
				Name: "Solo job money yield",
				Description: "Increases the money yield of solo jobs",
				Cost: []uint16{500, 600, 700, 800},
				RequiredLevel: []uint16{3, 7, 12, 18},
				Bonus: []float64{0.15, 0.3, 0.45, 0.6},
				BaseValue: GUARD_TYPE_1_DEFAULT_SOLO_JOB_MONEY_YIELD,
				NormalizerMultiplier:         100,
				RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
					// Level 1: Basic materials
					{
						{ItemID: 1, Amount: 4}, // Scrap Metal (3 * 1.2 = 3.6 → 4)
						{ItemID: 2, Amount: 3}, // Wood Planks (2 * 1.2 = 2.4 → 3)
					},
					// Level 2: Mix of basic and refined
					{
						{ItemID: 1, Amount: 6}, // Scrap Metal (5 * 1.2 = 6)
						{ItemID: 4, Amount: 4}, // Wires (3 * 1.2 = 3.6 → 4)
						{ItemID: 5, Amount: 3}, // Metal Sheets (2 * 1.2 = 2.4 → 3)
					},
					// Level 3: Refined and complex components
					{
						{ItemID: 5, Amount: 5}, // Metal Sheets (4 * 1.2 = 4.8 → 5)
						{ItemID: 8, Amount: 4}, // Insulated Cable (3 * 1.2 = 3.6 → 4)
						{ItemID: 11, Amount: 3}, // Small Gear (2 * 1.2 = 2.4 → 3)
					},
					// Level 4: Advanced systems
					{
						{ItemID: 11, Amount: 4}, // Small Gear (3 * 1.2 = 3.6 → 4)
						{ItemID: 13, Amount: 3}, // Basic Mechanism (2 * 1.2 = 2.4 → 3)
						{ItemID: 16, Amount: 2}, // Engine Core (1 * 1.2 = 1.2 → 2)
					},
				},
			},
			{
				ID: 2,
				Name: "Solo job experience yield",
				Description: "Increases the experience yield of solo jobs",
				Cost: []uint16{500, 600, 700, 800},
				RequiredLevel: []uint16{3, 7, 12, 18},
				Bonus: []float64{0.15, 0.3, 0.45, 0.6},
				BaseValue: GUARD_TYPE_1_DEFAULT_SOLO_JOB_EXPERIENCE_YIELD,
				NormalizerMultiplier:         100,
				RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
					// Level 1: Basic materials
					{
						{ItemID: 2, Amount: 5}, // Wood Planks (4 * 1.2 = 4.8 → 5)
						{ItemID: 3, Amount: 4}, // Plastic Bits (3 * 1.2 = 3.6 → 4)
					},
					// Level 2: Mix of basic and refined
					{
						{ItemID: 3, Amount: 6}, // Plastic Bits (5 * 1.2 = 6)
						{ItemID: 4, Amount: 3}, // Wires (2 * 1.2 = 2.4 → 3)
						{ItemID: 6, Amount: 3}, // Hardwood Panels (2 * 1.2 = 2.4 → 3)
					},
					// Level 3: Refined and complex components
					{
						{ItemID: 6, Amount: 4}, // Hardwood Panels (3 * 1.2 = 3.6 → 4)
						{ItemID: 7, Amount: 4}, // Reinforced Plastic (3 * 1.2 = 3.6 → 4)
						{ItemID: 10, Amount: 3}, // Circuit Board (2 * 1.2 = 2.4 → 3)
					},
					// Level 4: Advanced systems
					{
						{ItemID: 10, Amount: 4}, // Circuit Board (3 * 1.2 = 3.6 → 4)
						{ItemID: 12, Amount: 3}, // Power Cell (2 * 1.2 = 2.4 → 3)
						{ItemID: 15, Amount: 2}, // Sensor Array (1 * 1.2 = 1.2 → 2)
					},
				},
			},
			{
				ID: 3,
				Name: "Solo job item yield",
				Description: "Increases the item yield rate of solo jobs",
				Cost: []uint16{500, 600, 700, 800},
				RequiredLevel: []uint16{3, 7, 12, 18},
				Bonus: []float64{0.15, 0.3, 0.45, 0.6},
				BaseValue: GUARD_TYPE_1_DEFAULT_SOLO_JOB_ITEM_YIELD,
				NormalizerMultiplier:         100,
				RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
					// Level 1: Basic materials
					{
						{ItemID: 1, Amount: 3}, // Scrap Metal (2 * 1.2 = 2.4 → 3)
						{ItemID: 3, Amount: 5}, // Plastic Bits (4 * 1.2 = 4.8 → 5)
					},
					// Level 2: Mix of basic and refined
					{
						{ItemID: 2, Amount: 4}, // Wood Planks (3 * 1.2 = 3.6 → 4)
						{ItemID: 4, Amount: 5}, // Wires (4 * 1.2 = 4.8 → 5)
						{ItemID: 7, Amount: 3}, // Reinforced Plastic (2 * 1.2 = 2.4 → 3)
					},
					// Level 3: Refined and complex components
					{
						{ItemID: 7, Amount: 5}, // Reinforced Plastic (4 * 1.2 = 4.8 → 5)
						{ItemID: 9, Amount: 4}, // Carbon Fiber (3 * 1.2 = 3.6 → 4)
						{ItemID: 12, Amount: 3}, // Power Cell (2 * 1.2 = 2.4 → 3)
					},
					// Level 4: Advanced systems
					{
						{ItemID: 12, Amount: 4}, // Power Cell (3 * 1.2 = 3.6 → 4)
						{ItemID: 14, Amount: 3}, // Hydraulic Piston (2 * 1.2 = 2.4 → 3)
						{ItemID: 17, Amount: 2}, // Control Module (1 * 1.2 = 1.2 → 2)
					},
				},
			},
			{
				ID: 4,
				Name: "Solo job frequency",
				Description: "Increases the frequency of solo jobs",
				Cost: []uint16{1000, 1500, 2000, 2500},
				RequiredLevel: []uint16{5, 10, 15, 20},	
				Bonus: []float64{1, 2, 3, 4},	
				BaseValue: GUARD_TYPE_1_DEFAULT_SOLO_JOB_PER_MINUTE,
				NormalizerMultiplier:         1,
				RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
					// Level 1: Basic materials
					{
						{ItemID: 1, Amount: 6}, // Scrap Metal (5 * 1.2 = 6)
						{ItemID: 2, Amount: 5}, // Wood Planks (4 * 1.2 = 4.8 → 5)
						{ItemID: 4, Amount: 4}, // Wires (3 * 1.2 = 3.6 → 4)
					},
					// Level 2: Mix of basic and refined
					{
						{ItemID: 5, Amount: 5}, // Metal Sheets (4 * 1.2 = 4.8 → 5)
						{ItemID: 6, Amount: 4}, // Hardwood Panels (3 * 1.2 = 3.6 → 4)
						{ItemID: 8, Amount: 4}, // Insulated Cable (3 * 1.2 = 3.6 → 4)
					},
					// Level 3: Refined and complex components
					{
						{ItemID: 9, Amount: 5}, // Carbon Fiber (4 * 1.2 = 4.8 → 5)
						{ItemID: 11, Amount: 4}, // Small Gear (3 * 1.2 = 3.6 → 4)
						{ItemID: 13, Amount: 4}, // Basic Mechanism (3 * 1.2 = 3.6 → 4)
					},
					// Level 4: Complex components and advanced systems
					{
						{ItemID: 13, Amount: 5}, // Basic Mechanism (4 * 1.2 = 4.8 → 5)
						{ItemID: 14, Amount: 4}, // Hydraulic Piston (3 * 1.2 = 3.6 → 4)
						{ItemID: 16, Amount: 3}, // Engine Core (2 * 1.2 = 2.4 → 3)
					},
				},
			},
		},
	},
	{
		ID: 2,
		Type: 2,
		Name: "Jessie",
		Description: "Allows you to see all of your properties. Jessie is a bit of a know-it-all, but she's always got a smile and a helping hand.",
		Cost: 1000,
		Salary: GUARD_TYPE_2_BASE_SALARY,
		Upgrades: []models.DbGuardUpgrade{
			{
				ID: 1,
				Name: "Property Management",
				Description: "Automatically deposits money to your properties.",
				Cost: []uint16{500},
				RequiredLevel: []uint16{3},
				Bonus: []float64{1},
				BaseValue: 0,
				NormalizerMultiplier:         1,
				RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
					// Level 1: Basic materials
					{
						{ItemID: 1, Amount: 50}, // Scrap Metal
						{ItemID: 2, Amount: 50}, // Wood Planks
						{ItemID: 4, Amount: 50}, // Wires
					},
				},
			},
			
			{
				ID: 2,
				Name: "Item Management",
				Description: "Automatically repair equipped items.",
				Cost: []uint16{1000},
				RequiredLevel: []uint16{15},
				Bonus: []float64{1},
				BaseValue: 0,
				NormalizerMultiplier:         1,
				RequiredMaterialsToUpgrade: [][]models.DbMaterialToCraft{
					// Level 3: Refined and complex components
					{
						{ItemID: 7, Amount: 100}, // Scrap Metal
						{ItemID: 9, Amount: 100}, // Wood Planks
						{ItemID: 12, Amount: 100}, // Wires
					},
				},
			},
			
		},
	},
}