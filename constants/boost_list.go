package constants

import (
	"fmt"
	"shadow-streets/models"

	"gorm.io/datatypes"
)

// Price List for Shadow Coin
// 100 = 4.99$ (0.0499 per coin)
// 250 = 11.25$ (0.0450 per coin, 10% cheaper)
// 500 = 19.00$ (0.0380 per coin, 15% cheaper)
// 1000 = 33.00$ (0.0330 per coin, 20% cheaper)
// 5000 = 145.00$ (0.0290 per coin, 25% cheaper)

var BoostList = []models.BoostData{
	{
		ID: 6,
		Name: "Energy Regen Boost",
		Price: 50,	
		BonusKeys: []string{USER_BONUS_TYPE_ENERGY_REGEN},
		BonusValues: []float64{6},
		BonusMultiplier: 1.0,
		Duration: 6,
		ImageID: 0,
	},
	{
		ID: 1,
		Name: "Money Boost",
		Price: 50,	
		BonusKeys: []string{USER_BONUS_TYPE_MONEY_GAIN},
		BonusValues: []float64{0.15},
		BonusMultiplier: 100,
		Duration: 24,
		ImageID: 0,
	},
	{
		ID: 2,
		Name: "Stat Boost",
		Price: 50,	
		BonusKeys: []string{USER_BONUS_TYPE_STAT_GAIN},
		BonusValues: []float64{0.15},
		BonusMultiplier: 100,
		Duration: 24,
		ImageID: 0,
	},
	{
		ID: 3,
		Name: "Job Speed Boost",
		Price: 100,	
		BonusKeys: []string{"job_speed"},
		BonusValues: []float64{2.0},
		BonusMultiplier: 1,
		Duration: 12,
		ImageID: 0,
	},
	{
		ID: 4,
		Name: "Upgrade Chance Boost",
		Price: 250,	
		BonusKeys: []string{USER_BONUS_TYPE_UPGRADE_CHANCE},
		BonusValues: []float64{0.50},
		BonusMultiplier: 100,
		Duration: 4,
		ImageID: 0,
	},
	{
		ID: 7,
		Name: "Item Drop Chance Boost",
		Price: 50,	
		BonusKeys: []string{USER_BONUS_ITEM_DROP_CHANCE},
		BonusValues: []float64{0.10},
		BonusMultiplier: 100,
		Duration: 6,
		ImageID: 4,
	},
	{
		ID: 5,
		Name: "Premium Boost",
		Price: 700,	
		BonusKeys: []string{USER_BONUS_TYPE_MONEY_GAIN, USER_BONUS_TYPE_STAT_GAIN},
		BonusValues: []float64{0.2, 0.2},
		BonusMultiplier: 100,
		Duration: 168,
		ImageID: 0,
	},
	{
		ID: 8,
		Name: "Production Speed Boost",
		Price: 150,	
		BonusKeys: []string{USER_BONUS_TYPE_PRODUCTION_SPEED},
		BonusValues: []float64{0.4},
		BonusMultiplier: 100,
		Duration: 6,
		ImageID: 6,
	},
	{
		ID: 9,
		Name: "Prison & Hospital Escape Chance Boost (1x)",
		Price: 50,	
		BonusKeys: []string{USER_BONUS_TYPE_PRISON_AVOID_CHANCE, USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE},
		BonusValues: []float64{0.50, 0.50},
		BonusMultiplier: 100,
		Duration: 6,
		ImageID: 4,
	},
	{
		ID: 10,
		Name: "Prison & Hospital Escape Chance Boost (2x)",
		Price: 150,	
		BonusKeys: []string{USER_BONUS_TYPE_PRISON_AVOID_CHANCE, USER_BONUS_TYPE_HOSPITAL_AVOID_CHANCE},
		BonusValues: []float64{1.00, 1.00},
		BonusMultiplier: 100,
		Duration: 6,
		ImageID: 4,
	},
	{
		ID: 11,
		Name: "Experience Boost",
		Price: 200,	
		BonusKeys: []string{USER_BONUS_TYPE_EXPERIENCE_GAIN},
		BonusValues: []float64{0.3},
		BonusMultiplier: 100,
		Duration: 24,
		ImageID: 3,
	},
}

var DailyPackList = []models.Pack{
	{
		ID: 1,
		Name: "Daily Starter Pack",
		Type: PACK_TYPE_DAILY,
		Price: 75,
		Content: datatypes.JSONMap{
			fmt.Sprint(QUEST_REWARD_ITEM): []map[string]interface{}{
				{
					"item_id": Consumables[2].ID,
					"type":    ITEM_TYPE_CONSUMABLE,
					"amount":  100,
				},
				{
					"item_id": Consumables[4].ID,
					"type":    ITEM_TYPE_CONSUMABLE,
					"amount":  80,
				},
				{
					"item_id": Consumables[6].ID,
					"type":    ITEM_TYPE_CONSUMABLE,
					"amount":  50,
				},
			},
		},
	},
	{
		ID: 2,
		Name: "Daily Kaif Pack",
		Type: PACK_TYPE_DAILY,
		Price: 120,
		Content: datatypes.JSONMap{
			fmt.Sprint(QUEST_REWARD_ITEM): []map[string]interface{}{
				{
					"item_id": Consumables[9].ID,
					"type":    ITEM_TYPE_CONSUMABLE,
					"amount":  100,
				},
				{
					"item_id": Consumables[10].ID,
					"type":    ITEM_TYPE_CONSUMABLE,
					"amount":  80,
				},
				{
					"item_id": Consumables[11].ID,
					"type":    ITEM_TYPE_CONSUMABLE,
					"amount":  50,
				},
			},
		},
	},
	{
		ID: 11,
		Name: "Daily Special-Run Pack",
		Type: PACK_TYPE_DAILY,
		Price: 75,
		Content: datatypes.JSONMap{},
	},
}

var SoundPackList = []models.Pack{
	{
		ID: 1,
		Name: "Mix Sound Pack",
		Type: PACK_TYPE_SOUND,
		Price: 300,
	},
}
