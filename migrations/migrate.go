package migrations

import (
	"log"
	// "shadow-streets/crons"
	"shadow-streets/models"

	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.User{},
		&models.UserAuth{},
		&models.UserStatistic{},
		&models.UserConsumableItem{},
		&models.UserGoodsItem{},
		&models.UserWeaponItem{},
		&models.UserArmorItem{},
		&models.UserHelmetItem{},
		&models.UserMaterialItem{},
		&models.UserMessage{},
		&models.UserEncounter{},
		&models.UserSetting{},
		&models.UserTimeout{},
		&models.UserBonuses{},
		&models.UserStoryQuest{},
		&models.UserDailyQuest{},
		&models.UserBoost{},
		&models.UserTicket{},
		&models.UserTicketMessage{},
		&models.UserPurchase{},
		&models.UserAd{},
		&models.UserBan{},
		&models.Fight{},
		&models.FightResult{},
		&models.FightMessage{},
		&models.FightStatistics{},
		&models.UserMission{},
		&models.UserMissionResult{},
		&models.UserCosmetic{},
		&models.UserMarketingInfo{},
		&models.UserPack{},
		&models.RestrictedUser{},
		&models.UserProperty{},
		&models.PropertyPrivateItem{},
		&models.PropertyPublicItem{},
		&models.PropertyUserSpecificItem{},
		&models.PropertyVisitor{},
		&models.PropertyUpgrade{},
		&models.PropertyUserSpecificItemGeneration{},
		&models.PropertyItemProduction{},
		&models.PropertyCasinoBet{},
		&models.PropertyAuctionBid{},

		// Guards
		&models.UserGuard{},
		&models.UserGuardUpgrade{},
		&models.UserGuardStatistic{},
		&models.UserGuardTask{},

		&models.Gang{},
		&models.GangUpgrade{},
		&models.GangUpgradeData{},
		&models.GangApplication{},

		&models.Party{},
		&models.PartyCrew{},
		&models.PartyResult{},

		// Chat message model for real-time communication
		&models.ChatMessage{},

		// District models
		&models.DistrictFightPhase{},
		&models.DistrictOwner{},
		&models.DistrictFightTarget{},
		&models.DistrictFight{},

		&models.GameStats{},
		&models.GameTimeout{},
		&models.Report{},

		// Special Operations models (with stable session content)
		&models.UserSpecialRunSession{},
		&models.UserSpecialRunSessionEffect{},
		&models.UserSpecialRunSessionNode{},
		&models.UserSpecialRunSessionChoice{},

		// Group Fight models
		&models.GroupFight{},
		&models.GroupFightUser{},
		&models.GroupFightSide{},

		// Reports
		&models.HourlyReport{},
		&models.DailyReport{},

		// Logs
		&models.SystemLog{},

		// Announcements
		&models.Announcement{},
		&models.AnnouncementVote{},
	)

	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Migrations completed successfully")

	var count int64
	db.Model(&models.GameStats{}).Count(&count)
	if count == 0 {
		db.Create(&models.GameStats{
			AverageStrength:     3,
			AverageDexterity:    3,
			AverageIntelligence: 3,
			AverageCharisma:     3,
			AverageLevel:        1,
			ActivePlayers:       0,
		})
	}

	var timeoutCount int64
	db.Model(&models.GameTimeout{}).Count(&timeoutCount)
	if timeoutCount == 0 {
		db.Create(&models.GameTimeout{
			DailyQuestsResetAt: nil,
			DailyPacksResetAt: nil,
			DailyAdsResetAt: nil,
		})
	}

	CreateSystemUser(db)
	SeedSystemProperties(db)
	// SeedUserItems(db, 4)
	
	// Uncomment the line below to create district fight test data
	// CreateDistrictFightTestData(db)
	// VerifyDistrictFightResults(db)
	
	log.Println("Seeding completed successfully")

	// Create test group fights
	// crons.CreateGroupFights(db)
}