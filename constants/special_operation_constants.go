package constants

import "shadow-streets/models"

// Operation Generation Constants
const (
	MAX_DAILY_SPECIAL_OPERATIONS = 3
	SPECIAL_OPERATION_TIMEOUT    = 30 // minutes before session expires
	
	// Category Bonus Multipliers (removed - now handled in CalculateAndApplyChoiceRewards)
	// CATEGORY_STAT_BONUS_MULTIPLIER   = 1.5  // +50% stat bonuses
	// CATEGORY_MONEY_BONUS_MULTIPLIER  = 1.5  // +50% money/shadow coin  
	RAID_ITEM_BONUS                  = 1.5  // +50% item drop chance for Category 3 (Raid)
)

// Reward Calculation Constants
const (
	// Base rewards per choice (boosted by 100%)
	BASE_CHOICE_EXPERIENCE    = 35.0  // Doubled from 15.0
	BASE_CHOICE_MONEY         = 200.0 // Doubled from 75.0
	BASE_CHOICE_STAT_GAIN     = 6.0   // Doubled from 2.0
	BASE_CHOICE_SHADOW_COIN   = 1.5   // Doubled from 0.5
	
	// Shadow coin limits
	MAX_SHADOW_COIN_PER_OPERATION = 30  // Maximum shadow coins from one operation
	
	// Outcome-based reward modifiers
	FAILURE_PENALTY_MULTIPLIER = 0.6  // 60% rewards for prison/hospital/failure
	SUCCESS_BONUS_MULTIPLIER   = 1.3  // 130% rewards for successful completion
	
	// Outcome types for reward modifiers
	OUTCOME_SUCCESS  = "success"
	OUTCOME_FAILURE  = "failure"
	OUTCOME_PRISON   = "prison"
	OUTCOME_HOSPITAL = "hospital"
	
	// Level scaling
	LEVEL_REWARD_MULTIPLIER   = 0.1  // +10% per level
	
	// Risk scaling
	RISK_REWARD_MULTIPLIER    = 0.5  // +50% per risk level above 1
	
	// Category-specific bonus multipliers (+50% for each category's focus)
	TRAINING_STAT_BONUS          = 1.5  // +50% stat gains for training
	HEIST_MONEY_BONUS            = 1.5  // +50% money for heists
	HEIST_SHADOW_COIN_BONUS      = 1.5  // +50% shadow coin for heists
	RAID_EXPERIENCE_BONUS        = 1.5  // +50% experience for raids
	RAID_ITEM_DROP_BONUS         = 1.5  // +50% item drop chance for raids
	
	// Item drop configuration for special operations
	SPECIAL_OP_BASE_ITEM_DROP_CHANCE = 13.0   // Base 13% chance per choice (+30% increase)
	SPECIAL_OP_LEVEL_ITEM_BONUS      = 0.26  // +0.26% per user level (+30% increase)
	SPECIAL_OP_MAX_ITEM_DROP_CHANCE  = 52.0  // Maximum 52% chance (+30% increase)
)

// Story Templates for Dynamic Generation
var OperationTitleTemplates = map[uint8][]string{
	1: { // TRAINING - Stat Focus
		"Combat Training: {ADJECTIVE} {LOCATION}",
		"Skill Development: {CODE_NAME}",
		"The {ADJECTIVE} Training Program",
		"Mastery at {LOCATION}",
		"Elite Training: {CODE_NAME}",
	},
	2: { // HEIST - Money/Shadow Coin Focus  
		"The {ADJECTIVE} {LOCATION} Job",
		"Operation {CODE_NAME}",
		"{ADJECTIVE} {ITEM} Heist",
		"The {LOCATION} Break-In",
		"Midnight at {LOCATION}",
	},
	3: { // RAID - Item Drop Focus
		"Raid on {LOCATION}",
		"The {ADJECTIVE} Acquisition",
		"Looting {LOCATION}",
		"Supply Run: {CODE_NAME}",
		"The {LOCATION} Plunder",
	},
}

var OperationAdjectives = []string{
	"Silent", "Bloody", "Perfect", "Midnight", "Golden", "Shadow", "Diamond", "Steel",
	"Crimson", "Silver", "Black", "Emerald", "Frozen", "Burning", "Electric", "Phantom",
	"Deadly", "Swift", "Brutal", "Elegant", "Savage", "Clever", "Bold", "Ruthless",
}

var OperationLocations = []string{
	"Bank", "Casino", "Museum", "Warehouse", "Mansion", "Laboratory", "Factory", "Hotel",
	"Gallery", "Office Tower", "Penthouse", "Vault", "Compound", "Estate", "Facility",
	"Headquarters", "Nightclub", "Restaurant", "Mall", "Airport", "Harbor", "Station",
}

var OperationItems = []string{
	"Diamond", "Data", "Painting", "Gold", "Documents", "Prototype", "Cash", "Jewels",
	"Files", "Blueprint", "Statue", "Coin", "Artifact", "Sample", "Drive", "Code",
}

var OperationCodeNames = []string{
	"Blackout", "Phoenix", "Viper", "Thunder", "Eclipse", "Tempest", "Falcon", "Dragon",
	"Midnight", "Crimson", "Phantom", "Lightning", "Shadow", "Storm", "Blaze", "Frost",
	"Reaper", "Serpent", "Raven", "Wolf", "Tiger", "Eagle", "Shark", "Panther",
}

var OperationFactions = []string{
	"the Syndicate", "Corporate Elite", "the Underground", "City Council", "the Cartel",
	"Police Department", "the Yakuza", "Government Agents", "the Mafia", "Tech Giants",
	"the Resistance", "Crime Families", "the Network", "Shadow Organization", "the Bureau",
}

// Story Node Templates
var NodeStoryTemplates = map[string][]string{
	"start": {
		"You stand outside {LOCATION}, studying the {TIME_OF_DAY} shadows. {PLAYER_1} signals from across the street - the target is inside.",
		"The plan is simple: get in, {OBJECTIVE}, and get out. {PLAYER_1} has been watching the {LOCATION} for hours.",
		"After weeks of planning, tonight is the night. The {LOCATION} looks quiet, but {PLAYER_1} warns you about increased security.",
		"You grip the {TOOL} tightly as you approach {LOCATION}. {PLAYER_1} and {PLAYER_2} are in position.",
	},
	"infiltration": {
		"You slip through the shadows toward {LOCATION}. {PLAYER_1} whispers through the radio - security patterns look normal.",
		"The perimeter of {LOCATION} seems quiet, but appearances can be deceiving. You signal {PLAYER_1} to move into position.",
		"Every step toward {LOCATION} could be your last if you're spotted. {PLAYER_1} covers your approach from the rooftop.",
		"The outer defenses of {LOCATION} are impressive, but you've studied the blueprints. {PLAYER_1} points out the weak spot.",
	},
	"action": {
		"Adrenaline pumps as you {ACTION_VERB} through the {LOCATION}. Every shadow could hide danger.",
		"The {LOCATION} is {ATMOSPHERE}. You need to {ACTION_VERB} carefully to avoid detection.",
		"Time is running out. You {ACTION_VERB} faster, knowing {PLAYER_1} is counting on you.",
		"The {OBSTACLE} blocks your path. You'll need to {ACTION_VERB} around it somehow.",
		"Inside {LOCATION}, you make steady progress toward your goal. {PLAYER_1} keeps watch while you work.",
		"The layout of {LOCATION} matches the intelligence reports. You and {PLAYER_1} move with purpose.",
	},
	"conflict": {
		"Suddenly, {ENEMY_TYPE} appears! {PLAYER_1} shouts a warning as the situation escalates.",
		"The {LOCATION} erupts into chaos. {ENEMY_TYPE} blocks your escape route.",
		"Your cover is blown! {ENEMY_TYPE} spots you and raises the alarm.",
		"A {ENEMY_TYPE} steps into view, hand moving toward their weapon. This could get ugly.",
		"Things go sideways fast when {ENEMY_TYPE} rounds the corner. {PLAYER_1} draws their weapon.",
		"The mission takes a dangerous turn as {ENEMY_TYPE} discovers your presence in {LOCATION}.",
	},
	"escalation": {
		"Alarms blare throughout {LOCATION} as security swarms your position. {PLAYER_1} fights desperately to clear an escape route.",
		"The whole operation is falling apart! {ENEMY_TYPE} pours into {LOCATION} from every entrance.",
		"Sirens wail in the distance as reinforcements race toward {LOCATION}. {PLAYER_1} shouts for you to move faster.",
		"Chaos engulfs {LOCATION} as the situation spirals out of control. You and {PLAYER_1} are running out of options.",
		"The {LOCATION} becomes a war zone. {PLAYER_1} covers your advance while bullets fly overhead.",
	},
	"climax": {
		"This is it - the final moment. Everything depends on your next move in {LOCATION}. {PLAYER_1} gives you a determined nod.",
		"With {ENEMY_TYPE} closing in from all sides, you make one last desperate push in {LOCATION}. {PLAYER_1} fights beside you.",
		"The fate of the entire operation hangs in the balance. You and {PLAYER_1} face overwhelming odds in {LOCATION}.",
		"No room for error now. You steel yourself for the final confrontation in {LOCATION} while {PLAYER_1} covers your back.",
		"The endgame is here. With {PLAYER_1} by your side, you prepare for the climactic showdown in {LOCATION}.",
	},
	"success": {
		"Mission accomplished! You escape with {REWARD}. {PLAYER_1} grins as you disappear into the night.",
		"Perfect execution. The {OBJECTIVE} is complete and {PLAYER_1} confirms the coast is clear.",
		"Against all odds, you pulled it off. {PLAYER_1} and {PLAYER_2} celebrate your success.",
		"The job is done. You've earned {REWARD} and the respect of {PLAYER_1}.",
	},
	"failure": {
		"Things went sideways fast. You barely escape with {PARTIAL_REWARD}, but {PLAYER_1} got you out alive.",
		"The operation is compromised. {PLAYER_1} creates a distraction while you flee with what you can.",
		"Not everything went to plan, but you salvaged {PARTIAL_REWARD} from the disaster.",
		"Sirens wail in the distance. {PLAYER_1} pulls you away as the situation deteriorates.",
	},
}

// Dynamic replacement words
var TimeOfDay = []string{"evening", "midnight", "dawn", "twilight", "early morning", "late night"}
var Objectives = []string{"steal the data", "retrieve the package", "plant the device", "gather intelligence", "eliminate the target", "secure the area"}
var Tools = []string{"lockpick", "access card", "USB drive", "decoder", "scanner", "tablet"}
var ActionVerbs = []string{"sneak", "move", "advance", "proceed", "navigate", "slip"}
var Atmospheres = []string{"eerily quiet", "buzzing with activity", "dimly lit", "heavily guarded", "filled with smoke", "crawling with security"}
var Obstacles = []string{"security door", "laser grid", "guard patrol", "camera system", "motion detector", "pressure plate"}
var EnemyTypes = []string{"security guard", "police officer", "bouncer", "gangster", "detective", "federal agent"}
var Rewards = []string{"the data", "a briefcase of cash", "valuable intel", "the prototype", "precious diamonds", "classified documents"}
var PartialRewards = []string{"some data", "a few bills", "partial intel", "backup files", "minor gems", "random documents"}

// Choice Templates
var ChoiceTemplates = map[string][]string{
	"stealth": {
		"Sneak through the shadows",
		"Use the service entrance",
		"Disable the security system",
		"Create a distraction",
		"Wait for the patrol to pass",
	},
	"force": {
		"Fight your way through",
		"Smash through the window",
		"Overwhelm with force",
		"Charge straight in",
		"Use explosive entry",
	},
	"tech": {
		"Hack the security system",
		"Use electronic lockpick",
		"Deploy surveillance drone",
		"Override the controls",
		"Access the mainframe",
	},
	"social": {
		"Bluff your way past",
		"Bribe the guard",
		"Use your reputation",
		"Negotiate passage",
		"Charm your way in",
	},
}

// Difficulty scaling
var DifficultyConfig = map[uint8]struct {
	MinNodes        int
	MaxNodes        int
	BasePrisonChance float64
	BaseReward      uint
}{
	models.DIFFICULTY_SHORT: {
		MinNodes:         2,
		MaxNodes:         4,
		BasePrisonChance: 5.0,
		BaseReward:       500,
	},
	models.DIFFICULTY_MEDIUM: {
		MinNodes:         4,
		MaxNodes:         7,
		BasePrisonChance: 10.0,
		BaseReward:       1500,
	},
	models.DIFFICULTY_LONG: {
		MinNodes:         6,
		MaxNodes:         10,
		BasePrisonChance: 15.0,
		BaseReward:       5000,
	},
}

// Standard Node IDs
const (
	NODE_ID_START       uint = 1
	NODE_ID_END_SUCCESS uint = 2
	NODE_ID_END_FAILURE uint = 3
)

// Special Operation Base Values and Multipliers
const (
	// Base experience rewards
	BASE_NODE_EXPERIENCE        float64 = 5.0
	STAT_CHECK_BONUS_EXPERIENCE float64 = 5.0
	
	// Success calculation weights
	LUCK_WEIGHT                 float64 = 0.3  // 30% luck
	SKILL_WEIGHT                float64 = 0.7  // 70% stat-based
	DEFAULT_SUCCESS_RATE        float64 = 0.7  // 70% (fallback for special cases)
	
	// Difficulty multipliers for stat requirements
	EASY_STAT_MULTIPLIER       float64 = 0.5   // 50% of user's stats
	MEDIUM_STAT_MULTIPLIER     float64 = 1.0   // 100% of user's stats  
	HARD_STAT_MULTIPLIER       float64 = 1.5   // 150% of user's stats
	
	// Difficulty multipliers for rewards
	EASY_REWARD_MULTIPLIER     float64 = 0.6   // 60% rewards
	MEDIUM_REWARD_MULTIPLIER   float64 = 1.0   // 100% rewards
	HARD_REWARD_MULTIPLIER     float64 = 1.4   // 140% rewards
	
	// Risk level chances (per 100) - Adjusted to target ~50-60% prison/hospital rate on failure
	LOW_RISK_PRISON_CHANCE     float64 = 0.8   // 0.8% (was 1%)
	LOW_RISK_HOSPITAL_CHANCE   float64 = 0.8   // 0.8% (was 1%)
	MEDIUM_RISK_PRISON_CHANCE  float64 = 1.2   // 1.2% (was 2%)
	MEDIUM_RISK_HOSPITAL_CHANCE float64 = 1.2   // 1.2% (was 2%)
	HIGH_RISK_PRISON_CHANCE    float64 = 2.5   // 2.5% (was 5%)
	HIGH_RISK_HOSPITAL_CHANCE  float64 = 2.5   // 2.5% (was 5%)
	
	// Maximum accumulated risk chances (caps) - Set to target 50-60% combined rate
	MAX_PRISON_CHANCE_CAP      float64 = 15.0  // 15% maximum (was 25%)
	MAX_HOSPITAL_CHANCE_CAP    float64 = 15.0  // 15% maximum (was 25%)
	
	// Energy costs (removed prestige and level requirements)
	EASY_ENERGY_COST           uint = 50
	MEDIUM_ENERGY_COST         uint = 150
	HARD_ENERGY_COST           uint = 300
	
	// Random variation range for stat requirements (±20%)
	STAT_REQUIREMENT_VARIATION float64 = 0.2
	
	// Money requirement limits for special operations
	MAX_CHOICE_MONEY_REQUIREMENT uint = 50000  // Maximum money any choice can require (50k)
	MIN_CHOICE_MONEY_REQUIREMENT uint = 100    // Minimum money requirement to avoid tiny amounts
	
	// Daily limits
	DAILY_SPECIAL_RUN_LIMIT uint8 = 3
)

// Default player names for story injection when no active players found
var DefaultPlayerNames = []string{
	"Shadow", "Ghost", "Phantom", "Raven", "Wolf", "Viper", "Fox", "Hawk",
	"Eagle", "Tiger", "Dragon", "Snake", "Lion", "Panther", "Cobra", "Falcon",
}

// Story node types
const (
	NODE_TYPE_START   = "start"
	NODE_TYPE_ACTION  = "action"
	NODE_TYPE_SUCCESS = "success"
	NODE_TYPE_FAILURE = "failure"
)

// Risk levels (same as in models but here for consistency)
const (
	RISK_LOW    uint8 = 1
	RISK_MEDIUM uint8 = 2
	RISK_HIGH   uint8 = 3
)

// Special Run Error Codes (used for internal error handling)
const (
	SPECIAL_RUN_ERROR_STAT_REQUIREMENT_FAILED = 1001
	SPECIAL_RUN_ERROR_INSUFFICIENT_MONEY      = 1002
	SPECIAL_RUN_ERROR_INVALID_CHOICE          = 1003
	SPECIAL_RUN_ERROR_OPERATION_FAILED_PRISON = 1004
	SPECIAL_RUN_ERROR_OPERATION_FAILED_HOSPITAL = 1005
	SPECIAL_RUN_ERROR_NO_ACTIVE_SESSION       = 1006
	SPECIAL_RUN_ERROR_SESSION_NOT_FOUND       = 1007
	SPECIAL_RUN_ERROR_INVALID_DIFFICULTY      = 1008
	SPECIAL_RUN_ERROR_INVALID_CATEGORY        = 1009
	SPECIAL_RUN_ERROR_INSUFFICIENT_LEVEL      = 1010
	SPECIAL_RUN_ERROR_INSUFFICIENT_PRESTIGE   = 1011
	SPECIAL_RUN_ERROR_INSUFFICIENT_ENERGY     = 1012
	SPECIAL_RUN_ERROR_DAILY_LIMIT_REACHED     = 1013
	SPECIAL_RUN_ERROR_ALREADY_ACTIVE          = 1014
	SPECIAL_RUN_ERROR_SKILL_FAILED_RANDOM     = 1015
	SPECIAL_RUN_ERROR_BAD_LUCK_RANDOM         = 1016
	
	// Additional Error Codes for Helper Functions
	SPECIAL_RUN_ERROR_ALREADY_ACTIVE_SESSION = 1017
	SPECIAL_RUN_ERROR_USER_NOT_FOUND         = 1018
	SPECIAL_RUN_ERROR_DEDUCT_ENERGY_FAILED   = 1019
	SPECIAL_RUN_ERROR_GENERATE_OP_FAILED     = 1020
	SPECIAL_RUN_ERROR_CREATE_SESSION_FAILED  = 1021
	SPECIAL_RUN_ERROR_CREATE_EFFECTS_FAILED  = 1022
	SPECIAL_RUN_ERROR_SESSION_NODE_NOT_FOUND = 1023
	SPECIAL_RUN_ERROR_SESSION_CHOICES_NOT_FOUND = 1024
	SPECIAL_RUN_ERROR_SESSION_EFFECTS_NOT_FOUND = 1025
	SPECIAL_RUN_ERROR_CREATE_NODE_FAILED     = 1026
	SPECIAL_RUN_ERROR_CREATE_CHOICES_FAILED  = 1027
)

// Special Run Message Keys for Localization
const (
	// Success messages
	SPECIAL_RUN_CHOICE_SUCCESS        = "specialRun.choice.success"
	SPECIAL_RUN_CHOICE_FAILED         = "specialRun.choice.failed"
	SPECIAL_RUN_OPERATION_COMPLETED   = "specialRun.operation.completed"
	SPECIAL_RUN_START_SUCCESS         = "specialRun.start.success"
	
	// Failure messages (prison/hospital - still success HTTP codes)
	SPECIAL_RUN_OPERATION_FAILED_PRISON = "specialRun.operation.failed.prison"
	SPECIAL_RUN_OPERATION_FAILED_HOSPITAL = "specialRun.operation.failed.hospital"
	
	// Error messages (validation failures - 400 HTTP codes)
	SPECIAL_RUN_NO_ACTIVE_SESSION     = "specialRun.error.noActiveSession"
	SPECIAL_RUN_SESSION_NOT_FOUND     = "specialRun.error.sessionNotFound"
	SPECIAL_RUN_STAT_REQUIREMENT_FAILED = "specialRun.error.statRequirementFailed"
	SPECIAL_RUN_INSUFFICIENT_MONEY    = "specialRun.error.insufficientMoney"
	SPECIAL_RUN_INVALID_CHOICE        = "specialRun.error.invalidChoice"
	SPECIAL_RUN_INVALID_DIFFICULTY    = "specialRun.error.invalidDifficulty"
	SPECIAL_RUN_INVALID_CATEGORY      = "specialRun.error.invalidCategory"
	SPECIAL_RUN_INSUFFICIENT_LEVEL    = "specialRun.error.insufficientLevel"
	SPECIAL_RUN_INSUFFICIENT_PRESTIGE = "specialRun.error.insufficientPrestige"
	SPECIAL_RUN_INSUFFICIENT_ENERGY   = "specialRun.error.insufficientEnergy"
	SPECIAL_RUN_DAILY_LIMIT_REACHED   = "specialRun.error.dailyLimitReached"
	SPECIAL_RUN_ALREADY_ACTIVE        = "specialRun.error.alreadyActiveSession"
	
	// Special Run Localized Message Keys  
	SPECIAL_RUN_KEY_PRISON_OUTCOME     = "special_run_prison_outcome"
	SPECIAL_RUN_KEY_HOSPITAL_OUTCOME   = "special_run_hospital_outcome"
	SPECIAL_RUN_KEY_SUCCESS_OUTCOME    = "special_run_success_outcome"
	SPECIAL_RUN_KEY_NO_OPERATIONS      = "special_run_no_operations"
	SPECIAL_RUN_KEY_SESSION_EXPIRED    = "special_run_session_expired"
	SPECIAL_RUN_KEY_ALREADY_COMPLETED  = "special_run_already_completed"
	SPECIAL_RUN_KEY_INVALID_CHOICE     = "special_run_invalid_choice"
	SPECIAL_RUN_KEY_SKILL_FAILED       = "special_run_skill_failed"
	SPECIAL_RUN_KEY_BAD_LUCK           = "special_run_bad_luck"
	SPECIAL_RUN_KEY_RANDOM_FAILURE     = "special_run_random_failure"
	
	// Category Bonus Messages
	SPECIAL_RUN_KEY_TRAINING_BONUS = "special_run_training_bonus"
	SPECIAL_RUN_KEY_HEIST_BONUS    = "special_run_heist_bonus"
	SPECIAL_RUN_KEY_RAID_BONUS     = "special_run_raid_bonus"
	
	// Error Message Keys for Helpers
	SPECIAL_RUN_KEY_ACTIVE_SESSION        = "special_run_active_session"
	SPECIAL_RUN_KEY_USER_NOT_FOUND        = "special_run_user_not_found"
	SPECIAL_RUN_KEY_INSUFFICIENT_ENERGY   = "special_run_insufficient_energy"
	SPECIAL_RUN_KEY_DEDUCT_ENERGY_FAILED  = "special_run_deduct_energy_failed"
	SPECIAL_RUN_KEY_GENERATE_OP_FAILED    = "special_run_generate_operation_failed"
	SPECIAL_RUN_KEY_CREATE_SESSION_FAILED = "special_run_create_session_failed"
	SPECIAL_RUN_KEY_CREATE_EFFECTS_FAILED = "special_run_create_effects_failed"
	SPECIAL_RUN_KEY_SESSION_NODE_NOT_FOUND = "special_run_session_node_not_found"
	SPECIAL_RUN_KEY_SESSION_CHOICES_NOT_FOUND = "special_run_session_choices_not_found"
	SPECIAL_RUN_KEY_SESSION_EFFECTS_NOT_FOUND = "special_run_session_effects_not_found"
	SPECIAL_RUN_KEY_CREATE_NODE_FAILED    = "special_run_create_node_failed"
	SPECIAL_RUN_KEY_CREATE_CHOICES_FAILED = "special_run_create_choices_failed"
	SPECIAL_RUN_KEY_SUCCESS_MESSAGE       = "special_run_success_message"
	SPECIAL_RUN_KEY_FAILURE_MESSAGE       = "special_run_failure_message"
) 