package helpers

import (
	"fmt"
	"shadow-streets/models"

	"gorm.io/gorm"
)

// FightStatisticsTracker captures detailed aggregate statistics for a fight
type FightStatisticsTracker struct {
	FightID uint

	// Initial values
	AttackerID              uint
	DefenderID              uint  
	AttackerName            string
	DefenderName            string
	AttackerImgURL          string
	DefenderImgURL          string
	InitialAttackerDamage   float64
	InitialDefenderDamage   float64
	InitialAttackerDefence  float64
	InitialDefenderDefence  float64
	InitialAttackerHealth   float64
	InitialDefenderHealth   float64
	
	// Attacker statistics
	AttackerTotalDamageDealt   float64
	AttackerTotalDamageTaken   float64
	AttackerAttackCount        int
	AttackerHitCount           int  // Successful hits
	AttackerCriticalHitCount   int  // Critical hits
	AttackerDodgeCount         int
	AttackerInitiativeWins     int
	
	// Defender statistics
	DefenderTotalDamageDealt   float64
	DefenderTotalDamageTaken   float64
	DefenderAttackCount        int
	DefenderHitCount           int  // Successful hits
	DefenderCriticalHitCount   int  // Critical hits
	DefenderDodgeCount         int
	DefenderInitiativeWins     int

	// Round statistics
	RoundsCompleted            int
	TotalTurns                 int
	TotalDodges                int
	TotalCriticalHits          int
	HighestSingleHitDamage     float64
	HighestSingleHitAttackerID uint
	WasCriticalHit             bool  // Was the highest damage hit a critical?
	
	// Result statistics
	WinnerID                   uint
	ResultType                 uint8
	FinalAttackerHealth        float64
	FinalDefenderHealth        float64
	
	// Yield statistics
	YieldStats                 FightYield
}

// NewFightStatisticsTracker initializes a new statistics tracker for a fight
func NewFightStatisticsTracker(fight *models.Fight, attacker, defender *models.User) *FightStatisticsTracker {
	return &FightStatisticsTracker{
		FightID:                fight.ID,
		AttackerID:             attacker.ID,
		DefenderID:             defender.ID,
		AttackerName:           attacker.Name,
		DefenderName:           defender.Name,
		AttackerImgURL:         attacker.ImgURL,
		DefenderImgURL:         defender.ImgURL,
		InitialAttackerDamage:  fight.AttackerDamage,
		InitialDefenderDamage:  fight.DefenderDamage,
		InitialAttackerDefence: fight.AttackerDefence,
		InitialDefenderDefence: fight.DefenderDefence,
		InitialAttackerHealth:  attacker.Health,
		InitialDefenderHealth:  defender.Health,
	}
}

// RecordInitiativeWin records which player won initiative in a round
func (s *FightStatisticsTracker) RecordInitiativeWin(userID uint) {
	if userID == s.AttackerID {
		s.AttackerInitiativeWins++
	} else if userID == s.DefenderID {
		s.DefenderInitiativeWins++
	}
}

// RecordAttack records an attack attempt
func (s *FightStatisticsTracker) RecordAttack(attackerID uint) {
	if attackerID == s.AttackerID {
		s.AttackerAttackCount++
	} else if attackerID == s.DefenderID {
		s.DefenderAttackCount++
	}
	s.TotalTurns++
}

// RecordDodge records a successful dodge
func (s *FightStatisticsTracker) RecordDodge(dodgerID uint) {
	if dodgerID == s.AttackerID {
		s.AttackerDodgeCount++
	} else if dodgerID == s.DefenderID {
		s.DefenderDodgeCount++
	}
	s.TotalDodges++
}

// RecordHit records a successful hit
func (s *FightStatisticsTracker) RecordHit(attackerID, defenderID uint, damage float64, isCritical bool) {
	if attackerID == s.AttackerID {
		s.AttackerHitCount++
		s.AttackerTotalDamageDealt += damage
		s.DefenderTotalDamageTaken += damage
		if isCritical {
			s.AttackerCriticalHitCount++
			s.TotalCriticalHits++
		}
	} else if attackerID == s.DefenderID {
		s.DefenderHitCount++
		s.DefenderTotalDamageDealt += damage
		s.AttackerTotalDamageTaken += damage
		if isCritical {
			s.DefenderCriticalHitCount++
			s.TotalCriticalHits++
		}
	}
	
	// Track highest single hit
	if damage > s.HighestSingleHitDamage {
		s.HighestSingleHitDamage = damage
		s.HighestSingleHitAttackerID = attackerID
		s.WasCriticalHit = isCritical
	}
}

// RecordRoundCompletion increments the round counter
func (s *FightStatisticsTracker) RecordRoundCompletion() {
	s.RoundsCompleted++
}

// RecordFightEnd records the final state of the fight
func (s *FightStatisticsTracker) RecordFightEnd(resultType uint8, winnerID uint, attackerHealth, defenderHealth float64) {
	s.ResultType = resultType
	s.WinnerID = winnerID
	s.FinalAttackerHealth = attackerHealth
	s.FinalDefenderHealth = defenderHealth
}

// RecordYields records the yields from a fight
func (s *FightStatisticsTracker) RecordYields(yields FightYield) {
	s.YieldStats = yields
}

// CalculateHitRate calculates hit success rate for each player
func (s *FightStatisticsTracker) CalculateHitRate() (attackerHitRate, defenderHitRate float64) {
	if s.AttackerAttackCount > 0 {
		attackerHitRate = float64(s.AttackerHitCount) / float64(s.AttackerAttackCount)
	}
	
	if s.DefenderAttackCount > 0 {
		defenderHitRate = float64(s.DefenderHitCount) / float64(s.DefenderAttackCount)
	}
	
	return
}

// CalculateDodgeRate calculates dodge success rate for each player
func (s *FightStatisticsTracker) CalculateDodgeRate() (attackerDodgeRate, defenderDodgeRate float64) {
	totalAttacksAgainstAttacker := s.DefenderAttackCount
	totalAttacksAgainstDefender := s.AttackerAttackCount
	
	if totalAttacksAgainstAttacker > 0 {
		attackerDodgeRate = float64(s.AttackerDodgeCount) / float64(totalAttacksAgainstAttacker)
	}
	
	if totalAttacksAgainstDefender > 0 {
		defenderDodgeRate = float64(s.DefenderDodgeCount) / float64(totalAttacksAgainstDefender)
	}
	
	return
}

// CalculateAverageDamage calculates average damage per hit for each player
func (s *FightStatisticsTracker) CalculateAverageDamage() (attackerAvgDmg, defenderAvgDmg float64) {
	if s.AttackerHitCount > 0 {
		attackerAvgDmg = s.AttackerTotalDamageDealt / float64(s.AttackerHitCount)
	}
	
	if s.DefenderHitCount > 0 {
		defenderAvgDmg = s.DefenderTotalDamageDealt / float64(s.DefenderHitCount)
	}
	
	return
}

// CalculateDPS calculates damage per round for each player
func (s *FightStatisticsTracker) CalculateDPS() (attackerDPS, defenderDPS float64) {
	if s.RoundsCompleted > 0 {
		attackerDPS = s.AttackerTotalDamageDealt / float64(s.RoundsCompleted)
		defenderDPS = s.DefenderTotalDamageDealt / float64(s.RoundsCompleted)
	}
	
	return
}

// SaveFightStatistics saves the aggregate fight statistics to the database
func SaveFightStatistics(db *gorm.DB, stats *FightStatisticsTracker) error {
	// Create a JSON representation of the statistics
	attackerHitRate, defenderHitRate := stats.CalculateHitRate()
	attackerDodgeRate, defenderDodgeRate := stats.CalculateDodgeRate()
	attackerAvgDmg, defenderAvgDmg := stats.CalculateAverageDamage()
	attackerDPS, defenderDPS := stats.CalculateDPS()
	
	// Debug information
	fmt.Println("\n===== FIGHT STATISTICS =====")
	fmt.Printf("Fight ID: %d\n", stats.FightID)
	fmt.Printf("Participants: %s vs %s\n", stats.AttackerName, stats.DefenderName)
	fmt.Printf("Total Rounds: %d\n", stats.RoundsCompleted)
	fmt.Printf("Total Turns: %d\n", stats.TotalTurns)
	fmt.Printf("Result Type: %d\n", stats.ResultType)
	
	var winnerName string
	if stats.WinnerID == stats.AttackerID {
		winnerName = stats.AttackerName
	} else if stats.WinnerID == stats.DefenderID {
		winnerName = stats.DefenderName
	} else {
		winnerName = "None (Draw)"
	}
	fmt.Printf("Winner: %s (ID: %d)\n", winnerName, stats.WinnerID)
	fmt.Printf("Total Critical Hits: %d\n", stats.TotalCriticalHits)
	
	fmt.Println("\n----- Attacker Stats -----")
	fmt.Printf("Name: %s (ID: %d)\n", stats.AttackerName, stats.AttackerID)
	fmt.Printf("Initiative Wins: %d\n", stats.AttackerInitiativeWins)
	fmt.Printf("Attack Count: %d\n", stats.AttackerAttackCount)
	fmt.Printf("Hit Count: %d (Rate: %.2f%%)\n", stats.AttackerHitCount, attackerHitRate*100)
	fmt.Printf("Critical Hit Count: %d\n", stats.AttackerCriticalHitCount)
	fmt.Printf("Dodge Count: %d (Rate: %.2f%%)\n", stats.AttackerDodgeCount, attackerDodgeRate*100)
	fmt.Printf("Total Damage Dealt: %.1f (Avg: %.1f, DPS: %.1f)\n", 
		stats.AttackerTotalDamageDealt, attackerAvgDmg, attackerDPS)
	fmt.Printf("Total Damage Taken: %.1f\n", stats.AttackerTotalDamageTaken)
	fmt.Printf("Health: %.1f -> %.1f (Lost: %.1f)\n", 
		stats.InitialAttackerHealth, stats.FinalAttackerHealth, 
		stats.InitialAttackerHealth - stats.FinalAttackerHealth)
	
	fmt.Println("\n----- Defender Stats -----")
	fmt.Printf("Name: %s (ID: %d)\n", stats.DefenderName, stats.DefenderID)
	fmt.Printf("Initiative Wins: %d\n", stats.DefenderInitiativeWins)
	fmt.Printf("Attack Count: %d\n", stats.DefenderAttackCount)
	fmt.Printf("Hit Count: %d (Rate: %.2f%%)\n", stats.DefenderHitCount, defenderHitRate*100)
	fmt.Printf("Critical Hit Count: %d\n", stats.DefenderCriticalHitCount)
	fmt.Printf("Dodge Count: %d (Rate: %.2f%%)\n", stats.DefenderDodgeCount, defenderDodgeRate*100)
	fmt.Printf("Total Damage Dealt: %.1f (Avg: %.1f, DPS: %.1f)\n", 
		stats.DefenderTotalDamageDealt, defenderAvgDmg, defenderDPS)
	fmt.Printf("Total Damage Taken: %.1f\n", stats.DefenderTotalDamageTaken)
	fmt.Printf("Health: %.1f -> %.1f (Lost: %.1f)\n", 
		stats.InitialDefenderHealth, stats.FinalDefenderHealth, 
		stats.InitialDefenderHealth - stats.FinalDefenderHealth)
	
	fmt.Println("\n----- Highlight Stats -----")
	var highestHitAttackerName string
	if stats.HighestSingleHitAttackerID == stats.AttackerID {
		highestHitAttackerName = stats.AttackerName
	} else {
		highestHitAttackerName = stats.DefenderName
	}
	criticalText := ""
	if stats.WasCriticalHit {
		criticalText = "CRITICAL "
	}
	fmt.Printf("Highest Single %sHit: %.1f (by %s, ID: %d)\n", 
		criticalText, stats.HighestSingleHitDamage, highestHitAttackerName, stats.HighestSingleHitAttackerID)
	
	// If implementing a separate AggregateStatistics table:
	// However, we already store most of this data in FightStatistics model per round
	// So this function serves as a comprehensive statistics report rather than saving to DB
	
	return nil
}

// Helper function to calculate statistics for a given fight from the database
// This can be used to calculate statistics for historical fights
func CalculateFightStatisticsFromDB(db *gorm.DB, fightID uint) (*FightStatisticsTracker, error) {
	// Get the fight details
	var fight models.Fight
	if err := db.First(&fight, fightID).Error; err != nil {
		return nil, err
	}
	
	// Get the attacker and defender
	attacker, err := GetUserByID(fight.AttackerID, db)
	if err != nil {
		return nil, err
	}
	
	defender, err := GetUserByID(fight.DefenderID, db)
	if err != nil {
		return nil, err
	}
	
	// Create a statistics tracker
	stats := &FightStatisticsTracker{
		FightID:                fight.ID,
		AttackerID:             fight.AttackerID,
		DefenderID:             fight.DefenderID,
		AttackerName:           attacker.Name,
		DefenderName:           defender.Name,
		AttackerImgURL:         attacker.ImgURL,
		DefenderImgURL:         defender.ImgURL,
		InitialAttackerDamage:  fight.AttackerDamage,
		InitialDefenderDamage:  fight.DefenderDamage,
		InitialAttackerDefence: fight.AttackerDefence,
		InitialDefenderDefence: fight.DefenderDefence,
		InitialAttackerHealth:  fight.AttackerMaxHealth,
		InitialDefenderHealth:  fight.DefenderMaxHealth,
		FinalAttackerHealth:    fight.AttackerHealth,
		FinalDefenderHealth:    fight.DefenderHealth,
		ResultType:             fight.ResultType,
		WinnerID:               fight.WinnerID,
	}
	
	// Get all round statistics
	var roundStats []models.FightStatistics
	if err := db.Where("fight_id = ?", fightID).Order("round").Find(&roundStats).Error; err != nil {
		return nil, err
	}
	
	// Process round statistics
	stats.RoundsCompleted = len(roundStats)
	
	for _, round := range roundStats {
		// Count initiative wins
		if round.AttackerWentFirst {
			stats.AttackerInitiativeWins++
		} else {
			stats.DefenderInitiativeWins++
		}
		
		// First attack of the round
		if round.FirstAttackerID == fight.AttackerID {
			stats.AttackerAttackCount++
			stats.TotalTurns++
			
			if !round.FirstAttackDodged && round.FirstAttackDamage > 0 {
				stats.AttackerHitCount++
				stats.AttackerTotalDamageDealt += round.FirstAttackDamage
				stats.DefenderTotalDamageTaken += round.FirstAttackDamage
				
				// Check if this was a critical hit (if the field exists in the model)
				if round.FirstAttackCritical {
					stats.AttackerCriticalHitCount++
					stats.TotalCriticalHits++
				}
				
				if round.FirstAttackDamage > stats.HighestSingleHitDamage {
					stats.HighestSingleHitDamage = round.FirstAttackDamage
					stats.HighestSingleHitAttackerID = fight.AttackerID
					stats.WasCriticalHit = round.FirstAttackCritical
				}
			}
			
			if round.FirstAttackDodged {
				stats.DefenderDodgeCount++
				stats.TotalDodges++
			}
		} else {
			stats.DefenderAttackCount++
			stats.TotalTurns++
			
			if !round.FirstAttackDodged && round.FirstAttackDamage > 0 {
				stats.DefenderHitCount++
				stats.DefenderTotalDamageDealt += round.FirstAttackDamage
				stats.AttackerTotalDamageTaken += round.FirstAttackDamage
				
				// Check if this was a critical hit (if the field exists in the model)
				if round.FirstAttackCritical {
					stats.DefenderCriticalHitCount++
					stats.TotalCriticalHits++
				}
				
				if round.FirstAttackDamage > stats.HighestSingleHitDamage {
					stats.HighestSingleHitDamage = round.FirstAttackDamage
					stats.HighestSingleHitAttackerID = fight.DefenderID
					stats.WasCriticalHit = round.FirstAttackCritical
				}
			}
			
			if round.FirstAttackDodged {
				stats.AttackerDodgeCount++
				stats.TotalDodges++
			}
		}
		
		// Second attack of the round (if applicable)
		if round.SecondAttackerID > 0 {
			if round.SecondAttackerID == fight.AttackerID {
				stats.AttackerAttackCount++
				stats.TotalTurns++
				
				if !round.SecondAttackDodged && round.SecondAttackDamage > 0 {
					stats.AttackerHitCount++
					stats.AttackerTotalDamageDealt += round.SecondAttackDamage
					stats.DefenderTotalDamageTaken += round.SecondAttackDamage
					
					// Check if this was a critical hit (if the field exists in the model)
					if round.SecondAttackCritical {
						stats.AttackerCriticalHitCount++
						stats.TotalCriticalHits++
					}
					
					if round.SecondAttackDamage > stats.HighestSingleHitDamage {
						stats.HighestSingleHitDamage = round.SecondAttackDamage
						stats.HighestSingleHitAttackerID = fight.AttackerID
						stats.WasCriticalHit = round.SecondAttackCritical
					}
				}
				
				if round.SecondAttackDodged {
					stats.DefenderDodgeCount++
					stats.TotalDodges++
				}
			} else {
				stats.DefenderAttackCount++
				stats.TotalTurns++
				
				if !round.SecondAttackDodged && round.SecondAttackDamage > 0 {
					stats.DefenderHitCount++
					stats.DefenderTotalDamageDealt += round.SecondAttackDamage
					stats.AttackerTotalDamageTaken += round.SecondAttackDamage
					
					// Check if this was a critical hit (if the field exists in the model)
					if round.SecondAttackCritical {
						stats.DefenderCriticalHitCount++
						stats.TotalCriticalHits++
					}
					
					if round.SecondAttackDamage > stats.HighestSingleHitDamage {
						stats.HighestSingleHitDamage = round.SecondAttackDamage
						stats.HighestSingleHitAttackerID = fight.DefenderID
						stats.WasCriticalHit = round.SecondAttackCritical
					}
				}
				
				if round.SecondAttackDodged {
					stats.AttackerDodgeCount++
					stats.TotalDodges++
				}
			}
		}
	}
	
	// Get fight results for yield information
	var results []models.FightResult
	if err := db.Where("fight_id = ?", fightID).Find(&results).Error; err != nil {
		return nil, err
	}
	
	for _, result := range results {
		if result.UserID == fight.WinnerID && result.UserID == fight.AttackerID {
			// Attacker won
			stats.YieldStats = FightYield{
				MoneyYield:        result.MoneyGain,
				ExperienceYield:   result.ExperienceGain,
				StrengthYield:     result.StrengthGain,
				DexterityYield:    result.DexterityGain,
				IntelligenceYield: result.IntelligenceGain,
				CharismaYield:     result.CharismaGain,
				PrestigeYield:     result.PrestigeGain,
			}
		} else if result.UserID == fight.WinnerID && result.UserID == fight.DefenderID {
			// Defender won
			stats.YieldStats = FightYield{
				MoneyYield:        result.MoneyGain,
				ExperienceYield:   result.ExperienceGain,
				StrengthYield:     result.StrengthGain,
				DexterityYield:    result.DexterityGain,
				IntelligenceYield: result.IntelligenceGain,
				CharismaYield:     result.CharismaGain,
				PrestigeYield:     result.PrestigeGain,
			}
		}
	}
	
	return stats, nil
} 