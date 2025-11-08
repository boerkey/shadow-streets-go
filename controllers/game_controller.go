package controllers

import (
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ConfigResponse struct {
	DefaultHealth                  int      `json:"default_health"`
	HealthPerLevel                 int      `json:"health_per_level"`
	HealthPerMinute                float64  `json:"health_per_minute"`
	DefaultEnergy                  int      `json:"default_energy"`
	EnergyPerLevel                 int      `json:"energy_per_level"`
	EnergyPerMinute                int      `json:"energy_per_minute"`
	CountdownSecondsToNextJob      int      `json:"countdown_seconds_to_next_job"`
	CountdownSecondsToNextPartyJob int      `json:"countdown_seconds_to_next_party_job"`
	InvestigationCost              int      `json:"investigation_cost"`
	Languages                      []string `json:"languages"`
	PropertyNameChangeCost         int      `json:"property_name_change_cost"`
	GangCreationCost               int      `json:"gang_creation_cost"`
	GangMaxMemberAmount            int      `json:"gang_max_member_amount"`
	DiscordLink                    string   `json:"discord_link"`
	OneShadowCoinToMoneyRatio       int      `json:"one_shadow_coin_to_money_ratio"`
	ChangePropertyLocationCost     int      `json:"change_property_location_cost"`
	AuctionStartFee float64 `json:"auction_start_fee"`
	RemoveAllEncountersCost int `json:"remove_all_encounters_cost"`
	RemoveOneEncounterCost int `json:"remove_one_encounter_cost"`
}

func GetGameConfig(c *gin.Context) {
	// Construct the response based on constants
	response := ConfigResponse{
		DefaultHealth:                  constants.DEFAULT_HEALTH,
		HealthPerLevel:                 constants.HEALTH_PER_LEVEL,
		HealthPerMinute:                constants.HEALTH_PER_MINUTE,
		DefaultEnergy:                  constants.DEFAULT_ENERGY,
		EnergyPerLevel:                 constants.ENERGY_PER_LEVEL,
		EnergyPerMinute:                constants.ENERGY_PER_MINUTE,
		CountdownSecondsToNextJob:      constants.COUNTDOWN_SECONDS_TO_NEXT_JOB,
		CountdownSecondsToNextPartyJob: constants.COUNTDOWN_SECONDS_TO_NEXT_PARTY_JOB,
		InvestigationCost:              constants.INVESTIGATION_COST,
		Languages:                      constants.LANGUAGES,
		PropertyNameChangeCost:         constants.PROPERTY_NAME_CHANGE_COST,
		GangCreationCost:               constants.GANG_CREATION_COST,
		GangMaxMemberAmount:            constants.GANG_MAX_MEMBER_AMOUNT,
		DiscordLink:                    constants.DISCORD_LINK,
		OneShadowCoinToMoneyRatio:       constants.ONE_SHADOW_COIN_TO_MONEY_RATIO,
		ChangePropertyLocationCost:       constants.CHANGE_PROPERTY_LOCATION_COST,
		AuctionStartFee: constants.AUCTION_START_FEE,
		RemoveAllEncountersCost: constants.REMOVE_ALL_ENCOUNTERS_COST,
		RemoveOneEncounterCost: constants.REMOVE_ONE_ENCOUNTER_COST,	
	}

	// Return the response as JSON
	c.JSON(http.StatusOK, response)
}

// GetGameStreets returns all streets in the game
func GetGameStreets(c *gin.Context) {
	streets := make([]models.StreetData, len(constants.Streets))
	copy(streets, constants.Streets)

	for i := range streets {
		key := "street" + strconv.Itoa(i+1) + ".description"
		streets[i].Description = helpers.GetLocalizedMessage(c, key)
	}

	// Return streets as JSON
	c.JSON(http.StatusOK, streets)
}

// GetGameItemList returns a JSON response with all available items
func GetGameItemList(c *gin.Context) {
	// Construct the response
	response := gin.H{
		"consumables": constants.Consumables,
		"goods":       constants.Goods,
		"weapons":     constants.Weapons,
		"armors":      constants.Armors,
		"materials":   constants.Materials,
		"helmets":     constants.Helmets,
	}

	// Return the response as JSON
	c.JSON(http.StatusOK, response)
}

// GetGamePropertyUpgrades returns all property upgrades with translated names
func GetGamePropertyUpgrades(c *gin.Context) {
	// Get user's OS from header
	userOS := c.GetHeader("os")

	// Filter properties based on OS
	var filteredProperties []models.DbProperty
	for _, property := range constants.GamePropertyList {
		// Include property if:
		// 1. Property has no OS specified (OS field is empty)
		// 2. Property's OS matches user's OS
		if property.OS == "" || property.OS == userOS {
			filteredProperties = append(filteredProperties, property)
		}
	}

	// Translate property names
	for i := range filteredProperties {
		nameKey := "property." + strconv.Itoa(int(filteredProperties[i].ID)) + ".name"
		descriptionKey := "property." + strconv.Itoa(int(filteredProperties[i].ID)) + ".description"
		filteredProperties[i].Name = helpers.GetLocalizedMessage(c, nameKey)
		filteredProperties[i].Description = helpers.GetLocalizedMessage(c, descriptionKey)
	}

	// List all property upgrades
	upgrades := constants.PropertyUpgrades

	// Translate names dynamically
	for i := range upgrades {
		// Construct the translation key based on upgrade ID
		nameKey := "propertyUpgrades." + strconv.Itoa(int(upgrades[i].ID))
		descriptionKey := "propertyUpgrades." + strconv.Itoa(int(upgrades[i].ID)) + ".description"
		upgrades[i].Name = helpers.GetLocalizedMessage(c, nameKey)
		upgrades[i].Description = helpers.GetLocalizedMessage(c, descriptionKey)
	}

	// Return JSON response
	c.JSON(http.StatusOK, gin.H{"upgrades": upgrades, "properties": filteredProperties})
}

func GetGameGangUpgrades(c *gin.Context) {
	upgrades := make([]map[string]interface{}, len(constants.GangUpgrades))
	
	for i, upgrade := range constants.GangUpgrades {
		upgrades[i] = map[string]interface{}{
			"id":          upgrade.ID,
			"name":        helpers.GetLocalizedMessage(c, upgrade.Name),
			"description": helpers.GetLocalizedMessage(c, upgrade.Description),
			"cost":        upgrade.Cost,
			"bounty_point_cost": upgrade.BountyPointCost,
			"bonus":       upgrade.Bonus,
			"normalizer_multiplier": upgrade.NormalizerMultiplier,
			"bonus_indicator_end_character": upgrade.BonusIndicatorEndCharacter,
			"max_level":   upgrade.MaxLevel,
		}
	}
	
	c.JSON(http.StatusOK, gin.H{"gang_upgrades": upgrades})
}


func GetGameMissions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"missions": helpers.GetMissions(c)})
}

func GetAnnouncements(c *gin.Context, db *gorm.DB) {
	var announcements []models.Announcement
	err := db.Find(&announcements).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	for i := range announcements {
		var voteSum int64
		db.Model(&models.AnnouncementVote{}).Where("announcement_id = ?", announcements[i].ID).Select("COALESCE(SUM(vote), 0)").Scan(&voteSum)
		// Convert int64 to int for the vote field
		announcements[i].Vote = int(voteSum)
		announcements[i].CreatedAgo = helpers.GetTimeAgo(c, *announcements[i].CreatedAt, false)
	}

	c.JSON(http.StatusOK, gin.H{"announcements": announcements})
}

func ReadAnnouncement(c *gin.Context, db *gorm.DB) {
	var request struct {
		AnnouncementID uint `json:"announcement_id"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var announcement models.Announcement
	err := db.Where("id = ?", request.AnnouncementID).First(&announcement).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	user, _ := helpers.GetUser(c, db)

	var userTimeout models.UserTimeout
	err = db.Where("user_id = ?", user.ID).First(&userTimeout).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	if userTimeout.LastReadAnnouncementID < request.AnnouncementID {
		userTimeout.LastReadAnnouncementID = request.AnnouncementID
		db.Save(&userTimeout)
	}

	announcement.ViewAmount++
	db.Save(&announcement)

	c.JSON(http.StatusOK, gin.H{"message": "Announcement read successfully"})
}

func VoteAnnouncement(c *gin.Context, db *gorm.DB) {
	var request struct {
		AnnouncementID uint `json:"announcement_id"`
		Vote int8 `json:"vote"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}	

	user, _ := helpers.GetUser(c, db)

	var announcement models.Announcement
	err := db.Where("id = ?", request.AnnouncementID).First(&announcement).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}	

	var announcementVote models.AnnouncementVote
	err = db.Where("user_id = ? AND announcement_id = ?", user.ID, request.AnnouncementID).FirstOrCreate(&announcementVote, models.AnnouncementVote{UserID: user.ID, AnnouncementID: request.AnnouncementID}).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	announcementVote.Vote = request.Vote
	db.Save(&announcementVote)

	c.JSON(http.StatusOK, gin.H{"message": "Announcement voted successfully"})
}