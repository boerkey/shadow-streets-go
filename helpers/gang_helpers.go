package helpers

import (
	"errors"
	"math"
	"shadow-streets/constants"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetGangUpgrades(c *gin.Context) []models.GangUpgradeData {
	return []models.GangUpgradeData{
		{
			ID:              1,
			Name:            GetLocalizedMessage(c, "gangUpgrade1"),
			Description:     GetLocalizedMessage(c, "gangUpgrade1.description"),
			Cost:            []float64{2500000, 5000000, 7500000, 10000000},
			BountyPointCost: []float64{100, 300, 500, 1000},
			Bonus:           []float64{0.05, 0.10, 0.15, 0.20},
			NormalizerMultiplier: 100,
			BonusIndicatorEndCharacter: "%",
			MaxLevel:        4,
		},
		{
			ID:              2,
			Name:            GetLocalizedMessage(c, "gangUpgrade2"),
			Description:     GetLocalizedMessage(c, "gangUpgrade2.description"),
			Cost:            []float64{3000000, 6000000, 9000000, 12000000	},
			BountyPointCost: []float64{200, 500, 800, 1200},
			Bonus:           []float64{0.05, 0.10, 0.15, 0.20},
			NormalizerMultiplier: 100,
			BonusIndicatorEndCharacter: "%",
			MaxLevel:        4,
		},
		{
			ID:              3,
			Name:            GetLocalizedMessage(c, "gangUpgrade3"),
			Description:     GetLocalizedMessage(c, "gangUpgrade3.description"),
			Cost:            []float64{2000000, 4000000, 6000000, 8000000},
			BountyPointCost: []float64{50, 150, 300, 500},
			Bonus:           []float64{0.05, 0.10, 0.15, 0.20},
			NormalizerMultiplier: 100,
			BonusIndicatorEndCharacter: "%",
			MaxLevel:        4,
		},
		{
			ID:              4,
			Name:            GetLocalizedMessage(c, "gangUpgrade4"),
			Description:     GetLocalizedMessage(c, "gangUpgrade4.description"),
			Cost:            []float64{2500000, 5000000, 7500000},
			BountyPointCost: []float64{50, 150, 300},
			Bonus:           []float64{0.10, 0.15, 0.20},
			NormalizerMultiplier: 100,
			BonusIndicatorEndCharacter: "%",
			MaxLevel:        3,
		},
		{
			ID:              5,
			Name:            GetLocalizedMessage(c, "gangUpgrade5"),
			Description:     GetLocalizedMessage(c, "gangUpgrade5.description"),
			Cost:            []float64{2500000, 5000000, 7500000},
			BountyPointCost: []float64{100, 300, 500},
			Bonus:           []float64{0.03, 0.05, 0.08},
			NormalizerMultiplier: 100,
			BonusIndicatorEndCharacter: "%",
			MaxLevel:        3,
		},
	}
}

// AddBountyPointsToGang increments the gang's bounty points and
// calls AddBountyPointsToDistrictFight if the user is in a gang.
func AddBountyPointsToGang(user *models.User, db *gorm.DB) {
	// Check if user exists and belongs to a gang
	if user == nil || user.GangID == 0 {
		return
	}
	
	// Find the gang
	var gang models.Gang
	if err := db.First(&gang, user.GangID).Error; err != nil {
		// Gang not found or database error
		return
	}
	
	// Increment bounty point
	gang.BountyPoint++
	
	// Save the updated gang
	if err := db.Save(&gang).Error; err != nil {
		// Log or handle error saving gang
		return
	}

	// Add points for the district fight
	AddBountyPointsToDistrictFight(user, db)
}

// AddBountyPointsToDistrictFight adds points to a user's DistrictFight record.
// Points awarded depend on whether the district is targeted by the user's gang.
func AddBountyPointsToDistrictFight(user *models.User, db *gorm.DB,) {
	if user == nil || user.GangID == 0 {
		return // User must exist and be in a gang
	}

	// 0. Determine DistrictID from user's location
	districtID, foundDistrict := GetUserDistrict(user) // Use the new helper
	if !foundDistrict {
		// Log or handle: User is not in a recognized district street
		return
	}

	// 1. Check current phase
	var currentPhase models.DistrictFightPhase
	if err := db.Order("created_at desc").First(&currentPhase).Error; err != nil {
		// Log or handle error: Could not get current district fight phase
		return
	}

	if currentPhase.Phase != constants.DISTRICT_FIGHT_PHASE_FIGHTING {
		return // Points are only awarded during the fighting phase
	}

	// 2. Determine if the district is a target for the user's gang
	var target models.DistrictFightTarget
	isTargetDistrict := false
	err := db.Where("gang_id = ? AND district_id = ?", user.GangID, districtID).First(&target).Error
	if err == nil {
		isTargetDistrict = true
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// Log or handle unexpected DB error
		return
	}

	// 3. Determine points to add
	var pointsToAdd uint16
	if isTargetDistrict {
		pointsToAdd = constants.POINTS_GAIN_IN_TARGET_DISTRICT
	} else {
		pointsToAdd = constants.POINTS_GAIN_IN_NON_TARGET_DISTRICT
	}

	if pointsToAdd == 0 {
		return // No points to add
	}

	// 4. Create or Update DistrictFight record
	var fightRecord models.DistrictFight
	err = db.Where("user_id = ? AND gang_id = ? AND district_id = ?", user.ID, user.GangID, districtID).First(&fightRecord).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Create new record
		newFightRecord := models.DistrictFight{
			UserID:     user.ID,
			GangID:     uint(user.GangID), // Cast from uint64 to uint
			DistrictID: districtID,
			Points:     uint16(pointsToAdd),
		}
		if errCreate := db.Create(&newFightRecord).Error; errCreate != nil {
			// Log or handle error creating new DistrictFight record
		}
	} else if err == nil {
		// Update existing record
		currentPoints := uint16(fightRecord.Points) // Use uint16 for intermediate calculation
		newTotalPoints := currentPoints + uint16(pointsToAdd)

		if newTotalPoints > 255 { // Max for uint8
			fightRecord.Points = 255
		} else {
			fightRecord.Points = uint16(newTotalPoints)
		}

		if errUpdate := db.Save(&fightRecord).Error; errUpdate != nil {
			// Log or handle error updating DistrictFight record
		}
	} else {
		// Log or handle other DB error when fetching fightRecord
	}
}

func CalculateMaxUpgradeAmount(upgrades []models.GangUpgrade, upgradeData []models.GangUpgradeData) int {
	var maxUpgradeAmount float64
	
	// Calculate maximum possible upgrade amount based on upgrade data
	for _, data := range upgradeData {
		// The length of the Cost array represents the maximum possible upgrades
		// We divide by 2 to get the maximum amount that can be spent on upgrades
		maxUpgradeAmount += float64(len(data.Cost)) / 2
	}
	// Use ceiling to round up fractional values (e.g., 12.5 becomes 13)
	return int(math.Ceil(maxUpgradeAmount))
}