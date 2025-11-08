package constants

// Upgrade success chance percentages by grade
var UPGRADE_SUCCESS_CHANCE = []int{
	75, // +0 to +1: 75% success
	60, // +1 to +2: 60% success
	45, // +2 to +3: 45% success
	30, // +3 to +4: 30% success
	15, // +4 to +5: 15% success
	10, // +5 to +6: 10% success
	5,  // +6 to +7: 5% success
	3,  // +7 to +8: 3% success
	2,  // +8 to +9: 2% success
	1,  // +9 to +10: 1% success
}

// Upgrade cost multiplier (cost = item_base_price * current_grade * UPGRADE_COST_MULTIPLIER)
const UPGRADE_COST_MULTIPLIER = 0.5

// Safe grade threshold - grades below this won't be destroyed on failure
const SAFE_UPGRADE_THRESHOLD = 3

// Additional safety cost multiplier (safety_cost = upgrade_cost * SAFETY_COST_MULTIPLIER)
const SAFETY_COST_MULTIPLIER = 1.5

// Stat improvement per grade (10% increase per grade)
// const STAT_INCREASE_PER_GRADE = 0.1 // Commenting out the old constant

// UPGRADE_INCREASE_PERCENT_BY_GRADE defines the *percentage increase* relative to the base stat for each grade.
// Index 0 corresponds to Grade 1 (+10%), Index 1 to Grade 2 (+25%), and so on.
// The calculation becomes: NewStat = BaseStat * (1 + IncreasePercent)
// Example: Grade 1 = Base * (1 + 0.10), Grade 2 = Base * (1 + 0.25), Grade 10 = Base * (1 + 3.25)
var UPGRADE_INCREASE_PERCENT_BY_GRADE = []float64{
	0.10, // Grade 1 (+10% increase from base)
	0.125, // Grade 2 (+12.5% increase from base)
	0.15, // Grade 3 (+15% increase from base)
	0.20, // Grade 4 (+17.5% increase from base)
	0.25, // Grade 5 (+20% increase from base)
	0.30, // Grade 6 (+22.5% increase from base)
	0.375, // Grade 7 (+25% increase from base)
	0.45, // Grade 8 (+27.5% increase from base)
	0.525, // Grade 9 (+30% increase from base)
	0.65, // Grade 10 (+32.5% increase from base)
	// Add more percentages if MAX_UPGRADE_GRADE is higher
}

// MAX_UPGRADE_GRADE defines the highest grade an item can reach.
// This should match the number of entries in UPGRADE_INCREASE_PERCENT_BY_GRADE.
const MAX_UPGRADE_GRADE = 10

// Percentage chance that an item is destroyed on upgrade failure (0-100)
const UPGRADE_FAILURE_DESTRUCTION_CHANCE = 50

// Item quality generation chances (adding up to 100%)
const (
	QUALITY_CHANCE_COMMON    = 0.75 // 75% chance
	QUALITY_CHANCE_RARE      = 0.20 // 20% chance
	QUALITY_CHANCE_EPIC      = 0.04 // 4% chance
	QUALITY_CHANCE_LEGENDARY = 0.01 // 1% chance
)

// Quality base stat multipliers
const (
	QUALITY_BASE_MULT_COMMON    = 1.0
	QUALITY_BASE_MULT_RARE      = 1.4
	QUALITY_BASE_MULT_EPIC      = 1.8
	QUALITY_BASE_MULT_LEGENDARY = 2.5
)

// Quality sub-property multipliers
const (
	QUALITY_SUB_MULT_COMMON    = 1.0
	QUALITY_SUB_MULT_RARE      = 1.2
	QUALITY_SUB_MULT_EPIC      = 1.4
	QUALITY_SUB_MULT_LEGENDARY = 1.7
)

// Item generation parameters
const (
	MAX_SUB_PROPERTIES      = 3   // Maximum number of sub-properties per item
	ITEM_BASE_MULT_MIN      = 0.8 // Minimum multiplier for base stats
	ITEM_BASE_MULT_MAX      = 1.2 // Maximum multiplier for base stats
	ITEM_SUB_PROP_CHANCE    = 0.3 // 30% chance for each sub-property
	ITEM_SUB_PROP_MULT_MIN  = 0.8 // Minimum multiplier for sub-properties
	ITEM_SUB_PROP_MULT_MAX  = 1.2 // Maximum multiplier for sub-properties

	// Reroll system constants
	REROLL_BASE_COST              = 12.0  // Base shadow coin cost for rerolling
	REROLL_GRADE_BONUS_PER_LEVEL  = 0.1  // 10% bonus per grade level for property values
	REROLL_LEVEL_SCALING_FACTOR   = 0.05 // 5% increase per item required level for property values
)

// DefaultItemSubProps defines the base values for various item sub-properties
// Used in item generation to establish baseline stats before applying multipliers
var DefaultItemSubProps = map[string]float64{
	USER_BONUS_TYPE_DAMAGE:       1.0,  // Base damage bonus
	USER_BONUS_TYPE_DEFENCE:      0.8,  // Base defense bonus
	USER_BONUS_TYPE_MAX_HEALTH:   4.0,  // Base max health bonus
	USER_BONUS_TYPE_MAX_ENERGY:   10.0, // Base max energy bonus
	USER_BONUS_TYPE_HEALTH_REGEN: 0.2,  // Base health regeneration
	USER_BONUS_TYPE_ENERGY_REGEN: 0.5,  // Base energy regeneration
	USER_BONUS_ITEM_DROP_CHANCE:  0.015, // Base item drop chance (2%)
	USER_BONUS_TYPE_MONEY_GAIN:   0.015, // Base money gain bonus (2%)
	USER_BONUS_TYPE_UPGRADE_CHANCE: 0.015, // Base upgrade chance bonus (2%)
	USER_BONUS_TYPE_CRITICAL_CHANCE: 0.015, // Base critical chance bonus (3%)
	USER_BONUS_TYPE_EXPERIENCE_GAIN: 0.015, // Base experience gain bonus (4%)
} 

