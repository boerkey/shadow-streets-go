package helpers

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"shadow-streets/constants"
	"shadow-streets/models"
)

// GenerateSpecialOperation creates a unique operation based on user level and preferences
	func GenerateSpecialOperation(difficulty uint8, category uint8) (*models.SpecialOperation, error) {

	// Generate title
	title := generateOperationTitle(category)
	
	// Generate description
	description := generateOperationDescription(category)

	operation := &models.SpecialOperation{
		Title:            title,
		Description:      description,
		Difficulty:       difficulty,
		StartNodeID:      constants.NODE_ID_START,
		IsActive:         true,
		Category:         category,
	}

	return operation, nil
}

// generateOperationTitle creates a unique title based on category
func generateOperationTitle(category uint8) string {
	templates := constants.OperationTitleTemplates[category]
	if len(templates) == 0 {
		templates = constants.OperationTitleTemplates[models.CATEGORY_HEIST] // fallback
	}

	template := templates[rand.Intn(len(templates))]

	// Replace placeholders
	replacements := map[string][]string{
		"{ADJECTIVE}":  constants.OperationAdjectives,
		"{LOCATION}":   constants.OperationLocations,
		"{ITEM}":       constants.OperationItems,
		"{CODE_NAME}":  constants.OperationCodeNames,
		"{FACTION}":    constants.OperationFactions,
	}

	title := template
	for placeholder, options := range replacements {
		if strings.Contains(title, placeholder) {
			replacement := options[rand.Intn(len(options))]
			title = strings.ReplaceAll(title, placeholder, replacement)
		}
	}

	return title
}

// generateOperationDescription creates a fitting description
func generateOperationDescription(category uint8) string {
	descriptions := map[uint8][]string{
		models.CATEGORY_TRAINING: {
			"Combat and skill development mission with enhanced stat rewards.",
			"Train your abilities through challenging scenarios and tactical exercises.",
			"Sharpen your skills and push your limits for maximum growth.",
			"Elite training program designed to unlock your true potential.",
		},
		models.CATEGORY_HEIST: {
			"A high-stakes robbery requiring precision and nerve with premium payouts.",
			"Break in, steal the target, and escape with enhanced monetary rewards.",
			"The perfect crime awaits - maximum profit for those who can pull it off.",
			"Big risk, bigger reward - substantial money and shadow coin bonuses.",
		},
		models.CATEGORY_RAID: {
			"Supply acquisition mission with enhanced equipment and item rewards.",
			"Raid enemy stockpiles for valuable gear and rare materials.",
			"Systematic looting operation targeting high-value equipment caches.",
			"Resource gathering mission with premium item acquisition rates.",
		},
	}

	categoryDescriptions := descriptions[category]
	if len(categoryDescriptions) == 0 {
		categoryDescriptions = descriptions[models.CATEGORY_HEIST] // fallback
	}

	return categoryDescriptions[rand.Intn(len(categoryDescriptions))]
}

// GenerateStoryNode creates a dynamic story node
func GenerateStoryNode(nodeType string, operationContext *OperationContext, playerNames []string) *models.SpecialOperationNode {
	templates := constants.NodeStoryTemplates[nodeType]
	if len(templates) == 0 {
		templates = constants.NodeStoryTemplates["start"] // fallback
	}

	template := templates[rand.Intn(len(templates))]
	storyText := replaceStoryPlaceholders(template, operationContext, playerNames)

	node := &models.SpecialOperationNode{
		NodeID:          generateNodeID(nodeType),
		Title:           generateNodeTitle(nodeType),
		StoryText:       storyText,
		IsEndNode:       nodeType == "success" || nodeType == "failure",
		UsesPlayerNames: strings.Contains(storyText, "{PLAYER_"),
		PlayerNameSlots: countPlayerSlots(storyText),
	}

	return node
}

// OperationContext holds context for story generation
type OperationContext struct {
	Category     uint8
	Difficulty   uint8
	Location     string
	Objective    string
	Tool         string
	Enemy        string
	Reward       string
	TimeOfDay    string
}

// GenerateOperationContext creates context for consistent story generation
func GenerateOperationContext(category uint8, difficulty uint8) *OperationContext {
	return &OperationContext{
		Category:  category,
		Difficulty: difficulty,
		Location:  constants.OperationLocations[rand.Intn(len(constants.OperationLocations))],
		Objective: constants.Objectives[rand.Intn(len(constants.Objectives))],
		Tool:      constants.Tools[rand.Intn(len(constants.Tools))],
		Enemy:     constants.EnemyTypes[rand.Intn(len(constants.EnemyTypes))],
		Reward:    constants.Rewards[rand.Intn(len(constants.Rewards))],
		TimeOfDay: constants.TimeOfDay[rand.Intn(len(constants.TimeOfDay))],
	}
}

// replaceStoryPlaceholders fills in all story variables
func replaceStoryPlaceholders(text string, context *OperationContext, playerNames []string) string {
	result := text

	// Context replacements
	replacements := map[string]string{
		"{LOCATION}":        context.Location,
		"{OBJECTIVE}":       context.Objective,
		"{TOOL}":            context.Tool,
		"{ENEMY_TYPE}":      context.Enemy,
		"{REWARD}":          context.Reward,
		"{TIME_OF_DAY}":     context.TimeOfDay,
		"{ACTION_VERB}":     constants.ActionVerbs[rand.Intn(len(constants.ActionVerbs))],
		"{ATMOSPHERE}":      constants.Atmospheres[rand.Intn(len(constants.Atmospheres))],
		"{OBSTACLE}":        constants.Obstacles[rand.Intn(len(constants.Obstacles))],
		"{PARTIAL_REWARD}":  constants.PartialRewards[rand.Intn(len(constants.PartialRewards))],
	}

	for placeholder, replacement := range replacements {
		result = strings.ReplaceAll(result, placeholder, replacement)
	}

	// Player name replacements
	for i, name := range playerNames {
		if i >= 3 { // Support up to 3 player names
			break
		}
		placeholder := fmt.Sprintf("{PLAYER_%d}", i+1)
		result = strings.ReplaceAll(result, placeholder, name)
	}

	return result
}

// generateNodeID creates a unique node identifier
func generateNodeID(nodeType string) uint {
	// For now, use simple mapping for standard nodes
	switch nodeType {
	case "start":
		return constants.NODE_ID_START
	case "success":
		return constants.NODE_ID_END_SUCCESS
	case "failure":
		return constants.NODE_ID_END_FAILURE
	default:
		// For dynamic nodes, use timestamp-based ID
		return uint(time.Now().UnixNano() % 1000000) + 100 // Ensure it's above the reserved IDs
	}
}

// generateNodeTitle creates a fitting title for the node
func generateNodeTitle(nodeType string) string {
	titles := map[string][]string{
		"start": {
			"The Approach",
			"Mission Briefing",
			"Point of Entry",
			"The Target",
		},
		"action": {
			"In Progress",
			"The Infiltration",
			"Moving Forward",
			"Deep Inside",
		},
		"conflict": {
			"Trouble!",
			"Things Go Wrong",
			"Confrontation",
			"Under Fire",
		},
		"success": {
			"Mission Success",
			"Clean Getaway",
			"Job Well Done",
			"Victory",
		},
		"failure": {
			"Close Call",
			"Narrow Escape",
			"Damage Control",
			"Live to Fight Another Day",
		},
	}

	nodeTitles := titles[nodeType]
	if len(nodeTitles) == 0 {
		return "Unknown"
	}

	return nodeTitles[rand.Intn(len(nodeTitles))]
}

// countPlayerSlots counts how many player name placeholders are in the text
func countPlayerSlots(text string) int {
	count := 0
	for i := 1; i <= 3; i++ {
		placeholder := fmt.Sprintf("{PLAYER_%d}", i)
		if strings.Contains(text, placeholder) {
			count++
		}
	}
	return count
}

// GenerateChoices creates dynamic choices based on context and user stats
func GenerateChoices(nodeType string, userStats *models.User, context *OperationContext) []*models.SpecialOperationChoice {
	var choices []*models.SpecialOperationChoice

	choiceTypes := []string{"stealth", "force", "tech", "social"}
	
	// Generate 2-3 choices per node
	numChoices := 2 + rand.Intn(2)
	usedTypes := make(map[string]bool)

	for i := 0; i < numChoices; i++ {
		// Pick a unique choice type
		var choiceType string
		for {
			choiceType = choiceTypes[rand.Intn(len(choiceTypes))]
			if !usedTypes[choiceType] {
				usedTypes[choiceType] = true
				break
			}
		}

		choice := generateChoice(uint8(i+1), choiceType, userStats)
		choices = append(choices, choice)
	}

	return choices
}

// generateChoice creates a single choice with appropriate requirements and effects
func generateChoice(choiceID uint8, choiceType string, userStats *models.User) *models.SpecialOperationChoice {
	templates := constants.ChoiceTemplates[choiceType]
	if len(templates) == 0 {
		templates = constants.ChoiceTemplates["stealth"] // fallback
	}

	choiceText := templates[rand.Intn(len(templates))]
	
	choice := &models.SpecialOperationChoice{
		ChoiceID:   choiceID,
		ChoiceText: choiceText,
		NextNodeID: generateNextNodeID(),
		RiskLevel:  generateRiskLevel(choiceType),
		FlavorText: generateChoiceFlavorText(choiceType),
	}

	// Set requirements based on choice type
	setChoiceRequirements(choice, choiceType, userStats)

	return choice
}

// generateNextNodeID determines the next node based on story flow
func generateNextNodeID() uint {
	// This could be more sophisticated with actual story branching
	nodeTypes := []string{"action", "conflict", "success", "failure"}
	selectedType := nodeTypes[rand.Intn(len(nodeTypes))]
	return generateNodeID(selectedType)
}

// generateRiskLevel determines risk based on choice type
func generateRiskLevel(choiceType string) uint8 {
	riskMap := map[string]uint8{
		"stealth": models.RISK_LOW,
		"tech":    models.RISK_MEDIUM,
		"social":  models.RISK_MEDIUM,
		"force":   models.RISK_HIGH,
	}
	
	if risk, exists := riskMap[choiceType]; exists {
		return risk
	}
	return models.RISK_MEDIUM
}

// generateChoiceFlavorText creates descriptive text for choices
func generateChoiceFlavorText(choiceType string) string {
	flavorTexts := map[string][]string{
		"stealth": {
			"Silent but requires precision",
			"Avoid detection at all costs",
			"The shadows are your friend",
		},
		"force": {
			"Direct but dangerous",
			"Sometimes brute force is the answer",
			"High risk, high reward",
		},
		"tech": {
			"Requires technical expertise",
			"Let technology do the work",
			"Smart approach for smart people",
		},
		"social": {
			"Charisma can open many doors",
			"Words as weapons",
			"Smooth talking required",
		},
	}

	texts := flavorTexts[choiceType]
	if len(texts) == 0 {
		return "Choose carefully"
	}

	return texts[rand.Intn(len(texts))]
}

// setChoiceRequirements sets stat requirements based on choice type and user level
func setChoiceRequirements(choice *models.SpecialOperationChoice, choiceType string, userStats *models.User) {
	baseMultiplier := 0.7 // 70% of user's current stats as requirement

	switch choiceType {
	case "stealth":
		choice.RequiredDexterity = uint(float64(userStats.Dexterity) * baseMultiplier)
	case "force":
		choice.RequiredStrength = uint(float64(userStats.Strength) * baseMultiplier)
		choice.RequiredDamage = uint(float64(userStats.Level) * 5) // Level * 5 damage requirement
	case "tech":
		choice.RequiredIntelligence = uint(float64(userStats.Intelligence) * baseMultiplier)
	case "social":
		choice.RequiredCharisma = uint(float64(userStats.Charisma) * baseMultiplier)
		choice.RequiredMoney = uint(float64(userStats.Money) * 0.1) // 10% of user's money
	}

	// Add some randomization
	if rand.Float64() < 0.3 { // 30% chance for additional requirements
		choice.RequiredLevel = uint16(float64(userStats.Level) * 0.8)
	}
} 