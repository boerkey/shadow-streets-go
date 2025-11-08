package helpers

import (
	"fmt"
	"math"
	"shadow-streets/constants"
	"shadow-streets/models"
	"sort"
	"time"

	"gorm.io/gorm"
)

// UserEncounterInfo holds pre-fetched data to avoid repeated DB calls.
type UserEncounterInfo struct {
	User                 *models.User
	CurrentTotalEncounters int64
	CurrentBotEncounters   int64
}

const MAX_ENCOUNTER_GENERATION_VISITORS = 30
const MAX_BOT_ENCOUNTERS_PER_CALL = 10 // Increased from 5 to 10 for better encounter quality

// GetMaxBotEncounters returns dynamic bot encounter limits based on user level
func GetMaxBotEncounters(userLevel int) int {
	if userLevel <= 10 {
		return 12 // 40% bots for low-level players
	} else if userLevel <= 20 {
		return 18 // 60% bots for mid-level players  
	} else {
		return 23 // 75% bots for high-level players
	}
}

func AddVisitorsToUserEncounters(db *gorm.DB, userID uint, initialVisitors []models.PropertyVisitor, property models.UserProperty) error {
	if len(initialVisitors) == 0 {
		return nil // No visitors to process
	}

	userDetailsMap := make(map[uint]*UserEncounterInfo)
	involvedUserIDs := make(map[uint]struct{}) // Set to collect unique IDs

	// 1. Fetch Main User Details
	mainUser, err := GetUserByID(userID, db)
	if err != nil {
		return fmt.Errorf("failed to get main user details (ID: %d): %w", userID, err)
	}
	if mainUser == nil {
		return fmt.Errorf("main user not found (ID: %d)", userID)
	}
	userDetailsMap[userID] = &UserEncounterInfo{User: mainUser}
	involvedUserIDs[userID] = struct{}{}

	// 2. Fetch Initial Visitor Details & Filter out main user if present
	visitorDetails := make([]*models.User, 0, len(initialVisitors))
	for _, pv := range initialVisitors {
		if pv.UserID == userID {
			continue // Skip main user from visitor list
		}
		user, err := GetUserByID(pv.UserID, db)
		if err != nil {
			fmt.Printf("[Warning] AddVisitorsToUserEncounters: Could not get user for visitor ID %d: %v\n", pv.UserID, err)
			continue
		}
		if user == nil {
			fmt.Printf("[Warning] AddVisitorsToUserEncounters: GetUserByID returned nil for visitor ID %d\n", pv.UserID)
			continue
		}
		visitorDetails = append(visitorDetails, user)
		if _, exists := userDetailsMap[user.ID]; !exists {
			userDetailsMap[user.ID] = &UserEncounterInfo{User: user}
			involvedUserIDs[user.ID] = struct{}{}
		}
	}

	// 3. Separate and Cap Visitors with Level-Based Filtering
	var realPlayers, bots []*models.User
	mainUserLevel := int(mainUser.Level)
	
	for _, user := range visitorDetails {
		if IsBot(user.Role) {
			bots = append(bots, user)
		} else {
			// Apply level-based filtering for real players
			userLevel := int(user.Level)
			levelDiff := mainUserLevel - userLevel
			
			// Filter rules based on main user's level:
			if mainUserLevel <= 10 {
				// Low-level players: Accept visitors within ±8 levels
				if levelDiff >= -8 && levelDiff <= 8 {
					realPlayers = append(realPlayers, user)
				}
			} else if mainUserLevel <= 20 {
				// Mid-level players: Accept visitors within ±12 levels, but no one below level 5
				if levelDiff >= -12 && levelDiff <= 12 && userLevel >= 5 {
					realPlayers = append(realPlayers, user)
				}
			} else {
				// High-level players (21+): Be more selective
				// Don't accept visitors more than 15 levels below, and minimum level 10
				if levelDiff <= 10 && levelDiff >= -15 && userLevel >= 10 {
					realPlayers = append(realPlayers, user)
				}
			}
		}
	}

	// --- Improved Bot Selection: Dynamic level-based prioritization ---
	if len(bots) > 0 && mainUser != nil {
		mainUserLevel := int(mainUser.Level)
		selectedBots := []*models.User{}
		
		// Dynamic level ranges based on user level - prioritize higher levels first
		var levelTargets []int
		
		if mainUserLevel <= 10 {
			// Low level users: start slightly above, then go to same level, then below
			levelTargets = []int{
				mainUserLevel + 5,  // +5 levels
				mainUserLevel + 2,  // +2 levels  
				mainUserLevel,      // Same level
				mainUserLevel - 3,  // -3 levels
				mainUserLevel - 6,  // -6 levels
			}
		} else if mainUserLevel <= 20 {
			// Mid level users: more challenging range
			levelTargets = []int{
				mainUserLevel + 8,  // +8 levels
				mainUserLevel + 5,  // +5 levels
				mainUserLevel + 2,  // +2 levels
				mainUserLevel,      // Same level
				mainUserLevel - 5,  // -5 levels
				mainUserLevel - 10, // -10 levels
			}
		} else {
			// High level users: prioritize high-level challenges
			levelTargets = []int{
				mainUserLevel + 15, // +15 levels (very challenging)
				mainUserLevel + 10, // +10 levels
				mainUserLevel + 5,  // +5 levels
				mainUserLevel,      // Same level
				mainUserLevel - 5,  // -5 levels
				mainUserLevel - 10, // -10 levels
				mainUserLevel - 15, // -15 levels
			}
		}
		
		// Try each level target with a tolerance range
		maxBotEncounters := GetMaxBotEncounters(mainUserLevel)
		for _, targetLevel := range levelTargets {
			if len(selectedBots) >= maxBotEncounters {
				break
			}
			
			tolerance := 2 // ±2 levels around each target
			var botsInRange []*models.User
			
			// Find bots within tolerance of target level
			for _, bot := range bots {
				botLevel := int(bot.Level)
				levelDiff := botLevel - targetLevel
				if levelDiff < 0 {
					levelDiff = -levelDiff
				}
				
				// Check if bot is within tolerance and not already selected
				if levelDiff <= tolerance {
					alreadySelected := false
					for _, selected := range selectedBots {
						if selected.ID == bot.ID {
							alreadySelected = true
							break
						}
					}
					if !alreadySelected {
						botsInRange = append(botsInRange, bot)
					}
				}
			}
			
			// Sort bots by how close they are to the target level (closer = better)
			sort.Slice(botsInRange, func(i, j int) bool {
				diffI := int(botsInRange[i].Level) - targetLevel
				if diffI < 0 {
					diffI = -diffI
				}
				diffJ := int(botsInRange[j].Level) - targetLevel
				if diffJ < 0 {
					diffJ = -diffJ
				}
				return diffI < diffJ
			})
			
			// Add bots from this target level until we reach the limit  
			remainingSlots := maxBotEncounters - len(selectedBots)
			if len(botsInRange) <= remainingSlots {
				selectedBots = append(selectedBots, botsInRange...)
			} else {
				selectedBots = append(selectedBots, botsInRange[:remainingSlots]...)
			}
		}
		
		// If still not enough bots, add any remaining ones (shouldn't happen often)
		if len(selectedBots) < maxBotEncounters && len(selectedBots) < len(bots) {
			remainingSlots := maxBotEncounters - len(selectedBots)
			for _, bot := range bots {
				if remainingSlots <= 0 {
					break
				}
				// Check if not already selected
				alreadySelected := false
				for _, selected := range selectedBots {
					if selected.ID == bot.ID {
						alreadySelected = true
						break
					}
				}
				if !alreadySelected {
					selectedBots = append(selectedBots, bot)
					remainingSlots--
				}
			}
		}
		
		bots = selectedBots // Replace original bots list with dynamically selected bots
	}
	// --- End dynamic bot selection ---

	// Bots are already dynamically selected and prioritized by level appropriateness
	// The selection logic already respects MAX_BOT_ENCOUNTER_GENERATION_VISITORS

	remainingSlots := MAX_ENCOUNTER_GENERATION_VISITORS - len(bots)
	if len(realPlayers) > remainingSlots {
		realPlayers = realPlayers[:remainingSlots] // Cap real players
	}

	// Combine capped list, remove users who didn't make the cut from involvedIDs
	cappedVisitors := append(realPlayers, bots...)
	cappedVisitorIDs := make(map[uint]struct{})
	for _, v := range cappedVisitors {
		cappedVisitorIDs[v.ID] = struct{}{}
	}
	// Ensure involvedUserIDs only contains main user + capped visitors
	finalInvolvedUserIDs := make(map[uint]struct{})
	finalInvolvedUserIDs[userID] = struct{}{}
	for id := range cappedVisitorIDs {
		finalInvolvedUserIDs[id] = struct{}{}
	}

	// 4. Pre-fetch Existing Encounter Counts
	for userID := range finalInvolvedUserIDs {
		info := userDetailsMap[userID] // Should exist

		// Total count
		var totalCount int64
		db.Model(&models.UserEncounter{}).Where("user_id = ?", userID).Count(&totalCount)
		info.CurrentTotalEncounters = totalCount

		// Bot count (Assumes EncounteredUserRole field exists)
		var botCount int64
		db.Model(&models.UserEncounter{}).Where("user_id = ? AND (encountered_user_role = ? OR encountered_user_role = ?)", userID, constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT).Count(&botCount)
		info.CurrentBotEncounters = botCount
	}

	// --- Helper function to check if two users are in the same gang ---
	areInSameGang := func(user1, user2 *models.User) bool {
		// If either user has no gang (GangID = 0), they're not in the same gang
		if user1.GangID == 0 || user2.GangID == 0 {
			return false
		}
		// Check if they have the same gang ID
		return user1.GangID == user2.GangID
	}

	// --- Encounter Creation Phase ---
	encountersToCreate := []models.UserEncounter{}

	// Helper to check if a user can add an encounter with another user of a specific role
	canAddEncounter := func(userID uint, encounteredUserRole uint8) bool {
		info := userDetailsMap[userID]
		if info.CurrentTotalEncounters >= MAX_ENCOUNTER_GENERATION_VISITORS {
			return false // Total limit reached
		}
		if IsBot(encounteredUserRole) {
			// Use dynamic bot limit based on the user's level
			userLevel := int(info.User.Level)
			maxBotEncounters := GetMaxBotEncounters(userLevel)
			if info.CurrentBotEncounters >= int64(maxBotEncounters) {
				return false // Bot limit reached
			}
		}
		return true
	}

	// Helper to increment local counts after deciding to create an encounter
	incrementCounts := func(userID uint, encounteredUserRole uint8) {
		info := userDetailsMap[userID]
		info.CurrentTotalEncounters++
		if IsBot(encounteredUserRole) {
			info.CurrentBotEncounters++
		}
	}
	
	// 5. Process Main User <-> Visitor Encounters
	for _, visitor := range cappedVisitors {
		visitorInfo := userDetailsMap[visitor.ID]
		mainUserInfo := userDetailsMap[userID]

		// Skip if main user and visitor are in the same gang
		if areInSameGang(mainUser, visitor) {
			continue
		}

		// Check Main User -> Visitor
		var mainUserEncounterExists int64
		db.Model(&models.UserEncounter{}).Where("user_id = ? AND encountered_user_id = ?", userID, visitor.ID).Count(&mainUserEncounterExists)
		if mainUserEncounterExists == 0 && canAddEncounter(userID, visitorInfo.User.Role) {
			encountersToCreate = append(encountersToCreate, models.UserEncounter{
				UserID:                userID,
				EncounteredUserID:     visitor.ID,
				EncounteredUserName:   visitor.Name,
				EncounteredUserImgURL: visitor.ImgURL,
				EncounteredUserLevel:  int16(visitor.Level),
				EncounteredUserRole:   visitor.Role,
				LocationName:          property.Name,
				EncounterLocationX:    property.LocationX,
				EncounterLocationY:    property.LocationY,
				EncounterLocationB:    property.LocationB,
				EncounterLocationF:    property.LocationF,
				CreatedAt:             time.Now(),
				UpdatedAt:             time.Now(),
			})
			incrementCounts(userID, visitorInfo.User.Role) // Increment main user's counts
		}

		// Check Visitor -> Main User
		var visitorEncounterExists int64
		db.Model(&models.UserEncounter{}).Where("user_id = ? AND encountered_user_id = ?", visitor.ID, userID).Count(&visitorEncounterExists)
		if visitorEncounterExists == 0 && canAddEncounter(visitor.ID, mainUserInfo.User.Role) {
			encountersToCreate = append(encountersToCreate, models.UserEncounter{
				UserID:                visitor.ID,
				EncounteredUserID:     userID,
				EncounteredUserName:   mainUser.Name,
				EncounteredUserImgURL: mainUser.ImgURL,
				EncounteredUserLevel:  int16(mainUser.Level),
				EncounteredUserRole:   mainUser.Role,
				LocationName:          property.Name,
				EncounterLocationX:    property.LocationX,
				EncounterLocationY:    property.LocationY,
				EncounterLocationB:    property.LocationB,
				EncounterLocationF:    property.LocationF,
				CreatedAt:             time.Now(),
				UpdatedAt:             time.Now(),
			})
			incrementCounts(visitor.ID, mainUserInfo.User.Role) // Increment visitor's counts
		}
	}

	// 6. Process Visitor -> Visitor Encounters (One-directional as per original logic)
	visitorCount := len(cappedVisitors)
	for i := 0; i < visitorCount; i++ {
		user_i := cappedVisitors[i]

		for j := 0; j < visitorCount; j++ {
			if i == j { continue } // Skip self

			user_j := cappedVisitors[j]
			userInfo_j := userDetailsMap[user_j.ID]

			// Skip if both visitors are in the same gang
			if areInSameGang(user_i, user_j) {
				continue
			}

			// Check User_i -> User_j
			var visitorEncounterExists int64
			db.Model(&models.UserEncounter{}).Where("user_id = ? AND encountered_user_id = ?", user_i.ID, user_j.ID).Count(&visitorEncounterExists)

			if visitorEncounterExists == 0 && canAddEncounter(user_i.ID, userInfo_j.User.Role) {
				encountersToCreate = append(encountersToCreate, models.UserEncounter{
					UserID:                user_i.ID,
					EncounteredUserID:     user_j.ID,
					EncounteredUserName:   user_j.Name,
					EncounteredUserImgURL: user_j.ImgURL,
					EncounteredUserLevel:  int16(user_j.Level),
					EncounteredUserRole:   user_j.Role,
					LocationName:          property.Name,
					EncounterLocationX:    property.LocationX,
					EncounterLocationY:    property.LocationY,
					EncounterLocationB:    property.LocationB,
					EncounterLocationF:    property.LocationF,
					CreatedAt:             time.Now(),
					UpdatedAt:             time.Now(),
				})
				incrementCounts(user_i.ID, userInfo_j.User.Role) // Increment user_i's counts
			}
		}
	}

	// 7. Bulk Create Encounters
	if len(encountersToCreate) > 0 {
		// Use Clauses(clause.OnConflict{DoNothing: true}) if duplicates across calls are possible 
		// but the pre-check should handle duplicates within this call.
		// Consider adding DoNothing if concurrent calls might cause race conditions.
		if err := db.Create(&encountersToCreate).Error; err != nil {
			return fmt.Errorf("failed to bulk create encounters: %w", err)
		}
	}

	return nil
}

func RemoveEncountersForBothUsers(db *gorm.DB, userID uint, encounteredUserID uint) error {
	db.Model(&models.UserEncounter{}).Where("user_id = ? AND encountered_user_id = ?", userID, encounteredUserID).Delete(&models.UserEncounter{})
	db.Model(&models.UserEncounter{}).Where("user_id = ? AND encountered_user_id = ?", encounteredUserID, userID).Delete(&models.UserEncounter{})
	return nil
}

// GetStreetNameFromCoordinates returns the street name based on location coordinates
func GetStreetNameFromCoordinates(locationX, locationY int8) string {
	for _, street := range constants.Streets {
		if street.LocationX == locationX && street.LocationY == locationY {
			return street.Name
		}
	}
	return "Unknown Area" // Default if coordinates don't match any street
}

// These encounters are not tied to specific property visitor lists.
func GenerateBotEncountersForUser(db *gorm.DB, userID uint) error {
	fmt.Printf("🤖 [BOT_ENCOUNTERS] Starting location-aware bot encounter generation for User ID: %d\n", userID)
	
	mainUser, err := GetUserByID(userID, db)
	if err != nil {
		return fmt.Errorf("failed to get main user details (ID: %d): %w", userID, err)
	}
	if mainUser == nil {
		return fmt.Errorf("main user not found (ID: %d)", userID)
	}
	
	fmt.Printf("🎯 [BOT_ENCOUNTERS] Target User: %s (ID: %d, Level: %d, Location: %d,%d)\n", 
		mainUser.Name, mainUser.ID, mainUser.Level, mainUser.LocationX, mainUser.LocationY)

	// Get the user's current street name
	userStreetName := GetStreetNameFromCoordinates(mainUser.LocationX, mainUser.LocationY)
	fmt.Printf("🏙️ [BOT_ENCOUNTERS] User is currently in: %s\n", userStreetName)

	// 1. Fetch Current Encounter Counts for the mainUser
	var currentTotalEncounters int64
	if err := db.Model(&models.UserEncounter{}).Where("user_id = ?", userID).Count(&currentTotalEncounters).Error; err != nil {
		return fmt.Errorf("failed to count total encounters for user %d: %w", userID, err)
	}

	var currentBotEncounters int64
	if err := db.Model(&models.UserEncounter{}).Where("user_id = ? AND (encountered_user_role = ? OR encountered_user_role = ?)", userID, constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT).Count(&currentBotEncounters).Error; err != nil {
		return fmt.Errorf("failed to count bot encounters for user %d: %w", userID, err)
	}
	
	// Get dynamic bot limit based on user level
	maxBotEncounters := GetMaxBotEncounters(int(mainUser.Level))
	
	fmt.Printf("📊 [BOT_ENCOUNTERS] Current encounters - Total: %d/%d, Bots: %d/%d\n", 
		currentTotalEncounters, MAX_ENCOUNTER_GENERATION_VISITORS, 
		currentBotEncounters, maxBotEncounters)

	// 2. Determine how many new bot encounters can be added
	permissibleNewBots := maxBotEncounters - int(currentBotEncounters)
	permissibleNewTotal := MAX_ENCOUNTER_GENERATION_VISITORS - int(currentTotalEncounters)
	
	slotsToFill := permissibleNewBots
	if permissibleNewTotal < slotsToFill {
		slotsToFill = permissibleNewTotal
	}
	
	fmt.Printf("🔢 [BOT_ENCOUNTERS] Calculation - Permissible new bots: %d, Permissible new total: %d, Initial slots: %d\n", 
		permissibleNewBots, permissibleNewTotal, slotsToFill)
	
	// Limit to MAX_BOT_ENCOUNTERS_PER_CALL per function call
	if slotsToFill > MAX_BOT_ENCOUNTERS_PER_CALL {
		slotsToFill = MAX_BOT_ENCOUNTERS_PER_CALL
		fmt.Printf("⚡ [BOT_ENCOUNTERS] Limited to %d encounters per call (was %d)\n", MAX_BOT_ENCOUNTERS_PER_CALL, slotsToFill)
	}

	if slotsToFill <= 0 {
		fmt.Printf("❌ [BOT_ENCOUNTERS] No room for new bot encounters (slots: %d)\n", slotsToFill)
		return nil // No room for new bot encounters
	}
	
	fmt.Printf("✅ [BOT_ENCOUNTERS] Will generate %d new bot encounters\n", slotsToFill)

	// 3. Calculate location-based distribution (60-70% from same location, 30-40% from other locations)
	localEncounterPercentage := 0.65 // 65% from same location
	localEncountersCount := int(float64(slotsToFill) * localEncounterPercentage)
	randomEncountersCount := slotsToFill - localEncountersCount
	
	fmt.Printf("📍 [BOT_ENCOUNTERS] Distribution - Local (%s): %d, Random: %d\n", 
		userStreetName, localEncountersCount, randomEncountersCount)

	// 4. Fetch Local Bots (same location as user) with Level-Based Priority
	mainUserLevel := int(mainUser.Level)
	levelRange := 10
	minLevel := mainUserLevel - levelRange
	if minLevel < 1 {
		minLevel = 1
	}
	maxLevel := mainUserLevel + levelRange
	
	fmt.Printf("🎯 [BOT_ENCOUNTERS] Searching for local bots in priority range: Level %d-%d\n", minLevel, maxLevel)
	
	var localBots []*models.User
	if err := db.Where("(role = ? OR role = ?) AND id != ? AND location_x = ? AND location_y = ? AND level BETWEEN ? AND ?", 
		constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT, userID, mainUser.LocationX, mainUser.LocationY, minLevel, maxLevel).Find(&localBots).Error; err != nil {
		return fmt.Errorf("failed to fetch local priority bots: %w", err)
	}
	
	fmt.Printf("🔍 [BOT_ENCOUNTERS] Found %d local bots in priority range\n", len(localBots))
	
	// If we don't have enough local bots in the priority range, fetch more from wider level range
	if len(localBots) < localEncountersCount*2 {
		fmt.Printf("🌐 [BOT_ENCOUNTERS] Expanding local search to all level ranges...\n")
		if err := db.Where("(role = ? OR role = ?) AND id != ? AND location_x = ? AND location_y = ?", 
			constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT, userID, mainUser.LocationX, mainUser.LocationY).Find(&localBots).Error; err != nil {
			return fmt.Errorf("failed to fetch all local bots: %w", err)
		}
		fmt.Printf("🌐 [BOT_ENCOUNTERS] Found %d total local bots\n", len(localBots))
	}

	// 5. Fetch Random Bots (different locations) with Level-Based Priority
	var randomBots []*models.User
	if randomEncountersCount > 0 {
		fmt.Printf("🎲 [BOT_ENCOUNTERS] Searching for random bots from other locations...\n")
		if err := db.Where("(role = ? OR role = ?) AND id != ? AND NOT (location_x = ? AND location_y = ?) AND level BETWEEN ? AND ?", 
			constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT, userID, mainUser.LocationX, mainUser.LocationY, minLevel, maxLevel).Find(&randomBots).Error; err != nil {
			return fmt.Errorf("failed to fetch random priority bots: %w", err)
		}
		
		fmt.Printf("🔍 [BOT_ENCOUNTERS] Found %d random bots in priority range\n", len(randomBots))
		
		// If we don't have enough random bots in the priority range, fetch more from wider level range
		if len(randomBots) < randomEncountersCount*2 {
			fmt.Printf("🌐 [BOT_ENCOUNTERS] Expanding random search to all level ranges...\n")
			if err := db.Where("(role = ? OR role = ?) AND id != ? AND NOT (location_x = ? AND location_y = ?)", 
				constants.ROLE_STATIC_BOT, constants.ROLE_DYNAMIC_BOT, userID, mainUser.LocationX, mainUser.LocationY).Find(&randomBots).Error; err != nil {
				return fmt.Errorf("failed to fetch all random bots: %w", err)
			}
			fmt.Printf("🌐 [BOT_ENCOUNTERS] Found %d total random bots\n", len(randomBots))
		}
	}

	// 6. Sort Both Bot Lists by Level Difference to the Main User
	mainUserLevelFloat := float64(mainUser.Level)
	
	if len(localBots) > 0 {
		fmt.Printf("📋 [BOT_ENCOUNTERS] Sorting %d local bots by level difference\n", len(localBots))
		sort.Slice(localBots, func(i, j int) bool {
			levelDiffI := math.Abs(float64(localBots[i].Level) - mainUserLevelFloat)
			levelDiffJ := math.Abs(float64(localBots[j].Level) - mainUserLevelFloat)
			return levelDiffI < levelDiffJ
		})
	}
	
	if len(randomBots) > 0 {
		fmt.Printf("📋 [BOT_ENCOUNTERS] Sorting %d random bots by level difference\n", len(randomBots))
		sort.Slice(randomBots, func(i, j int) bool {
			levelDiffI := math.Abs(float64(randomBots[i].Level) - mainUserLevelFloat)
			levelDiffJ := math.Abs(float64(randomBots[j].Level) - mainUserLevelFloat)
			return levelDiffI < levelDiffJ
		})
	}

	// 7. Select Bots for Encounter Creation
	fmt.Printf("🎲 [BOT_ENCOUNTERS] Selecting bots for encounter creation...\n")
	encountersToCreate := []models.UserEncounter{}
	encounteredBotIDs := make(map[uint]struct{})
	skippedCount := 0
	errorCount := 0

	// First, select local bots
	localSelected := 0
	for _, bot := range localBots {
		if localSelected >= localEncountersCount {
			break
		}
		
		if _, alreadySelected := encounteredBotIDs[bot.ID]; alreadySelected {
			continue
		}

		// Check if an encounter already exists
		var existingEncounterCount int64
		err := db.Model(&models.UserEncounter{}).Where("user_id = ? AND encountered_user_id = ?", userID, bot.ID).Count(&existingEncounterCount).Error
		if err != nil {
			fmt.Printf("❌ [BOT_ENCOUNTERS] DB error checking existing encounter: %v\n", err)
			errorCount++
			continue
		}

		if existingEncounterCount == 0 {
			levelDiff := math.Abs(float64(bot.Level) - mainUserLevelFloat)
			roleStr := "Dynamic"
			if bot.Role == constants.ROLE_STATIC_BOT {
				roleStr = "Static"
			}
			
			botStreetName := GetStreetNameFromCoordinates(bot.LocationX, bot.LocationY)
			fmt.Printf("✅ [BOT_ENCOUNTERS] Selected LOCAL bot %d/%d: %s (ID:%d, Level:%d, Diff:%.1f, Role:%s, Location:%s)\n", 
				localSelected+1, localEncountersCount, bot.Name, bot.ID, bot.Level, levelDiff, roleStr, botStreetName)

			encountersToCreate = append(encountersToCreate, models.UserEncounter{
				UserID:                userID,
				EncounteredUserID:     bot.ID,
				EncounteredUserName:   bot.Name,
				EncounteredUserImgURL: bot.ImgURL,
				EncounteredUserLevel:  int16(bot.Level),
				EncounteredUserRole:   bot.Role,
				LocationName:          botStreetName,
				EncounterLocationX:    bot.LocationX,
				EncounterLocationY:    bot.LocationY,
				EncounterLocationB:    0, // These might be property-specific, using 0 for now
				EncounterLocationF:    0, // These might be property-specific, using 0 for now
				CreatedAt:             time.Now(),
				UpdatedAt:             time.Now(),
			})
			encounteredBotIDs[bot.ID] = struct{}{}
			localSelected++
		} else {
			skippedCount++
			fmt.Printf("⏭️ [BOT_ENCOUNTERS] Skipped local bot %s (ID:%d) - encounter already exists\n", bot.Name, bot.ID)
		}
	}

	// Then, select random bots
	randomSelected := 0
	for _, bot := range randomBots {
		if randomSelected >= randomEncountersCount {
			break
		}
		
		if _, alreadySelected := encounteredBotIDs[bot.ID]; alreadySelected {
			continue
		}

		// Check if an encounter already exists
		var existingEncounterCount int64
		err := db.Model(&models.UserEncounter{}).Where("user_id = ? AND encountered_user_id = ?", userID, bot.ID).Count(&existingEncounterCount).Error
		if err != nil {
			fmt.Printf("❌ [BOT_ENCOUNTERS] DB error checking existing encounter: %v\n", err)
			errorCount++
			continue
		}

		if existingEncounterCount == 0 {
			levelDiff := math.Abs(float64(bot.Level) - mainUserLevelFloat)
			roleStr := "Dynamic"
			if bot.Role == constants.ROLE_STATIC_BOT {
				roleStr = "Static"
			}
			
			botStreetName := GetStreetNameFromCoordinates(bot.LocationX, bot.LocationY)
			fmt.Printf("✅ [BOT_ENCOUNTERS] Selected RANDOM bot %d/%d: %s (ID:%d, Level:%d, Diff:%.1f, Role:%s, Location:%s)\n", 
				randomSelected+1, randomEncountersCount, bot.Name, bot.ID, bot.Level, levelDiff, roleStr, botStreetName)

			encountersToCreate = append(encountersToCreate, models.UserEncounter{
				UserID:                userID,
				EncounteredUserID:     bot.ID,
				EncounteredUserName:   bot.Name,
				EncounteredUserImgURL: bot.ImgURL,
				EncounteredUserLevel:  int16(bot.Level),
				EncounteredUserRole:   bot.Role,
				LocationName:          botStreetName,
				EncounterLocationX:    bot.LocationX,
				EncounterLocationY:    bot.LocationY,
				EncounterLocationB:    0, // These might be property-specific, using 0 for now
				EncounterLocationF:    0, // These might be property-specific, using 0 for now
				CreatedAt:             time.Now(),
				UpdatedAt:             time.Now(),
			})
			encounteredBotIDs[bot.ID] = struct{}{}
			randomSelected++
		} else {
			skippedCount++
			fmt.Printf("⏭️ [BOT_ENCOUNTERS] Skipped random bot %s (ID:%d) - encounter already exists\n", bot.Name, bot.ID)
		}
	}

	// 8. Summary and Bulk Create Encounters
	fmt.Printf("📈 [BOT_ENCOUNTERS] Selection Summary - Created: %d (Local: %d, Random: %d), Skipped: %d, Errors: %d\n", 
		len(encountersToCreate), localSelected, randomSelected, skippedCount, errorCount)
	
	if len(encountersToCreate) > 0 {
		if err := db.Create(&encountersToCreate).Error; err != nil {
			return fmt.Errorf("failed to bulk create bot encounters: %w", err)
		}
		
		// Debug: Show location distribution of selected bots
		fmt.Printf("🎉 [BOT_ENCOUNTERS] Successfully generated %d new location-aware bot encounters for user %d (level %d):\n", 
			len(encountersToCreate), userID, mainUser.Level)
		
		locationStats := make(map[string]int)
		for _, encounter := range encountersToCreate {
			locationStats[encounter.LocationName]++
		}
		
		fmt.Printf("📊 [BOT_ENCOUNTERS] Location Distribution:\n")
		for location, count := range locationStats {
			percentage := float64(count) / float64(len(encountersToCreate)) * 100
			fmt.Printf("  - %s: %d encounters (%.1f%%)\n", location, count, percentage)
		}
	} else {
		fmt.Printf("ℹ️ [BOT_ENCOUNTERS] No new bot encounters created\n")
	}
	
	fmt.Printf("🏁 [BOT_ENCOUNTERS] Completed bot encounter generation for User ID: %d\n", userID)
	return nil
}

