package constants

const (
	// Group Fight Types
	GROUP_FIGHT_TYPE_BOT_VS_PLAYER = 1
	GROUP_FIGHT_TYPE_PLAYER_VS_PLAYER = 2

	// Group Fight Goals
	GROUP_FIGHT_GOAL_BLOCKADE = 1
	GROUP_FIGHT_GOAL_TERRITORY_CONTROL = 2 // Future expansion
	GROUP_FIGHT_GOAL_RESOURCE_CONTROL = 3  // Future expansion

	// Group Fight Status (already in enums.go, but keeping here for reference)
	// GROUP_FIGHT_STATUS_PREPARING = 0
	// GROUP_FIGHT_STATUS_FIGHTING = 1
	// GROUP_FIGHT_STATUS_FINISHED = 2

	// Group Fight Sides
	GROUP_FIGHT_SIDE_ATTACKER = 1
	GROUP_FIGHT_SIDE_DEFENDER = 2

	// Group Fight User Status
	GROUP_FIGHT_USER_STATUS_NOT_IN_FIGHT = 0
	GROUP_FIGHT_USER_STATUS_IN_FIGHT = 1
	GROUP_FIGHT_USER_STATUS_DEFEATED = 2

	// Group Fight User Roles
	GROUP_FIGHT_USER_ROLE_USER = 1
	GROUP_FIGHT_USER_ROLE_BOT = 2

	// Boss Fight Grades
	GROUP_FIGHT_GRADE_WEAK   = 1
	GROUP_FIGHT_GRADE_MIDDLE = 2
	GROUP_FIGHT_GRADE_STRONG = 3

	// Boss Fight Configuration
	GROUP_FIGHT_BOSS_COUNT                          = 1
	GROUP_FIGHT_MINION_COUNT                        = 9  // Legacy fallback - actual count is now dynamic (1-10)
	GROUP_FIGHT_DYNAMIC_MINION_MIN                  = 1  // Minimum minions in a group fight
	GROUP_FIGHT_DYNAMIC_MINION_MAX                  = 10 // Maximum minions in a group fight
	GROUP_FIGHT_BOSS_STRENGTH_MULTIPLIER            = 1.5
	GROUP_FIGHT_BOSS_PRESTIGE_RANK_RANGE_STRONG_MIN = 1
	GROUP_FIGHT_BOSS_PRESTIGE_RANK_RANGE_STRONG_MAX = 2
	GROUP_FIGHT_BOSS_PRESTIGE_RANK_RANGE_MIDDLE_MIN = 1
	GROUP_FIGHT_BOSS_PRESTIGE_RANK_RANGE_MIDDLE_MAX = 3
	GROUP_FIGHT_BOSS_PRESTIGE_RANK_RANGE_WEAK_MIN   = 1
	GROUP_FIGHT_BOSS_PRESTIGE_RANK_RANGE_WEAK_MAX   = 5
	GROUP_FIGHT_BOSS_NAME_PREFIX                    = "BOSS"

	// Reward Scaling
	REWARD_DAMAGE_DEALT_WEIGHT = 0.7
	REWARD_DAMAGE_TAKEN_WEIGHT = 0.3
	GROUP_FIGHT_ROUND_REWARD_PERCENTAGE = 0.1 // Each round gives 10% of the total participation bonus

	// Bot Group Fight Configuration
	GROUP_FIGHT_BOT_GANG_NAME_PREFIX = "Bot Group"
	GROUP_FIGHT_MIN_BOTS_PER_FIGHT = 3
	GROUP_FIGHT_MAX_BOTS_PER_FIGHT = 8
	GROUP_FIGHT_BOT_POWER_RATIO_TO_TOP_30 = 1.2  // Bots 20% stronger than top 30 players
	GROUP_FIGHT_BOT_POWER_RATIO_ALTERNATIVE = 5.0 // Alternative: 5:1 ratio if top players too weak

	// Fight Creation (Simplified)
	GROUP_FIGHT_CREATION_CHANCE_PERCENT = 15 // 15% chance per hour to create new fight
	GROUP_FIGHT_MAX_DAILY_FIGHTS = 4 // Maximum number of group fights per day

	// Target Selection
	GROUP_FIGHT_STREET_TARGET_WEIGHT = 80 // 80% chance to target streets
	GROUP_FIGHT_BUILDING_TARGET_WEIGHT = 15 // 15% chance to target buildings
	GROUP_FIGHT_PROPERTY_TARGET_WEIGHT = 5 // 5% chance to target properties

	// Player Participation
	GROUP_FIGHT_MIN_PLAYERS_TO_START = 2 // Minimum players needed to start fight
	GROUP_FIGHT_MAX_PLAYERS_PER_SIDE = 20 // Maximum players per side

	// Rewards and Penalties
	GROUP_FIGHT_VICTORY_MONEY_BONUS = 10000.0
	GROUP_FIGHT_VICTORY_EXPERIENCE_BONUS = 1000.0
	GROUP_FIGHT_VICTORY_PRESTIGE_BONUS = 30.0
	GROUP_FIGHT_VICTORY_SHADOW_COIN_BONUS = 15.0
	GROUP_FIGHT_PARTICIPATION_MONEY_BONUS = 5000.0
	GROUP_FIGHT_PARTICIPATION_EXPERIENCE_BONUS = 300.0
	GROUP_FIGHT_PARTICIPATION_PRESTIGE_BONUS = 12.0
	GROUP_FIGHT_PARTICIPATION_SHADOW_COIN_BONUS = 12.0
	
	// Performance-based reward multipliers
	GROUP_FIGHT_HIGH_PERFORMER_MULTIPLIER = 1.5    // Top damage dealers get 50% bonus
	GROUP_FIGHT_MVP_MULTIPLIER = 2.0               // MVP (highest damage) gets 100% bonus
	GROUP_FIGHT_MINIMUM_DAMAGE_FOR_REWARDS = 10.0  // Minimum damage to get performance bonuses

	// Time to prepare for a group fight
	GROUP_FIGHT_PREPARATION_MIN_TIME = 10
	GROUP_FIGHT_PREPARATION_MAX_TIME = 40

	// Group Fight Rounds
	GROUP_FIGHT_ROUNDS_MIN = 20
	GROUP_FIGHT_ROUNDS_MAX = 75

	// Bot Creation for Group Fights
	GROUP_FIGHT_BOT_BASE_LEVEL = 15
	GROUP_FIGHT_BOT_LEVEL_VARIANCE = 10
	GROUP_FIGHT_BOT_CLASS_GANGSTER_WEIGHT = 50 // 50% chance for gangster class
	GROUP_FIGHT_BOT_CLASS_DETECTIVE_WEIGHT = 30 // 30% chance for detective class
	GROUP_FIGHT_BOT_CLASS_BUSINESSMAN_WEIGHT = 20 // 20% chance for businessman class

	// Blockade Effects
	BLOCKADE_EFFECT_RADIUS = 1 // Blocks adjacent areas too
	BLOCKADE_JOB_EFFICIENCY_PENALTY = 0.5 // 50% job efficiency in blocked areas
	BLOCKADE_MOVEMENT_ENERGY_COST_MULTIPLIER = 2.0 // 2x energy cost to move through

	// Group Fight Combat Constants
	GROUP_FIGHT_CRIT_INFLUENCE_FACTOR = 0.3
	GROUP_FIGHT_CRIT_INFLUENCE_MIN    = -0.04
	GROUP_FIGHT_CRIT_INFLUENCE_MAX    = 0.04
	GROUP_FIGHT_DODGE_INFLUENCE_FACTOR = 0.5
	GROUP_FIGHT_DODGE_INFLUENCE_MIN    = -0.25
	GROUP_FIGHT_DODGE_INFLUENCE_MAX    = 0.25

	// Defense Penetration System
	BASE_DEFENSE_PENETRATION    = 0.2  // 20% of defense is ignored by default
	MAX_DAMAGE_DEFENSE_RATIO    = 3.0  // If attacker's damage is 3x defender's defense
	MAX_PENETRATION_BONUS       = 0.3  // They get up to 30% additional penetration
	LEVEL_PENETRATION_FACTOR    = 0.05 // 5% additional penetration per level difference
	MAX_LEVEL_PENETRATION      = 0.25 // Cap at 25% from level difference

	// Minimum Values
	MIN_GROUP_FIGHT_DAMAGE = 1.0

	// Group Fight Damage Scaling
	GROUP_FIGHT_DAMAGE_SCALE_FACTOR = 15.0  // Divide damage/defense by this to make fights longer and more strategic

	// --- Group Fight Bot Penalty System ---
	GROUP_FIGHT_BOT_MIN_PENALTY_PERCENT         = 20   // Minimum penalty percentage (15%)
	GROUP_FIGHT_BOT_MAX_PENALTY_PERCENT         = 75   // Maximum penalty percentage (50%)
)

// Bot group name templates for variety
var GROUP_FIGHT_BOT_GANG_NAMES = []string{
	"Street Raiders",
	"Urban Hunters",
	"City Prowlers",
	"Street Patrol",
	"District Watch",
	"Night Guard",
	"Street Force",
	"Urban Unit",
	"City Patrol",
	"Street Watch",
}