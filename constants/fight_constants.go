package constants

const (
	// Cooldown times
	NEXT_ATTACK_COOLDOWN = 30         // 30 minutes cooldown for attacker
	NEXT_ATTACK_COOLDOWN_FOR_TARGET = 60 // 60 minutes cooldown for target
	
	// Fight Result Types
	RESULT_TYPE_DEFENDER_CHARISMA_DODGE = 1
	RESULT_TYPE_DEFENDER_WIN            = 2
	RESULT_TYPE_ATTACKER_WIN            = 3
	RESULT_TYPE_END_AFTER_TURNS         = 4
	RESULT_TYPE_UNEXPECTED_SYSTEM_ERROR = 5

	// Yield and Bounty Constants
	BASE_YIELD_PERCENTAGE   = 0.05 // 5% base yield
	SAFE_LEVEL_BOUNDARY     = 3    // Level difference before penalties/benefits apply
	MAX_BOUNTY_MULTIPLIER   = 3.0  // Maximum bounty multiplier (300%)
	BOUNTY_POINTS_PER_LEVEL = 10   // Each bounty level equals 10% yield - 10 BP = 100% yield

	// Level Bonus Constants
	BONUS_PER_LEVEL_OVER_BOUNDARY    = 0.1  // 10% bonus per level over boundary
	PENALTY_PER_LEVEL_UNDER_BOUNDARY = 0.05 // 5% penalty per level under boundary
	MIN_YIELD_PERCENTAGE             = 0.1  // Minimum 10% yield

	// Yield Saturation Points (for diminishing returns on absolute yield)
	MONEY_YIELD_SATURATION_POINT = 250000.0 // Yield approaches this value
	STAT_YIELD_SATURATION_POINT  = 250.0    // For Str, Dex, Int, Cha yields

	// Prestige
	PVP_PRESTIGE_BASE_GAIN = 1000.00
	LOSER_PRESTIGE_MULTIPLIER = 0.2

	// Bullying Constants
	BULLYING_MULTIPLIER = 15  // Points per level over boundary
	MAX_BULLYING_POINTS = 100 // Maximum bullying points that can be received
	BULLING_REDUCTION_FACTOR_FOR_LOWER_LEVEL_ATTACKER = 0.5

	// Fight Message Types
	FIGHT_MSG_CRITICAL_HIT      = "fight.criticalHitSuccess"  // Critical hit message
	FIGHT_MSG_PLAYER_HOSPITALIZED = "fight.playerHospitalized" // Player hospitalized message

	// Attack and Defense Constants
	MIN_DAMAGE              = 1.0  // Minimum damage dealt even when defense is high
	CRITICAL_HIT_MULTIPLIER = 1.75 // Damage multiplier for critical hits
	
	// Health and Status Constants
	MAX_HEALTH_RATIO     = 0.75 // Health ratio above which damage is not reduced
	MIN_HEALTH_RATIO     = 0.10 // Health ratio below which damage is minimum
	MAX_DAMAGE_MULTIPLIER = 1.0  // No damage reduction at high health
	MIN_DAMAGE_MULTIPLIER = 0.25 // Reduced damage at low health
	
	// Dodge and Initiative Constants
	BASE_DODGE_CHANCE     = 0.05 // Base chance to dodge an attack
	MAX_DODGE_CHANCE      = 0.30 // Maximum possible dodge chance
	DODGE_INFLUENCE_FACTOR = 0.5  // How much dexterity affects dodge chance
	
	// Charisma dodge constants
	BASE_CHARISMA_DODGE_CHANCE = 0.05 // Base chance at 1.5x charisma ratio
	MAX_CHARISMA_DODGE_CHANCE = 0.25  // Maximum chance at 5x charisma ratio
	MIN_CHARISMA_RATIO       = 1.5   // Minimum ratio to activate charisma dodge
	MAX_CHARISMA_RATIO       = 5.0   // Ratio at which charisma dodge is maximum
	
	// Initiative constants
	INITIATIVE_STAT_WEIGHT_DEX = 0.6 // Weight of dexterity in initiative calculation
	INITIATIVE_STAT_WEIGHT_INT = 0.4 // Weight of intelligence in initiative calculation
	
	// Critical hit constants
	BASE_CRIT_CHANCE = 0.05 // Base chance for critical hit
	MAX_CRIT_CHANCE  = 0.10 // Maximum critical hit chance
	MIN_CRIT_CHANCE  = 0.01 // Minimum critical hit chance
	
	// Random damage variation
	MIN_DAMAGE_VARIANCE = 0.8 // Minimum damage multiplier in randomization
	MAX_DAMAGE_VARIANCE = 1.2 // Maximum damage multiplier in randomization
	
	// Stats influence on damage and defense
	STRENGTH_DMG_WEIGHT     = 0.45 // Strength influence on damage
	DEXTERITY_DMG_WEIGHT    = 0.25 // Dexterity influence on damage
	INTELLIGENCE_DMG_WEIGHT = 0.30 // Intelligence influence on damage
	
	STRENGTH_DEF_WEIGHT      = 0.2  // Strength influence on defense
	DEXTERITY_DEF_WEIGHT     = 0.4  // Dexterity influence on defense
	INTELLIGENCE_DEF_WEIGHT  = 0.4  // Intelligence influence on defense
	
	// Base stats
	BASE_DAMAGE  = 2.0 // Base damage without any weapons
	BASE_DEFENSE = 1.0 // Base defense without any armor
	
	// Hospitalization constants
	HOSPITAL_BASE_DURATION      = 300 // Base duration in seconds (5 minutes)
	HOSPITAL_DURATION_PER_LEVEL = 30  // Additional seconds per level
	HOSPITAL_MAX_DURATION       = 3600 // Maximum hospital stay (1 hour)
	HOSPITAL_ROUND_TO_MINUTES   = 60  // Round duration to nearest minute

	LOGARITHMIC_SCALING_FACTOR = 25.00 // Factor for logarithmic scaling

	FIGHT_MAX_ROUNDS = 5 // Maximum rounds in a fight	
)
