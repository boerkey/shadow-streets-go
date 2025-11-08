package migrations

import (
	"log"
	"shadow-streets/constants"
	"shadow-streets/models"
	"time"

	"gorm.io/gorm"
)

// Global variables to store test data for verification
var testUserIDs []uint
var testGangID uint
var expectedPayouts map[uint]ExpectedPayout

type ExpectedPayout struct {
	UserID              uint
	UserName            string
	StartingMoney       float64
	StartingShadowCoin  float64
	FighterMoney        float64
	FighterShadow       float64
	GangMemberMoney     float64
	GangMemberShadow    float64
	TotalExpectedMoney  float64
	TotalExpectedShadow float64
	FinalExpectedMoney  float64
	FinalExpectedShadow float64
	Points              uint16
	PointsPercentage    float64
	IsFighter           bool
}

func CreateDistrictFightTestData(db *gorm.DB) {
	log.Printf("🚀 Starting CORRECTED District Fight Test Migration...")
	log.Printf("📋 Testing the CORRECTED distribution logic:")
	log.Printf("   • 80%% goes ONLY to fighters who have points > 0 (proportional to their points)")
	log.Printf("   • 20%% goes EQUALLY to ALL gang members (fighters and non-fighters)")

	// Clean up existing test data
	log.Printf("\n🧹 Cleaning up existing test data...")
	db.Exec("DELETE FROM district_fights WHERE gang_id >= 7")
	db.Exec("DELETE FROM district_owners WHERE owner_gang_id >= 7")
	db.Exec("DELETE FROM district_fight_phases WHERE id >= 6")
	db.Exec("DELETE FROM users WHERE id >= 59")
	db.Exec("DELETE FROM gangs WHERE id >= 7")
	log.Printf("✅ Cleanup complete")

	log.Printf("\n🏴‍☠️ STEP 1: Creating Test Gang")
	testGang := models.Gang{
		Name:    "District Fight Test Gang",
		Money:   1000000,
		OwnerID: 1, // Assuming user 1 exists
	}
	if err := db.Create(&testGang).Error; err != nil {
		log.Printf("❌ Failed to create test gang: %v", err)
		return
	}
	testGangID = uint(testGang.ID)
	log.Printf("✅ Created test gang: ID=%d, Name='%s', Money=%.0f", testGang.ID, testGang.Name, testGang.Money)

	log.Printf("\n👥 STEP 2: Creating Test Users (Mix of Fighters and Non-Fighters)")
	testUsers := []models.User{
		{
			Name:         "TopFighter",       // Will have highest points
			Level:        40,
			Money:        100000,
			ShadowCoin:   200,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
		{
			Name:         "HighFighter",      // Will have high points
			Level:        35,
			Money:        80000,
			ShadowCoin:   150,
			GangID:       testGang.ID,
			Lang:         "en", 
			LastActivity: time.Now(),
		},
		{
			Name:         "MediumFighter",    // Will have medium points
			Level:        30,
			Money:        60000,
			ShadowCoin:   120,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
		{
			Name:         "LowFighter",       // Will have low points
			Level:        25,
			Money:        40000,
			ShadowCoin:   80,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
		{
			Name:         "MinimalFighter",   // Will have very few points
			Level:        20,
			Money:        30000,
			ShadowCoin:   60,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
		{
			Name:         "NonFighterVet",    // High level but never fought
			Level:        38,
			Money:        70000,
			ShadowCoin:   140,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
		{
			Name:         "NonFighterMid",    // Medium level, never fought
			Level:        28,
			Money:        50000,
			ShadowCoin:   100,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
		{
			Name:         "NonFighterNew",    // New member, never fought
			Level:        15,
			Money:        20000,
			ShadowCoin:   40,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
		{
			Name:         "InactiveMember",   // Gang member but inactive
			Level:        22,
			Money:        25000,
			ShadowCoin:   50,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
		{
			Name:         "CasualMember",     // Low level casual member
			Level:        12,
			Money:        15000,
			ShadowCoin:   30,
			GangID:       testGang.ID,
			Lang:         "en",
			LastActivity: time.Now(),
		},
	}

	for i, user := range testUsers {
		if err := db.Create(&user).Error; err != nil {
			log.Printf("❌ Failed to create test user %d: %v", i+1, err)
			return
		}
		testUsers[i] = user // Update with generated ID
		testUserIDs = append(testUserIDs, user.ID)
		log.Printf("✅ Created test user %d:", i+1)
		log.Printf("   - ID: %d, Name: %s, Level: %d", user.ID, user.Name, user.Level)
		log.Printf("   - Starting Money: %.2f, Shadow: %.2f", user.Money, user.ShadowCoin)
	}

	log.Printf("\n⚔️ STEP 3: Creating Multi-District Fight Records")
	log.Printf("📍 Testing across Districts: 1 (Smokehaven), 2 (Neon Heights), 3 (Industrial Zone)")
	
	// Create fight records with diverse point distribution:
	// TopFighter: 1500 points total (highest contributor)
	// HighFighter: 900 points total (high contributor)
	// MediumFighter: 600 points total (medium contributor) 
	// LowFighter: 300 points total (low contributor)
	// MinimalFighter: 100 points total (minimal contributor)
	// Total: 3400 points across 5 fighters
	// Non-fighters (5 users): 0 points each
	fightRecords := []models.DistrictFight{
		// District 1 - TopFighter: 600 points
		{DistrictID: 1, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 200},
		{DistrictID: 1, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 200},
		{DistrictID: 1, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 200},
		// District 1 - HighFighter: 360 points
		{DistrictID: 1, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 120},
		{DistrictID: 1, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 120},
		{DistrictID: 1, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 120},
		// District 1 - MediumFighter: 240 points
		{DistrictID: 1, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 80},
		{DistrictID: 1, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 80},
		{DistrictID: 1, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 80},
		// District 1 - LowFighter: 120 points
		{DistrictID: 1, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 40},
		{DistrictID: 1, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 40},
		{DistrictID: 1, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 40},
		// District 1 - MinimalFighter: 40 points
		{DistrictID: 1, UserID: testUsers[4].ID, GangID: uint(testGang.ID), Points: 20},
		{DistrictID: 1, UserID: testUsers[4].ID, GangID: uint(testGang.ID), Points: 20},
		
		// District 2 - TopFighter: 450 points
		{DistrictID: 2, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 150},
		{DistrictID: 2, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 150},
		{DistrictID: 2, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 150},
		// District 2 - HighFighter: 270 points
		{DistrictID: 2, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 90},
		{DistrictID: 2, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 90},
		{DistrictID: 2, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 90},
		// District 2 - MediumFighter: 180 points
		{DistrictID: 2, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 60},
		{DistrictID: 2, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 60},
		{DistrictID: 2, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 60},
		// District 2 - LowFighter: 90 points
		{DistrictID: 2, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 30},
		{DistrictID: 2, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 30},
		{DistrictID: 2, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 30},
		// District 2 - MinimalFighter: 30 points
		{DistrictID: 2, UserID: testUsers[4].ID, GangID: uint(testGang.ID), Points: 15},
		{DistrictID: 2, UserID: testUsers[4].ID, GangID: uint(testGang.ID), Points: 15},
		
		// District 3 - TopFighter: 450 points
		{DistrictID: 3, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 150},
		{DistrictID: 3, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 150},
		{DistrictID: 3, UserID: testUsers[0].ID, GangID: uint(testGang.ID), Points: 150},
		// District 3 - HighFighter: 270 points
		{DistrictID: 3, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 90},
		{DistrictID: 3, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 90},
		{DistrictID: 3, UserID: testUsers[1].ID, GangID: uint(testGang.ID), Points: 90},
		// District 3 - MediumFighter: 180 points
		{DistrictID: 3, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 60},
		{DistrictID: 3, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 60},
		{DistrictID: 3, UserID: testUsers[2].ID, GangID: uint(testGang.ID), Points: 60},
		// District 3 - LowFighter: 90 points
		{DistrictID: 3, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 30},
		{DistrictID: 3, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 30},
		{DistrictID: 3, UserID: testUsers[3].ID, GangID: uint(testGang.ID), Points: 30},
		// District 3 - MinimalFighter: 30 points
		{DistrictID: 3, UserID: testUsers[4].ID, GangID: uint(testGang.ID), Points: 15},
		{DistrictID: 3, UserID: testUsers[4].ID, GangID: uint(testGang.ID), Points: 15},
	}

	for i, fight := range fightRecords {
		if err := db.Create(&fight).Error; err != nil {
			log.Printf("❌ Failed to create fight record %d: %v", i+1, err)
			return
		}
	}

	// Calculate and display totals
	topFighterPoints := 600 + 450 + 450    // 1500 total
	highFighterPoints := 360 + 270 + 270   // 900 total
	mediumFighterPoints := 240 + 180 + 180 // 600 total
	lowFighterPoints := 120 + 90 + 90      // 300 total
	minimalFighterPoints := 40 + 30 + 30   // 100 total
	totalFighterPoints := topFighterPoints + highFighterPoints + mediumFighterPoints + lowFighterPoints + minimalFighterPoints // 3400 total
	
	log.Printf("\n📊 Multi-District Fight Summary:")
	log.Printf("   Fighter Points Distribution:")
	log.Printf("   • %s (Top Fighter): %d points (%.1f%%)", testUsers[0].Name, topFighterPoints, float64(topFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("   • %s (High Fighter): %d points (%.1f%%)", testUsers[1].Name, highFighterPoints, float64(highFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("   • %s (Medium Fighter): %d points (%.1f%%)", testUsers[2].Name, mediumFighterPoints, float64(mediumFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("   • %s (Low Fighter): %d points (%.1f%%)", testUsers[3].Name, lowFighterPoints, float64(lowFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("   • %s (Minimal Fighter): %d points (%.1f%%)", testUsers[4].Name, minimalFighterPoints, float64(minimalFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("   • %s (Non-Fighter): 0 points", testUsers[5].Name)
	log.Printf("   • %s (Non-Fighter): 0 points", testUsers[6].Name)
	log.Printf("   • %s (Non-Fighter): 0 points", testUsers[7].Name)
	log.Printf("   • %s (Non-Fighter): 0 points", testUsers[8].Name)
	log.Printf("   • %s (Non-Fighter): 0 points", testUsers[9].Name)
	log.Printf("   Total Fighter Points: %d", totalFighterPoints)
	log.Printf("   Total Gang Members: %d (5 fighters + 5 non-fighters)", len(testUsers))

	log.Printf("\n🏆 STEP 4: Creating District Owner Record")
	tributeAmount := uint64(9000000) // 9M tribute for clean calculations
	owningEndsAt := time.Now().Add(2 * time.Minute)
	
	districtOwner := models.DistrictOwner{
		DistrictID:             1, // Smokehaven
		OwnerGangID:            uint(testGang.ID),
		CollectedTributeAmount: uint(tributeAmount),
		OwningEndsAt:           &owningEndsAt,
	}
	
	if err := db.Create(&districtOwner).Error; err != nil {
		log.Printf("❌ Failed to create district owner: %v", err)
		return
	}
	
	log.Printf("✅ Created district owner record:")
	log.Printf("   - District: %d (Smokehaven), Gang: %d", districtOwner.DistrictID, districtOwner.OwnerGangID)
	log.Printf("   - Tribute Amount: %d", districtOwner.CollectedTributeAmount)

	log.Printf("\n📅 STEP 5: Setting Up District Fight Phase")
	db.Exec("DELETE FROM district_fight_phases")
	
	nextPhaseAt := time.Now().Add(1 * time.Minute) // Trigger in 1 minute
	phase := models.DistrictFightPhase{
		Phase:       constants.DISTRICT_FIGHT_PHASE_OWNING,
		NextPhaseAt: nextPhaseAt,
	}
	
	if err := db.Create(&phase).Error; err != nil {
		log.Printf("❌ Failed to create district fight phase: %v", err)
		return
	}
	
	log.Printf("✅ Created district fight phase (triggers in 1 minute)")

	log.Printf("\n💰 STEP 6: Calculating CORRECTED Expected Payouts")
	log.Printf("📊 Game Constants:")
	log.Printf("   - Tribute → Money: %.1f%% (%.4f)", constants.DISTRICT_FIGHT_TRIBUTE_MONEY_SHARE*100, constants.DISTRICT_FIGHT_TRIBUTE_MONEY_SHARE)
	log.Printf("   - Tribute → Shadow: %.1f%% (%.4f)", constants.DISTRICT_FIGHT_TRIBUTE_SHADOW_COIN_SHARE*100, constants.DISTRICT_FIGHT_TRIBUTE_SHADOW_COIN_SHARE)
	log.Printf("   - Fighters Share: %.1f%% (%.4f)", constants.DISTRICT_FIGHT_ATTACKERS_SHARE*100, constants.DISTRICT_FIGHT_ATTACKERS_SHARE)
	log.Printf("   - Gang Members Share: %.1f%% (%.4f)", constants.DISTRICT_FIGHT_GANG_MEMBERS_SHARE*100, constants.DISTRICT_FIGHT_GANG_MEMBERS_SHARE)
	log.Printf("   - Shadow Coin Ratio: %.0f", constants.ONE_SHADOW_COIN_TO_MONEY_RATIO)

	// Calculate totals
	totalMoney := float64(tributeAmount) * constants.DISTRICT_FIGHT_TRIBUTE_MONEY_SHARE
	totalShadow := (float64(tributeAmount) * constants.DISTRICT_FIGHT_TRIBUTE_SHADOW_COIN_SHARE) / constants.ONE_SHADOW_COIN_TO_MONEY_RATIO
	
	fightersPoolMoney := totalMoney * constants.DISTRICT_FIGHT_ATTACKERS_SHARE
	fightersPoolShadow := totalShadow * constants.DISTRICT_FIGHT_ATTACKERS_SHARE
	
	gangPoolMoney := totalMoney * constants.DISTRICT_FIGHT_GANG_MEMBERS_SHARE
	gangPoolShadow := totalShadow * constants.DISTRICT_FIGHT_GANG_MEMBERS_SHARE
	
	log.Printf("\n🧮 Calculation Breakdown:")
	log.Printf("   1. Total Available:")
	log.Printf("      • Money: %.2f (%.0f × %.4f)", totalMoney, float64(tributeAmount), constants.DISTRICT_FIGHT_TRIBUTE_MONEY_SHARE)
	log.Printf("      • Shadow: %.2f (%.0f × %.4f ÷ %.0f)", totalShadow, float64(tributeAmount), constants.DISTRICT_FIGHT_TRIBUTE_SHADOW_COIN_SHARE, constants.ONE_SHADOW_COIN_TO_MONEY_RATIO)
	
	log.Printf("   2. Pool Distribution:")
	log.Printf("      • Fighters Pool (80%%): %.2f money, %.2f shadow", fightersPoolMoney, fightersPoolShadow)
	log.Printf("      • Gang Pool (20%%): %.2f money, %.2f shadow", gangPoolMoney, gangPoolShadow)
	
	// Gang member equal share (ALL 5 members get this)
	gangMembers := len(testUsers)
	moneyPerMember := gangPoolMoney / float64(gangMembers)
	shadowPerMember := gangPoolShadow / float64(gangMembers)
	
	log.Printf("   3. Gang Member Equal Share:")
	log.Printf("      • %d total gang members", gangMembers)
	log.Printf("      • Money per member: %.2f (%.2f ÷ %d)", moneyPerMember, gangPoolMoney, gangMembers)
	log.Printf("      • Shadow per member: %.2f (%.2f ÷ %d)", shadowPerMember, gangPoolShadow, gangMembers)
	
	log.Printf("   4. Fighter Proportional Share (ONLY for fighters with points > 0):")
	
	// Initialize expected payouts
	expectedPayouts = make(map[uint]ExpectedPayout)
	
	// Calculate for each user
	for i, user := range testUsers {
		var userPoints int
		var fighterMoney, fighterShadow float64
		isFighter := false
		
		// Determine if user is a fighter and calculate their fighter rewards
		switch i {
		case 0: // TopFighter
			userPoints = topFighterPoints
			isFighter = true
		case 1: // HighFighter
			userPoints = highFighterPoints
			isFighter = true
		case 2: // MediumFighter
			userPoints = mediumFighterPoints
			isFighter = true
		case 3: // LowFighter
			userPoints = lowFighterPoints
			isFighter = true
		case 4: // MinimalFighter
			userPoints = minimalFighterPoints
			isFighter = true
		default: // Non-fighters
			userPoints = 0
			isFighter = false
		}
		
		// Calculate fighter share (only if they have points)
		if userPoints > 0 {
			proportion := float64(userPoints) / float64(totalFighterPoints)
			fighterMoney = fightersPoolMoney * proportion
			fighterShadow = fightersPoolShadow * proportion
			
			log.Printf("      • %s: %d points (%.1f%%) → %.2f money, %.2f shadow", 
				user.Name, userPoints, proportion*100, fighterMoney, fighterShadow)
		} else {
			fighterMoney = 0
			fighterShadow = 0
			log.Printf("      • %s: 0 points → NO fighter rewards", user.Name)
		}
		
		// Total expected amounts
		totalExpectedMoney := fighterMoney + moneyPerMember
		totalExpectedShadow := fighterShadow + shadowPerMember
		finalExpectedMoney := user.Money + totalExpectedMoney
		finalExpectedShadow := user.ShadowCoin + totalExpectedShadow
		
		expectedPayouts[user.ID] = ExpectedPayout{
			UserID:              user.ID,
			UserName:            user.Name,
			StartingMoney:       user.Money,
			StartingShadowCoin:  user.ShadowCoin,
			FighterMoney:        fighterMoney,
			FighterShadow:       fighterShadow,
			GangMemberMoney:     moneyPerMember,
			GangMemberShadow:    shadowPerMember,
			TotalExpectedMoney:  totalExpectedMoney,
			TotalExpectedShadow: totalExpectedShadow,
			FinalExpectedMoney:  finalExpectedMoney,
			FinalExpectedShadow: finalExpectedShadow,
			Points:              uint16(userPoints),
			PointsPercentage:    float64(userPoints) / float64(totalFighterPoints) * 100,
			IsFighter:           isFighter,
		}
	}
	
	log.Printf("\n🎯 FINAL EXPECTED RESULTS PER USER:")
	for _, user := range testUsers {
		expected := expectedPayouts[user.ID]
		log.Printf("   %s (ID: %d):", expected.UserName, expected.UserID)
		log.Printf("      • Fighter Status: %v", expected.IsFighter)
		if expected.IsFighter {
			log.Printf("      • Fighter Points: %d (%.1f%%)", expected.Points, expected.PointsPercentage)
			log.Printf("      • Fighter Rewards: %.2f money + %.2f shadow", expected.FighterMoney, expected.FighterShadow)
		}
		log.Printf("      • Gang Member Rewards: %.2f money + %.2f shadow", expected.GangMemberMoney, expected.GangMemberShadow)
		log.Printf("      • Total Rewards: %.2f money + %.2f shadow", expected.TotalExpectedMoney, expected.TotalExpectedShadow)
		log.Printf("      • Starting Balance: %.2f money + %.2f shadow", expected.StartingMoney, expected.StartingShadowCoin)
		log.Printf("      • Final Expected: %.2f money + %.2f shadow", expected.FinalExpectedMoney, expected.FinalExpectedShadow)
	}
	
	// Verification calculation
	totalDistributedMoney := 0.0
	totalDistributedShadow := 0.0
	for _, expected := range expectedPayouts {
		totalDistributedMoney += expected.TotalExpectedMoney
		totalDistributedShadow += expected.TotalExpectedShadow
	}
	
	log.Printf("\n✅ DISTRIBUTION VERIFICATION:")
	log.Printf("   • Total Money to Distribute: %.2f", totalMoney)
	log.Printf("   • Total Money Being Distributed: %.2f", totalDistributedMoney)
	log.Printf("   • Money Match: %v", abs(totalMoney - totalDistributedMoney) < 0.01)
	log.Printf("   • Total Shadow to Distribute: %.2f", totalShadow)
	log.Printf("   • Total Shadow Being Distributed: %.2f", totalDistributedShadow)
	log.Printf("   • Shadow Match: %v", abs(totalShadow - totalDistributedShadow) < 0.01)

	log.Printf("\n🎯 CORRECTED DISTRICT FIGHT TEST SETUP COMPLETE!")
	log.Printf("📋 Key Test Points to Verify:")
	log.Printf("   1. ⏰ Cron will trigger in 1 minute")
	log.Printf("   2. 🔍 Watch for logs containing:")
	log.Printf("      • 'Fetching fighter points for GangID %d across ALL DISTRICTS'", testGang.ID)
	log.Printf("      • 'Fighter UserID X: points=Y, proportion=Z%%'")
	log.Printf("      • '80%% attackers share' going only to users with points > 0")
	log.Printf("      • '20%% gang members share' going equally to all 10 members")
	log.Printf("   3. 🏆 Expected Behavior:")
	log.Printf("      • 5 fighters get both fighter rewards (80%% share) + gang member rewards (20%% share)")
	log.Printf("      • 5 non-fighters get only gang member rewards (20%% share)")
	log.Printf("      • Points aggregated across all 3 districts")
	log.Printf("   4. 📧 Expected Notifications:")
	log.Printf("      • 5 fighter notifications (for users with points > 0)")
	log.Printf("      • 10 gang member notifications (for all members)")
	log.Printf("   5. 🧮 After cron runs, call VerifyDistrictFightResults() to check results")
	log.Printf("\n👥 Gang Composition:")
	log.Printf("   🗡️  FIGHTERS (will get both fighter + gang rewards):")
	log.Printf("      • %s: %d points (%.1f%% of fighter pool)", testUsers[0].Name, topFighterPoints, float64(topFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("      • %s: %d points (%.1f%% of fighter pool)", testUsers[1].Name, highFighterPoints, float64(highFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("      • %s: %d points (%.1f%% of fighter pool)", testUsers[2].Name, mediumFighterPoints, float64(mediumFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("      • %s: %d points (%.1f%% of fighter pool)", testUsers[3].Name, lowFighterPoints, float64(lowFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("      • %s: %d points (%.1f%% of fighter pool)", testUsers[4].Name, minimalFighterPoints, float64(minimalFighterPoints)/float64(totalFighterPoints)*100)
	log.Printf("   🏠 NON-FIGHTERS (will get only gang rewards):")
	log.Printf("      • %s: High level veteran (L%d) - should receive gang share", testUsers[5].Name, testUsers[5].Level)
	log.Printf("      • %s: Medium level member (L%d) - should receive gang share", testUsers[6].Name, testUsers[6].Level)
	log.Printf("      • %s: New member (L%d) - should receive gang share", testUsers[7].Name, testUsers[7].Level)
	log.Printf("      • %s: Inactive member (L%d) - should receive gang share", testUsers[8].Name, testUsers[8].Level)
	log.Printf("      • %s: Casual member (L%d) - should receive gang share", testUsers[9].Name, testUsers[9].Level)
}

// VerifyDistrictFightResults checks if the money distribution worked correctly
func VerifyDistrictFightResults(db *gorm.DB) {
	log.Println("\n🔍 VERIFYING CORRECTED DISTRICT FIGHT RESULTS...")
	
	if len(expectedPayouts) == 0 {
		log.Println("❌ No expected payouts data available. Run CreateDistrictFightTestData first.")
		return
	}
	
	allCorrect := true
	
	log.Printf("📊 Checking %d users...", len(expectedPayouts))
	
	for userID, expected := range expectedPayouts {
		log.Printf("\n👤 Checking %s (ID: %d):", expected.UserName, userID)
		
		var actualUser models.User
		if err := db.First(&actualUser, userID).Error; err != nil {
			log.Printf("❌ ERROR: Could not find user %d: %v", userID, err)
			allCorrect = false
			continue
		}
		
		log.Printf("   📈 Expected Rewards:")
		if expected.IsFighter {
			log.Printf("      • Fighter: %.2f money + %.2f shadow (%.1f%% of fighter pool)", 
				expected.FighterMoney, expected.FighterShadow, expected.PointsPercentage)
		} else {
			log.Printf("      • Fighter: NONE (not a fighter)")
		}
		log.Printf("      • Gang Member: %.2f money + %.2f shadow", expected.GangMemberMoney, expected.GangMemberShadow)
		log.Printf("      • Total Reward: %.2f money + %.2f shadow", expected.TotalExpectedMoney, expected.TotalExpectedShadow)
		
		log.Printf("   💰 Balance Comparison:")
		log.Printf("      • Starting: %.2f money + %.2f shadow", expected.StartingMoney, expected.StartingShadowCoin)
		log.Printf("      • Expected Final: %.2f money + %.2f shadow", expected.FinalExpectedMoney, expected.FinalExpectedShadow)
		log.Printf("      • Actual Final: %.2f money + %.2f shadow", actualUser.Money, actualUser.ShadowCoin)
		
		moneyDiff := actualUser.Money - expected.FinalExpectedMoney
		shadowDiff := actualUser.ShadowCoin - expected.FinalExpectedShadow
		
		moneyCorrect := abs(moneyDiff) < 0.01
		shadowCorrect := abs(shadowDiff) < 0.01
		
		if moneyCorrect && shadowCorrect {
			log.Printf("   ✅ %s payouts are CORRECT!", expected.UserName)
		} else {
			log.Printf("   ❌ %s payouts are INCORRECT!", expected.UserName)
			if !moneyCorrect {
				log.Printf("      • Money difference: %.2f", moneyDiff)
			}
			if !shadowCorrect {
				log.Printf("      • Shadow difference: %.2f", shadowDiff)
			}
			allCorrect = false
		}
	}
	
	// Check district owner tribute reset
	log.Println("\n🏆 Checking District Owner Status:")
	var districtOwner models.DistrictOwner
	if err := db.Where("district_id = ? AND owner_gang_id = ?", 1, testGangID).First(&districtOwner).Error; err != nil {
		log.Printf("❌ ERROR: Could not find district owner: %v", err)
		allCorrect = false
	} else {
		log.Printf("   Tribute Amount: %d (should be 0 after payout)", districtOwner.CollectedTributeAmount)
		if districtOwner.CollectedTributeAmount == 0 {
			log.Println("   ✅ District tribute correctly reset to 0")
		} else {
			log.Println("   ❌ District tribute NOT reset to 0")
			allCorrect = false
		}
	}
	
	// Check notifications
	log.Println("\n📨 Checking Recent Notifications:")
	fighterNotificationCount := 0
	gangMemberNotificationCount := 0
	
	for userID, expected := range expectedPayouts {
		var messageCount int64
		db.Model(&models.UserMessage{}).Where("user_id = ? AND created_at > ?", userID, time.Now().Add(-10*time.Minute)).Count(&messageCount)
		
		log.Printf("   %s: %d recent messages", expected.UserName, messageCount)
		
		if messageCount > 0 {
			var recentMessages []models.UserMessage
			db.Where("user_id = ? AND created_at > ?", userID, time.Now().Add(-10*time.Minute)).
				Order("created_at DESC").Limit(3).Find(&recentMessages)
			
			for _, msg := range recentMessages {
				log.Printf("      📧 \"%s\"", msg.Message)
				
				// Count message types
				if contains(msg.Message, "share of tributes from") {
					fighterNotificationCount++
				} else if contains(msg.Message, "Your gang received tributes") {
					gangMemberNotificationCount++
				}
			}
		}
	}
	
	log.Printf("\n📊 Notification Summary:")
	log.Printf("   • Fighter notifications: %d (expected: 5 for users with points)", fighterNotificationCount)
	log.Printf("   • Gang member notifications: %d (expected: 10 for all members)", gangMemberNotificationCount)
	
	log.Println("\n🎯 FINAL VERIFICATION SUMMARY:")
	if allCorrect {
		log.Println("✅ ALL TESTS PASSED! The CORRECTED district fight distribution is working perfectly.")
		log.Println("   📊 Test Coverage:")
		log.Println("   • 10 total gang members tested")
		log.Println("   • 5 fighters with varied point contributions (1500, 900, 600, 300, 100 points)")
		log.Println("   • 5 non-fighters with different levels and backgrounds")
		log.Println("   • Points aggregated across 3 districts")
		log.Println("   ✅ Distribution Logic:")
		log.Println("   • Fighters get proportional 80% share + equal 20% share")
		log.Println("   • Non-fighters get only equal 20% share") 
		log.Println("   • Points correctly aggregated across all districts")
		log.Println("   • High-level non-fighters don't get fighter rewards (correct!)")
	} else {
		log.Println("❌ SOME TESTS FAILED! There are still issues with the district fight distribution.")
		log.Println("   🔍 Check the individual user results above for details.")
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		 containsHelper(s, substr))))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}