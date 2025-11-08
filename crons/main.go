package crons

import (
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"time"

	"gorm.io/gorm"
)

// StartScheduler starts all crons jobs
func StartScheduler(db *gorm.DB) {


	runCron(time.Minute*1, func() {
		RegenCharacterStats(db)
	})
	runCron(time.Minute*1, func() {
		RegenGuards(db)
	})

	runCron(time.Minute*5, func() {
		ReleaseConfinedUsers(db)
	})

	runCron(time.Minute*1, func() {
		ReleaseConfinedGuards(db)
	})

	runCron(time.Hour*1, func() {
		DeleteOldPropertyVisitorsAndEncounters(db)
	})

	runCron(time.Hour*4, func() {
		CalculateGameStats(db)
	})

	runCron(constants.PRODUCTION_SITE_NEXT_PRODUCTION_TIME_BUFFER, func() {
		PropertyItemProduction(db)
	})

	runCron(time.Hour*2, func() {
		helpers.RestockSystemProperties(db)
	})

	runCron(time.Minute*5, func() {
		HandleAuctions(db)
	})

	runCron(time.Hour*1, func() {
		GenerateAndUpdateGameBots(db)
	})

	runCron(time.Minute*20, func() {
		CalculateUserBonuses(db)
	})

	runCron(time.Minute*1, func() {
		RunGuardsType1(db)
	})
	runCron(time.Minute*5, func() {
		RunGuardsType2(db)
	})

	runCron(time.Hour*1, func() {
		CalculateGuardSalaries(db)
	})

	runCron(time.Minute*10, func() {
		RemoveOldBoosts(db)
	})

	runCron(time.Hour*1, func() {
		DecayBountyPoints(db)
	})

	runCron(time.Hour*12, func() {
		AutoTransferGangLeadership(db)
	})

	runCron(time.Minute*1, func() {
		AutoHeal(db)
	})

	runCron(time.Minute*1, func() {
		RunMissions(db)
	})

	runCron(time.Minute*1, func() {
		DistrictFightManager(db)
	})

	runCron(time.Hour*1, func() {
		RemoveOldBotRestrictions(db)
	})

	runCron(time.Hour*1, func() {
		DecayEquippedUserItems(db)
	})

	runCron(time.Minute*1, func() {
		DoSoloJobs(db)
	})

	runCron(time.Minute*3, func() {
		DoPartyJobs(db)
	})

    runCron(time.Minute*5, func() {
		FixStuckStatuses(db)
	})

	// LOG CLEANUP - Delete old logs and all guard logs every 6 hours
	runCron(time.Hour*6, func() {
		DeleteOldLogs(db)
	})

	// DAILY CRONS
	runCron(time.Minute*3, func() {
		ResetDailyQuests(db)
	})

	runCron(time.Minute*3, func() {
		ResetUserAds(db)
	})

	runCron(time.Minute*3, func() {
		ResetUserPacks(db)
	})

	// REPORTS SYSTEM
	runCron(time.Hour*1, func() {
		CreateHourlyReport(db)
	})

	runCron(time.Hour*24, func() {
		CreateDailyReport(db)
	})

	// Run property maintenance hourly 
	runCron(time.Minute*3, func() {
		RunPropertyMaintenance(db)
	})

	// Simulate automatic property activity (shops, casinos, garages)
	// Note: Interval matches PROPERTY_ACTIVITY_CRON_INTERVAL in buy_stuff_from_user_properties.go
	runCron(time.Hour*2, func() {
		BuyStuffFromUserProperties(db)
	})

	// GROUP FIGHTS 
	runCron(time.Minute*1, func() {
		RunGroupFights(db)
	})
	runCron(time.Minute*30, func() {
		CreateGroupFights(db)
	})
	

	// Prevent the program from exiting
	select {}
	
}

// RunCron runs a job at the specified interval
func runCron(interval time.Duration, job func()) {
	// Infinite loop to execute the job
	go func() {
		for {
			start := time.Now()

			func() {
				defer func() {
					if r := recover(); r != nil {
			
					
					}
				}()
				job()
			}()

			// Ensure jobs don't run too frequently if they take longer than expected
			elapsed := time.Since(start)
			sleepTime := interval - elapsed
			if sleepTime > 0 {
				time.Sleep(sleepTime)
			}
		}
	}()
}
