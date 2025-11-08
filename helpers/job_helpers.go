package helpers

import (
	"encoding/json" // Needed for marshalling items
	"fmt"
	"shadow-streets/constants"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// PartyJobOutcomeParams encapsulates all data needed to record the result of a party job.
// This version aligns with PartyResult directly holding stat and item yields.
type PartyJobOutcomeParams struct {
	PartyID             uint
	Succeeded           bool
	MoneyYield          float64
	ExperienceYield     float64
	ShadowCoinYield     float64
	StatusYield         uint8
	StatusYieldDuration uint16
	StatsGained         models.Stats // The actual stats gained (Str, Dex, Int, Cha)
	ItemsToYield        []map[string]interface{} // Simplified structure for items: e.g., {"item_id": 1, "item_type": 2, "user_id": 3}
	HealthDamage        float64
}

func GetUserJobs(class uint8, c *gin.Context) []models.Job {
	var jobs []models.Job

	// For users with no class, return two basic jobs.
	if class == constants.NO_CLASS {
		jobs = []models.Job{
			{
				ID:               1,
				Name:             GetLocalizedMessage(c, "runErrands"),
				RequiredLevel:    1,
				RequiredEnergy:   4,
				RecommendedStats: models.Stats{},
			},
			{
				ID:               2,
				Name:             GetLocalizedMessage(c, "helpStoreOwner"),
				RequiredLevel:    2,
				RequiredEnergy:   7,
				RecommendedStats: models.Stats{},
			},
		}
	}

	switch class {
	case constants.GANGSTER:
		jobs = []models.Job{
			{
				ID:             1,
				Name:           GetLocalizedMessage(c, "streetFight"),
				RequiredLevel:  3,
				RequiredEnergy: 8,
				RecommendedStats: models.Stats{
					Strength:     5,
					Intelligence: 5,
				},
			},
			{
				ID:             2,
				Name:           GetLocalizedMessage(c, "robConvenienceStore"),
				RequiredLevel:  5,
				RequiredEnergy: 11,
				RecommendedStats: models.Stats{
					Strength:     8,
					Intelligence: 8,
				},
			},
			{
				ID:             3,
				Name:           GetLocalizedMessage(c, "extortBusinesses"),
				RequiredLevel:  8,
				RequiredEnergy: 13,
				RecommendedStats: models.Stats{
					Strength:     12,
					Intelligence: 12,
				},
			},
			{
				ID:             4,
				Name:           GetLocalizedMessage(c, "smuggleContraband"),
				RequiredLevel:  12,
				RequiredEnergy: 18,
				RecommendedStats: models.Stats{
					Strength:     18,
					Intelligence: 18,
				},
			},
			{
				ID:             5,
				Name:           GetLocalizedMessage(c, "stealCar"),
				RequiredLevel:  17,
				RequiredEnergy: 23,
				RecommendedStats: models.Stats{
					Strength:     30,
					Intelligence: 30,
				},
			},
			{
				ID:             6,
				Name:           GetLocalizedMessage(c, "fightArena"),
				RequiredLevel:  23,
				RequiredEnergy: 28,
				RecommendedStats: models.Stats{
					Strength:     45,
					Intelligence: 45,
				},
			},
			{
				ID:             7,
				Name:           GetLocalizedMessage(c, "breakWarehouse"),
				RequiredLevel:  30,
				RequiredEnergy: 33,
				RecommendedStats: models.Stats{
					Strength:     60,
					Intelligence: 60,
				},
			},
			{
				ID:             8,
				Name:           GetLocalizedMessage(c, "bankRobbery"),
				RequiredLevel:  38,
				RequiredEnergy: 38,
				RecommendedStats: models.Stats{
					Strength:     75,
					Intelligence: 75,
				},
			},
			{
				ID:             9,
				Name:           GetLocalizedMessage(c, "hijackTruck"),
				RequiredLevel:  47,
				RequiredEnergy: 43,
				RecommendedStats: models.Stats{
					Strength:     95,
					Intelligence: 95,
				},
			},
			{
				ID:             10,
				Name:           GetLocalizedMessage(c, "weaponDeal"),
				RequiredLevel:  57,
				RequiredEnergy: 48,
				RecommendedStats: models.Stats{
					Strength:     120,
					Intelligence: 120,
				},
			},
		}
	case constants.DETECTIVE:
		jobs = []models.Job{
			{
				ID:             1,
				Name:           GetLocalizedMessage(c, "investigateCrime"),
				RequiredLevel:  3,
				RequiredEnergy: 8,
				RecommendedStats: models.Stats{
					Dexterity:    5,
					Intelligence: 5,
				},
			},
			{
				ID:             2,
				Name:           GetLocalizedMessage(c, "gatherEvidence"),
				RequiredLevel:  5,
				RequiredEnergy: 11,
				RecommendedStats: models.Stats{
					Dexterity:    8,
					Intelligence: 8,
				},
			},
			{
				ID:             3,
				Name:           GetLocalizedMessage(c, "interrogateSuspect"),
				RequiredLevel:  8,
				RequiredEnergy: 13,
				RecommendedStats: models.Stats{
					Dexterity:    12,
					Intelligence: 12,
				},
			},
			{
				ID:             4,
				Name:           GetLocalizedMessage(c, "analyzeForensics"),
				RequiredLevel:  12,
				RequiredEnergy: 18,
				RecommendedStats: models.Stats{
					Dexterity:    18,
					Intelligence: 18,
				},
			},
			{
				ID:             5,
				Name:           GetLocalizedMessage(c, "solveCase"),
				RequiredLevel:  17,
				RequiredEnergy: 23,
				RecommendedStats: models.Stats{
					Dexterity:    30,
					Intelligence: 30,
				},
			},
			{
				ID:             6,
				Name:           GetLocalizedMessage(c, "stakeoutOperation"),
				RequiredLevel:  23,
				RequiredEnergy: 28,
				RecommendedStats: models.Stats{
					Dexterity:    45,
					Intelligence: 45,
				},
			},
			{
				ID:             7,
				Name:           GetLocalizedMessage(c, "infiltrateOrganization"),
				RequiredLevel:  30,
				RequiredEnergy: 33,
				RecommendedStats: models.Stats{
					Dexterity:    60,
					Intelligence: 60,
				},
			},
			{
				ID:             8,
				Name:           GetLocalizedMessage(c, "breakTheCode"),
				RequiredLevel:  38,
				RequiredEnergy: 38,
				RecommendedStats: models.Stats{
					Dexterity:    75,
					Intelligence: 75,
				},
			},
			{
				ID:             9,
				Name:           GetLocalizedMessage(c, "undercoverInvestigation"),
				RequiredLevel:  47,
				RequiredEnergy: 43,
				RecommendedStats: models.Stats{
					Dexterity:    95,
					Intelligence: 95,
				},
			},
			{
				ID:             10,
				Name:           GetLocalizedMessage(c, "exposeConspiracy"),
				RequiredLevel:  57,
				RequiredEnergy: 48,
				RecommendedStats: models.Stats{
					Dexterity:    120,
					Intelligence: 120,
				},
			},
		}
	case constants.BUSINESSMAN:
		jobs = []models.Job{
			{
				ID:             1,
				Name:           GetLocalizedMessage(c, "negotiateDeal"),
				RequiredLevel:  3,
				RequiredEnergy: 8,
				RecommendedStats: models.Stats{
					Intelligence: 5,
					Charisma:     5,
				},
			},
			{
				ID:             2,
				Name:           GetLocalizedMessage(c, "investInMarket"),
				RequiredLevel:  5,
				RequiredEnergy: 11,
				RecommendedStats: models.Stats{
					Intelligence: 8,
					Charisma:     8,
				},
			},
			{
				ID:             3,
				Name:           GetLocalizedMessage(c, "acquireCompany"),
				RequiredLevel:  8,
				RequiredEnergy: 13,
				RecommendedStats: models.Stats{
					Intelligence: 12,
					Charisma:     12,
				},
			},
			{
				ID:             4,
				Name:           GetLocalizedMessage(c, "expandEmpire"),
				RequiredLevel:  12,
				RequiredEnergy: 18,
				RecommendedStats: models.Stats{
					Intelligence: 18,
					Charisma:     18,
				},
			},
			{
				ID:             5,
				Name:           GetLocalizedMessage(c, "hostGala"),
				RequiredLevel:  17,
				RequiredEnergy: 23,
				RecommendedStats: models.Stats{
					Intelligence: 30,
					Charisma:     30,
				},
			},
			{
				ID:             6,
				Name:           GetLocalizedMessage(c, "launchNewVenture"),
				RequiredLevel:  23,
				RequiredEnergy: 28,
				RecommendedStats: models.Stats{
					Intelligence: 45,
					Charisma:     45,
				},
			},
			{
				ID:             7,
				Name:           GetLocalizedMessage(c, "mergeWithRival"),
				RequiredLevel:  30,
				RequiredEnergy: 33,
				RecommendedStats: models.Stats{
					Intelligence: 60,
					Charisma:     60,
				},
			},
			{
				ID:             8,
				Name:           GetLocalizedMessage(c, "dominateIndustry"),
				RequiredLevel:  38,
				RequiredEnergy: 38,
				RecommendedStats: models.Stats{
					Intelligence: 75,
					Charisma:     75,
				},
			},
			{
				ID:             9,
				Name:           GetLocalizedMessage(c, "globalExpansion"),
				RequiredLevel:  47,
				RequiredEnergy: 43,
				RecommendedStats: models.Stats{
					Intelligence: 95,
					Charisma:     95,
				},
			},
			{
				ID:             10,
				Name:           GetLocalizedMessage(c, "becomeATycoon"),
				RequiredLevel:  57,
				RequiredEnergy: 48,
				RecommendedStats: models.Stats{
					Intelligence: 120,
					Charisma:     120,
				},
			},
		}
	}

	return jobs
}

func GetPartyJobs(c *gin.Context) []models.PartyJob {
	var partyJobs []models.PartyJob

	partyJobs = []models.PartyJob{
		{
			ID:             1,
			Name:           GetLocalizedMessage(c, "storeFrontSmashGrab"),
			Description:    GetLocalizedMessage(c, "storeFrontSmashGrab.description"),
			RequiredLevel:  6,
			RequiredEnergy: 18,
			RecommendedStats: models.Stats{
				Strength:     15,
				Intelligence: 15,
			},
			RequiredCrew: 2,
		},
		{
			ID:             2,
			Name:           GetLocalizedMessage(c, "nightClubExtortion"),
			Description:    GetLocalizedMessage(c, "nightClubExtortion.description"),
			RequiredLevel:  13,
			RequiredEnergy: 30,
			RecommendedStats: models.Stats{
				Strength:     30,
				Intelligence: 30,
				Charisma:     30,
			},
			RequiredCrew: 2,
		},
		{
			ID:             3,
			Name:           GetLocalizedMessage(c, "drugLabRaid"),
			Description:    GetLocalizedMessage(c, "drugLabRaid.description"),
			RequiredLevel:  20,
			RequiredEnergy: 40,
			RecommendedStats: models.Stats{
				Strength:     50,
				Intelligence: 50,
				Charisma:     50,
				Dexterity:    50,
			},
			RequiredCrew: 3,
		},
		{
			ID:             4,
			Name:           GetLocalizedMessage(c, "casinoHeist"),
			Description:    GetLocalizedMessage(c, "casinoHeist.description"),
			RequiredLevel:  30,
			RequiredEnergy: 60,
			RecommendedStats: models.Stats{
				Strength:     75,
				Intelligence: 75,
				Charisma:     75,
				Dexterity:    75,
			},
			RequiredCrew: 3,
		},
		{
			ID:             5,
			Name:           GetLocalizedMessage(c, "politicalAssassination"),
			Description:    GetLocalizedMessage(c, "politicalAssassination.description"),
			RequiredLevel:  40,
			RequiredEnergy: 75,
			RecommendedStats: models.Stats{
				Strength:     100,
				Intelligence: 100,
				Charisma:     100,
				Dexterity:    100,
			},
			RequiredCrew: 4,
		},
	}

	return partyJobs
}

// GetAllMissionStaticData returns a slice containing only the static, non-localized data for all missions.
// This is suitable for use in contexts without localization (e.g., crons).
func GetAllMissionStaticData() []models.MissionStaticData {
	missions := []models.MissionStaticData{
		{
			ID: 1,
			Rounds: 3,
			RequiredLevel:  5,
			RequiredEnergy: 30,
			DamagePerRound: 20,
			TotalHealth: 75,
		},
		{
			ID: 2,
			Rounds: 4,
			RequiredLevel:  12,
			RequiredEnergy: 60,
			DamagePerRound: 40,
			TotalHealth: 200,
		},
		{
			ID: 3,
			Rounds: 5,
			RequiredLevel:  20,
			RequiredEnergy: 90,
			DamagePerRound: 70,
			TotalHealth: 700,
		},
		{
			ID: 4,
			Rounds: 6,
			RequiredLevel:  30,
			RequiredEnergy: 120,
			DamagePerRound: 100,
			TotalHealth: 1500,
		},
	}
	return missions
}

func GetMissions(c *gin.Context) []models.Mission {
	// Get the static data first
	staticDataList := GetAllMissionStaticData()
	
	// Create the final list with localized names/descriptions
	localizedMissions := make([]models.Mission, 0, len(staticDataList))

	for _, staticData := range staticDataList {
		mission := models.Mission{
			// Copy static fields
			ID:             staticData.ID,
			Rounds:         staticData.Rounds,
			RequiredLevel:  staticData.RequiredLevel,
			RequiredEnergy: float64(staticData.RequiredEnergy), // Cast uint16 to float64
			DamagePerRound: staticData.DamagePerRound,
			TotalHealth:    staticData.TotalHealth,

			// Add localized fields
			Name:           GetLocalizedMessage(c, fmt.Sprintf("mission.%d.name", staticData.ID)),
		}
		localizedMissions = append(localizedMissions, mission)
	}

	return localizedMissions
}

// GetMissionDefinition retrieves a specific mission's details by its ID.
// It calls GetMissions internally.
// NOTE: Passing nil context might affect localization in GetMissions.
func GetMissionDefinition(c *gin.Context, missionID uint8) *models.Mission {
	allMissions := GetMissions(c) // Call GetMissions internally
	for i := range allMissions {
		if allMissions[i].ID == missionID {
			return &allMissions[i]
		}
	}
	return nil
}

// UpdatePartyMessage updates the message of a given party.
func UpdatePartyMessage(db *gorm.DB, partyID uint, message string) error {
	return db.Model(&models.Party{}).Where("id = ?", partyID).Updates(map[string]interface{}{
		"message": message,
	}).Error
}

// RecordPartyJobOutcome records the results of a completed party job.
// Now directly populates the enhanced models.PartyResult.
func RecordPartyJobOutcome(
	db *gorm.DB,
	params PartyJobOutcomeParams,
) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// Convert ItemsToYield to datatypes.JSON
		var itemsYieldJSONValue datatypes.JSON // Changed from datatypes.JSONMap
		if len(params.ItemsToYield) > 0 {
			itemsBytes, err := json.Marshal(params.ItemsToYield)
			if err != nil {
				return fmt.Errorf("failed to marshal items to yield: %w", err)
			}
			itemsYieldJSONValue = datatypes.JSON(itemsBytes) // Assign marshaled bytes directly
		} else {
			// For an empty list, assign an empty JSON array.
			itemsYieldJSONValue = datatypes.JSON("[]") 
		}

		// 1. Create models.PartyResult with all consolidated data
		partyResult := models.PartyResult{
			PartyID:             params.PartyID,
			Succeeded:           params.Succeeded,
			MoneyYield:          params.MoneyYield,
			ExperienceYield:     params.ExperienceYield,
			ShadowCoinYield:     params.ShadowCoinYield,
			StatusYield:         params.StatusYield,
			StatusYieldDuration: params.StatusYieldDuration,
			StrengthYield:       params.StatsGained.Strength, 
			DexterityYield:      params.StatsGained.Dexterity,
			IntelligenceYield:   params.StatsGained.Intelligence,
			CharismaYield:       params.StatsGained.Charisma,
			ItemsYield:          itemsYieldJSONValue, // Assign the datatypes.JSON value
			HealthDamage:        params.HealthDamage,
		}

		if err := tx.Create(&partyResult).Error; err != nil {
			return fmt.Errorf("failed to create party result: %w", err)
		}

		// No more separate PartyStatsGain or PartyDroppedItem records needed here.

		return nil // All operations successful, commit the transaction.
	})
} 