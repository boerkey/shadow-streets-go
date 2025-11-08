package crons

import (
	"encoding/json"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"sort"
	"time"

	"gorm.io/gorm"
)

// CreateHourlyReport counts various metrics in the last hour and stores comprehensive data
func CreateHourlyReport(db *gorm.DB) {
	now := time.Now()
	
	// Check if enough time has passed since last hourly report
	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		if timeout.HourlyReportResetAt != nil && now.Before(*timeout.HourlyReportResetAt) {
			helpers.LogInfo(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Hourly report generation on cooldown", map[string]interface{}{
				"next_reset_at": timeout.HourlyReportResetAt.Format(time.RFC3339),
				"minutes_remaining": int(timeout.HourlyReportResetAt.Sub(now).Minutes()),
			})
			return
		}
	}
	
	startTime := now
	oneHourAgo := now.Add(-1 * time.Hour)
	
	// Basic active players count (excluding bots)
	var activePlayerCount int64
	if err := db.Model(&models.User{}).
		Where("role = ? AND last_activity > ?", constants.ROLE_USER, oneHourAgo).
		Count(&activePlayerCount).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Failed to count active players", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// EASY METRICS - Count activities in last hour
	
	// New registrations
	var newRegistrations int64
	if err := db.Model(&models.User{}).
		Where("role = ? AND created_at > ?", constants.ROLE_USER, oneHourAgo).
		Count(&newRegistrations).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Failed to count new registrations", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// Total fights
	var totalFights int64
	if err := db.Model(&models.Fight{}).
		Where("created_at > ?", oneHourAgo).
		Count(&totalFights).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Failed to count fights", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// Group fights
	var groupFights int64
	if err := db.Model(&models.GroupFight{}).
		Where("created_at > ?", oneHourAgo).
		Count(&groupFights).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Failed to count group fights", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// Missions completed (from UserMission table with status = MISSION_STATUS_COMPLETED)
	var missionsCompleted int64
	if err := db.Model(&models.UserMission{}).
		Where("status = ? AND updated_at > ?", constants.MISSION_STATUS_COMPLETED, oneHourAgo).
		Count(&missionsCompleted).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Failed to count missions", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// MODERATE METRICS - Calculate financial flows
	
	// Money flow (sum of money gains in last hour from user statistics)
	var moneyFlow float64
	if err := db.Model(&models.UserStatistic{}).
		Joins("JOIN users ON users.id = user_statistics.user_id").
		Where("users.updated_at > ? AND users.role = ?", oneHourAgo, constants.ROLE_USER).
		Select("COALESCE(SUM(money_gain + party_money_gain + gambling_gain), 0)").
		Scan(&moneyFlow).Error; err != nil {
		helpers.LogWarn(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Failed to calculate money flow, using default", map[string]interface{}{
			"error": err.Error(),
		})
		moneyFlow = 0
	}
	
	// Shadow coin flow (sum from purchases in last hour)
	var shadowCoinFlow float64
	if err := db.Model(&models.UserPurchase{}).
		Where("processed_at > ?", oneHourAgo).
		Select("COALESCE(SUM(coin_amount), 0)").
		Scan(&shadowCoinFlow).Error; err != nil {
		helpers.LogWarn(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Failed to calculate shadow coin flow, using default", map[string]interface{}{
			"error": err.Error(),
		})
		shadowCoinFlow = 0
	}
	
	// Create the hourly report
	hourlyReport := models.HourlyReport{
		ActivePlayers:     int(activePlayerCount),
		NewRegistrations:  int(newRegistrations),
		TotalFights:       int(totalFights),
		TotalGroupFights:  int(groupFights),
		TotalMissions:     int(missionsCompleted),
		MoneyFlowHourly:   moneyFlow,
		ShadowCoinFlow:    shadowCoinFlow,
	}
	
	// Save to database
	if err := db.Create(&hourlyReport).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Failed to create hourly report", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// Log the successful report creation with key metrics
	helpers.LogInfo(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Hourly report created successfully", map[string]interface{}{
		"active_players":     activePlayerCount,
		"new_registrations":  newRegistrations,
		"total_fights":       totalFights,
		"group_fights":       groupFights,
		"missions_completed": missionsCompleted,
		"money_flow":         moneyFlow,
		"shadow_coin_flow":   shadowCoinFlow,
		"processing_time":    time.Since(startTime).Milliseconds(),
	})
	
	// Set next hourly report reset time (1 hour from now)
	if err := db.First(&timeout).Error; err != nil {
		// Create new timeout record if it doesn't exist
		timeout = models.GameTimeout{}
	}
	nextReset := now.Add(time.Hour * 1)
	timeout.HourlyReportResetAt = &nextReset
	db.Save(&timeout)
	
	helpers.LogInfo(db, constants.LOG_CATEGORY_HOURLY_REPORT, "Next hourly report scheduled", map[string]interface{}{
		"next_reset_at": nextReset.Format(time.RFC3339),
	})
}

// CreateDailyReport aggregates the last 24 hours of data and determines top active hours
func CreateDailyReport(db *gorm.DB) {
	now := time.Now()
	
	// Check if enough time has passed since last daily report
	var timeout models.GameTimeout
	if err := db.First(&timeout).Error; err == nil {
		if timeout.DailyReportResetAt != nil && now.Before(*timeout.DailyReportResetAt) {
			helpers.LogInfo(db, constants.LOG_CATEGORY_DAILY_REPORT, "Daily report generation on cooldown", map[string]interface{}{
				"next_reset_at": timeout.DailyReportResetAt.Format(time.RFC3339),
				"hours_remaining": int(timeout.DailyReportResetAt.Sub(now).Hours()),
			})
			return
		}
	}
	
	startTime := now
	
	// Get all hourly reports from the last 24 hours
	twentyFourHoursAgo := now.Add(-24 * time.Hour)
	var hourlyReports []models.HourlyReport
	
	if err := db.Where("created_at > ?", twentyFourHoursAgo).
		Order("created_at DESC").
		Find(&hourlyReports).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_DAILY_REPORT, "Failed to fetch hourly reports", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	if len(hourlyReports) == 0 {
		helpers.LogWarn(db, constants.LOG_CATEGORY_DAILY_REPORT, "No hourly reports found for last 24 hours", nil)
		return
	}
	
	// Calculate aggregated metrics
	var totalActivePlayers, totalNewRegistrations, totalFights, totalGroupFights, totalMissions int
	var totalMoneyFlow, totalShadowCoinFlow float64
	
	// Track activity by hour to find most active hours
	hourlyActivity := make(map[int]int) // hour -> total activity score
	
	for _, report := range hourlyReports {
		totalActivePlayers += report.ActivePlayers
		totalNewRegistrations += report.NewRegistrations
		totalFights += report.TotalFights
		totalGroupFights += report.TotalGroupFights
		totalMissions += report.TotalMissions
		totalMoneyFlow += report.MoneyFlowHourly
		totalShadowCoinFlow += report.ShadowCoinFlow
		
		// Calculate activity score for this hour
		activityScore := report.ActivePlayers + 
			(report.TotalFights * 2) + 
			(report.TotalGroupFights * 5) + 
			(report.TotalMissions * 3) +
			report.NewRegistrations
		
		hourlyActivity[report.CreatedAt.Hour()] += activityScore
	}
	
	// Find top 5 most active hours
	type hourActivity struct {
		Hour     int `json:"hour"`
		Activity int `json:"activity"`
	}
	
	var hourActivities []hourActivity
	for hour, activity := range hourlyActivity {
		hourActivities = append(hourActivities, hourActivity{
			Hour:     hour,
			Activity: activity,
		})
	}
	
	// Sort by activity (descending)
	sort.Slice(hourActivities, func(i, j int) bool {
		return hourActivities[i].Activity > hourActivities[j].Activity
	})
	
	// Get top 5 hours
	topActiveHours := make([]int, 0, 5)
	for i, ha := range hourActivities {
		if i >= 5 {
			break
		}
		topActiveHours = append(topActiveHours, ha.Hour)
	}
	
	// Convert to JSON for storage
	activeHoursJSON, _ := json.Marshal(topActiveHours)
	
	// Calculate averages
	reportCount := len(hourlyReports)
	avgActivePlayers := float64(totalActivePlayers) / float64(reportCount)
	
	// Create the daily report
	dailyReport := models.DailyReport{
		ActivePlayers:        int(avgActivePlayers),
		ActiveHours:          activeHoursJSON,
		TotalRegistrations:   totalNewRegistrations,
		TotalFights:          totalFights,
		TotalGroupFights:     totalGroupFights,
		TotalMissions:        totalMissions,
		MoneyFlowTotal:       totalMoneyFlow,
		ShadowCoinFlow:       totalShadowCoinFlow,
	}
	
	// Save to database
	if err := db.Create(&dailyReport).Error; err != nil {
		helpers.LogError(db, constants.LOG_CATEGORY_DAILY_REPORT, "Failed to create daily report", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}
	
	// Log the successful report creation with key metrics
	helpers.LogInfo(db, constants.LOG_CATEGORY_DAILY_REPORT, "Daily report created successfully", map[string]interface{}{
		"avg_active_players":       avgActivePlayers,
		"total_registrations":      totalNewRegistrations,
		"total_fights":             totalFights,
		"total_group_fights":       totalGroupFights,
		"total_missions":           totalMissions,
		"money_flow_total":         totalMoneyFlow,
		"shadow_coin_flow":         totalShadowCoinFlow,
		"top_active_hours":         topActiveHours,
		"reports_processed":        reportCount,
		"processing_time":          time.Since(startTime).Milliseconds(),
	})
	
	// Set next daily report reset time (24 hours from now)
	if err := db.First(&timeout).Error; err != nil {
		// Create new timeout record if it doesn't exist
		timeout = models.GameTimeout{}
	}
	nextReset := now.Add(time.Hour * 24)
	timeout.DailyReportResetAt = &nextReset
	db.Save(&timeout)
	
	helpers.LogInfo(db, constants.LOG_CATEGORY_DAILY_REPORT, "Next daily report scheduled", map[string]interface{}{
		"next_reset_at": nextReset.Format(time.RFC3339),
	})
}