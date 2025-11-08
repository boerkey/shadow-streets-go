package helpers

import (
	"encoding/json"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// === CONCURRENT LOGGING FUNCTIONS FOR IMPORTANT MODULES ===

// Concurrent logging functions - all run in goroutines for better performance

// LogInfo logs an informational message concurrently
func LogInfo(db *gorm.DB, category string, message string, data ...interface{}) {
	go writeLog(db, constants.LOG_LEVEL_INFO, category, message, data...)
}

// LogWarn logs a warning message concurrently
func LogWarn(db *gorm.DB, category string, message string, data ...interface{}) {
	go writeLog(db, constants.LOG_LEVEL_WARN, category, message, data...)
}

// LogError logs an error message concurrently
func LogError(db *gorm.DB, category string, message string, data ...interface{}) {
	go writeLog(db, constants.LOG_LEVEL_ERROR, category, message, data...)
}

// LogDebug logs a debug message concurrently
func LogDebug(db *gorm.DB, category string, message string, data ...interface{}) {
	go writeLog(db, constants.LOG_LEVEL_DEBUG, category, message, data...)
}

// Synchronous logging functions for critical operations that need immediate logging
// Use these sparingly for critical events where you need to ensure the log is written

// LogInfoSync logs an informational message synchronously
func LogInfoSync(db *gorm.DB, category string, message string, data ...interface{}) {
	writeLog(db, constants.LOG_LEVEL_INFO, category, message, data...)
}

// LogErrorSync logs an error message synchronously
func LogErrorSync(db *gorm.DB, category string, message string, data ...interface{}) {
	writeLog(db, constants.LOG_LEVEL_ERROR, category, message, data...)
}

// writeLog writes a log entry to the database
func writeLog(db *gorm.DB, level string, category string, message string, data ...interface{}) {
	logEntry := models.SystemLog{
		Level:    level,
		Category: category,
		Message:  message,
	}

	// If additional data is provided, marshal it to JSON
	if len(data) > 0 {
		if len(data) == 1 {
			// Single data item
			if jsonData, err := json.Marshal(data[0]); err == nil {
				logEntry.Data = jsonData
			}
		} else {
			// Multiple data items - wrap in an array
			if jsonData, err := json.Marshal(data); err == nil {
				logEntry.Data = jsonData
			}
		}
	}

	// Write to database (ignore errors to prevent logging loops)
	db.Create(&logEntry)
}

// === SPECIALIZED CONCURRENT LOGGING FUNCTIONS FOR IMPORTANT MODULES ===

// LogFightEvent logs solo fight events concurrently
func LogFightEvent(db *gorm.DB, fightID uint, attackerID uint, defenderID uint, event string, details map[string]interface{}) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_SOLO_FIGHT, event, map[string]interface{}{
		"fight_id":    fightID,
		"attacker_id": attackerID,
		"defender_id": defenderID,
		"event":       event,
		"details":     details,
	})
}

// LogFightResult logs solo fight results concurrently
func LogFightResult(db *gorm.DB, fightID uint, attackerID uint, defenderID uint, winnerID uint, resultType uint8, roundsCompleted int, totalDamage map[string]float64) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_SOLO_FIGHT, "Fight completed", map[string]interface{}{
		"fight_id":         fightID,
		"attacker_id":      attackerID,
		"defender_id":      defenderID,
		"winner_id":        winnerID,
		"result_type":      resultType,
		"rounds_completed": roundsCompleted,
		"total_damage":     totalDamage,
	})
}

// LogGroupFightEvent logs group fight related events concurrently
func LogGroupFightEvent(db *gorm.DB, level string, message string, details map[string]interface{}) {
	go writeLog(db, level, constants.LOG_CATEGORY_GROUP_FIGHT, message, details)
}

// LogGroupFightCombat logs group fight combat events concurrently
func LogGroupFightCombat(db *gorm.DB, fightID uint, round int, attackers int, defenders int, damage map[string]interface{}) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_GROUP_FIGHT, "Combat round completed", map[string]interface{}{
		"fight_id":   fightID,
		"round":      round,
		"attackers":  attackers,
		"defenders":  defenders,
		"damage":     damage,
	})
}

// LogDistrictFightEvent logs district fight events concurrently
func LogDistrictFightEvent(db *gorm.DB, event string, districtID uint, userID uint, gangID uint, points uint16, details map[string]interface{}) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_DISTRICT_FIGHT, event, map[string]interface{}{
		"district_id": districtID,
		"user_id":     userID,
		"gang_id":     gangID,
		"points":      points,
		"event":       event,
		"details":     details,
	})
}

// LogDistrictPhaseChange logs district fight phase changes concurrently
func LogDistrictPhaseChange(db *gorm.DB, oldPhase uint8, newPhase uint8, nextPhaseAt time.Time, details map[string]interface{}) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_DISTRICT_FIGHT, "Phase change", map[string]interface{}{
		"old_phase":     oldPhase,
		"new_phase":     newPhase,
		"next_phase_at": nextPhaseAt,
		"details":       details,
	})
}

// LogAuctionEvent logs auction related events concurrently
func LogAuctionEvent(db *gorm.DB, event string, auctionID uint, userID uint, amount float64, details map[string]interface{}) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_AUCTION, event, map[string]interface{}{
		"auction_id": auctionID,
		"user_id":    userID,
		"amount":     amount,
		"event":      event,
		"details":    details,
	})
}

// LogAuctionBid logs auction bid events concurrently
func LogAuctionBid(db *gorm.DB, auctionID uint, bidderID uint, bidAmount float64, previousBid float64, isWinning bool) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_AUCTION, "Bid placed", map[string]interface{}{
		"auction_id":   auctionID,
		"bidder_id":    bidderID,
		"bid_amount":   bidAmount,
		"previous_bid": previousBid,
		"is_winning":   isWinning,
	})
}

// LogPropertyMoneyEvent logs property money operations concurrently
func LogPropertyMoneyEvent(db *gorm.DB, event string, propertyID uint, userID uint, amount float64, operationType string, details map[string]interface{}) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_PROPERTY_MONEY, event, map[string]interface{}{
		"property_id":    propertyID,
		"user_id":        userID,
		"amount":         amount,
		"operation_type": operationType,
		"event":          event,
		"details":        details,
	})
}

// LogItemUpgradeEvent logs item upgrade operations concurrently
func LogItemUpgradeEvent(db *gorm.DB, event string, itemID uint, userID uint, upgradeLevel int, cost float64, success bool, details map[string]interface{}) {
	go writeLog(db, constants.LOG_LEVEL_INFO, constants.LOG_CATEGORY_ITEM_UPGRADE, event, map[string]interface{}{
		"item_id":       itemID,
		"user_id":       userID,
		"upgrade_level": upgradeLevel,
		"cost":          cost,
		"success":       success,
		"event":         event,
		"details":       details,
	})
}

// === UTILITY FUNCTIONS ===

// GetRecentLogs retrieves recent log entries for debugging/monitoring
func GetRecentLogs(db *gorm.DB, category string, limit int) ([]models.SystemLog, error) {
	var logs []models.SystemLog
	query := db.Order("created_at DESC").Limit(limit)
	
	if category != "" {
		query = query.Where("category = ?", category)
	}
	
	err := query.Find(&logs).Error
	return logs, err
}

// GetLogStats returns statistics about log entries
func GetLogStats(db *gorm.DB) (map[string]interface{}, error) {
	var stats map[string]interface{} = make(map[string]interface{})
	
	// Count total logs
	var totalCount int64
	if err := db.Model(&models.SystemLog{}).Count(&totalCount).Error; err != nil {
		return nil, err
	}
	stats["total_logs"] = totalCount
	
	// Count by level
	var levelCounts []struct {
		Level string
		Count int64
	}
	if err := db.Model(&models.SystemLog{}).Select("level, COUNT(*) as count").Group("level").Find(&levelCounts).Error; err != nil {
		return nil, err
	}
	stats["by_level"] = levelCounts
	
	// Count by category
	var categoryCounts []struct {
		Category string
		Count    int64
	}
	if err := db.Model(&models.SystemLog{}).Select("category, COUNT(*) as count").Group("category").Find(&categoryCounts).Error; err != nil {
		return nil, err
	}
	stats["by_category"] = categoryCounts
	
	return stats, nil
}

// CleanOldLogs removes log entries older than specified days
func CleanOldLogs(db *gorm.DB, days int) error {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	return db.Where("created_at < ?", cutoffDate).Delete(&models.SystemLog{}).Error
} 