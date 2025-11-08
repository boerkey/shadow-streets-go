package helpers

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"shadow-streets/constants"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Extended structures for dynamic operations
type ExtendedSpecialOperationNode struct {
	*models.SpecialOperationNode
	Choices []ExtendedSpecialOperationChoice         `json:"choices"`
	Effects []models.SpecialOperationNodeEffect     `json:"effects"`
}

type ExtendedSpecialOperationChoice struct {
	*models.SpecialOperationChoice
	Effects []models.SpecialOperationChoiceEffect   `json:"effects"`
}

// StartSpecialOperation creates a new dynamic operation session for a user
func StartSpecialOperation(db *gorm.DB, userID uint, difficulty uint8, category uint8) (*models.UserSpecialRunSession, error) {
	fmt.Printf("[StartSpecialOperation] User %d starting operation - Difficulty: %d, Category: %d\n", userID, difficulty, category)
	
	// Use existing validation function to check if user can start operation
	canStart, reason := CanUserStartOperation(db, userID)
	if !canStart {
		fmt.Printf("[StartSpecialOperation] User %d validation failed: %s\n", userID, reason)
		return nil, errors.New(reason)
	}
	fmt.Printf("[StartSpecialOperation] User %d validation passed\n", userID)

	// Get user for energy check and operation generation
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		fmt.Printf("[StartSpecialOperation] User %d not found in database\n", userID)
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_USER_NOT_FOUND))
	}
	fmt.Printf("[StartSpecialOperation] User %d found - Level: %d, Energy: %.1f\n", userID, user.Level, user.Energy)

	// Get difficulty multipliers and energy cost
	_, _, energyRequired := GetDifficultyMultipliers(difficulty)
	fmt.Printf("[StartSpecialOperation] Energy required: %d, User has: %.1f\n", energyRequired, user.Energy)
	
	// Check energy requirement
	if user.Energy < float64(energyRequired) {
		fmt.Printf("[StartSpecialOperation] User %d insufficient energy (needs %d, has %.1f)\n", userID, energyRequired, user.Energy)
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_INSUFFICIENT_ENERGY))
	}

	// Deduct energy only
	if err := db.Model(&user).Update("energy", gorm.Expr("energy - ?", energyRequired)).Error; err != nil {
		fmt.Printf("[StartSpecialOperation] User %d failed to deduct energy: %v\n", userID, err)
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_DEDUCT_ENERGY_FAILED))
	}
	fmt.Printf("[StartSpecialOperation] User %d energy deducted successfully (-%d)\n", userID, energyRequired)

	// Generate dynamic operation
	operation, err := GenerateSpecialOperation(difficulty, category)
	if err != nil {
		fmt.Printf("[StartSpecialOperation] User %d operation generation failed: %v\n", userID, err)
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_GENERATE_OP_FAILED))
	}
	fmt.Printf("[StartSpecialOperation] Generated operation: '%s' (Difficulty: %d, Category: %d)\n", operation.Title, operation.Difficulty, operation.Category)
	
	// Inject player names if needed
	fmt.Printf("[StartSpecialOperation] Fetching player names for story injection...\n")
	injectedNames, err := GetRandomPlayerNames(db, 8) // Get up to 8 player names
	if err != nil {
		fmt.Printf("[StartSpecialOperation] Error getting player names: %v\n", err)
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_CREATE_SESSION_FAILED))
	}
	fmt.Printf("[StartSpecialOperation] Using player names: %v\n", injectedNames)

	injectedNamesJSON, _ := json.Marshal(injectedNames)

	// Create session
	session := models.UserSpecialRunSession{
		UserID:              userID,
		OperationID:         0, // Dynamic operations don't have DB IDs
		Name:                operation.Title,
		Difficulty:          difficulty,
		Category:            category,
		CurrentNodeID:       operation.StartNodeID,
		InjectedPlayerNames: string(injectedNamesJSON),
		IsCompleted:         false,
	}

	if err := db.Create(&session).Error; err != nil {
		fmt.Printf("[StartSpecialOperation] User %d failed to create session: %v\n", userID, err)
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_CREATE_SESSION_FAILED))
	}
	fmt.Printf("[StartSpecialOperation] Created session %d for user %d\n", session.ID, userID)

	// Create initial session effects record
	sessionEffects := models.UserSpecialRunSessionEffect{
		SessionID: session.ID,
	}
	
	if err := db.Create(&sessionEffects).Error; err != nil {
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_CREATE_EFFECTS_FAILED))
	}

	// Generate and store the stable start node content
	fmt.Printf("[StartSpecialOperation] Generating start node content...\n")
	context := GenerateOperationContext(operation.Category, operation.Difficulty)
	startNode := GenerateStoryNode("start", context, injectedNames)
	
	sessionNode := models.UserSpecialRunSessionNode{
		SessionID: session.ID,
		NodeID:    constants.NODE_ID_START,
		Title:     startNode.Title,
		StoryText: startNode.StoryText, // Already has player names injected
		IsEndNode: startNode.IsEndNode,
	}

	if err := db.Create(&sessionNode).Error; err != nil {
		fmt.Printf("[StartSpecialOperation] Error creating session node: %v\n", err)
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_CREATE_NODE_FAILED))
	}
	fmt.Printf("[StartSpecialOperation] Created start node: '%s'\n", startNode.Title)

	// Generate and store the stable choices for the start node with dynamic stat requirements
	fmt.Printf("[StartSpecialOperation] Generating choices for start node...\n")
	statMultiplier, rewardMultiplier, _ := GetDifficultyMultipliers(difficulty)
	levelMultiplier := 1.0 + (float64(user.Level) * 0.1) // +10% per level
	fmt.Printf("[StartSpecialOperation] Multipliers - Stat: %.2f, Reward: %.2f, Level: %.2f\n", statMultiplier, rewardMultiplier, levelMultiplier)
	choices := GenerateChoicesWithDynamicStats(db, constants.NODE_TYPE_START, &user, statMultiplier, rewardMultiplier, constants.NODE_ID_START, difficulty)
	
	fmt.Printf("[StartSpecialOperation] Generated %d choices for session %d\n", len(choices), session.ID)
	
	for i, choice := range choices {
		fmt.Printf("Processing choice %d: %+v\n", i+1, choice)
		fmt.Printf("Effect arrays - Types: %v (len=%d), Values: %v (len=%d)\n", 
			choice.EffectTypes, len(choice.EffectTypes), choice.EffectValues, len(choice.EffectValues))
		fmt.Printf("Bonus arrays - Types: %v (len=%d), Values: %v (len=%d)\n", 
			choice.StatCheckBonusTypes, len(choice.StatCheckBonusTypes), choice.StatCheckBonusValues, len(choice.StatCheckBonusValues))
		
		// The issue is that GORM converts slices to binary instead of JSON strings  
		// We need to manually marshal to datatypes.JSON
		fmt.Printf("Creating choice with datatypes.JSON arrays...\n")
		
		// Marshal arrays to JSON
		effectTypesJSON, err := json.Marshal(choice.EffectTypes)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal effect types: %v", err)
		}
		
		effectValuesJSON, err := json.Marshal(choice.EffectValues)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal effect values: %v", err)
		}
		
		bonusTypesJSON, err := json.Marshal(choice.StatCheckBonusTypes)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal bonus types: %v", err)
		}
		
		bonusValuesJSON, err := json.Marshal(choice.StatCheckBonusValues)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal bonus values: %v", err)
		}
		
		fmt.Printf("Marshaled JSON strings:\n")
		fmt.Printf("  EffectTypes: %s\n", string(effectTypesJSON))
		fmt.Printf("  EffectValues: %s\n", string(effectValuesJSON))
		fmt.Printf("  BonusTypes: %s\n", string(bonusTypesJSON))
		fmt.Printf("  BonusValues: %s\n", string(bonusValuesJSON))
		
		sessionChoice := models.UserSpecialRunSessionChoice{
			SessionID:           session.ID,
			NodeID:              constants.NODE_ID_START,
			ChoiceID:            choice.ChoiceID,
			ChoiceText:          choice.ChoiceText,
			NextNodeID:          choice.NextNodeID,
			RequiredStrength:    choice.RequiredStrength,
			RequiredDexterity:   choice.RequiredDexterity,
			RequiredIntelligence: choice.RequiredIntelligence,
			RequiredCharisma:    choice.RequiredCharisma,
			RequiredLevel:       choice.RequiredLevel,
			RequiredMoney:       choice.RequiredMoney,
			RequiredDamage:      choice.RequiredDamage,
			RequiredDefence:     choice.RequiredDefence,
			RiskLevel:           choice.RiskLevel,
			FlavorText:          choice.FlavorText,
			// Use datatypes.JSON with pre-marshaled JSON strings
			EffectTypes:         datatypes.JSON(effectTypesJSON),
			EffectValues:        datatypes.JSON(effectValuesJSON),
			StatCheckBonusTypes: datatypes.JSON(bonusTypesJSON),
			StatCheckBonusValues: datatypes.JSON(bonusValuesJSON),
		}

		fmt.Printf("About to create sessionChoice: %+v\n", sessionChoice)

		if err := db.Create(&sessionChoice).Error; err != nil {
			return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_CREATE_CHOICES_FAILED))
		}
		
		fmt.Printf("[StartSpecialOperation] Successfully created choice %d\n", i+1)
	}

	fmt.Printf("[StartSpecialOperation] Operation setup complete for user %d - Session %d ready\n", userID, session.ID)
	return &session, nil
}

// GetCurrentNode retrieves the current node for a session from stable database content
func GetCurrentNode(db *gorm.DB, session *models.UserSpecialRunSession) (*ExtendedSpecialOperationNode, error) {
	// Get the stable node content from database
	var sessionNode models.UserSpecialRunSessionNode
	if err := db.Where("session_id = ? AND node_id = ?", session.ID, session.CurrentNodeID).First(&sessionNode).Error; err != nil {
		return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_SESSION_NODE_NOT_FOUND))
	}

	// Convert to base operation node
	baseNode := &models.SpecialOperationNode{
		NodeID:    sessionNode.NodeID,
		Title:     sessionNode.Title,
		StoryText: sessionNode.StoryText,
		IsEndNode: sessionNode.IsEndNode,
	}
	
	// Create extended node with static effects
	extendedNode := &ExtendedSpecialOperationNode{
		SpecialOperationNode: baseNode,
		Effects: []models.SpecialOperationNodeEffect{
			{
				EffectTypes:  []uint8{models.EFFECT_EXPERIENCE},
				EffectValues: []float64{constants.BASE_NODE_EXPERIENCE},
			},
		},
	}
	
	// Get stable choices for this node if it's not an end node
	if !sessionNode.IsEndNode {
		var sessionChoices []models.UserSpecialRunSessionChoice
		if err := db.Where("session_id = ? AND node_id = ?", session.ID, session.CurrentNodeID).Find(&sessionChoices).Error; err != nil {
			return nil, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_SESSION_CHOICES_NOT_FOUND))
		}
		
		// Convert to extended choices
		extendedChoices := make([]ExtendedSpecialOperationChoice, len(sessionChoices))
		for i, sessionChoice := range sessionChoices {
			baseChoice := &models.SpecialOperationChoice{
				ChoiceID:             sessionChoice.ChoiceID,
				ChoiceText:           sessionChoice.ChoiceText,
				NextNodeID:           sessionChoice.NextNodeID,
				RequiredStrength:     sessionChoice.RequiredStrength,
				RequiredDexterity:    sessionChoice.RequiredDexterity,
				RequiredIntelligence: sessionChoice.RequiredIntelligence,
				RequiredCharisma:     sessionChoice.RequiredCharisma,
				RequiredLevel:        sessionChoice.RequiredLevel,
				RequiredMoney:        sessionChoice.RequiredMoney,
				RequiredDamage:       sessionChoice.RequiredDamage,
				RequiredDefence:      sessionChoice.RequiredDefence,
				RiskLevel:            sessionChoice.RiskLevel,
				FlavorText:           sessionChoice.FlavorText,
			}
			
			// Unmarshal JSON back to slices for processing
			var effectTypes []uint8
			var effectValues []float64
			var bonusTypes []uint8
			var bonusValues []float64
			
			if err := json.Unmarshal(sessionChoice.EffectTypes, &effectTypes); err != nil {
				effectTypes = []uint8{} // fallback to empty
			}
			if err := json.Unmarshal(sessionChoice.EffectValues, &effectValues); err != nil {
				effectValues = []float64{} // fallback to empty
			}
			if err := json.Unmarshal(sessionChoice.StatCheckBonusTypes, &bonusTypes); err != nil {
				bonusTypes = []uint8{} // fallback to empty
			}
			if err := json.Unmarshal(sessionChoice.StatCheckBonusValues, &bonusValues); err != nil {
				bonusValues = []float64{} // fallback to empty
			}
			
			extendedChoices[i] = ExtendedSpecialOperationChoice{
				SpecialOperationChoice: baseChoice,
				Effects: []models.SpecialOperationChoiceEffect{
					{
						ChoiceID:            uint(sessionChoice.ChoiceID),
						EffectTypes:         effectTypes,
						EffectValues:        effectValues,
						StatCheckBonusTypes: bonusTypes,
						StatCheckBonusValues: bonusValues,
					},
				},
			}
		}
		
		extendedNode.Choices = extendedChoices
	}

	return extendedNode, nil
}

// ProcessNodeEntry applies node effects when entering a node
func ProcessNodeEntry(db *gorm.DB, session *models.UserSpecialRunSession, node *ExtendedSpecialOperationNode) error {
	fmt.Printf("[ProcessNodeEntry] Processing node entry for session %d, node '%s'\n", session.ID, node.Title)
	
	// Get user for level scaling
	var user models.User
	if err := db.First(&user, session.UserID).Error; err != nil {
		fmt.Printf("[ProcessNodeEntry] User %d not found for session %d\n", session.UserID, session.ID)
		return errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_USER_NOT_FOUND))
	}

	// Get current session effects
	var sessionEffects models.UserSpecialRunSessionEffect
	if err := db.Where("session_id = ?", session.ID).First(&sessionEffects).Error; err != nil {
		fmt.Printf("[ProcessNodeEntry] Session effects not found for session %d\n", session.ID)
		return errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_SESSION_EFFECTS_NOT_FOUND))
	}

	// Apply all node effects to session effects with level scaling
	levelMultiplier := 1.0 + (float64(user.Level) * 0.1) // +10% per level
	fmt.Printf("[ProcessNodeEntry] Applying %d node effects with level multiplier %.2f (User level: %d)\n", len(node.Effects), levelMultiplier, user.Level)
	
	for i, effect := range node.Effects {
		// Scale effect values by user level
		scaledValues := make([]float64, len(effect.EffectValues))
		for j, value := range effect.EffectValues {
			scaledValues[j] = value * levelMultiplier
		}
		fmt.Printf("[ProcessNodeEntry] Effect %d - Types: %v, Original Values: %v, Scaled Values: %v\n", i+1, effect.EffectTypes, effect.EffectValues, scaledValues)
		ApplyEffectsToSessionEffects(&sessionEffects, effect.EffectTypes, scaledValues)
	}

	fmt.Printf("[ProcessNodeEntry] Node entry effects applied successfully for session %d\n", session.ID)
	return db.Save(&sessionEffects).Error
}

// MakeChoice processes a player's choice and moves to next node
// Returns the next node and whether the individual choice was successful
func MakeChoice(db *gorm.DB, session *models.UserSpecialRunSession, choiceID uint8) (*ExtendedSpecialOperationNode, bool, error) {
	fmt.Printf("[MakeChoice] Starting - Session: %d, CurrentNodeID: %d, ChoiceID: %d\n", 
		session.ID, session.CurrentNodeID, choiceID)
	
	// Get current node
	currentNode, err := GetCurrentNode(db, session)
	if err != nil {
		fmt.Printf("[MakeChoice] Failed to get current node: %v\n", err)
		return nil, false, err
	}
	
	fmt.Printf("[MakeChoice] Current node: %s, Choices available: %d\n", 
		currentNode.Title, len(currentNode.Choices))

	// Find the choice
	var selectedChoice *ExtendedSpecialOperationChoice
	for _, choice := range currentNode.Choices {
		if choice.ChoiceID == choiceID {
			selectedChoice = &choice
			break
		}
	}

	if selectedChoice == nil {
		return nil, false, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_INVALID_CHOICE))
	}

	// Get user for stat checking
	var user models.User
	if err := db.First(&user, session.UserID).Error; err != nil {
		return nil, false, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_USER_NOT_FOUND))
	}

	// Calculate if this individual choice succeeds (for user feedback)
	individualChoiceSuccess := CalculateChoiceSuccess(db, &user, selectedChoice.SpecialOperationChoice)
	fmt.Printf("[MakeChoice] Individual choice success: %t\n", individualChoiceSuccess)

	// Check money requirement
	if selectedChoice.RequiredMoney > 0 {
		if user.Money < float64(selectedChoice.RequiredMoney) {
			return nil, false, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_INSUFFICIENT_MONEY))
		}
		SubtractMoneyFromUser(&user, float64(selectedChoice.RequiredMoney), db)
	}

	// Get current session effects
	var sessionEffects models.UserSpecialRunSessionEffect
	if err := db.Where("session_id = ?", session.ID).First(&sessionEffects).Error; err != nil {
		return nil, false, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_SESSION_EFFECTS_NOT_FOUND))
	}

	// Apply choice rewards using the new calculation function
	CalculateAndApplyChoiceRewards(&sessionEffects, &user, session.Difficulty, session.Category, selectedChoice.RiskLevel)

	// Process item drops after rewards calculation
	fmt.Printf("[MakeChoice] Processing item drops for choice...\n")
	if err := ProcessItemDrops(db, &sessionEffects, &user, session.Difficulty, session.Category, selectedChoice.RiskLevel); err != nil {
		fmt.Printf("[MakeChoice] Warning: Item drop processing failed: %v\n", err)
		// Don't return error - item drops are bonus, operation should continue
	}

	// Save effects (including any dropped items)
	if err := db.Save(&sessionEffects).Error; err != nil {
		return nil, false, err
	}

	// Check if user should go to prison or hospital after this choice
	prisonRoll := rand.Float64() * 100
	hospitalRoll := rand.Float64() * 100
	
	fmt.Printf("[MakeChoice] Risk rolls - Prison: %.2f (chance: %.2f), Hospital: %.2f (chance: %.2f)\n", 
		prisonRoll, sessionEffects.PrisonChance, hospitalRoll, sessionEffects.HospitalChance)
	
	if sessionEffects.PrisonChance > 0 && prisonRoll < sessionEffects.PrisonChance {
		fmt.Printf("[MakeChoice] User sent to prison (roll: %.2f, chance: %.2f) - operation ending\n", prisonRoll, sessionEffects.PrisonChance)
		// User goes to prison - operation ends
		session.IsCompleted = true
		session.CurrentNodeID = 0
		
		// Apply effects and send to prison using helper function
		prisonDuration := int(time.Hour.Seconds()) // 1 hour in seconds
		_, err := PutUserToPrison(db, &user, prisonDuration, user.Lang)
		if err != nil {
			fmt.Printf("[MakeChoice] Warning: Failed to put user to prison: %v\n", err)
		}
		
		// Subtract 1 from available special runs since operation is completed
		if err := db.Model(&models.UserTimeout{}).Where("user_id = ?", user.ID).UpdateColumn("available_special_runs", gorm.Expr("available_special_runs - 1")).Error; err != nil {
			fmt.Printf("[MakeChoice] Warning: Failed to update available special runs: %v\n", err)
		}
		
		// Apply failure penalty to rewards (50% reduction)
		ApplyOutcomeModifierToEffects(&sessionEffects, constants.OUTCOME_PRISON)
		
		// Save modified session effects to database for frontend display
		if err := db.Save(&sessionEffects).Error; err != nil {
			fmt.Printf("[MakeChoice] Warning: Failed to save modified session effects: %v\n", err)
		}
		
		// Apply all other accumulated effects except prison chance
		if err := ApplySessionEffectsToUser(db, &user, &sessionEffects, false, false); err != nil {
			return nil, false, err
		}
		
		// Save session
		db.Save(session)
		return nil, false, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_OPERATION_FAILED_PRISON))
		
	} else if sessionEffects.HospitalChance > 0 && hospitalRoll < sessionEffects.HospitalChance {
		fmt.Printf("[MakeChoice] User sent to hospital (roll: %.2f, chance: %.2f) - operation ending\n", hospitalRoll, sessionEffects.HospitalChance)
		// User goes to hospital - operation ends
		session.IsCompleted = true
		session.CurrentNodeID = 0
		
		// Apply effects and send to hospital using helper function
		hospitalDuration := int((30 * time.Minute).Seconds()) // 30 minutes in seconds
		_, _, err := HospitalizeUser(db, &user, hospitalDuration)
		if err != nil {
			fmt.Printf("[MakeChoice] Warning: Failed to hospitalize user: %v\n", err)
		}
		
		// Subtract 1 from available special runs since operation is completed
		if err := db.Model(&models.UserTimeout{}).Where("user_id = ?", user.ID).UpdateColumn("available_special_runs", gorm.Expr("available_special_runs - 1")).Error; err != nil {
			fmt.Printf("[MakeChoice] Warning: Failed to update available special runs: %v\n", err)
		}
		
		// Apply failure penalty to rewards (50% reduction)
		ApplyOutcomeModifierToEffects(&sessionEffects, constants.OUTCOME_HOSPITAL)
		
		// Save modified session effects to database for frontend display
		if err := db.Save(&sessionEffects).Error; err != nil {
			fmt.Printf("[MakeChoice] Warning: Failed to save modified session effects: %v\n", err)
		}
		
		// Apply all other accumulated effects except hospital chance
		if err := ApplySessionEffectsToUser(db, &user, &sessionEffects, false, false); err != nil {
			return nil, false, err
		}
		
		// Save session
		db.Save(session)
		return nil, false, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_OPERATION_FAILED_HOSPITAL))
	}

	// Determine next node
	nextNodeID := selectedChoice.NextNodeID
	fmt.Printf("[MakeChoice] Choice NextNodeID: %d\n", nextNodeID)
	
	if nextNodeID == 0 {
		fmt.Printf("[MakeChoice] NextNodeID is 0, calculating final operation success/failure\n")
		// Calculate final operation success based on stat checks (70%) + luck (30%)
		finalOperationSuccess := CalculateChoiceSuccess(db, &user, selectedChoice.SpecialOperationChoice)
		if finalOperationSuccess {
			nextNodeID = constants.NODE_ID_END_SUCCESS
			fmt.Printf("[MakeChoice] Final operation success! Moving to END_SUCCESS node\n")
		} else {
			nextNodeID = constants.NODE_ID_END_FAILURE
			fmt.Printf("[MakeChoice] Final operation failure! Moving to END_FAILURE node\n")
		}
	} else {
		fmt.Printf("[MakeChoice] NextNodeID is %d, continuing to next node\n", nextNodeID)
	}

	// Move to next node or complete normally
	if nextNodeID == constants.NODE_ID_END_SUCCESS || nextNodeID == constants.NODE_ID_END_FAILURE {
		fmt.Printf("[MakeChoice] Operation completed with result: %d\n", nextNodeID)
		// Operation completed
		session.IsCompleted = true
		session.CurrentNodeID = nextNodeID
		
		// Subtract 1 from available special runs since operation is completed (only if > 0 to prevent underflow)
		if err := db.Model(&models.UserTimeout{}).Where("user_id = ? AND available_special_runs > 0", user.ID).UpdateColumn("available_special_runs", gorm.Expr("available_special_runs - 1")).Error; err != nil {
			fmt.Printf("[MakeChoice] Warning: Failed to update available special runs: %v\n", err)
		}
		
		// Apply outcome modifier based on success/failure
		if nextNodeID == constants.NODE_ID_END_SUCCESS {
			ApplyOutcomeModifierToEffects(&sessionEffects, constants.OUTCOME_SUCCESS)
		} else {
			ApplyOutcomeModifierToEffects(&sessionEffects, constants.OUTCOME_FAILURE)
		}
		
		// Save modified session effects to database for frontend display
		if err := db.Save(&sessionEffects).Error; err != nil {
			fmt.Printf("[MakeChoice] Warning: Failed to save modified session effects: %v\n", err)
		}
		
		// Apply final effects to user (no prison/hospital since we already checked)
		if err := ApplySessionEffectsToUser(db, &user, &sessionEffects, false, false); err != nil {
			return nil, false, err
		}
		
		// Create end node in database for consistency
		var injectedNames []string
		if err := json.Unmarshal([]byte(session.InjectedPlayerNames), &injectedNames); err != nil {
			injectedNames = constants.DefaultPlayerNames
		}
		
		var endNodeTitle, endNodeText string
		if nextNodeID == constants.NODE_ID_END_SUCCESS {
			endNodeTitle = "Mission Successful"
			endNodeText = "Operation successful" // Will be localized in controller
		} else {
			endNodeTitle = "Mission Failed"
			endNodeText = "Operation failed" // Will be localized in controller
		}
		
		endNode := models.UserSpecialRunSessionNode{
			SessionID: session.ID,
			NodeID:    nextNodeID,
			Title:     endNodeTitle,
			StoryText: endNodeText,
			IsEndNode: true,
		}
		
		db.Create(&endNode) // Don't fail the whole operation if this fails
		
	} else {
		fmt.Printf("[MakeChoice] Moving to next node: %d\n", nextNodeID)
		// Move to next node - generate and save the next node content
		session.CurrentNodeID = nextNodeID
		
		// Get injected names for the session
		var injectedNames []string
		if err := json.Unmarshal([]byte(session.InjectedPlayerNames), &injectedNames); err != nil {
			injectedNames = constants.DefaultPlayerNames
		}
		
		// Determine story progression based on node sequence
		nodeSequence := getNodeSequence(session.Difficulty, nextNodeID)
		storyPhase := determineStoryPhase(nodeSequence)
		
		// Get original operation context from the first session node to maintain coherence
		var startNode models.UserSpecialRunSessionNode
		db.Where("session_id = ? AND node_id = ?", session.ID, constants.NODE_ID_START).First(&startNode)
		
		// Extract context from start node or generate if not found
		var context *OperationContext
		if startNode.ID != 0 {
			// Extract location and other context from start story text
			context = extractContextFromStartStory(startNode.StoryText, session.Difficulty)
		} else {
			// Fallback: generate new context based on session name
			context = deriveContextFromSessionName(session.Name, session.Difficulty)
		}
		
		// Generate coherent next node based on story progression
		nextNode := GenerateProgressiveStoryNode(storyPhase, context, injectedNames, nodeSequence)
		
		sessionNode := models.UserSpecialRunSessionNode{
			SessionID: session.ID,
			NodeID:    nextNodeID,
			Title:     nextNode.Title,
			StoryText: nextNode.StoryText,
			IsEndNode: nextNode.IsEndNode,
		}
		
		if err := db.Create(&sessionNode).Error; err != nil {
			fmt.Printf("Error creating session node: %v\n", err)
			return nil, false, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_CREATE_NODE_FAILED))
		}
		
		fmt.Printf("[MakeChoice] Created next node: %s (ID: %d)\n", nextNode.Title, nextNodeID)
		
		// Generate choices for the next node if it's not an end node
		if !nextNode.IsEndNode {
			fmt.Printf("[MakeChoice] Generating choices for next node\n")
			statMultiplier, rewardMultiplier, _ := GetDifficultyMultipliers(session.Difficulty)
			choices := GenerateChoicesWithDynamicStats(db, storyPhase, &user, statMultiplier, rewardMultiplier, nextNodeID, session.Difficulty)
			fmt.Printf("[MakeChoice] Generated %d choices for next node\n", len(choices))
			
			for _, choice := range choices {
				// Marshal arrays to JSON
				effectTypesJSON, _ := json.Marshal(choice.EffectTypes)
				effectValuesJSON, _ := json.Marshal(choice.EffectValues)
				bonusTypesJSON, _ := json.Marshal(choice.StatCheckBonusTypes)
				bonusValuesJSON, _ := json.Marshal(choice.StatCheckBonusValues)
				
				sessionChoice := models.UserSpecialRunSessionChoice{
					SessionID:           session.ID,
					NodeID:              nextNodeID,
					ChoiceID:            choice.ChoiceID,
					ChoiceText:          choice.ChoiceText,
					NextNodeID:          choice.NextNodeID,
					RequiredStrength:    choice.RequiredStrength,
					RequiredDexterity:   choice.RequiredDexterity,
					RequiredIntelligence: choice.RequiredIntelligence,
					RequiredCharisma:    choice.RequiredCharisma,
					RequiredLevel:       choice.RequiredLevel,
					RequiredMoney:       choice.RequiredMoney,
					RequiredDamage:      choice.RequiredDamage,
					RequiredDefence:     choice.RequiredDefence,
					RiskLevel:           choice.RiskLevel,
					FlavorText:          choice.FlavorText,
					EffectTypes:         datatypes.JSON(effectTypesJSON),
					EffectValues:        datatypes.JSON(effectValuesJSON),
					StatCheckBonusTypes: datatypes.JSON(bonusTypesJSON),
					StatCheckBonusValues: datatypes.JSON(bonusValuesJSON),
				}
				
				if err := db.Create(&sessionChoice).Error; err != nil {
					return nil, false, errors.New(strconv.Itoa(constants.SPECIAL_RUN_ERROR_CREATE_CHOICES_FAILED))
				}
			}
		}
	}

	// Save session
	if err := db.Save(session).Error; err != nil {
		fmt.Printf("[MakeChoice] Failed to save session: %v\n", err)
		return nil, false, err
	}
	
	fmt.Printf("[MakeChoice] Session saved - IsCompleted: %t, CurrentNodeID: %d\n", 
		session.IsCompleted, session.CurrentNodeID)

	// If completed, return final node and individual choice success
	if session.IsCompleted {
		fmt.Printf("[MakeChoice] Returning final node\n")
		finalNode, err := GetCurrentNode(db, session)
		return finalNode, individualChoiceSuccess, err
	}

	fmt.Printf("[MakeChoice] Returning next node\n")
	nextNode, err := GetCurrentNode(db, session)
	return nextNode, individualChoiceSuccess, err
}

// CheckStatRequirements checks if user meets all stat requirements for a choice
func CheckStatRequirements(user *models.User, choice *models.SpecialOperationChoice) bool {
	if choice.RequiredStrength > 0 && user.Strength < float64(choice.RequiredStrength) {
		return false
	}
	if choice.RequiredDexterity > 0 && user.Dexterity < float64(choice.RequiredDexterity) {
		return false
	}
	if choice.RequiredIntelligence > 0 && user.Intelligence < float64(choice.RequiredIntelligence) {
		return false
	}
	if choice.RequiredCharisma > 0 && user.Charisma < float64(choice.RequiredCharisma) {
		return false
	}
	if choice.RequiredLevel > 0 && user.Level < choice.RequiredLevel {
		return false
	}
	if choice.RequiredMoney > 0 && user.Money < float64(choice.RequiredMoney) {
		return false
	}
	if choice.RequiredDamage > 0 {
		totalDamage := CalculateUserTotalDamage(user)
		if totalDamage < choice.RequiredDamage {
			return false
		}
	}
	if choice.RequiredDefence > 0 {
		totalDefence := CalculateUserTotalDefence(user)
		if totalDefence < choice.RequiredDefence {
			return false
		}
	}
	return true
}

// CalculateStatRequirementRatio calculates how well a user meets stat requirements
// Returns a ratio from 0.0 to 1.3 (capped at 130% for bonus calculation)
func CalculateStatRequirementRatio(user *models.User, choice *models.SpecialOperationChoice) float64 {
	var totalRatio float64
	var statChecks int
	
	// Check each stat requirement and calculate ratio
	if choice.RequiredStrength > 0 {
		statChecks++
		ratio := user.Strength / float64(choice.RequiredStrength)
		totalRatio += math.Min(ratio, 1.3) // Cap at 130%
	}
	
	if choice.RequiredDexterity > 0 {
		statChecks++
		ratio := user.Dexterity / float64(choice.RequiredDexterity)
		totalRatio += math.Min(ratio, 1.3)
	}
	
	if choice.RequiredIntelligence > 0 {
		statChecks++
		ratio := user.Intelligence / float64(choice.RequiredIntelligence)
		totalRatio += math.Min(ratio, 1.3)
	}
	
	if choice.RequiredCharisma > 0 {
		statChecks++
		ratio := user.Charisma / float64(choice.RequiredCharisma)
		totalRatio += math.Min(ratio, 1.3)
	}
	
	if choice.RequiredDamage > 0 {
		statChecks++
		totalDamage := CalculateUserTotalDamage(user)
		ratio := float64(totalDamage) / float64(choice.RequiredDamage)
		totalRatio += math.Min(ratio, 1.3)
	}
	
	if choice.RequiredDefence > 0 {
		statChecks++
		totalDefence := CalculateUserTotalDefence(user)
		ratio := float64(totalDefence) / float64(choice.RequiredDefence)
		totalRatio += math.Min(ratio, 1.3)
	}
	
	// If no stat requirements, return 1.0 (100%)
	if statChecks == 0 {
		return 1.0
	}
	
	// Return average ratio across all checked stats
	return totalRatio / float64(statChecks)
}

// CalculateChoiceSuccess calculates success based on stat checks (70%) + luck (30%)
func CalculateChoiceSuccess(db *gorm.DB, user *models.User, choice *models.SpecialOperationChoice) bool {
	// 30% luck component
	luckComponent := rand.Float64()
	
	// 70% skill component - calculate how well user meets stat requirements
	skillComponent := float64(0)
	statChecks := 0
	
	// Check each stat requirement
	if choice.RequiredStrength > 0 {
		statChecks++
		ratio := user.Strength / float64(choice.RequiredStrength)
		skillComponent += math.Min(ratio, 1.3) // Cap at 130% (more realistic for dynamic system)
	}
	
	if choice.RequiredDexterity > 0 {
		statChecks++
		ratio := user.Dexterity / float64(choice.RequiredDexterity)
		skillComponent += math.Min(ratio, 1.3)
	}
	
	if choice.RequiredIntelligence > 0 {
		statChecks++
		ratio := user.Intelligence / float64(choice.RequiredIntelligence)
		skillComponent += math.Min(ratio, 1.3)
	}
	
	if choice.RequiredCharisma > 0 {
		statChecks++
		ratio := user.Charisma / float64(choice.RequiredCharisma)
		skillComponent += math.Min(ratio, 1.3)
	}
	
	if choice.RequiredDamage > 0 {
		statChecks++
		// Calculate damage using best available equipment (anti-exploit)
		totalDamage := CalculateUserBestDamage(db, user)
		ratio := totalDamage / float64(choice.RequiredDamage)
		skillComponent += math.Min(ratio, 1.3)
	}
	
	if choice.RequiredDefence > 0 {
		statChecks++
		// Calculate defence using best available equipment (anti-exploit)
		totalDefence := CalculateUserBestDefence(db, user)
		ratio := totalDefence / float64(choice.RequiredDefence)
		skillComponent += math.Min(ratio, 1.3)
	}
	
	// If no stat requirements, fall back to default success rate
	if statChecks == 0 {
		return rand.Float64() < constants.DEFAULT_SUCCESS_RATE
	}
	
	// Average the skill component across all checked stats
	skillComponent = skillComponent / float64(statChecks)
	
	// Calculate final success chance: 30% luck + 70% skill
	finalSuccessChance := (constants.LUCK_WEIGHT * luckComponent) + (constants.SKILL_WEIGHT * skillComponent)
	
	// Cap at 90% maximum success rate
	finalSuccessChance = math.Min(finalSuccessChance, 0.9)
	
	// Roll for success
	return rand.Float64() < finalSuccessChance
}

// ApplyEffectsToSessionEffects applies effects to session effects structure
// CalculateAndApplyChoiceRewards calculates rewards based on choice and applies them to session effects
func CalculateAndApplyChoiceRewards(sessionEffects *models.UserSpecialRunSessionEffect, user *models.User, difficulty uint8, category uint8, riskLevel uint8) {
	// Get multipliers
	_, rewardMultiplier, _ := GetDifficultyMultipliers(difficulty)
	levelMultiplier := 1.0 + (float64(user.Level) * constants.LEVEL_REWARD_MULTIPLIER)
	
	// Calculate base rewards using constants
	baseExperience := constants.BASE_CHOICE_EXPERIENCE
	baseMoney := constants.BASE_CHOICE_MONEY
	baseStatGain := constants.BASE_CHOICE_STAT_GAIN
	baseShadowCoin := constants.BASE_CHOICE_SHADOW_COIN
	
	// Risk level affects rewards (higher risk = higher reward)
	riskMultiplier := 1.0 + (float64(riskLevel-1) * constants.RISK_REWARD_MULTIPLIER)
	
	// Apply base multipliers (level, difficulty, risk) to all rewards
	finalExperience := baseExperience * rewardMultiplier * levelMultiplier * riskMultiplier
	finalMoney := baseMoney * rewardMultiplier * levelMultiplier * riskMultiplier
	finalStatGain := baseStatGain * levelMultiplier * riskMultiplier
	finalShadowCoin := baseShadowCoin * rewardMultiplier * levelMultiplier * riskMultiplier
	
	// Apply category-specific bonuses (+50% only to the category's focus)
	switch category {
	case models.CATEGORY_TRAINING:
		// Training: +50% stats only
		finalStatGain *= constants.TRAINING_STAT_BONUS
	case models.CATEGORY_HEIST:
		// Heist: +50% money and shadow coin only
		finalMoney *= constants.HEIST_MONEY_BONUS
		finalShadowCoin *= constants.HEIST_SHADOW_COIN_BONUS
	case models.CATEGORY_RAID:
		// Raid: +50% experience only (items bonus will be added later)
		finalExperience *= constants.RAID_EXPERIENCE_BONUS
	}
	
	// Get risk chances based on risk level and add them
	prisonChance, hospitalChance := GetRiskChances(riskLevel)
	
	// Cap shadow coin at operation maximum (check current + new)
	maxAllowedShadowCoin := float64(constants.MAX_SHADOW_COIN_PER_OPERATION) - float64(sessionEffects.GainedShadowCoin)
	if finalShadowCoin > maxAllowedShadowCoin && maxAllowedShadowCoin > 0 {
		finalShadowCoin = maxAllowedShadowCoin
	} else if maxAllowedShadowCoin <= 0 {
		finalShadowCoin = 0 // Already at max
	}
	
	// Create effect arrays to use with ApplyEffectsToSessionEffects (including risks)
	effectTypes := []uint8{models.EFFECT_EXPERIENCE, models.EFFECT_MONEY, models.EFFECT_SHADOW_COIN, models.EFFECT_PRISON_CHANCE, models.EFFECT_HOSPITAL_CHANCE}
	effectValues := []float64{finalExperience, finalMoney, finalShadowCoin, prisonChance, hospitalChance}
	
	// Apply the main rewards and risks
	ApplyEffectsToSessionEffects(sessionEffects, effectTypes, effectValues)
	
	// Apply stat gain randomly (for variety)
	statTypes := []uint8{models.EFFECT_STRENGTH, models.EFFECT_DEXTERITY, models.EFFECT_INTELLIGENCE, models.EFFECT_CHARISMA}
	chosenStatType := statTypes[rand.Intn(len(statTypes))]
	
	statEffectTypes := []uint8{chosenStatType}
	statEffectValues := []float64{finalStatGain}
	
	ApplyEffectsToSessionEffects(sessionEffects, statEffectTypes, statEffectValues)
	
	statNames := map[uint8]string{
		models.EFFECT_STRENGTH:     "strength",
		models.EFFECT_DEXTERITY:    "dexterity", 
		models.EFFECT_INTELLIGENCE: "intelligence",
		models.EFFECT_CHARISMA:     "charisma",
	}
	
	fmt.Printf("[CalculateAndApplyChoiceRewards] Applied rewards - Exp: %.1f, Money: %.1f, ShadowCoin: %.1f, %s: %.1f (FINAL AMOUNT)\n", 
		finalExperience, finalMoney, finalShadowCoin, statNames[chosenStatType], finalStatGain)
	fmt.Printf("[CalculateAndApplyChoiceRewards] Applied risks - Prison: %.2f%%, Hospital: %.2f%%\n", 
		prisonChance, hospitalChance)
	fmt.Printf("[CalculateAndApplyChoiceRewards] Multipliers - Level: %.2f, Reward: %.2f, Risk: %.2f, Category: %d\n", 
		levelMultiplier, rewardMultiplier, riskMultiplier, category)
	
	// Process item drops (separate from other rewards)
	fmt.Printf("[CalculateAndApplyChoiceRewards] Processing item drops...\n")
	// Note: We pass the database connection through a global or session context
	// For now, we'll add this as a separate call in MakeChoice function
}

// ApplyOutcomeModifierToEffects applies success/failure modifiers to rewards
func ApplyOutcomeModifierToEffects(effects *models.UserSpecialRunSessionEffect, outcomeType string) {
	var multiplier float64
	
	switch outcomeType {
	case constants.OUTCOME_SUCCESS:
		multiplier = constants.SUCCESS_BONUS_MULTIPLIER
		fmt.Printf("[ApplyOutcomeModifier] Applying SUCCESS bonus: %.1fx rewards\n", multiplier)
	case constants.OUTCOME_FAILURE, constants.OUTCOME_PRISON, constants.OUTCOME_HOSPITAL:
		multiplier = constants.FAILURE_PENALTY_MULTIPLIER  
		fmt.Printf("[ApplyOutcomeModifier] Applying FAILURE penalty: %.1fx rewards\n", multiplier)
	default:
		fmt.Printf("[ApplyOutcomeModifier] Unknown outcome type: %s, no modifier applied\n", outcomeType)
		return
	}
	
	// Apply multiplier to all rewards (but not to risks/damage)
	originalExp := effects.GainedExperience
	originalMoney := effects.GainedMoney
	originalShadowCoin := effects.GainedShadowCoin
	originalStr := effects.GainedStrength
	originalDex := effects.GainedDexterity
	originalInt := effects.GainedIntelligence
	originalCha := effects.GainedCharisma
	
	effects.GainedExperience = uint(float64(effects.GainedExperience) * multiplier)
	effects.GainedMoney = int(float64(effects.GainedMoney) * multiplier)
	effects.GainedShadowCoin = uint8(float64(effects.GainedShadowCoin) * multiplier)
	effects.GainedStrength = effects.GainedStrength * multiplier
	effects.GainedDexterity = effects.GainedDexterity * multiplier
	effects.GainedIntelligence = effects.GainedIntelligence * multiplier
	effects.GainedCharisma = effects.GainedCharisma * multiplier
	
	// Apply completion bonus/penalty to item drops
	if len(effects.DroppedItems) > 0 {
		var droppedItems []models.DroppedItem
		if err := json.Unmarshal(effects.DroppedItems, &droppedItems); err == nil {
			originalItemCount := len(droppedItems)
			
			// Check for lucky save on failure (20% chance to keep full amounts)
			luckySave := false
			if outcomeType == constants.OUTCOME_FAILURE || outcomeType == constants.OUTCOME_PRISON || outcomeType == constants.OUTCOME_HOSPITAL {
				luckySaveRoll := rand.Float64()
				if luckySaveRoll < 0.2 { // 20% chance
					luckySave = true
					fmt.Printf("[ApplyOutcomeModifier] Lucky save! Items kept at full amount despite failure (roll: %.2f%%)\n", luckySaveRoll*100)
				}
			}
			
			// Apply multiplier to item quantities
			for i := range droppedItems {
				originalAmount := droppedItems[i].Amount
				var newAmount uint
				
				if luckySave {
					// Lucky save: keep full amounts even on failure
					newAmount = originalAmount
				} else {
					// Normal outcome: apply multiplier
					newAmount = uint(float64(droppedItems[i].Amount) * multiplier)
					
					// Ensure minimum 1 for success, but allow 0 for failures (item lost)
					if outcomeType == constants.OUTCOME_SUCCESS && newAmount < 1 {
						newAmount = 1
					}
				}
				
				droppedItems[i].Amount = newAmount
				fmt.Printf("[ApplyOutcomeModifier] Item drop %d: Amount %d→%d%s\n", i+1, originalAmount, newAmount, 
					map[bool]string{true: " (lucky save!)", false: ""}[luckySave])
			}
			
			// Remove items with 0 amount (lost due to failure)
			var finalItems []models.DroppedItem
			for _, item := range droppedItems {
				if item.Amount > 0 {
					finalItems = append(finalItems, item)
				}
			}
			
			// Update the stored dropped items
			if updatedJSON, err := json.Marshal(finalItems); err == nil {
				effects.DroppedItems = datatypes.JSON(updatedJSON)
				fmt.Printf("[ApplyOutcomeModifier] Item drops: %d→%d items after %s outcome\n", 
					originalItemCount, len(finalItems), outcomeType)
			}
		}
	}
	
	fmt.Printf("[ApplyOutcomeModifier] Outcome: %s - Experience: %d→%d, Money: %d→%d, ShadowCoin: %d→%d\n",
		outcomeType, originalExp, effects.GainedExperience, originalMoney, effects.GainedMoney, 
		originalShadowCoin, effects.GainedShadowCoin)
	fmt.Printf("[ApplyOutcomeModifier] Stats - STR: %.1f→%.1f, DEX: %.1f→%.1f, INT: %.1f→%.1f, CHA: %.1f→%.1f\n",
		originalStr, effects.GainedStrength, originalDex, effects.GainedDexterity,
		originalInt, effects.GainedIntelligence, originalCha, effects.GainedCharisma)
}

func ApplyEffectsToSessionEffects(sessionEffects *models.UserSpecialRunSessionEffect, effectTypes []uint8, effectValues []float64) {
	for i, effectType := range effectTypes {
		if i >= len(effectValues) {
			break // Safety check
		}
		
		value := effectValues[i]
		
		switch effectType {
		case models.EFFECT_PRISON_CHANCE:
			sessionEffects.PrisonChance += value
			// Cap prison chance at maximum limit
			if sessionEffects.PrisonChance > constants.MAX_PRISON_CHANCE_CAP {
				sessionEffects.PrisonChance = constants.MAX_PRISON_CHANCE_CAP
			}
		case models.EFFECT_HOSPITAL_CHANCE:
			sessionEffects.HospitalChance += value
			// Cap hospital chance at maximum limit
			if sessionEffects.HospitalChance > constants.MAX_HOSPITAL_CHANCE_CAP {
				sessionEffects.HospitalChance = constants.MAX_HOSPITAL_CHANCE_CAP
			}
		case models.EFFECT_DAMAGE:
			sessionEffects.TakenDamage += uint(value)
		case models.EFFECT_EXPERIENCE:
			sessionEffects.GainedExperience += uint(value)
		case models.EFFECT_STRENGTH:
			sessionEffects.GainedStrength += value
		case models.EFFECT_DEXTERITY:
			sessionEffects.GainedDexterity += value
		case models.EFFECT_INTELLIGENCE:
			sessionEffects.GainedIntelligence += value
		case models.EFFECT_CHARISMA:
			sessionEffects.GainedCharisma += value
		case models.EFFECT_MONEY:
			sessionEffects.GainedMoney += int(value)
		case models.EFFECT_SHADOW_COIN:
			sessionEffects.GainedShadowCoin += uint8(value)
		case models.EFFECT_ITEM_DROP:
			// Item drops are handled separately in ProcessItemDrops function
			// This effect type is used as a flag to indicate item drop should be attempted
		}
	}
}

// ApplySessionEffectsToUser applies accumulated effects to the user (category bonuses already applied in CalculateAndApplyChoiceRewards)
func ApplySessionEffectsToUser(db *gorm.DB, user *models.User, effects *models.UserSpecialRunSessionEffect, checkPrison bool, checkHospital bool) error {
	// Category bonuses are already applied in CalculateAndApplyChoiceRewards, so just apply effects directly
	return applyEffectsWithoutCategoryBonus(db, user, effects)
}

// applyEffectsWithoutCategoryBonus handles the actual effect application
func applyEffectsWithoutCategoryBonus(db *gorm.DB, user *models.User, effects *models.UserSpecialRunSessionEffect) error {
	// Apply stat gains
	user.Strength += effects.GainedStrength
	user.Dexterity += effects.GainedDexterity
	user.Intelligence += effects.GainedIntelligence
	user.Charisma += effects.GainedCharisma
	
	// Apply experience (with level-up handling), money, and shadow coin
	AddExperienceToUser(user, float64(effects.GainedExperience), db)
	AddMoneyToUser(user, float64(effects.GainedMoney), db)
	user.ShadowCoin += float64(effects.GainedShadowCoin)
	
	// Apply damage (reduce health)
	if effects.TakenDamage > 0 {
		if user.Health > float64(effects.TakenDamage) {
			user.Health -= float64(effects.TakenDamage)
		} else {
			user.Health = 1 // Don't let health go to 0
		}
	}
	
	// Apply item drops with completion bonuses already applied
	if len(effects.DroppedItems) > 0 {
		var droppedItems []models.DroppedItem
		if err := json.Unmarshal(effects.DroppedItems, &droppedItems); err == nil {
			fmt.Printf("[applyEffectsWithoutCategoryBonus] Processing %d item drops with completion bonuses\n", len(droppedItems))
			
			// Track if we need to update the DroppedItems JSON with actual item IDs
			needsUpdate := false
			
			for i, droppedItem := range droppedItems {
				fmt.Printf("[applyEffectsWithoutCategoryBonus] Processing drop %d: ID=%d, Type=%d, Amount=%d\n", 
					i+1, droppedItem.ItemID, droppedItem.ItemType, droppedItem.Amount)
				
				if droppedItem.Amount > 0 {
					switch droppedItem.ItemType {
					case constants.ITEM_TYPE_WEAPON, constants.ITEM_TYPE_ARMOR, constants.ITEM_TYPE_HELMET:
						// Generate weapons/armor with quality based on session performance
						var baseItemID uint
						for j := 0; j < int(droppedItem.Amount); j++ {
							// Calculate quality based on session performance
							quality := CalculateItemQualityFromSessionPerformance(effects, user)
							itemLevel := user.Level // Use user's current level
							
							generatedItem, err := GenerateItemWithQualityAndType(db, user.ID, itemLevel, quality, droppedItem.ItemType)
							if err != nil {
								fmt.Printf("[applyEffectsWithoutCategoryBonus] Warning: Failed to generate item: %v\n", err)
								continue
							}
							
							if err := db.Create(generatedItem).Error; err != nil {
								fmt.Printf("[applyEffectsWithoutCategoryBonus] Warning: Failed to save item: %v\n", err)
								continue
							}
							
							// Get the base item ID from the item list (not the unique generated item ID)
							// Use safe type assertions to prevent panic
							if weapon, ok := generatedItem.(*models.UserWeaponItem); ok {
								baseItemID = uint(weapon.ItemID) // This is the base item ID from constants
								fmt.Printf("[applyEffectsWithoutCategoryBonus] Added weapon item ID %d (base item ID %d, quality %d) to user inventory\n", 
									weapon.ID, weapon.ItemID, quality)
							} else if armor, ok := generatedItem.(*models.UserArmorItem); ok {
								baseItemID = uint(armor.ItemID) // This is the base item ID from constants
								fmt.Printf("[applyEffectsWithoutCategoryBonus] Added armor item ID %d (base item ID %d, quality %d) to user inventory\n", 
									armor.ID, armor.ItemID, quality)
							} else if helmet, ok := generatedItem.(*models.UserHelmetItem); ok {
								baseItemID = uint(helmet.ItemID) // This is the base item ID from constants
								fmt.Printf("[applyEffectsWithoutCategoryBonus] Added helmet item ID %d (base item ID %d, quality %d) to user inventory\n", 
									helmet.ID, helmet.ItemID, quality)
							} else {
								fmt.Printf("[applyEffectsWithoutCategoryBonus] Warning: Generated item type assertion failed for item type %d\n", droppedItem.ItemType)
							}
						}
						
						// Update the dropped item with the base item ID from the item list
						if baseItemID > 0 {
							droppedItems[i].ItemID = baseItemID
							needsUpdate = true
							fmt.Printf("[applyEffectsWithoutCategoryBonus] Updated drop %d with base item ID %d\n", i+1, baseItemID)
						}
						
					case constants.ITEM_TYPE_CONSUMABLE, constants.ITEM_TYPE_GOODS, constants.ITEM_TYPE_MATERIAL:
						// For stackable items, use AddDefaultItemToUser
						err := AddDefaultItemToUser(db, user.ID, user.Lang, droppedItem.ItemType, uint16(droppedItem.ItemID), uint16(droppedItem.Amount))
						if err != nil {
							fmt.Printf("[applyEffectsWithoutCategoryBonus] Warning: Failed to add item %d (type %d, amount %d): %v\n", 
								droppedItem.ItemID, droppedItem.ItemType, droppedItem.Amount, err)
						} else {
							fmt.Printf("[applyEffectsWithoutCategoryBonus] Added item %d (type %d, amount %d) to user inventory\n", 
								droppedItem.ItemID, droppedItem.ItemType, droppedItem.Amount)
						}
						
					default:
						fmt.Printf("[applyEffectsWithoutCategoryBonus] Warning: Unknown item type %d for item %d\n", droppedItem.ItemType, droppedItem.ItemID)
					}
				}
			}
			
			// Update the DroppedItems JSON with actual item IDs if needed
			if needsUpdate {
				if updatedJSON, err := json.Marshal(droppedItems); err == nil {
					effects.DroppedItems = updatedJSON
					if err := db.Save(effects).Error; err != nil {
						fmt.Printf("[applyEffectsWithoutCategoryBonus] Warning: Failed to update DroppedItems JSON: %v\n", err)
					} else {
						fmt.Printf("[applyEffectsWithoutCategoryBonus] Updated DroppedItems JSON with actual item IDs\n")
					}
				}
			}
		}
	}
	
	// Save user
	return db.Save(user).Error
}

// GetRandomPlayerNames gets random active player names for story injection
func GetRandomPlayerNames(db *gorm.DB, count int) ([]string, error) {
	fmt.Printf("[GetRandomPlayerNames] Fetching %d random player names from last 7 days\n", count)
	var users []models.User
	
	// Get active REAL players from last 7 days (exclude bots and system user)
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	
	err := db.Where("role = ? AND last_activity > ? AND name != '' AND name != 'System'", constants.ROLE_USER, sevenDaysAgo).
		Order("RAND()").
		Limit(count).
		Select("name").
		Find(&users).Error
	
	if err != nil {
		fmt.Printf("[GetRandomPlayerNames] Database query failed: %v\n", err)
		return nil, err
	}

	// Create a map to track used names and avoid duplicates
	usedNames := make(map[string]bool)
	var names []string

	// Add real player names first
	for _, user := range users {
		if !usedNames[user.Name] {
			names = append(names, user.Name)
			usedNames[user.Name] = true
		}
	}

	fmt.Printf("[GetRandomPlayerNames] Found %d active real players: %v\n", len(names), names)
	
	// If no active players found, use default names
	if len(names) < 1 {
		fmt.Printf("[GetRandomPlayerNames] No active players found, using default names\n")
		return getDefaultPlayerNames(count), nil
	}
	
	// If we found some users but not enough, pad with default names
	if len(names) < count {
		// Get shuffled default names
		defaultNames := getDefaultPlayerNames(count)
		
		// Add default names while avoiding duplicates
		for _, name := range defaultNames {
			if len(names) >= count {
				break
			}
			if !usedNames[name] {
				names = append(names, name)
				usedNames[name] = true
			}
		}
	}
	
	return names, nil
}

// getDefaultPlayerNames returns a random selection of default player names
func getDefaultPlayerNames(count int) []string {
	// Create a copy of the default names slice to shuffle
	names := make([]string, len(constants.DefaultPlayerNames))
	copy(names, constants.DefaultPlayerNames)
	
	// Shuffle the names
	rand.Shuffle(len(names), func(i, j int) {
		names[i], names[j] = names[j], names[i]
	})
	
	// Return requested number of names (or all if count > len)
	if count >= len(names) {
		return names
	}
	return names[:count]
}

// InjectPlayerNamesIntoText replaces placeholders with real player names
func InjectPlayerNamesIntoText(text string, playerNames []string) string {
	result := text
	
	// Replace placeholders like {PLAYER_1}, {PLAYER_2}, etc.
	for i, name := range playerNames {
		placeholder := fmt.Sprintf("{PLAYER_%d}", i+1)
		result = strings.ReplaceAll(result, placeholder, name)
	}
	
	// Replace generic {PLAYER} with first name
	if len(playerNames) > 0 {
		result = strings.ReplaceAll(result, "{PLAYER}", playerNames[0])
	}
	
	return result
}

// GetUserActiveSession gets user's current active session if any
func GetUserActiveSession(db *gorm.DB, userID uint) (*models.UserSpecialRunSession, error) {
	fmt.Printf("[GetUserActiveSession] Looking for active session for user %d\n", userID)
	var session models.UserSpecialRunSession
	err := db.Where("user_id = ? AND is_completed = false", userID).First(&session).Error
	if err != nil {
		fmt.Printf("[GetUserActiveSession] No active session found: %v\n", err)
		return nil, err
	}
	fmt.Printf("[GetUserActiveSession] Found active session: ID=%d, CurrentNodeID=%d, IsCompleted=%t\n", 
		session.ID, session.CurrentNodeID, session.IsCompleted)
	return &session, nil
}

// CancelActiveSession cancels user's active session (admin function or timeout)
func CancelActiveSession(db *gorm.DB, userID uint) error {
	return db.Model(&models.UserSpecialRunSession{}).
		Where("user_id = ? AND is_completed = false", userID).
		Update("is_completed", true).Error
}

// GetDailyUsageCount is deprecated - use AvailableSpecialRuns from UserTimeout instead
// func GetDailyUsageCount(db *gorm.DB, userID uint) (int64, error) {
//	 This function has been replaced by checking AvailableSpecialRuns in UserTimeout model
// }

// CanUserStartOperation checks if user can start a new operation (daily limit, etc.)
func CanUserStartOperation(db *gorm.DB, userID uint) (bool, string) {
	fmt.Printf("[CanUserStartOperation] Checking if user %d can start operation\n", userID)
	
	// Check if user has active session
	_, err := GetUserActiveSession(db, userID)
	if err == nil {
		fmt.Printf("[CanUserStartOperation] User %d already has active session\n", userID)
		return false, strconv.Itoa(constants.SPECIAL_RUN_ERROR_ALREADY_ACTIVE_SESSION)
	}
	fmt.Printf("[CanUserStartOperation] User %d has no active session\n", userID)

	// Check available special runs from user timeout
	var userTimeout models.UserTimeout
	if err := db.Where("user_id = ?", userID).First(&userTimeout).Error; err != nil {
		fmt.Printf("[CanUserStartOperation] User %d timeout record not found: %v\n", userID, err)
		return false, strconv.Itoa(constants.SPECIAL_RUN_ERROR_CREATE_SESSION_FAILED) // Generic internal error
	}

	fmt.Printf("[CanUserStartOperation] User %d has %d available special runs\n", userID, userTimeout.AvailableSpecialRuns)
	if userTimeout.AvailableSpecialRuns <= 0 {
		fmt.Printf("[CanUserStartOperation] User %d has no available runs (daily limit reached)\n", userID)
		return false, strconv.Itoa(constants.SPECIAL_RUN_ERROR_DAILY_LIMIT_REACHED)
	}

	fmt.Printf("[CanUserStartOperation] User %d validation passed\n", userID)
	return true, ""
}

// Helper functions for damage/defense calculation
// CalculateUserTotalDamage is deprecated - use CalculateDamage from fight_helpers instead
// This function doesn't account for equipped items and inventory optimization
func CalculateUserTotalDamage(user *models.User) uint {
	// DEPRECATED: Use fight_helpers.CalculateDamage instead for accurate damage calculation
	// This basic calculation doesn't consider equipped weapons or best available items
	baseDamage := uint(user.Strength * 0.5)
	return baseDamage
}

// CalculateUserTotalDefence is deprecated - use CalculateDefence from fight_helpers instead  
// This function doesn't account for equipped items and inventory optimization
func CalculateUserTotalDefence(user *models.User) uint {
	// DEPRECATED: Use fight_helpers.CalculateDefence instead for accurate defence calculation
	// This basic calculation doesn't consider equipped armor or best available items
	baseDefence := uint(user.Dexterity * 0.3)
	return baseDefence
}

// CalculateUserBestDamage calculates damage using equipped items or best available weapon (anti-exploit)
func CalculateUserBestDamage(db *gorm.DB, user *models.User) float64 {
	// First, check if user has equipped weapon - if so, use fight_helpers calculation
	if _, err := GetEquippedWeapon(db, user.ID); err == nil {
		// User has equipped weapon, use standard calculation
		return CalculateDamage(db, *user)
	}
	
	// No equipped weapon, find best available weapon from inventory
	var bestWeapon models.UserWeaponItem
	err := db.Where("user_id = ?", user.ID).
		Order("damage DESC").
		First(&bestWeapon).Error
		
	if err != nil {
		// No weapons in inventory, use base calculation
		return float64(user.Strength * 0.5)
	}
	
	// Get equipped armor (if any) for calculation
	armor, err := GetEquippedArmor(db, user.ID)
	if err != nil {
		// No equipped armor, use default
		armor = &models.UserArmorItem{
			Defence:    0,
			Properties: nil,
		}
	}
	
	// Calculate damage with best weapon + current armor
	baseDamage := CalculateDamageStats(*user, bestWeapon, *armor)
	
	// Apply health effect
	maxHealth := GetMaxHealth(db, user)
	healthRatio := float64(user.Health) / float64(maxHealth)
	healthDamageEffect := CalculateHealthEffectOnDamageAndDefence(healthRatio)
	
	return baseDamage * healthDamageEffect
}

// CalculateUserBestDefence calculates defence using equipped items or best available armor (anti-exploit)
func CalculateUserBestDefence(db *gorm.DB, user *models.User) float64 {
	// First, check if user has equipped armor - if so, use fight_helpers calculation
	if _, err := GetEquippedArmor(db, user.ID); err == nil {
		// User has equipped armor, use standard calculation
		return CalculateDefence(db, *user)
	}
	
	// No equipped armor, find best available armor from inventory
	var bestArmor models.UserArmorItem
	err := db.Where("user_id = ?", user.ID).
		Order("defence DESC").
		First(&bestArmor).Error
		
	if err != nil {
		// No armor in inventory, use base calculation
		return float64(user.Dexterity * 0.3)
	}
	
	// Get equipped weapon (if any) for calculation
	weapon, err := GetEquippedWeapon(db, user.ID)
	if err != nil {
		// No equipped weapon, use default
		weapon = &models.UserWeaponItem{
			Damage:     0,
			Properties: nil,
		}
	}
	
	// Calculate defence with best armor + current weapon
	baseDefence := CalculateDefenceStats(*user, *weapon, bestArmor)
	
	// Apply health effect
	maxHealth := GetMaxHealth(db, user)
	healthRatio := float64(user.Health) / float64(maxHealth)
	healthDefenceEffect := CalculateHealthEffectOnDamageAndDefence(healthRatio)
	
	return float64(baseDefence) * healthDefenceEffect
}

// Legacy function compatibility - kept for backward compatibility but converts to session effects
func ApplyEffectsToAccumulated(accumulated *models.AccumulatedEffects, effectTypes []uint8, effectValues []float64) {
	// This function is kept for backward compatibility but converts to session effects
	sessionEffects := &models.UserSpecialRunSessionEffect{
		PrisonChance:        accumulated.PrisonChance,
		HospitalChance:      accumulated.HospitalChance,
		TakenDamage:         accumulated.TakenDamage,
		GainedExperience:    accumulated.GainedExperience,
		GainedStrength:      accumulated.GainedStrength,
		GainedDexterity:     accumulated.GainedDexterity,
		GainedIntelligence:  accumulated.GainedIntelligence,
		GainedCharisma:      accumulated.GainedCharisma,
		GainedMoney:         accumulated.GainedMoney,
		GainedShadowCoin:    accumulated.GainedShadowCoin,
	}
	
	ApplyEffectsToSessionEffects(sessionEffects, effectTypes, effectValues)
	
	// Convert back
	accumulated.PrisonChance = sessionEffects.PrisonChance
	accumulated.HospitalChance = sessionEffects.HospitalChance
	accumulated.TakenDamage = sessionEffects.TakenDamage
	accumulated.GainedExperience = sessionEffects.GainedExperience
	accumulated.GainedStrength = sessionEffects.GainedStrength
	accumulated.GainedDexterity = sessionEffects.GainedDexterity
	accumulated.GainedIntelligence = sessionEffects.GainedIntelligence
	accumulated.GainedCharisma = sessionEffects.GainedCharisma
	accumulated.GainedMoney = sessionEffects.GainedMoney
	accumulated.GainedShadowCoin = sessionEffects.GainedShadowCoin
}

// Legacy function compatibility
func ApplyAccumulatedEffectsToUser(db *gorm.DB, user *models.User, effects *models.AccumulatedEffects, checkPrison bool, checkHospital bool) error {
	sessionEffects := &models.UserSpecialRunSessionEffect{
		PrisonChance:        effects.PrisonChance,
		HospitalChance:      effects.HospitalChance,
		TakenDamage:         effects.TakenDamage,
		GainedExperience:    effects.GainedExperience,
		GainedStrength:      effects.GainedStrength,
		GainedDexterity:     effects.GainedDexterity,
		GainedIntelligence:  effects.GainedIntelligence,
		GainedCharisma:      effects.GainedCharisma,
		GainedMoney:         effects.GainedMoney,
		GainedShadowCoin:    effects.GainedShadowCoin,
	}
	
	return ApplySessionEffectsToUser(db, user, sessionEffects, checkPrison, checkHospital)
}

// Legacy function compatibility
func ApplyFinalEffectsToUser(db *gorm.DB, user *models.User, effects *models.AccumulatedEffects) error {
	return ApplyAccumulatedEffectsToUser(db, user, effects, true, true)
}

// GetDifficultyMultipliers returns stat and reward multipliers for a difficulty level
func GetDifficultyMultipliers(difficulty uint8) (statMultiplier, rewardMultiplier float64, energyCost uint) {
	switch difficulty {
	case models.DIFFICULTY_SHORT: // Easy
		return constants.EASY_STAT_MULTIPLIER, constants.EASY_REWARD_MULTIPLIER, constants.EASY_ENERGY_COST
	case models.DIFFICULTY_MEDIUM: // Medium  
		return constants.MEDIUM_STAT_MULTIPLIER, constants.MEDIUM_REWARD_MULTIPLIER, constants.MEDIUM_ENERGY_COST
	case models.DIFFICULTY_LONG: // Hard
		return constants.HARD_STAT_MULTIPLIER, constants.HARD_REWARD_MULTIPLIER, constants.HARD_ENERGY_COST
	default:
		return constants.MEDIUM_STAT_MULTIPLIER, constants.MEDIUM_REWARD_MULTIPLIER, constants.MEDIUM_ENERGY_COST
	}
}

// GenerateRandomStatRequirement generates a random stat requirement based on user's stat and difficulty
func GenerateRandomStatRequirement(userStat float64, statMultiplier float64) uint {
	if userStat <= 0 {
		return 0
	}
	
	// Base requirement is user's stat * difficulty multiplier
	baseRequirement := userStat * statMultiplier
	
	// Add random variation (±20%)
	variation := baseRequirement * constants.STAT_REQUIREMENT_VARIATION
	randomFactor := (rand.Float64() * 2 - 1) // Random between -1 and 1
	finalRequirement := baseRequirement + (variation * randomFactor)
	
	// Ensure minimum of 1 if user has any stat points
	if finalRequirement < 1 && userStat > 0 {
		finalRequirement = 1
	}
	
	return uint(finalRequirement)
}

// GetRiskChances returns prison and hospital chances for a risk level
func GetRiskChances(riskLevel uint8) (prisonChance, hospitalChance float64) {
	switch riskLevel {
	case constants.RISK_LOW:
		return constants.LOW_RISK_PRISON_CHANCE, constants.LOW_RISK_HOSPITAL_CHANCE
	case constants.RISK_MEDIUM:
		return constants.MEDIUM_RISK_PRISON_CHANCE, constants.MEDIUM_RISK_HOSPITAL_CHANCE
	case constants.RISK_HIGH:
		return constants.HIGH_RISK_PRISON_CHANCE, constants.HIGH_RISK_HOSPITAL_CHANCE
	default:
		return constants.MEDIUM_RISK_PRISON_CHANCE, constants.MEDIUM_RISK_HOSPITAL_CHANCE
	}
}

// GenerateChoicesWithDynamicStats generates choices with stat requirements adapted to user's stats and difficulty
func GenerateChoicesWithDynamicStats(db *gorm.DB, nodeType string, user *models.User, statMultiplier, rewardMultiplier float64, currentNodeID uint, difficulty uint8) []ExtendedChoiceWithEffects {
	// Base choice templates for different story phases
	var choiceTemplates []ChoiceTemplate
	
	switch nodeType {
	case constants.NODE_TYPE_START:
		choiceTemplates = []ChoiceTemplate{
			{
				Text:      "Access the mainframe",
				FlavorText: "Smart approach for smart people",
				StatType:  "intelligence",
				RiskLevel: constants.RISK_LOW,
			},
			{
				Text:      "Charge straight in", 
				FlavorText: "Direct but dangerous",
				StatType:  "strength",
				RiskLevel: constants.RISK_HIGH,
			},
			{
				Text:      "Sneak through the shadows",
				FlavorText: "Silent and precise",
				StatType:  "dexterity", 
				RiskLevel: constants.RISK_MEDIUM,
			},
		}
	case "infiltration":
		choiceTemplates = []ChoiceTemplate{
			{
				Text:      "Study the patrol patterns",
				FlavorText: "Knowledge is power",
				StatType:  "intelligence",
				RiskLevel: constants.RISK_LOW,
			},
			{
				Text:      "Create a diversion",
				FlavorText: "Bold move, high risk",
				StatType:  "charisma",
				RiskLevel: constants.RISK_HIGH,
			},
			{
				Text:      "Find an alternate route",
				FlavorText: "Patience and stealth",
				StatType:  "dexterity",
				RiskLevel: constants.RISK_MEDIUM,
			},
		}
	case "action":
		choiceTemplates = []ChoiceTemplate{
			{
				Text:      "Disable the security system",
				FlavorText: "Technical expertise pays off",
				StatType:  "intelligence",
				RiskLevel: constants.RISK_MEDIUM,
			},
			{
				Text:      "Move swiftly and silently",
				FlavorText: "Grace under pressure",
				StatType:  "dexterity",
				RiskLevel: constants.RISK_LOW,
			},
			{
				Text:      "Push forward aggressively",
				FlavorText: "Sometimes force is the answer",
				StatType:  "strength",
				RiskLevel: constants.RISK_HIGH,
			},
		}
	case "conflict":
		choiceTemplates = []ChoiceTemplate{
			{
				Text:      "Talk your way out",
				FlavorText: "Words can be weapons too",
				StatType:  "charisma",
				RiskLevel: constants.RISK_LOW,
			},
			{
				Text:      "Fight your way through",
				FlavorText: "When diplomacy fails...",
				StatType:  "strength",
				RiskLevel: constants.RISK_HIGH,
			},
		}
	case "escalation":
		choiceTemplates = []ChoiceTemplate{
			{
				Text:      "Coordinate with your team",
				FlavorText: "Teamwork under fire",
				StatType:  "charisma",
				RiskLevel: constants.RISK_MEDIUM,
			},
			{
				Text:      "Make a desperate charge",
				FlavorText: "Sometimes you need to take risks",
				StatType:  "strength",
				RiskLevel: constants.RISK_HIGH,
			},
		}
	case "climax":
		choiceTemplates = []ChoiceTemplate{
			{
				Text:      "Execute the perfect plan",
				FlavorText: "Everything comes down to this",
				StatType:  "intelligence",
				RiskLevel: constants.RISK_HIGH,
			},
			{
				Text:      "Trust your instincts",
				FlavorText: "When all else fails, go with your gut",
				StatType:  "dexterity",
				RiskLevel: constants.RISK_HIGH,
			},
		}
	default:
		// Default fallback choices
		choiceTemplates = []ChoiceTemplate{
			{
				Text:      "Use brute force",
				FlavorText: "Sometimes direct is best",
				StatType:  "strength",
				RiskLevel: constants.RISK_HIGH,
			},
			{
				Text:      "Find another way",
				FlavorText: "Patience and cunning",
				StatType:  "intelligence",
				RiskLevel: constants.RISK_LOW,
			},
		}
	}
	
	choices := make([]ExtendedChoiceWithEffects, len(choiceTemplates))
	
	for i, template := range choiceTemplates {
		// Calculate risk-adjusted stat multiplier
		// Low risk = easier requirements, High risk = harder requirements
		var riskStatMultiplier float64
		switch template.RiskLevel {
		case constants.RISK_LOW:
			riskStatMultiplier = statMultiplier * 0.7 // 30% easier than base
		case constants.RISK_MEDIUM:
			riskStatMultiplier = statMultiplier * 1.0 // Base difficulty
		case constants.RISK_HIGH:
			riskStatMultiplier = statMultiplier * 1.3 // 30% harder than base
		default:
			riskStatMultiplier = statMultiplier
		}
		
		// Generate primary stat requirement based on template type
		var primaryRequiredStat uint
		switch template.StatType {
		case "strength":
			primaryRequiredStat = GenerateRandomStatRequirement(user.Strength, riskStatMultiplier)
		case "dexterity":
			primaryRequiredStat = GenerateRandomStatRequirement(user.Dexterity, riskStatMultiplier)
		case "intelligence": 
			primaryRequiredStat = GenerateRandomStatRequirement(user.Intelligence, riskStatMultiplier)
		case "charisma":
			primaryRequiredStat = GenerateRandomStatRequirement(user.Charisma, riskStatMultiplier)
		}
		
		// Generate secondary requirements (50% chance each)
		var secondaryStrengthReq, secondaryDexterityReq, secondaryIntelligenceReq, secondaryCharismaReq uint
		var damageReq, defenseReq, moneyReq uint
		
		// Add secondary stat requirements (excluding primary stat)
		if template.StatType != "strength" && rand.Float64() < 0.4 { // 40% chance for secondary strength
			secondaryStrengthReq = GenerateRandomStatRequirement(user.Strength, riskStatMultiplier * 0.6) // Easier secondary req
		}
		if template.StatType != "dexterity" && rand.Float64() < 0.4 { // 40% chance for secondary dexterity
			secondaryDexterityReq = GenerateRandomStatRequirement(user.Dexterity, riskStatMultiplier * 0.6)
		}
		if template.StatType != "intelligence" && rand.Float64() < 0.4 { // 40% chance for secondary intelligence
			secondaryIntelligenceReq = GenerateRandomStatRequirement(user.Intelligence, riskStatMultiplier * 0.6)
		}
		if template.StatType != "charisma" && rand.Float64() < 0.4 { // 40% chance for secondary charisma
			secondaryCharismaReq = GenerateRandomStatRequirement(user.Charisma, riskStatMultiplier * 0.6)
		}
		
		// Add damage/defense requirements for combat-focused choices (30% chance each)
		if template.StatType == "strength" || template.RiskLevel == constants.RISK_HIGH {
			if rand.Float64() < 0.3 { // 30% chance for damage requirement
				userTotalDamage := CalculateUserBestDamage(db, user) // Pass db for proper calculation
				damageReq = uint(userTotalDamage * riskStatMultiplier * 0.8) // 80% of user's best damage
				if damageReq < 1 {
					damageReq = 1
				}
			}
		}
		
		if template.StatType == "dexterity" || template.RiskLevel >= constants.RISK_MEDIUM {
			if rand.Float64() < 0.25 { // 25% chance for defense requirement
				userTotalDefense := CalculateUserBestDefence(db, user) // Pass db for proper calculation
				defenseReq = uint(userTotalDefense * riskStatMultiplier * 0.8) // 80% of user's best defense
				if defenseReq < 1 {
					defenseReq = 1
				}
			}
		}
		
		// Add money requirements for social/high-risk choices (20% chance)
		if template.StatType == "charisma" || template.RiskLevel == constants.RISK_HIGH {
			if rand.Float64() < 0.2 { // 20% chance for money requirement
				moneyReq = uint(user.Money * riskStatMultiplier * 0.05) // 5% of user's money
				
				// Apply absolute caps to prevent ridiculous requirements
				if moneyReq < constants.MIN_CHOICE_MONEY_REQUIREMENT {
					moneyReq = 0 // Don't require tiny amounts
				}
				if moneyReq > constants.MAX_CHOICE_MONEY_REQUIREMENT {
					moneyReq = constants.MAX_CHOICE_MONEY_REQUIREMENT // Cap at 50k maximum
				}
				
				// Also cap at 30% of user's money (but no higher than absolute max)
				userMoneyCap := uint(user.Money * 0.3)
				if moneyReq > userMoneyCap {
					moneyReq = userMoneyCap
				}
				
				// Final safety check against absolute maximum
				if moneyReq > constants.MAX_CHOICE_MONEY_REQUIREMENT {
					moneyReq = constants.MAX_CHOICE_MONEY_REQUIREMENT
				}
			}
		}
		
		// Calculate rewards based on difficulty with proper level scaling
		levelMultiplier := 1.0 + (float64(user.Level) * constants.LEVEL_REWARD_MULTIPLIER) // Use constant
		baseExperience := constants.BASE_CHOICE_EXPERIENCE * rewardMultiplier * levelMultiplier
		baseMoney := constants.BASE_CHOICE_MONEY * rewardMultiplier * levelMultiplier
		bonusExperience := constants.STAT_CHECK_BONUS_EXPERIENCE * rewardMultiplier * levelMultiplier
		
		// Get risk chances
		prisonChance, hospitalChance := GetRiskChances(template.RiskLevel)
		
		// Determine next node ID based on node type and difficulty
		var nextNodeID uint
		switch nodeType {
		case constants.NODE_TYPE_START:
			// For start nodes, continue to the next sequential node
			// Use node IDs that don't conflict with end nodes (NODE_ID_END_SUCCESS = 2, NODE_ID_END_FAILURE = 3)
			nextNodeID = 10 // Move from node 1 (start) to node 10 (to avoid conflicts)
		default:
			// For continuation nodes, determine next node based on current progress and difficulty
			// This creates longer operations based on difficulty:
			// Short: 5 nodes (1 -> 10 -> 11 -> 12 -> 13 -> End)
			// Medium: 8 nodes (1 -> 10 -> 11 -> 12 -> 13 -> 14 -> 15 -> 16 -> End) 
			// Long: 12 nodes (1 -> 10 -> 11 -> 12 -> 13 -> 14 -> 15 -> 16 -> 17 -> 18 -> 19 -> 20 -> End)
			
			// Calculate maximum nodes for this difficulty
			var maxNodeID uint
			switch difficulty {
			case models.DIFFICULTY_SHORT: // 5 nodes total
				maxNodeID = 13 // 1 -> 10 -> 11 -> 12 -> 13 -> End
			case models.DIFFICULTY_MEDIUM: // 8 nodes total  
				maxNodeID = 16 // 1 -> 10 -> 11 -> 12 -> 13 -> 14 -> 15 -> 16 -> End
			case models.DIFFICULTY_LONG: // 12 nodes total
				maxNodeID = 20 // 1 -> 10 -> 11 -> 12 -> 13 -> 14 -> 15 -> 16 -> 17 -> 18 -> 19 -> 20 -> End
			default:
				maxNodeID = 16 // Default to medium
			}
			
			// If we haven't reached the max, continue to next node
			if currentNodeID < maxNodeID {
				nextNodeID = currentNodeID + 1
			} else {
				nextNodeID = 0 // End the operation
			}
		}

		// Create choice with ALL requirements set appropriately
		choice := ExtendedChoiceWithEffects{
			ChoiceID:       uint8(i + 1),
			ChoiceText:     template.Text,
			NextNodeID:     nextNodeID,
			FlavorText:     template.FlavorText,
			RiskLevel:      template.RiskLevel,
		}
		
		// Set the primary stat requirement
		switch template.StatType {
		case "strength":
			choice.RequiredStrength = primaryRequiredStat
		case "dexterity":
			choice.RequiredDexterity = primaryRequiredStat
		case "intelligence":
			choice.RequiredIntelligence = primaryRequiredStat
		case "charisma":
			choice.RequiredCharisma = primaryRequiredStat
		}
		
		// Set secondary stat requirements
		if choice.RequiredStrength == 0 { // Don't override primary requirement
			choice.RequiredStrength = secondaryStrengthReq
		}
		if choice.RequiredDexterity == 0 {
			choice.RequiredDexterity = secondaryDexterityReq
		}
		if choice.RequiredIntelligence == 0 {
			choice.RequiredIntelligence = secondaryIntelligenceReq
		}
		if choice.RequiredCharisma == 0 {
			choice.RequiredCharisma = secondaryCharismaReq
		}
		
		// Set damage, defense, and money requirements
		choice.RequiredDamage = damageReq
		choice.RequiredDefence = defenseReq
		choice.RequiredMoney = moneyReq

		// Create effect arrays for this choice
		choice.EffectTypes = []uint8{
			models.EFFECT_EXPERIENCE,        // Base experience reward
			models.EFFECT_MONEY,            // Base money reward
			models.EFFECT_PRISON_CHANCE,    // Prison risk
			models.EFFECT_HOSPITAL_CHANCE,  // Hospital risk
		}

		choice.EffectValues = []float64{
			baseExperience,  // Experience gained
			baseMoney,       // Money gained
			prisonChance,    // Prison chance
			hospitalChance,  // Hospital chance
		}

		// Stat check bonus (only experience)
		choice.StatCheckBonusTypes = []uint8{models.EFFECT_EXPERIENCE}
		choice.StatCheckBonusValues = []float64{bonusExperience}

		choices[i] = choice
	}

	return choices
}

// Helper types for choice generation
type ChoiceTemplate struct {
	Text       string
	FlavorText string
	StatType   string // "strength", "dexterity", "intelligence", "charisma"
	RiskLevel  uint8
}

type ExtendedChoiceWithEffects struct {
	ChoiceID            uint8     `json:"choice_id"`
	ChoiceText          string    `json:"choice_text"`
	NextNodeID          uint      `json:"next_node_id"`
	RequiredStrength    uint      `json:"required_strength"`
	RequiredDexterity   uint      `json:"required_dexterity"`
	RequiredIntelligence uint     `json:"required_intelligence"`
	RequiredCharisma    uint      `json:"required_charisma"`
	RequiredLevel       uint16    `json:"required_level"`
	RequiredMoney       uint      `json:"required_money"`
	RequiredDamage      uint      `json:"required_damage"`
	RequiredDefence     uint      `json:"required_defence"`
	RiskLevel           uint8     `json:"risk_level"`
	FlavorText          string    `json:"flavor_text"`
	EffectTypes         []uint8   `json:"effect_types"`
	EffectValues        []float64 `json:"effect_values"`
	StatCheckBonusTypes []uint8   `json:"stat_check_bonus_types"`
	StatCheckBonusValues []float64 `json:"stat_check_bonus_values"`
}

// GetLastSpecialRunRewards gets the last completed special run rewards for a user
func GetLastSpecialRunRewards(db *gorm.DB, c *gin.Context, userID uint) (gin.H, error) {
	// Get the most recent completed session
	var session models.UserSpecialRunSession
	err := db.Where("user_id = ? AND is_completed = true", userID).
		Order("updated_at DESC").
		First(&session).Error
	if err != nil {
		return nil, err
	}
	
	// Get the session effects (rewards)
	var effects models.UserSpecialRunSessionEffect
	err = db.Where("session_id = ?", session.ID).First(&effects).Error
	if err != nil {
		return nil, err
	}
	
	// Calculate if it was a success or failure based on final node
	wasSuccess := session.CurrentNodeID == constants.NODE_ID_END_SUCCESS
	
	return gin.H{
		"session_id":         session.ID,
		"operation_name":     session.Name,
		"category_id":        session.Category,
		"difficulty":         session.Difficulty,
		"was_success":        wasSuccess,
		"completed_at":       session.UpdatedAt,
		"completed_at_ago":       GetTimeAgo(c, session.UpdatedAt, false),
		"rewards": gin.H{
			"gained_experience":   effects.GainedExperience,
			"gained_strength":     effects.GainedStrength,
			"gained_dexterity":    effects.GainedDexterity,
			"gained_intelligence": effects.GainedIntelligence,
			"gained_charisma":     effects.GainedCharisma,
			"gained_money":        effects.GainedMoney,
			"gained_shadow_coin":  effects.GainedShadowCoin,
			"taken_damage":        effects.TakenDamage,
			"dropped_items":       effects.DroppedItems,
		},
	}, nil
}

// getNodeSequence determines which step in the operation we're at
func getNodeSequence(difficulty uint8, nodeID uint) int {
	// Node 1 = start, nodes 10+ = progression
	if nodeID == constants.NODE_ID_START {
		return 0 // Start
	}
	
	// Calculate progression step
	step := int(nodeID - 9) // 10->1, 11->2, 12->3, etc.
	
	// Get max steps for this difficulty
	var maxSteps int
	switch difficulty {
	case models.DIFFICULTY_SHORT:
		maxSteps = 4 // 1 -> 10 -> 11 -> 12 -> 13 -> End
	case models.DIFFICULTY_MEDIUM:
		maxSteps = 7 // 1 -> 10 -> 11 -> 12 -> 13 -> 14 -> 15 -> 16 -> End
	case models.DIFFICULTY_LONG:
		maxSteps = 11 // 1 -> 10 -> 11 -> 12 -> 13 -> 14 -> 15 -> 16 -> 17 -> 18 -> 19 -> 20 -> End
	default:
		maxSteps = 7
	}
	
	// Ensure step doesn't exceed max
	if step > maxSteps {
		step = maxSteps
	}
	
	return step
}

// determineStoryPhase maps node sequence to story phases
func determineStoryPhase(nodeSequence int) string {
	switch {
	case nodeSequence == 0:
		return constants.NODE_TYPE_START
	case nodeSequence <= 2:
		return "infiltration" // Early game - getting inside
	case nodeSequence <= 4:
		return "action" // Mid game - main objectives  
	case nodeSequence <= 6:
		return "conflict" // Late game - complications
	case nodeSequence <= 8:
		return "escalation" // High tension
	default:
		return "climax" // Final challenges before end
	}
}

// extractContextFromStartStory tries to extract location and context from the original story
func extractContextFromStartStory(storyText string, difficulty uint8) *OperationContext {
	context := &OperationContext{
		Difficulty: difficulty,
		TimeOfDay: "evening", // Default
	}
	
	// Try to extract location from common patterns
	for _, location := range constants.OperationLocations {
		if strings.Contains(storyText, location) {
			context.Location = location
			break
		}
	}
	
	// Try to extract objective
	for _, objective := range constants.Objectives {
		if strings.Contains(storyText, objective) {
			context.Objective = objective
			break
		}
	}
	
	// Try to extract tools/items
	for _, tool := range constants.Tools {
		if strings.Contains(storyText, tool) {
			context.Tool = tool
			break
		}
	}
	
	// Fallback to random if nothing found
	if context.Location == "" {
		context.Location = constants.OperationLocations[rand.Intn(len(constants.OperationLocations))]
	}
	if context.Objective == "" {
		context.Objective = constants.Objectives[rand.Intn(len(constants.Objectives))]
	}
	if context.Tool == "" {
		context.Tool = constants.Tools[rand.Intn(len(constants.Tools))]
	}
	
	// Set other context based on common patterns
	context.Enemy = constants.EnemyTypes[rand.Intn(len(constants.EnemyTypes))]
	context.Reward = constants.Rewards[rand.Intn(len(constants.Rewards))]
	
	return context
}

// deriveContextFromSessionName creates context based on operation title
func deriveContextFromSessionName(sessionName string, difficulty uint8) *OperationContext {
	context := &OperationContext{
		Difficulty: difficulty,
		TimeOfDay: "evening",
	}
	
	// Extract category clues from session name
	sessionLower := strings.ToLower(sessionName)
	
	// Determine likely location
	for _, location := range constants.OperationLocations {
		if strings.Contains(sessionLower, strings.ToLower(location)) {
			context.Location = location
			break
		}
	}
	
	// Determine likely objective based on common operation words
	if strings.Contains(sessionLower, "heist") || strings.Contains(sessionLower, "steal") {
		context.Objective = "steal the data"
		context.Reward = "the data"
	} else if strings.Contains(sessionLower, "infiltrat") {
		context.Objective = "gather intelligence"
		context.Reward = "valuable intel"
	} else if strings.Contains(sessionLower, "sabotage") {
		context.Objective = "plant the device"
		context.Reward = "mission success"
	}
	
	// Fallback to random if nothing matched
	if context.Location == "" {
		context.Location = constants.OperationLocations[rand.Intn(len(constants.OperationLocations))]
	}
	if context.Objective == "" {
		context.Objective = constants.Objectives[rand.Intn(len(constants.Objectives))]
	}
	if context.Reward == "" {
		context.Reward = constants.Rewards[rand.Intn(len(constants.Rewards))]
	}
	
	context.Tool = constants.Tools[rand.Intn(len(constants.Tools))]
	context.Enemy = constants.EnemyTypes[rand.Intn(len(constants.EnemyTypes))]
	
	return context
}

// GenerateProgressiveStoryNode creates nodes that follow a logical story progression
func GenerateProgressiveStoryNode(storyPhase string, context *OperationContext, playerNames []string, nodeSequence int) *models.SpecialOperationNode {
	// Get appropriate templates based on story phase
	templates := constants.NodeStoryTemplates[storyPhase]
	if len(templates) == 0 {
		// Fallback to action templates for unknown phases
		templates = constants.NodeStoryTemplates["action"]
	}
	
	// Select template and apply context
	template := templates[rand.Intn(len(templates))]
	storyText := replaceStoryPlaceholders(template, context, playerNames)
	
	// Generate contextual title based on phase and sequence
	title := generateProgressiveNodeTitle(storyPhase, nodeSequence, context)
	
	node := &models.SpecialOperationNode{
		NodeID:          generateNodeID(storyPhase),
		Title:           title,
		StoryText:       storyText,
		IsEndNode:       false, // Progressive nodes are never end nodes
		UsesPlayerNames: strings.Contains(storyText, "{PLAYER_"),
		PlayerNameSlots: countPlayerSlots(storyText),
	}
	
	return node
}

// generateProgressiveNodeTitle creates contextual titles based on story progression
func generateProgressiveNodeTitle(storyPhase string, nodeSequence int, context *OperationContext) string {
	// Create meaningful titles based on phase and context
	switch storyPhase {
	case "infiltration":
		titles := []string{
			fmt.Sprintf("Approaching %s", context.Location),
			"Gaining Entry",
			"Inside the Perimeter",
			"Initial Breach",
		}
		return titles[nodeSequence%len(titles)]
		
	case "action":
		titles := []string{
			"Moving Deeper",
			fmt.Sprintf("Navigating %s", context.Location),
			"Pursuing the Objective",
			"Getting Closer",
		}
		return titles[nodeSequence%len(titles)]
		
	case "conflict":
		titles := []string{
			"Complications Arise",
			"Under Pressure",
			"Things Heat Up",
			"Unexpected Resistance",
		}
		return titles[nodeSequence%len(titles)]
		
	case "escalation":
		titles := []string{
			"All Hell Breaks Loose",
			"The Stakes Rise",
			"No Turning Back",
			"Point of No Return",
		}
		return titles[nodeSequence%len(titles)]
		
	case "climax":
		titles := []string{
			"The Final Push",
			"Now or Never",
			"Last Stand",
			"The Moment of Truth",
		}
		return titles[nodeSequence%len(titles)]
		
	default:
		// Fallback generic titles
		titles := []string{
			"The Mission Continues",
			"Next Phase",
			"Moving Forward",
			"Deeper In",
		}
		return titles[nodeSequence%len(titles)]
	}
}

// ProcessItemDrops handles item generation for special operations
func ProcessItemDrops(db *gorm.DB, sessionEffects *models.UserSpecialRunSessionEffect, user *models.User, difficulty uint8, category uint8, riskLevel uint8) error {
	fmt.Printf("[ProcessItemDrops] Processing item drops for user %d - Difficulty: %d, Category: %d, Risk: %d\n", 
		user.ID, difficulty, category, riskLevel)
	
	// Calculate item drop chance based on special operation parameters
	baseChance := constants.SPECIAL_OP_BASE_ITEM_DROP_CHANCE
	levelBonus := float64(user.Level) * constants.SPECIAL_OP_LEVEL_ITEM_BONUS
	
	// Risk level affects drop chance
	riskMultiplier := 1.0 + (float64(riskLevel-1) * constants.RISK_REWARD_MULTIPLIER)
	
	// Calculate final drop chance
	finalChance := (baseChance + levelBonus) * riskMultiplier
	
	// Apply category-specific bonus for RAID operations
	if category == models.CATEGORY_RAID {
		finalChance *= constants.RAID_ITEM_DROP_BONUS
		fmt.Printf("[ProcessItemDrops] RAID category bonus applied: %.2fx\n", constants.RAID_ITEM_DROP_BONUS)
	}
	
	// Apply user's item drop chance bonus from equipment/boosts using the standard bonus system
	originalChance := finalChance
	finalChance = ApplyBonusToValue(db, finalChance, user, constants.USER_BONUS_ITEM_DROP_CHANCE)
	if finalChance != originalChance {
		bonusMultiplier := finalChance / originalChance
		fmt.Printf("[ProcessItemDrops] User item drop bonus applied: %.2fx (from equipment/boosts)\n", bonusMultiplier)
	}
	
	// Cap the chance
	if finalChance > constants.SPECIAL_OP_MAX_ITEM_DROP_CHANCE {
		finalChance = constants.SPECIAL_OP_MAX_ITEM_DROP_CHANCE
	}
	
	fmt.Printf("[ProcessItemDrops] Final drop chance calculation - Base: %.1f%%, Level: +%.1f%%, Risk: %.2fx, User bonus: included, Final: %.1f%%\n", 
		baseChance, levelBonus, riskMultiplier, finalChance)
	
	// Roll for item drop using our calculated chance
	roll := rand.Float64() * 100.0
	fmt.Printf("[ProcessItemDrops] Drop roll: %.2f%% vs chance: %.2f%%\n", roll, finalChance)
	if roll > finalChance {
		fmt.Printf("[ProcessItemDrops] No item drop - failed roll\n")
		return nil // No item dropped
	}
	
	fmt.Printf("[ProcessItemDrops] Item drop successful! Generating items...\n")
	
	// Generate item drops - can generate multiple items based on difficulty/category
	var droppedItems []models.DroppedItem
	
	// Determine number of items to potentially drop (higher difficulty = more chances)
	maxDrops := 1
	switch difficulty {
	case models.DIFFICULTY_MEDIUM:
		maxDrops = 2
	case models.DIFFICULTY_LONG:
		maxDrops = 3
	}
	
	// For RAID category, increase max drops
	if category == models.CATEGORY_RAID {
		maxDrops++
	}
	
	fmt.Printf("[ProcessItemDrops] Maximum possible drops: %d\n", maxDrops)
	
	// Generate items
	for i := 0; i < maxDrops; i++ {
		// Each additional drop has reduced chance (50% for 2nd, 25% for 3rd, etc.)
		dropChance := finalChance / float64(i+1)
		if rand.Float64()*100 < dropChance {
			item, err := GenerateSpecialOperationItem(db, user, difficulty, category, riskLevel)
			if err != nil {
				fmt.Printf("[ProcessItemDrops] Error generating item %d: %v\n", i+1, err)
				continue
			}
			if item != nil {
				droppedItems = append(droppedItems, *item)
				fmt.Printf("[ProcessItemDrops] Generated item %d: ID=%d, Type=%d, Amount=%d\n", 
					i+1, item.ItemID, item.ItemType, item.Amount)
			}
		} else {
			fmt.Printf("[ProcessItemDrops] Drop %d failed (chance: %.1f%%)\n", i+1, dropChance)
		}
	}
	
	// Store dropped items in session effects
	if len(droppedItems) > 0 {
		droppedItemsJSON, err := json.Marshal(droppedItems)
		if err != nil {
			return fmt.Errorf("failed to marshal dropped items: %v", err)
		}
		sessionEffects.DroppedItems = datatypes.JSON(droppedItemsJSON)
		fmt.Printf("[ProcessItemDrops] Stored %d dropped items in session effects\n", len(droppedItems))
	}
	
	return nil
}

// GenerateSpecialOperationItem generates a single item drop for special operations
func GenerateSpecialOperationItem(db *gorm.DB, user *models.User, difficulty uint8, category uint8, riskLevel uint8) (*models.DroppedItem, error) {
	fmt.Printf("[GenerateSpecialOperationItem] Generating item for user %d\n", user.ID)
	
	// Determine item type based on category and randomness
	var itemType uint8
	
	switch category {
	case models.CATEGORY_TRAINING:
		// Training: More likely to drop consumables (energy drinks, stat boosters)
		randomValue := rand.Float64()
		if randomValue < 0.6 {
			itemType = constants.ITEM_TYPE_CONSUMABLE
		} else if randomValue < 0.75 {
			itemType = constants.ITEM_TYPE_WEAPON
		} else if randomValue < 0.9 {
			itemType = constants.ITEM_TYPE_ARMOR
		} else {
			itemType = constants.ITEM_TYPE_HELMET
		}
	case models.CATEGORY_HEIST:
		// Heist: More likely to drop weapons, valuable items, and goods
		randomValue := rand.Float64()
		if randomValue < 0.35 {
			itemType = constants.ITEM_TYPE_WEAPON
		} else if randomValue < 0.55 {
			itemType = constants.ITEM_TYPE_ARMOR
		} else if randomValue < 0.7 {
			itemType = constants.ITEM_TYPE_HELMET
		} else if randomValue < 0.85 {
			itemType = constants.ITEM_TYPE_CONSUMABLE
		} else {
			itemType = constants.ITEM_TYPE_GOODS // Valuable goods from heists
		}
	case models.CATEGORY_RAID:
		// Raid: Balanced chance for all item types including materials
		randomValue := rand.Float64()
		if randomValue < 0.25 {
			itemType = constants.ITEM_TYPE_WEAPON
		} else if randomValue < 0.45 {
			itemType = constants.ITEM_TYPE_ARMOR
		} else if randomValue < 0.6 {
			itemType = constants.ITEM_TYPE_HELMET
		} else if randomValue < 0.75 {
			itemType = constants.ITEM_TYPE_CONSUMABLE
		} else if randomValue < 0.87 {
			itemType = constants.ITEM_TYPE_GOODS
		} else {
			itemType = constants.ITEM_TYPE_MATERIAL // Crafting materials from raids
		}
	default:
		// Default: random item type (focus on common types)
		itemTypes := []uint8{constants.ITEM_TYPE_WEAPON, constants.ITEM_TYPE_ARMOR, constants.ITEM_TYPE_HELMET, constants.ITEM_TYPE_CONSUMABLE, constants.ITEM_TYPE_GOODS}
		itemType = itemTypes[rand.Intn(len(itemTypes))]
	}
	
	fmt.Printf("[GenerateSpecialOperationItem] Selected item type: %d\n", itemType)
	
	// Calculate item level range - user must be able to use the items
	minLevel := uint16(1)
	maxLevel := user.Level // User can't use items above their level
	
	// Adjust level range based on difficulty (affects variety, not max level)
	switch difficulty {
	case models.DIFFICULTY_SHORT:
		// Easy: items well within user's level range
		minLevel = uint16(math.Max(1, float64(user.Level)-8))
	case models.DIFFICULTY_MEDIUM:
		// Medium: items closer to user's level
		minLevel = uint16(math.Max(1, float64(user.Level)-5))
	case models.DIFFICULTY_LONG:
		// Hard: items closer to user's current level (better quality range)
		minLevel = uint16(math.Max(1, float64(user.Level)-3))
	}
	
	fmt.Printf("[GenerateSpecialOperationItem] Item level range: %d-%d\n", minLevel, maxLevel)
	
	// Generate item and store for later inventory addition with completion bonuses
	var droppedItem *models.DroppedItem
	
	switch itemType {
	case constants.ITEM_TYPE_WEAPON, constants.ITEM_TYPE_ARMOR, constants.ITEM_TYPE_HELMET:
		// Store basic weapon/armor/helmet info - quality and level will be calculated at completion based on performance
		droppedItem = &models.DroppedItem{
			ItemID:   0, // Will be set when actually generated at completion
			ItemType: itemType,
			Amount:   1, // Weapons, armor, and helmets are always unique (amount = 1)
		}
		
	case constants.ITEM_TYPE_CONSUMABLE:
		// Get random consumable item from constants
		if len(constants.Consumables) == 0 {
			return nil, fmt.Errorf("no consumables available")
		}
		
		// Filter consumables by level requirement
		var availableConsumables []models.DbConsumableItem
		for _, consumable := range constants.Consumables {
			if consumable.RequiredLevel >= minLevel && consumable.RequiredLevel <= maxLevel {
				availableConsumables = append(availableConsumables, consumable)
			}
		}
		
		if len(availableConsumables) == 0 {
			// Fallback to any consumable if none match level range
			availableConsumables = constants.Consumables
		}
		
		// Select random consumable
		selectedConsumable := availableConsumables[rand.Intn(len(availableConsumables))]
		
		// Calculate amount using existing GetItemYieldDropAmount function
		// Use the user's level as the activity level (since special operations scale with user level)
		amount := GetItemYieldDropAmount(user.Level)
		
		// Apply difficulty bonus to amount (higher difficulty = more items)
		difficultyBonus := uint16(difficulty) // +1 for medium, +2 for hard
		amount += difficultyBonus
		
		// Ensure minimum amount of 1
		if amount < 1 {
			amount = 1
		}
		
		fmt.Printf("[GenerateSpecialOperationItem] Consumable amount calculation - Activity level: %d, Base: %d, Difficulty bonus: %d, Final: %d\n", 
			user.Level, GetItemYieldDropAmount(user.Level), difficultyBonus, amount)
		
		// Note: Items will be added to inventory at operation completion with completion bonuses applied
		// For now, just create the drop record
		
		droppedItem = &models.DroppedItem{
			ItemID:   uint(selectedConsumable.ID),
			ItemType: itemType,
			Amount:   uint(amount),
		}
		
	case constants.ITEM_TYPE_GOODS:
		// Get random goods item from constants
		if len(constants.Goods) == 0 {
			return nil, fmt.Errorf("no goods available")
		}
		
		// Filter goods by level requirement
		var availableGoods []models.DbGoodsItem
		for _, goods := range constants.Goods {
			if goods.RequiredLevel >= minLevel && goods.RequiredLevel <= maxLevel {
				availableGoods = append(availableGoods, goods)
			}
		}
		
		if len(availableGoods) == 0 {
			// Fallback to any goods if none match level range
			availableGoods = constants.Goods
		}
		
		// Select random goods
		selectedGoods := availableGoods[rand.Intn(len(availableGoods))]
		
		// Calculate amount using GetItemYieldDropAmount
		amount := GetItemYieldDropAmount(user.Level)
		difficultyBonus := uint16(difficulty)
		amount += difficultyBonus
		if amount < 1 {
			amount = 1
		}
		
		fmt.Printf("[GenerateSpecialOperationItem] Goods amount calculation - Activity level: %d, Base: %d, Difficulty bonus: %d, Final: %d\n", 
			user.Level, GetItemYieldDropAmount(user.Level), difficultyBonus, amount)
		
		// Note: Items will be added to inventory at operation completion with completion bonuses applied
		// For now, just create the drop record
		
		droppedItem = &models.DroppedItem{
			ItemID:   uint(selectedGoods.ID),
			ItemType: itemType,
			Amount:   uint(amount),
		}
		
	case constants.ITEM_TYPE_MATERIAL:
		// Get random material item from constants
		if len(constants.Materials) == 0 {
			return nil, fmt.Errorf("no materials available")
		}
		
		// Filter materials by level requirement
		var availableMaterials []models.DbMaterialItem
		for _, material := range constants.Materials {
			if material.RequiredLevel >= minLevel && material.RequiredLevel <= maxLevel {
				availableMaterials = append(availableMaterials, material)
			}
		}
		
		if len(availableMaterials) == 0 {
			// Fallback to any material if none match level range
			availableMaterials = constants.Materials
		}
		
		// Select random material
		selectedMaterial := availableMaterials[rand.Intn(len(availableMaterials))]
		
		// Calculate amount using GetItemYieldDropAmount (materials often drop in higher quantities)
		amount := GetItemYieldDropAmount(user.Level)
		difficultyBonus := uint16(difficulty) * 2 // Double bonus for materials
		amount += difficultyBonus
		if amount < 1 {
			amount = 1
		}
		
		fmt.Printf("[GenerateSpecialOperationItem] Material amount calculation - Activity level: %d, Base: %d, Difficulty bonus: %d, Final: %d\n", 
			user.Level, GetItemYieldDropAmount(user.Level), difficultyBonus, amount)
		
		// Note: Items will be added to inventory at operation completion with completion bonuses applied
		// For now, just create the drop record
		
		droppedItem = &models.DroppedItem{
			ItemID:   uint(selectedMaterial.ID),
			ItemType: itemType,
			Amount:   uint(amount),
		}
		
	default:
		return nil, fmt.Errorf("unknown item type: %d", itemType)
	}
	
	fmt.Printf("[GenerateSpecialOperationItem] Generated item: ID=%d, Type=%d, Amount=%d\n", 
		droppedItem.ItemID, droppedItem.ItemType, droppedItem.Amount)
	
	return droppedItem, nil
}

// CalculateItemQualityFromSessionPerformance determines item quality based on user's session performance
func CalculateItemQualityFromSessionPerformance(effects *models.UserSpecialRunSessionEffect, user *models.User) int {
	fmt.Printf("[CalculateItemQuality] Analyzing session performance for user %d\n", user.ID)
	
	// Calculate performance score to determine quality chances
	performanceScore := 0.0
	
	// Factor 1: Risk taken (higher risk = better quality chances)
	riskScore := effects.PrisonChance + effects.HospitalChance
	if riskScore >= 30.0 { // High risk (30%+ danger)
		performanceScore += 3.0
		fmt.Printf("[CalculateItemQuality] High risk taken: %.1f%% total danger (+3.0 points)\n", riskScore)
	} else if riskScore >= 15.0 { // Medium risk (15-30% danger)
		performanceScore += 1.5
		fmt.Printf("[CalculateItemQuality] Medium risk taken: %.1f%% total danger (+1.5 points)\n", riskScore)
	} else if riskScore >= 5.0 { // Low risk (5-15% danger)
		performanceScore += 0.5
		fmt.Printf("[CalculateItemQuality] Low risk taken: %.1f%% total danger (+0.5 points)\n", riskScore)
	}
	
	// Factor 2: Rewards earned (indicates successful choices)
	rewardScore := 0.0
	if effects.GainedExperience > 50 {
		rewardScore += 1.0
	}
	if effects.GainedMoney > 200 {
		rewardScore += 1.0
	}
	if effects.GainedShadowCoin > 3 {
		rewardScore += 1.0
	}
	if effects.GainedStrength + effects.GainedDexterity + effects.GainedIntelligence + effects.GainedCharisma > 8.0 {
		rewardScore += 1.0
	}
	performanceScore += rewardScore
	fmt.Printf("[CalculateItemQuality] Reward performance: +%.1f points (Exp: %d, Money: %d, Shadow: %d, Stats: %.1f)\n", 
		rewardScore, effects.GainedExperience, effects.GainedMoney, effects.GainedShadowCoin,
		effects.GainedStrength + effects.GainedDexterity + effects.GainedIntelligence + effects.GainedCharisma)
	
	// Factor 3: User level (higher level users get slightly better quality chances)
	if user.Level >= 30 {
		performanceScore += 1.0
		fmt.Printf("[CalculateItemQuality] High level user (%d): +1.0 points\n", user.Level)
	} else if user.Level >= 15 {
		performanceScore += 0.5
		fmt.Printf("[CalculateItemQuality] Medium level user (%d): +0.5 points\n", user.Level)
	}
	
	fmt.Printf("[CalculateItemQuality] Total performance score: %.1f\n", performanceScore)
	
	// Determine quality chances based on performance
	var legendaryChance, epicChance, rareChance float64
	
	if performanceScore >= 7.0 { // Exceptional performance
		legendaryChance = 25.0 // 25% chance for legendary
		epicChance = 35.0      // 35% chance for epic (total 60% for epic+)
		rareChance = 25.0      // 25% chance for rare (total 85% for rare+)
		fmt.Printf("[CalculateItemQuality] Exceptional performance - Legendary: 25%%, Epic: 35%%, Rare: 25%%, Common: 15%%\n")
	} else if performanceScore >= 5.0 { // High performance
		legendaryChance = 15.0 // 15% chance for legendary
		epicChance = 25.0      // 25% chance for epic (total 40% for epic+)
		rareChance = 35.0      // 35% chance for rare (total 75% for rare+)
		fmt.Printf("[CalculateItemQuality] High performance - Legendary: 15%%, Epic: 25%%, Rare: 35%%, Common: 25%%\n")
	} else if performanceScore >= 3.0 { // Medium performance
		legendaryChance = 5.0  // 5% chance for legendary
		epicChance = 15.0      // 15% chance for epic (total 20% for epic+)
		rareChance = 35.0      // 35% chance for rare (total 55% for rare+)
		fmt.Printf("[CalculateItemQuality] Medium performance - Legendary: 5%%, Epic: 15%%, Rare: 35%%, Common: 45%%\n")
	} else if performanceScore >= 1.0 { // Low performance
		legendaryChance = 1.0  // 1% chance for legendary
		epicChance = 5.0       // 5% chance for epic (total 6% for epic+)
		rareChance = 20.0      // 20% chance for rare (total 26% for rare+)
		fmt.Printf("[CalculateItemQuality] Low performance - Legendary: 1%%, Epic: 5%%, Rare: 20%%, Common: 74%%\n")
	} else { // Very low performance
		legendaryChance = 0.5  // 0.5% chance for legendary
		epicChance = 2.0       // 2% chance for epic (total 2.5% for epic+)
		rareChance = 10.0      // 10% chance for rare (total 12.5% for rare+)
		fmt.Printf("[CalculateItemQuality] Very low performance - Legendary: 0.5%%, Epic: 2%%, Rare: 10%%, Common: 87.5%%\n")
	}
	
	// Roll for quality
	roll := rand.Float64() * 100.0
	fmt.Printf("[CalculateItemQuality] Quality roll: %.1f%%\n", roll)
	
	var quality int
	if roll < legendaryChance {
		quality = constants.ITEM_QUALITY_LEGENDARY
		fmt.Printf("[CalculateItemQuality] LEGENDARY quality rolled!\n")
	} else if roll < legendaryChance + epicChance {
		quality = constants.ITEM_QUALITY_EPIC
		fmt.Printf("[CalculateItemQuality] EPIC quality rolled!\n")
	} else if roll < legendaryChance + epicChance + rareChance {
		quality = constants.ITEM_QUALITY_RARE
		fmt.Printf("[CalculateItemQuality] RARE quality rolled!\n")
	} else {
		quality = constants.ITEM_QUALITY_COMMON
		fmt.Printf("[CalculateItemQuality] COMMON quality rolled\n")
	}
	
	return quality
}