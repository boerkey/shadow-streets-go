package migrations

import (
	"log"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"gorm.io/gorm"
)

// SeedUserItems seeds a few RNG-modified items (weapons and armors) for the given userID.
// It randomly selects items from the available database item lists and uses the RNG function
// to generate a modified version before inserting it into the user's inventory.
func SeedUserItems(db *gorm.DB, userID uint) error {
	// Check if user exists
	var userCount int64
	db.Model(&models.User{}).Where("id = ?", userID).Count(&userCount)
	if userCount == 0 {
		log.Printf("User with ID %d not found, skipping item seeding.\n", userID)
		return nil // Or return an error if this is unexpected
	}

	log.Println("Starting item seeding process...")


	// Seed Helmets
	log.Println("Seeding Helmets...")
	for i := 0; i < 10; i++ { // Generate 10 helmets
		// Get a random helmet template
		dbHelmet, err := helpers.GetRandomItemByType(30, constants.ITEM_TYPE_HELMET) // Example level 5
		if err != nil {
			log.Printf("Error getting random helmet template: %v\n", err)
			continue
		}

		// Generate a user-specific helmet instance
		generatedItem, err := helpers.GenerateUserItemFromDb(dbHelmet, userID)
		if err != nil {
			log.Printf("Error generating helmet: %v\n", err)
			continue
		}

		// Assert type to access details and log
		if helmet, ok := generatedItem.(*models.UserHelmetItem); ok {
			log.Printf("  Generated Helmet: Name='%s', Quality=%d, Health=%.2f, RequiredLevel=%d\n",
				helmet.Name, helmet.Quality, helmet.Health, helmet.RequiredLevel)
			log.Printf("    Properties: %+v\n", helmet.Properties) // Log the generated properties
			
			// Check for our new properties specifically
			if helmet.Properties != nil {
				if itemDropChance, exists := helmet.Properties[constants.USER_BONUS_ITEM_DROP_CHANCE]; exists {
					log.Printf("    *** NEW PROPERTY FOUND: Item Drop Chance = %.4f ***", itemDropChance)
				}
				if moneyGain, exists := helmet.Properties[constants.USER_BONUS_TYPE_MONEY_GAIN]; exists {
					log.Printf("    *** NEW PROPERTY FOUND: Money Gain = %.4f ***", moneyGain)
				}
			}

			// Insert the new armor into the database
			if err := db.Create(helmet).Error; err != nil {
				log.Printf("Error saving generated helmet %s: %v\n", helmet.Name, err)
			} else {
				log.Printf("    Successfully saved helmet ID %d for user %d\n", helmet.ID, userID)
			}
		} else {
			log.Printf("  Error: Generated item was not of type *models.UserArmorItem\n")
		}
	}
	
	user, err := helpers.GetUserByID(userID, db)
	if err != nil {
		log.Printf("Error getting user: %v\n", err)
		return err
	}

	// Seed Weapons
	log.Println("Seeding Weapons...")
	for i := 0; i < 10; i++ { // Generate 10 weapons
		// Get a random weapon template (adjust level range as needed)
		dbWeapon, err := helpers.GetRandomItemByType(user.Level, constants.ITEM_TYPE_WEAPON) // Example level 5
		if err != nil {
			log.Printf("Error getting random weapon template: %v\n", err)
			continue
		}

		// Generate a user-specific weapon instance from the template
		generatedItem, err := helpers.GenerateUserItemFromDb(dbWeapon, userID)
		if err != nil {
			log.Printf("Error generating weapon: %v\n", err)
			continue
		}

		// Assert type to access details and log
		if weapon, ok := generatedItem.(*models.UserWeaponItem); ok {
			log.Printf("  Generated Weapon: Name='%s', Quality=%d, Damage=%.2f, RequiredLevel=%d\n",
				weapon.Name, weapon.Quality, weapon.Damage, weapon.RequiredLevel)
			log.Printf("    Properties: %+v\n", weapon.Properties) // Log the generated properties
			
			// Check for our new properties specifically
			if weapon.Properties != nil {
				if itemDropChance, exists := weapon.Properties[constants.USER_BONUS_ITEM_DROP_CHANCE]; exists {
					log.Printf("    *** NEW PROPERTY FOUND: Item Drop Chance = %.4f ***", itemDropChance)
				}
				if moneyGain, exists := weapon.Properties[constants.USER_BONUS_TYPE_MONEY_GAIN]; exists {
					log.Printf("    *** NEW PROPERTY FOUND: Money Gain = %.4f ***", moneyGain)
				}
			}

			// Insert the new weapon into the database
			if err := db.Create(weapon).Error; err != nil {
				log.Printf("Error saving generated weapon %s: %v\n", weapon.Name, err)
				// Decide if you want to continue or return error
			} else {
				log.Printf("    Successfully saved weapon ID %d for user %d\n", weapon.ID, userID)
			}
		} else {
			log.Printf("  Error: Generated item was not of type *models.UserWeaponItem\n")
		}
	}
	log.Println("Finished seeding Weapons.")

	// Seed Armors
	log.Println("Seeding Armors...")
	for i := 0; i < 10; i++ { // Generate 10 armors
		// Get a random armor template
		dbArmor, err := helpers.GetRandomItemByType(5, constants.ITEM_TYPE_ARMOR) // Example level 5
		if err != nil {
			log.Printf("Error getting random armor template: %v\n", err)
			continue
		}

		// Generate a user-specific armor instance
		generatedItem, err := helpers.GenerateUserItemFromDb(dbArmor, userID)
		if err != nil {
			log.Printf("Error generating armor: %v\n", err)
			continue
		}

		// Assert type to access details and log
		if armor, ok := generatedItem.(*models.UserArmorItem); ok {
			log.Printf("  Generated Armor: Name='%s', Quality=%d, Defence=%.2f, RequiredLevel=%d\n",
				armor.Name, armor.Quality, armor.Defence, armor.RequiredLevel)
			log.Printf("    Properties: %+v\n", armor.Properties) // Log the generated properties
			
			// Check for our new properties specifically
			if armor.Properties != nil {
				if itemDropChance, exists := armor.Properties[constants.USER_BONUS_ITEM_DROP_CHANCE]; exists {
					log.Printf("    *** NEW PROPERTY FOUND: Item Drop Chance = %.4f ***", itemDropChance)
				}
				if moneyGain, exists := armor.Properties[constants.USER_BONUS_TYPE_MONEY_GAIN]; exists {
					log.Printf("    *** NEW PROPERTY FOUND: Money Gain = %.4f ***", moneyGain)
				}
			}

			// Insert the new armor into the database
			if err := db.Create(armor).Error; err != nil {
				log.Printf("Error saving generated armor %s: %v\n", armor.Name, err)
			} else {
				log.Printf("    Successfully saved armor ID %d for user %d\n", armor.ID, userID)
			}
		} else {
			log.Printf("  Error: Generated item was not of type *models.UserArmorItem\n")
		}
	}

	log.Println("Finished seeding Armors.")

	log.Println("Item seeding process completed.")
	return nil
}
