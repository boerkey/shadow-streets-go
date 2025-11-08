package crons

import (
	"log"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// Struct to hold average results from the query
type ActivePlayerStats struct {
	AverageLevel        float32
	AverageStrength     float32
	AverageDexterity    float32
	AverageIntelligence float32
	AverageCharisma     float32
	AverageMoney        float32
	ActiveUserCount   int64 // Count of active non-bot users
}

func CalculateGameStats(db *gorm.DB) {
	log.Println("Starting CalculateGameStats...")
	activeTimeWindow := time.Now().Add(-168 * time.Hour) // 168 hours ago

	// --- Calculate Averages & Count for ACTIVE Non-Bot Users --- 
	var activeStats ActivePlayerStats

	err := db.Model(&models.User{}).Select(
		"AVG(level) as average_level, AVG(strength) as average_strength, "+
			"AVG(dexterity) as average_dexterity, AVG(intelligence) as average_intelligence, "+
			"AVG(charisma) as average_charisma, AVG(money) as average_money, COUNT(*) as active_user_count",
			).Where("role != ? AND role != ? AND last_activity >= ?", constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT, activeTimeWindow).
		Scan(&activeStats).Error

	if err != nil {
		log.Printf("Error calculating active user stats: %v. Skipping GameStats update.", err)
		return
	}

	// --- Fetch Total Non-Bot User Count --- 
	var totalUserCount int64
	err = db.Model(&models.User{}).Where("role != ? AND role != ?", constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT).Count(&totalUserCount).Error
	if err != nil {
		log.Printf("Error counting total non-bot users: %v. Skipping GameStats update.", err)
		return
	}

	// --- Handle Case of No Active Users --- 
	if activeStats.ActiveUserCount == 0 {
		log.Println("No active users found in the last 12 hours. Setting averages to defaults.")
		// Set averages to defaults if no active users are found
		// You might want to define these defaults more formally
		activeStats = ActivePlayerStats{
			AverageLevel:        1.0,
			AverageStrength:     5.0,
			AverageDexterity:    5.0,
			AverageIntelligence: 5.0,
			AverageCharisma:     5.0,
			AverageMoney:        100.0,
			ActiveUserCount:   0,
		}
	} else {
		// Ensure minimum average level is 1 even if calculated lower
		if activeStats.AverageLevel < 1.0 {
			activeStats.AverageLevel = 1.0
		}
		// Could add similar minimum checks for other stats if needed
	}

	// --- Prepare GameStats Update --- 
	gameStatsToUpdate := models.GameStats{
		AverageStrength:     activeStats.AverageStrength,
		AverageDexterity:    activeStats.AverageDexterity,
		AverageIntelligence: activeStats.AverageIntelligence,
		AverageCharisma:     activeStats.AverageCharisma,
		AverageLevel:        activeStats.AverageLevel,
		AverageMoney:        activeStats.AverageMoney,
		ActivePlayers:       uint(activeStats.ActiveUserCount),
		TotalPlayers:        uint(totalUserCount),
	}

	// --- Update GameStats Record --- 
	if err := db.Model(&models.GameStats{}).Where("id = ?", 1).Updates(gameStatsToUpdate).Error; err != nil {
		log.Printf("Error updating GameStats record: %v", err)
		return
	}

	log.Printf("Successfully updated GameStats: TotalPlayers=%d, ActivePlayers=%d, AvgLevel=%.2f, AvgMoney=%.2f, AvgStr=%.2f, AvgDex=%.2f, AvgInt=%.2f, AvgCha=%.2f",
		gameStatsToUpdate.TotalPlayers, gameStatsToUpdate.ActivePlayers, gameStatsToUpdate.AverageLevel, gameStatsToUpdate.AverageMoney, gameStatsToUpdate.AverageStrength, gameStatsToUpdate.AverageDexterity, gameStatsToUpdate.AverageIntelligence, gameStatsToUpdate.AverageCharisma)
}
