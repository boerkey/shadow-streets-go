package migrations

import (
	"fmt"
	"gorm.io/gorm"
	"shadow-streets/constants"
	"shadow-streets/models"
)

type StreetData struct {
	Name      string
	LocationX int8
	LocationY int8
}

func SeedGameStreets(db *gorm.DB) {

	for i, streetData := range constants.Streets {
		street := models.StreetData{
			Name:      streetData.Name,
			LocationX: streetData.LocationX,
			LocationY: streetData.LocationY,
		}

		// Apply bonuses
		switch i {
		case 0, 1:
			street.EconomicBonus = 0.30
		case 2:
			street.MoneyGainBonus = 0.20
		case 3:
			street.StatGainBonus = 0.20
		}

		db.Create(&street)
		fmt.Printf("Seeded: %+v\n", street)
	}
}
