package migrations

import (
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"gorm.io/gorm"
)

var SystemProperties = []models.BuildingPropertyInfo{
	// Veil Bazaar (Economic Bonus 0.3) - Focus on goods items
	// Distribution: 5 shops, 2 casinos
	{BuildingID: 1, Name: "Dusk Goods", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[1].LocationX, LocationY: constants.Streets[1].LocationY},
	{BuildingID: 2, Name: "Ash Goods", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[1].LocationX, LocationY: constants.Streets[1].LocationY},
	{BuildingID: 3, Name: "Wraith Goods", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[1].LocationX, LocationY: constants.Streets[1].LocationY},
	{BuildingID: 4, Name: "Grave Goods", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[1].LocationX, LocationY: constants.Streets[1].LocationY},
	{BuildingID: 5, Name: "Crimson Goods", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[1].LocationX, LocationY: constants.Streets[1].LocationY},
	{BuildingID: 6, Name: "Void Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[1].LocationX, LocationY: constants.Streets[1].LocationY},
	{BuildingID: 7, Name: "Snare Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[1].LocationX, LocationY: constants.Streets[1].LocationY},
	{BuildingID: 7, Name: "Dealer Billy", Type: constants.PROPERTY_TYPE_WEAPON_DEALER, LocationX: constants.Streets[1].LocationX, LocationY: constants.Streets[1].LocationY},

	// Smokehaven (Economic Bonus 0.3) - Focus on consumable items 
	// Distribution: 5 shops, 2 casinos
	{BuildingID: 1, Name: "Cinder Cons", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},
	{BuildingID: 2, Name: "Drift Cons", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},
	{BuildingID: 3, Name: "Ashden Cons", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},
	{BuildingID: 4, Name: "Murk Cons", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},
	{BuildingID: 5, Name: "Smog Cons", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},
	{BuildingID: 6, Name: "Flicker Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},{BuildingID: 6, Name: "Garage's Billy", Type: constants.PROPERTY_TYPE_GARAGE, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},
	{BuildingID: 7, Name: "Fog Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},
	{BuildingID: 7, Name: "Jackson Dealer", Type: constants.PROPERTY_TYPE_WEAPON_DEALER, LocationX: constants.Streets[0].LocationX, LocationY: constants.Streets[0].LocationY},

	// Noir Passage (Money Gain Bonus 0.2) - Premium goods and high-stakes gambling
	// Distribution: 3 shops, 4 casinos
	{BuildingID: 1, Name: "Noir Prem", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[3].LocationX, LocationY: constants.Streets[3].LocationY},
	{BuildingID: 2, Name: "Gutter Prem", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[3].LocationX, LocationY: constants.Streets[3].LocationY},
	{BuildingID: 3, Name: "Vault Prem", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[3].LocationX, LocationY: constants.Streets[3].LocationY},
	{BuildingID: 4, Name: "High Roller", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[3].LocationX, LocationY: constants.Streets[3].LocationY},
	{BuildingID: 5, Name: "Fixer Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[3].LocationX, LocationY: constants.Streets[3].LocationY},
	{BuildingID: 6, Name: "Case Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[3].LocationX, LocationY: constants.Streets[3].LocationY},
	{BuildingID: 7, Name: "Hound Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[3].LocationX, LocationY: constants.Streets[3].LocationY},

	// The Shallows (Stat Gain Bonus 0.2) - Stat-boosting items and skill games
	// Distribution: 4 shops, 3 casinos
	{BuildingID: 1, Name: "Salt Boost", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[2].LocationX, LocationY: constants.Streets[2].LocationY},
	{BuildingID: 2, Name: "Low Boost", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[2].LocationX, LocationY: constants.Streets[2].LocationY},
	{BuildingID: 3, Name: "Drift Boost", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[2].LocationX, LocationY: constants.Streets[2].LocationY},
	{BuildingID: 4, Name: "Pier Boost", Type: constants.PROPERTY_TYPE_SHOP, LocationX: constants.Streets[2].LocationX, LocationY: constants.Streets[2].LocationY},
	{BuildingID: 5, Name: "Wade Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[2].LocationX, LocationY: constants.Streets[2].LocationY},
	{BuildingID: 6, Name: "Ghost Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[2].LocationX, LocationY: constants.Streets[2].LocationY},
	{BuildingID: 6, Name: "Billy's Garage", Type: constants.PROPERTY_TYPE_GARAGE, LocationX: constants.Streets[2].LocationX, LocationY: constants.Streets[2].LocationY},
	{BuildingID: 7, Name: "Tide Casino", Type: constants.PROPERTY_TYPE_CASINO, LocationX: constants.Streets[2].LocationX, LocationY: constants.Streets[2].LocationY},
}

func SeedSystemProperties(db *gorm.DB) {
	for _, sp := range SystemProperties {
		x := sp.LocationX
		y := sp.LocationY
		b := sp.BuildingID

		var existing models.UserProperty
		if err := db.Where("user_id = ? AND location_x = ? AND location_y = ? AND location_b = ? AND type = ?", constants.SYSTEM_USER_ID, x, y, b, sp.Type).First(&existing).Error; err == nil {
			continue
		}

		property := models.UserProperty{
			UserID:    constants.SYSTEM_USER_ID,
			Name:      sp.Name,
			Type:      sp.Type,
			LocationX: x,
			LocationY: y,
			LocationB: b,
		}

		db.Create(&property)
	}
	helpers.RestockSystemProperties(db)
}
