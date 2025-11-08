package models

import (
	"time"

	"gorm.io/datatypes"
)

type User struct {
	ID                 uint    `gorm:"primaryKey" json:"id"`
	Role               uint8   `gorm:"default:1" json:"role"`
	AvatarFrameID      uint8    `gorm:"default:0" json:"avatar_frame_id"`
	PartyID            uint64   `gorm:"default:0" json:"party_id"`
	Name               string  `gorm:"unique;not null" json:"name"` // Unique constraint added
	Status             uint8   `gorm:"default:0" json:"status"`
	Health             float64 `gorm:"type:decimal(10,2);default:100" json:"health"`
	Energy             float64 `gorm:"type:decimal(10,2);default:100" json:"energy"`
	LocationX          int8    `gorm:"default:1" json:"location_x"`
	LocationY          int8    `gorm:"default:1" json:"location_y"`
	GangID             uint64  `gorm:"default:0" json:"gang_id"`
	Class              uint8   `gorm:"default:0" json:"class"`
	Money              float64 `gorm:"type:decimal(12,2);default:100" json:"money"`
	ShadowCoin         float64 `gorm:"type:decimal(10,2);default:100" json:"shadow_coin"`
	Experience         float64 `gorm:"type:decimal(10,2);default:0" json:"experience"`
	RequiredExperience float64 `gorm:"type:decimal(10,2);default:100" json:"required_experience"`
	Level              uint16  `gorm:"default:1" json:"level"`
	Strength           float64 `gorm:"type:decimal(10,2);default:5" json:"strength"`
	Dexterity          float64 `gorm:"type:decimal(10,2);default:5" json:"dexterity"`
	Intelligence       float64 `gorm:"type:decimal(10,2);default:5" json:"intelligence"`
	Charisma           float64 `gorm:"type:decimal(10,2);default:5" json:"charisma"`
	Lang               string  `gorm:"default:'en'" json:"lang"`
	BountyLevel        float64 `gorm:"type:decimal(10,2);default:0" json:"bounty_level"`
	ImgURL             string  `gorm:"type:varchar(300);default:''" json:"img_url"`
	Prestige           float64 `gorm:"type:decimal(10,3);default:0" json:"prestige"`
	PushNotificationID string  `gorm:"type:varchar(255);default:''" json:"push_notification_id"`

	StatusBlockUntil        *time.Time `gorm:"default:null" json:"status_block_until"`
	LastJobAt               *time.Time `gorm:"default:null" json:"last_job_at"`
	LastPartyJobCompletedAt *time.Time `gorm:"default:null" json:"last_party_job_completed_at"`
	LastActivity            time.Time  `gorm:"default:null" json:"last_activity"`
	CreatedAt               time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt               time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Temporary fields that are not stored in the database
	UnreadEncounters int `gorm:"-" json:"unread_encounters"`
	UnreadMessages   int `gorm:"-" json:"unread_messages"`
	HasUnreadAnnouncements bool `gorm:"-" json:"has_unread_announcements"`
	CanClaimQuestReward bool `gorm:"-" json:"can_claim_quest_reward"`

	// One-to-One relationship
	Auth      UserAuth      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"auth"`
	Statistic UserStatistic `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"statistic"`
	Timeouts  UserTimeout   `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"timeouts"`
	Bonuses   UserBonuses   `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"bonuses"`

	// One-to-Many relationship
	ConsumableItem []UserConsumableItem `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"items_consumables"`
	GoodsItem      []UserGoodsItem      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"items_goods"`
	WeaponItem     []UserWeaponItem     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"items_weapons"`
	ArmorItem      []UserArmorItem      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"items_armors"`
	HelmetItem     []UserHelmetItem     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"items_helmets"`
	MaterialItem   []UserMaterialItem   `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"items_materials"`
	Properties     []UserProperty       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"properties"`
	Messages       []UserMessage        `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"messages"`
	Encounters     []UserEncounter      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"encounters"`
	StoryQuests    []UserStoryQuest     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"story_quests"`
	DailyQuests    []UserDailyQuest     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"daily_quests"`
	Boosts         []UserBoost          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"boosts"`
	Purchases      []UserPurchase       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"purchases"`
	Ads            []UserAd             `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"ads"`
	Guards         []UserGuard          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"guards"`
}

type UserAuth struct {
	ID                     uint   `gorm:"primaryKey" json:"id"`
	UserID                 uint   `gorm:"not null;index" json:"user_id"`
	Email                  string `gorm:"default: ''" json:"email"` // Unique constraint added
	EmailVerificationToken string `gorm:"default: ''" json:"email_verification_token"`
	EmailVerified          bool   `gorm:"default: false" json:"email_verified"`
	Password               string `json:"-"`
	DeviceID               string `gorm:"index" json:"device_id"`
	LoginToken             string `json:"-"`
	GoogleToken            string `json:"-"`
	PasswordResetToken     string `json:"-"`
	IsRegistered           bool   `gorm:"default: false" json:"is_registered"`
	WillBeDeletedAt        *time.Time `gorm:"default: null" json:"will_be_deleted_at"`
}

type UserStatistic struct {
	ID                uint    `gorm:"primaryKey" json:"id"`
	UserID            uint    `gorm:"not null;index" json:"user_id"` // Foreign key without unique constraint
	Jobs              float64 `gorm:"type:decimal(15,2);default: 0" json:"jobs"`
	PartyJobs         float64 `gorm:"type:decimal(15,2);default: 0" json:"party_jobs"`
	Attacks           float64 `gorm:"type:decimal(15,2);default: 0" json:"total_attacks"`
	ReceivedAttacks   float64 `gorm:"type:decimal(15,2);default: 0" json:"total_received_attacks"`
	LostFights        float64 `gorm:"type:decimal(15,2);default: 0" json:"total_lost_fights"`
	WonFights         float64 `gorm:"type:decimal(15,2);default: 0" json:"total_won_fights"`
	GamblingGain      float64 `gorm:"type:decimal(15,2);default: 0" json:"gambling_gain"`
	MoneyGain         float64 `gorm:"type:decimal(15,2);default: 0" json:"money_gain"`
	PartyMoneyGain    float64 `gorm:"type:decimal(15,2);default: 0" json:"party_money_gain"`
	ItemUpgradeAmount float64 `gorm:"type:decimal(15,2);default: 0" json:"item_upgrade_amount"`
	PlayTime          float64 `gorm:"type:decimal(15,2);default: 0" json:"play_time"`
	Missions 		  float64 `gorm:"type:decimal(15,2);default: 0" json:"missions"`
	Prison      	  float64 `gorm:"type:decimal(15,2);default: 0" json:"prison"`
	Hospital    	  float64 `gorm:"type:decimal(15,2);default: 0" json:"hospital"`
}

type UserMessage struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	Title      string    `gorm:"not null" json:"title"`
	Message    string    `gorm:"not null" json:"message"`
	SenderID   uint      `gorm:"not null" json:"sender_id"`
	SenderName string    `gorm:"not null" json:"sender_name"`
	IsRead     bool      `gorm:"default: 0" json:"is_read"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	TimeAgo    string    `gorm:"-" json:"time_ago"`
}

type UserSetting struct {
	ID      uint  `gorm:"primaryKey" json:"id"`
	UserID  uint  `gorm:"not null;index" json:"user_id"`
	AutoEat uint8 `gorm:"default: 0" json:"auto_eat"`
	AutoHeal uint8 `gorm:"default: 0" json:"auto_heal"`
	AutoJobID   uint8 `gorm:"default: 0" json:"auto_job_id"`
	AutoJobAmount uint8 `gorm:"default: 1" json:"auto_job_amount"`
	AutoPartyJobID uint8 `gorm:"default: 0" json:"auto_party_job_id"`
}

type UserMarketingInfo struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"not null;index;unique" json:"user_id"`
	OS              string    `json:"os"`
	Country         string    `json:"country"`
	TotalPlayTime   uint64   `json:"total_play_time"`
	CreatedAt       time.Time `json:"created_at"`      
}

// LIST OF USER ITEMS

type UserConsumableItem struct {
	ID     uint    `gorm:"primaryKey" json:"id"`
	UserID uint    `gorm:"not null;index" json:"user_id"`
	ItemID uint16  `gorm:"not null;index" json:"item_id"`
	Type   uint8   `json:"type"`
	Name   string  `json:"name"`
	Energy float64 `gorm:"type:decimal(5,2)" json:"energy"`
	Health float64 `gorm:"type:decimal(5,2)" json:"health"`
	Amount uint32  `json:"amount"`
}

type UserGoodsItem struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID uint   `gorm:"not null;index" json:"user_id"`
	ItemID uint16 `gorm:"not null;index" json:"item_id"`
	Type   uint8  `json:"type"`
	Name   string `json:"name"`
	Amount uint32 `json:"amount"`
}

type UserMaterialItem struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID uint   `gorm:"not null;index" json:"user_id"`
	ItemID uint16 `gorm:"not null;index" json:"item_id"`
	Type   uint8  `json:"type"`
	Name   string `json:"name"`
	Amount uint32 `json:"amount"`
}

type UserWeaponItem struct {
	ID            uint              `gorm:"primaryKey" json:"id"`
	UserID        uint              `gorm:"not null;index" json:"user_id"`
	ItemID        uint16            `gorm:"not null;index" json:"item_id"`
	Type          uint8             `json:"type"`
	Name          string            `json:"name"`
	Damage        float64           `gorm:"type:decimal(8,2)" json:"damage"`
	IsEquipped    bool              `json:"is_equipped"`
	Properties    datatypes.JSONMap `gorm:"type:json" json:"properties,omitempty"`
	RequiredLevel uint16            `json:"required_level"`
	Quality       int               `json:"quality"`
	Grade         int               `gorm:"default:0" json:"grade"`
	Durability    float64           `gorm:"type:decimal(5,2);default:100" json:"durability"`
	BaseMainStats datatypes.JSONMap `gorm:"type:json" json:"base_main_stats,omitempty"`
	BaseSubStats  datatypes.JSONMap `gorm:"type:json" json:"base_sub_stats,omitempty"`
}

type UserArmorItem struct {
	ID            uint              `gorm:"primaryKey" json:"id"`
	UserID        uint              `gorm:"not null;index" json:"user_id"`
	ItemID        uint16            `gorm:"not null;index" json:"item_id"`
	Type          uint8             `json:"type"`
	Name          string            `json:"name"`
	Defence       float64           `gorm:"type:decimal(8,2)" json:"defence"`
	IsEquipped    bool              `json:"is_equipped"`
	Properties    datatypes.JSONMap `gorm:"type:json" json:"properties,omitempty"`
	RequiredLevel uint16            `json:"required_level"`
	Quality       int               `json:"quality"`
	Grade         int               `gorm:"default:0" json:"grade"`
	Durability    float64           `gorm:"type:decimal(5,2);default:100" json:"durability"`
	BaseMainStats datatypes.JSONMap `gorm:"type:json" json:"base_main_stats,omitempty"`
	BaseSubStats  datatypes.JSONMap `gorm:"type:json" json:"base_sub_stats,omitempty"`
}

type UserHelmetItem struct {
	ID            uint              `gorm:"primaryKey" json:"id"`
	UserID        uint              `gorm:"not null;index" json:"user_id"`
	ItemID        uint16            `gorm:"not null;index" json:"item_id"`
	Type          uint8             `json:"type"`
	Name          string            `json:"name"`
	Health        float64           `gorm:"type:decimal(5,2)" json:"health"`
	IsEquipped    bool              `json:"is_equipped"`
	Properties    datatypes.JSONMap `gorm:"type:json" json:"properties,omitempty"`
	RequiredLevel uint16            `json:"required_level"`
	Quality       int               `json:"quality"`
	Grade         int               `gorm:"default:0" json:"grade"`
	Durability    float64           `gorm:"type:decimal(5,2);default:100" json:"durability"`
	BaseMainStats datatypes.JSONMap `gorm:"type:json" json:"base_main_stats,omitempty"`
	BaseSubStats  datatypes.JSONMap `gorm:"type:json" json:"base_sub_stats,omitempty"`
}

type UserEncounter struct {
	ID                    uint      `gorm:"primaryKey" json:"id"`
	UserID                uint      `gorm:"not null;index" json:"user_id"`
	IsRead                bool      `gorm:"default:false" json:"is_read"`
	EncounteredUserID     uint      `gorm:"not null" json:"encountered_user_id"`
	EncounteredUserName   string    `gorm:"not null" json:"encountered_user_name"`
	EncounteredUserLevel  int16     `gorm:"default:0" json:"encountered_user_level"`
	EncounteredUserImgURL string    `gorm:"not null" json:"encountered_user_img_url"`
	EncounteredUserRole   uint8    `gorm:"not null" json:"encountered_user_role"`
	HasSearched           bool      `gorm:"default:false" json:"has_searched"`
	HasInvestigated       bool      `gorm:"default:false" json:"has_investigated"`
	LocationName          string    `gorm:"default:''" json:"location_name"`
	EncounterLocationX    int8      `gorm:"default:0" json:"encounter_location_x"`
	EncounterLocationY    int8      `gorm:"default:0" json:"encounter_location_y"`
	EncounterLocationB    uint8     `gorm:"default:0" json:"encounter_location_b"`
	EncounterLocationF    int16     `gorm:"default:0" json:"encounter_location_f"`
	FoundLocationX        int8      `gorm:"default:0" json:"found_location_x"`
	FoundLocationY        int8      `gorm:"default:0" json:"found_location_y"`
	CreatedAt             time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UserTimeout struct {
	ID                   uint       `gorm:"primaryKey" json:"id"`
	UserID               uint       `gorm:"not null;uniqueIndex" json:"user_id"`
	RelocationCooldown   *time.Time `json:"relocation_cooldown"`
	MissionCooldown      *time.Time `json:"mission_cooldown"`
	BotRestrictionCooldown *time.Time `json:"bot_restriction_cooldown"`
	LastAttackedAt       *time.Time `json:"last_attacked_at"`
	LastAttackReceivedAt *time.Time `json:"last_attack_received_at"`
	LastMissionAt        *time.Time `json:"last_mission_at"`
	LastPrisonAt         *time.Time `json:"last_prison_at"`
	LastHospitalAt       *time.Time `json:"last_hospital_at"`
	ClassChangedAt       *time.Time `json:"class_changed_at"`
	AvailableSpecialRuns uint8      `gorm:"default:3" json:"available_special_runs"`
	LastReadAnnouncementID uint `gorm:"default:0" json:"last_read_announcement_id"`
}

type UserBonuses struct {
	ID                   uint              `gorm:"primaryKey" json:"id"`
	UserID               uint              `gorm:"not null;uniqueIndex" json:"user_id"`
	TradeEfficiency      float64           `gorm:"type:decimal(10,2);default:0" json:"trade_efficiency"`
	ProductionEfficiency float64           `gorm:"type:decimal(10,2);default:0" json:"production_efficiency"`
	MaxHealth            float64           `gorm:"type:decimal(10,2);default:100" json:"max_health"`
	MaxEnergy            float64           `gorm:"type:decimal(10,2);default:100" json:"max_energy"`
	HealthRegen          float64           `gorm:"type:decimal(10,2);default:0" json:"health_regen"`
	EnergyRegen          float64           `gorm:"type:decimal(10,2);default:0" json:"energy_regen"`
	MoneyGain            float64           `gorm:"type:decimal(10,2);default:0" json:"money_gain"`
	StatGain             float64           `gorm:"type:decimal(10,2);default:0" json:"stat_gain"`
	ExperienceGain       float64           `gorm:"type:decimal(10,2);default:0" json:"experience_gain"`
	CriticalChance       float64           `gorm:"type:decimal(10,2);default:0" json:"critical_chance"`
	UpgradeChance        float64           `gorm:"type:decimal(10,2);default:0" json:"upgrade_chance"`
	ItemDropChance       float64           `gorm:"type:decimal(10,2);default:0" json:"item_drop_chance"`
	ProductionSpeed      float64           `gorm:"type:decimal(10,2);default:0" json:"production_speed"`
	PrisonAvoidChance    float64           `gorm:"type:decimal(10,2);default:0" json:"prison_avoid_chance"`
	HospitalAvoidChance  float64           `gorm:"type:decimal(10,2);default:0" json:"hospital_avoid_chance"`
	BonusDetails         datatypes.JSONMap `gorm:"type:json" json:"bonus_details"`
	LastCalculated       time.Time         `gorm:"default:null" json:"last_calculated"`
}

type UserStoryQuest struct {
	ID              uint              `gorm:"primaryKey" json:"id"`
	UserID          uint              `gorm:"not null;" json:"user_id"`
	QuestID         uint16            `gorm:"not null;index" json:"quest_id"`
	IsClaimed       bool              `gorm:"default:false" json:"is_claimed"`
	Name            string            `gorm:"default:''" json:"name"`
	Description     string            `gorm:"default:''" json:"description"`
	CompletedAmount uint32            `gorm:"default:0" json:"completed_amount"`
	RequiredAmount  uint32            `gorm:"default:0" json:"required_amount"`
	Rewards         datatypes.JSONMap `gorm:"type:json" json:"rewards"`
}

type UserDailyQuest struct {
	ID              uint              `gorm:"primaryKey" json:"id"`
	UserID          uint              `gorm:"not null;" json:"user_id"`
	QuestID         uint8            `gorm:"not null;index" json:"quest_id"`
	Type            uint8             `gorm:"not null;" json:"type"`
	IsClaimed       bool              `gorm:"default:false" json:"is_claimed"`
	Name            string            `gorm:"default:''" json:"name"`
	Description     string            `gorm:"default:''" json:"description"`
	CompletedAmount uint32            `gorm:"default:0" json:"completed_amount"`
	RequiredAmount  uint32            `gorm:"default:0" json:"required_amount"`
	Rewards         datatypes.JSONMap `gorm:"type:json" json:"rewards"`
}

type Fight struct {
	ID         uint  `gorm:"primaryKey" json:"id"`
	ResultType uint8 `gorm:"default:0" json:"result_type"`

	AttackerID uint `gorm:"not null;index" json:"attacker_id"`
	DefenderID uint `gorm:"not null;index" json:"defender_id"`
	WinnerID   uint `gorm:"not null;index" json:"winner_id"`

	AttackerHealth float64 `gorm:"type:decimal(10,2);default:100" json:"attacker_health"`
	DefenderHealth float64 `gorm:"type:decimal(10,2);default:100" json:"defender_health"`

	AttackerInitialHealth float64 `gorm:"type:decimal(10,2);default:100" json:"attacker_initial_health"`
	DefenderInitialHealth float64 `gorm:"type:decimal(10,2);default:100" json:"defender_initial_health"`

	AttackerMaxHealth float64 `gorm:"type:decimal(10,2);default:100" json:"attacker_max_health"`
	DefenderMaxHealth float64 `gorm:"type:decimal(10,2);default:100" json:"defender_max_health"`

	AttackerDamage float64 `gorm:"type:decimal(10,2);default:0" json:"attacker_damage"`
	DefenderDamage float64 `gorm:"type:decimal(10,2);default:0" json:"defender_damage"`

	AttackerDefence float64 `gorm:"type:decimal(10,2);default:0" json:"attacker_defence"`
	DefenderDefence float64 `gorm:"type:decimal(10,2);default:0" json:"defender_defence"`

	AttackerLevel uint16 `gorm:"default:0" json:"attacker_level"`
	DefenderLevel uint16 `gorm:"default:0" json:"defender_level"`

	LocationX int8 `gorm:"default:0" json:"location_x"`
	LocationY int8 `gorm:"default:0" json:"location_y"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Messages   []FightMessage    `gorm:"foreignKey:FightID;constraint:OnDelete:CASCADE;" json:"messages"`
	Result     []FightResult     `gorm:"foreignKey:FightID;constraint:OnDelete:CASCADE;" json:"result"`
	Statistics []FightStatistics `gorm:"foreignKey:FightID;constraint:OnDelete:CASCADE;" json:"statistics"`
}

type FightMessage struct {
	ID               uint              `gorm:"primaryKey" json:"id"`
	FightID          uint              `gorm:"default:0;index" json:"fight_id"`
	Messages         datatypes.JSONMap `gorm:"type:json" json:"messages"`
	HighlightedWords string            `gorm:"type:text" json:"highlighted_words"`
}

type FightResult struct {
	ID               uint    `gorm:"primaryKey" json:"id"`
	FightID          uint    `gorm:"default:0;index" json:"fight_id"`
	UserID           uint    `gorm:"not null;index" json:"user_id"`
	StrengthGain     float64 `gorm:"type:decimal(10,2);default:0" json:"strength_gain"`
	DexterityGain    float64 `gorm:"type:decimal(10,2);default:0" json:"dexterity_gain"`
	IntelligenceGain float64 `gorm:"type:decimal(10,2);default:0" json:"intelligence_gain"`
	CharismaGain     float64 `gorm:"type:decimal(10,2);default:0" json:"charisma_gain"`
	MoneyGain        float64 `gorm:"type:decimal(10,2);default:0" json:"money_gain"`
	ExperienceGain   float64 `gorm:"type:decimal(10,2);default:0" json:"experience_gain"`
	PrestigeGain     float64 `gorm:"type:decimal(10,2);default:0" json:"prestige_gain"`
	BountyGain       float64 `gorm:"type:decimal(10,2);default:0" json:"bounty_gain"`
	DamageDealt      float64 `gorm:"type:decimal(10,2);default:0" json:"damage_dealt"`
	DamageTaken      float64 `gorm:"type:decimal(10,2);default:0" json:"damage_taken"`
}

// FightStatistics captures detailed statistics for each fight round
type FightStatistics struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	FightID    uint `gorm:"not null;index" json:"fight_id"`
	Round      int  `gorm:"not null" json:"round"`
	AttackerID uint `gorm:"not null" json:"attacker_id"`
	DefenderID uint `gorm:"not null" json:"defender_id"`

	// Initiative data
	AttackerInitiativeChance float64 `gorm:"type:decimal(10,2);default:0" json:"attacker_initiative_chance"`
	AttackerWentFirst        bool    `gorm:"default:false" json:"attacker_went_first"`

	// First attack of the round
	FirstAttackerID        uint    `gorm:"not null" json:"first_attacker_id"`
	FirstAttackDodged      bool    `gorm:"default:false" json:"first_attack_dodged"`
	FirstAttackDodgeChance float64 `gorm:"type:decimal(10,2);default:0" json:"first_attack_dodge_chance"`
	FirstAttackDamage      float64 `gorm:"type:decimal(10,2);default:0" json:"first_attack_damage"`
	FirstAttackCritical    bool    `gorm:"default:false" json:"first_attack_critical"`

	// Second attack of the round (if applicable)
	SecondAttackerID        uint    `gorm:"default:0" json:"second_attacker_id"`
	SecondAttackDodged      bool    `gorm:"default:false" json:"second_attack_dodged"`
	SecondAttackDodgeChance float64 `gorm:"type:decimal(10,2);default:0" json:"second_attack_dodge_chance"`
	SecondAttackDamage      float64 `gorm:"type:decimal(10,2);default:0" json:"second_attack_damage"`
	SecondAttackCritical    bool    `gorm:"default:false" json:"second_attack_critical"`

	// Health values after the round
	AttackerHealthAfter float64 `gorm:"type:decimal(10,2);default:0" json:"attacker_health_after"`
	DefenderHealthAfter float64 `gorm:"type:decimal(10,2);default:0" json:"defender_health_after"`

	// Fight status
	RoundEndedFight bool `gorm:"default:false" json:"round_ended_fight"`
	WinnerID        uint `gorm:"default:0" json:"winner_id"` // 0 if no winner in this round

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

type UserBoost struct {
	ID      uint `gorm:"primaryKey" json:"id"`
	UserID  uint `gorm:"not null;index" json:"user_id"`
	BoostID uint `gorm:"not null;index" json:"boost_id"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	EndsAt    time.Time `gorm:"default:null" json:"ends_at"`
}

type UserTicket struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	UserID  uint   `gorm:"not null;index" json:"user_id"`
	Topic   uint8  `gorm:"not null;" json:"topic"`
	Status  uint8  `gorm:"default:1" json:"status"`
	ImgURLs string `gorm:"type:text" json:"img_urls"`

	TimeAgo   string              `gorm:"-" json:"time_ago"`
	CreatedAt time.Time           `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time           `gorm:"autoUpdateTime" json:"updated_at"`
	Messages  []UserTicketMessage `gorm:"foreignKey:TicketID;constraint:OnDelete:CASCADE;" json:"messages"`
}

type UserTicketMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TicketID  uint      `gorm:"not null;index" json:"ticket_id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	UserName  string    `gorm:"default:''" json:"user_name"`
	Message   string    `gorm:"type:varchar(1200);default:''" json:"message"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	TimeAgo   string    `gorm:"-" json:"time_ago"`
}

type UserAd struct {
	ID                     uint      `gorm:"primaryKey" json:"id"`
	UserID                 uint      `gorm:"not null;uniqueIndex" json:"user_id"` // Ensure only one record per user
	WatchedAdsCount        uint32    `gorm:"default:0" json:"watched_ads_count"`
	GainedShadowCoins float64   `gorm:"type:decimal(10,2);default:0" json:"gained_shadow_coins"`
	LastResetAt            time.Time `gorm:"default:null" json:"last_reset_at"` // Tracks when counters were last reset
	CreatedAt              time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt              time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UserBan struct {
	ID uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null;index" json:"user_id"`

	CommunicationBanBonus uint16 `gorm:"default:0" json:"communication_ban_bonus"`
	ProfileImageBanBonus uint16 `gorm:"default:0" json:"profile_image_ban_bonus"`
	NicknameBanBonus uint16 `gorm:"default:0" json:"nickname_ban_bonus"`
	GangImageBanBonus uint16 `gorm:"default:0" json:"gang_image_ban_bonus"`

	CommunicationBanUntil *time.Time `gorm:"default:null" json:"communication_ban_until"`
	ProfileImageBanUntil *time.Time `gorm:"default:null" json:"profile_image_ban_until"`
	NicknameBanUntil *time.Time `gorm:"default:null" json:"nickname_ban_until"`
	GangImageBanUntil *time.Time `gorm:"default:null" json:"gang_image_ban_until"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UserCosmetic struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Status uint8 `gorm:"default:0" json:"status"`
	UserID uint `gorm:"not null;index" json:"user_id"`
	Type uint8 `gorm:"not null;" json:"type"`
	CosmeticID uint `gorm:"not null;" json:"cosmetic_id"`
	AssignedID uint `gorm:"not null;" json:"assigned_id"`
	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UserMission struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Status uint8 `gorm:"default:0" json:"status"`
	Round uint8 `gorm:"default:0" json:"round"`
	UserID uint `gorm:"not null;index" json:"user_id"`
	MissionID uint8 `gorm:"not null;index" json:"mission_id"`
	DamageReceived float64 `gorm:"type:decimal(10,2);default:0" json:"damage_received"`
	DamageDealt float64 `gorm:"type:decimal(10,2);default:0" json:"damage_dealt"`	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UserMissionResult struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	UserID    uint             `gorm:"not null;index" json:"user_id"`
	MissionID uint8            `gorm:"not null;index" json:"mission_id"`
	Outcome   datatypes.JSON   `gorm:"type:json" json:"outcome"`
	CreatedAt time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

type UserPack struct {
	ID uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null;index" json:"user_id"`
	DailyPack_1 uint8 `gorm:"default:0" json:"daily_pack_1"`
	DailyPack_2 uint8 `gorm:"default:0" json:"daily_pack_2"`
	DailyPack_11 uint8 `gorm:"default:0" json:"daily_pack_11"`

	SoundPack_1 uint8 `gorm:"default:0" json:"sound_pack_1"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type RestrictedUser struct {
	ID uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null;index" json:"user_id"`
	Type uint8 `gorm:"not null;" json:"type"`
	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	RestrictionEndsAt time.Time `gorm:"default:null" json:"restriction_ends_at"`
}


type UserGuard struct {
	ID uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null;index" json:"user_id"`
	Type uint8 `gorm:"not null;index" json:"type"`
	ImgURL             string  `gorm:"type:varchar(300);default:''" json:"img_url"`
	Name               string  `gorm:"not null" json:"name"`
	Status             uint8   `gorm:"default:0" json:"status"`
	Health             float64 `gorm:"type:decimal(10,2);default:100" json:"health"`
	MaxHealth          float64 `gorm:"type:decimal(10,2);default:100" json:"max_health"`
	Energy             float64 `gorm:"type:decimal(10,2);default:100" json:"energy"`
	MaxEnergy          float64 `gorm:"type:decimal(10,2);default:100" json:"max_energy"`
	Salary             float64 `gorm:"type:decimal(10,2);default:0" json:"salary"`

	Experience         float64 `gorm:"type:decimal(10,2);default:0" json:"experience"`
	RequiredExperience float64 `gorm:"type:decimal(10,2);default:100" json:"required_experience"`
	Level              uint16  `gorm:"default:1" json:"level"`
	Strength           float64 `gorm:"type:decimal(10,2);default:5" json:"strength"`
	Dexterity          float64 `gorm:"type:decimal(10,2);default:5" json:"dexterity"`
	Intelligence       float64 `gorm:"type:decimal(10,2);default:5" json:"intelligence"`
	Charisma           float64 `gorm:"type:decimal(10,2);default:5" json:"charisma"`
	AutoEat            bool `gorm:"default:true" json:"auto_eat"`
	
	StatusBlockUntil *time.Time `gorm:"default:null" json:"status_block_until"`
	LastActivity time.Time `gorm:"default:null" json:"last_activity"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Upgrades []UserGuardUpgrade `gorm:"foreignKey:GuardID;constraint:OnDelete:CASCADE" json:"upgrades"`
	Tasks []UserGuardTask `gorm:"foreignKey:GuardID;constraint:OnDelete:CASCADE" json:"tasks"`
	Statistics UserGuardStatistic `gorm:"foreignKey:GuardID;constraint:OnDelete:CASCADE" json:"statistics"`
}

type UserGuardUpgrade struct {
	ID uint `gorm:"primaryKey" json:"id"`
	GuardID uint `gorm:"not null;index" json:"guard_id"`
	UpgradeID uint8 `gorm:"not null;index" json:"upgrade_id"`
	Level uint8 `gorm:"default:0" json:"level"`
	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UserGuardStatistic struct {
	ID uint `gorm:"primaryKey" json:"id"`
	GuardID uint `gorm:"not null;index" json:"guard_id"`

	Jobs              float64 `gorm:"type:decimal(15,2);default: 0" json:"jobs"`
	PartyJobs         float64 `gorm:"type:decimal(15,2);default: 0" json:"party_jobs"`
	MoneyGain         float64 `gorm:"type:decimal(15,2);default: 0" json:"money_gain"`
	ExperienceGain    float64 `gorm:"type:decimal(15,2);default: 0" json:"experience_gain"`
	EnergySpent       float64 `gorm:"type:decimal(15,2);default: 0" json:"energy_spent"`
	ManagedPropertyAmount float64 `gorm:"type:decimal(15,2);default: 0" json:"managed_property_amount"`
	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UserGuardTask struct {
	ID uint `gorm:"primaryKey" json:"id"`
	GuardID uint `gorm:"not null;index" json:"guard_id"`
	TaskID uint32 `gorm:"not null;index" json:"task_id"`
	TaskValue uint32 `gorm:"default:1" json:"task_value"`
	
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}