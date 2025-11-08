package helpers

import (
	"errors"
	"fmt"
	"shadow-streets/constants"
	"shadow-streets/models"

	"encoding/json"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func GetAllStoryQuests(c *gin.Context) []models.UserStoryQuest {
	// Define all story quests here
	quests := []models.UserStoryQuest{
		{
			QuestID:         constants.Story_Quest1_GetMoneyFromBilly,
			Name:            GetLocalizedMessage(c, "story_quest.1.name"),
			Description:     GetLocalizedMessage(c, "story_quest.1.description"),
			RequiredAmount:  1,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 250,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest2_GetSuppliesFromBilly,
			Name:            GetLocalizedMessage(c, "story_quest.2.name"),
			Description:     GetLocalizedMessage(c, "story_quest.2.description"),
			RequiredAmount:  1,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[0].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  30,
				},
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest3_GainSomeMoney,
			Name:            GetLocalizedMessage(c, "story_quest.3.name"),
			Description:     GetLocalizedMessage(c, "story_quest.3.description"),
			RequiredAmount:  100,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE): 25,
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[1].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  30,
				},
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest4_EatSomeFood,
			Name:            GetLocalizedMessage(c, "story_quest.4.name"),
			Description:     GetLocalizedMessage(c, "story_quest.4.description"),
			RequiredAmount:  1,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 100,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest5_GetUsedToJobs,
			Name:            GetLocalizedMessage(c, "story_quest.5.name"),
			Description:     GetLocalizedMessage(c, "story_quest.5.description"),
			RequiredAmount:  5,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE): 40,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest6_ReachLevel3,
			Name:            GetLocalizedMessage(c, "story_quest.6.name"),
			Description:     GetLocalizedMessage(c, "story_quest.6.description"),
			RequiredAmount:  3,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 10,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest7_CheckChat,
			Name:            GetLocalizedMessage(c, "story_quest.7.name"),
			Description:     GetLocalizedMessage(c, "story_quest.7.description"),
			RequiredAmount:  1,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE): 30,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest8_VisitShops,
			Name:            GetLocalizedMessage(c, "story_quest.8.name"),
			Description:     GetLocalizedMessage(c, "story_quest.8.description"),
			RequiredAmount:  1,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 5,
			},
			CompletedAmount: 0,
		},
		// --- New Quests ---
		{
			QuestID:         constants.Story_Quest9_GearUp,
			Name:            GetLocalizedMessage(c, "story_quest.9.name"),
			Description:     GetLocalizedMessage(c, "story_quest.9.description"),
			RequiredAmount:  1,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE): 50,
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 500,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest10_ReachLevel5,
			Name:            GetLocalizedMessage(c, "story_quest.10.name"),
			Description:     GetLocalizedMessage(c, "story_quest.10.description"),
			RequiredAmount:  5,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 25,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest11_SharpenYourTools,
			Name:            GetLocalizedMessage(c, "story_quest.11.name"),
			Description:     GetLocalizedMessage(c, "story_quest.11.description"),
			RequiredAmount:  1,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE): 50,
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 500,
			},
			CompletedAmount: 0,
		},
		{	
			QuestID:         constants.Story_Quest12_MarketTrader,
			Name:            GetLocalizedMessage(c, "story_quest.12.name"),
			Description:     GetLocalizedMessage(c, "story_quest.12.description"),
			RequiredAmount:  1,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 10,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest13_ReachLevel7,
			Name:            GetLocalizedMessage(c, "story_quest.13.name"),
			Description:     GetLocalizedMessage(c, "story_quest.13.description"),
			RequiredAmount:  7,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE): 200,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest14_ReachLevel10,
			Name:            GetLocalizedMessage(c, "story_quest.14.name"),
			Description:     GetLocalizedMessage(c, "story_quest.14.description"),
			RequiredAmount:  10,
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_RANDOM_ITEM_BY_QUALITY): map[string]interface{}{
					"quality": constants.ITEM_QUALITY_RARE,
					"level":   10,
				},
			},
			CompletedAmount: 0,
		},
		// --- Definitions for Quests 15-19 ---
		{
			QuestID:         constants.Story_Quest15_EstablishFoothold,
			Name:            GetLocalizedMessage(c, "story_quest.15.name"),
			Description:     GetLocalizedMessage(c, "story_quest.15.description"),
			RequiredAmount:  1, // Buy 1 property
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE): 200,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest16_TerritorialExpansion,
			Name:            GetLocalizedMessage(c, "story_quest.16.name"),
			Description:     GetLocalizedMessage(c, "story_quest.16.description"),
			RequiredAmount:  5, // Win 5 attacks
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 5000,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest17_NetworkOfShadows,
			Name:            GetLocalizedMessage(c, "story_quest.17.name"),
			Description:     GetLocalizedMessage(c, "story_quest.17.description"),
			RequiredAmount:  1, // Join or create 1 gang
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 2000,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest18_ReachLevel15,
			Name:            GetLocalizedMessage(c, "story_quest.18.name"),
			Description:     GetLocalizedMessage(c, "story_quest.18.description"),
			RequiredAmount:  15, // Reach level 15
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 10000,
			},
			CompletedAmount: 0,
		},
		{
			QuestID:         constants.Story_Quest19_MasterCraftsman,
			Name:            GetLocalizedMessage(c, "story_quest.19.name"),
			Description:     GetLocalizedMessage(c, "story_quest.19.description"),
			RequiredAmount:  1, // Upgrade 1 item to +3
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_RANDOM_ITEM_BY_QUALITY): map[string]interface{}{
					"quality": constants.ITEM_QUALITY_RARE, // Reward: Epic Item
					"level":   15, // Suitable for Level 15
				},
			},
			CompletedAmount: 0,
		},
	}
	return quests
}

func GetAllDailyQuests(lang string) []models.UserDailyQuest {
	return []models.UserDailyQuest{
		{
			ID: 1,
			Type:        constants.DAILY_QUEST_TYPE_LOGIN,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.1.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.1.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_MONEY):       100,
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 7,
			},
			RequiredAmount: 1,
		},
		{
			ID: 2,
			Type:        constants.DAILY_QUEST_TYPE_DO_JOB,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.2.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.2.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[2].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  30,
				},
			},
			RequiredAmount: 30,
		},
		{
			ID: 3,
			Type:        constants.DAILY_QUEST_TYPE_DO_JOB,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.2.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.2.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[1].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  50,
				},
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 2000,
			},
			RequiredAmount: 100,
		},
		{
			ID: 4,
			Type:        constants.DAILY_QUEST_TYPE_DO_JOB,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.2.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.2.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[2].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  50,
				},
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 7,
			},
			RequiredAmount: 500,
		},
		{
			ID: 5,
			Type:        constants.DAILY_QUEST_TYPE_DO_PARTY_JOB,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.3.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.3.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[1].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  30,
				},
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 3000,
			},
			RequiredAmount: 10,
		},
		{
			ID: 6,
			Type:        constants.DAILY_QUEST_TYPE_DO_PARTY_JOB,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.3.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.3.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[2].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  50,
				},
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 5000,
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 10,
			},
			RequiredAmount: 50,
		},
		{
			ID: 7,
			Type:        constants.DAILY_QUEST_TYPE_USE_ENERGY_ITEM,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.4.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.4.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[3].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  50,
				},
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 10,
			},
			RequiredAmount: 125,
		},
		{
			ID: 8,
			Type:        constants.DAILY_QUEST_TYPE_TRAVEL,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.5.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.5.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_MONEY): 500,
				fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE): 100,
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 5,
			},
			RequiredAmount: 1,
		},
		{
			ID: 9,
			Type:        constants.DAILY_QUEST_TYPE_ATTACK,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.6.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.6.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_MONEY):  1000,
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 5,
			},
			RequiredAmount: 1,
		},
		{
			ID: 10,
			Type:        constants.DAILY_QUEST_TYPE_ATTACK,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.6.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.6.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[3].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  30,
				},
			},
			RequiredAmount: 3,
		},
		{
			ID: 11,
			Type:        constants.DAILY_QUEST_TYPE_PLAY_TIME,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.7.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.7.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 5,
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[5].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  30,
				},
			},
			RequiredAmount: 30,
		},
		{
			ID: 12,
			Type:        constants.DAILY_QUEST_TYPE_PLAY_TIME,
			Name:        GetLocalizedMessageFromUser(lang, "daily_quest.7.name"),
			Description: GetLocalizedMessageFromUser(lang, "daily_quest.7.description"),
			Rewards: datatypes.JSONMap{
				fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN): 10,
				fmt.Sprint(constants.QUEST_REWARD_ITEM): map[string]interface{}{
					"item_id": constants.Consumables[7].ID,
					"type":    constants.ITEM_TYPE_CONSUMABLE,
					"amount":  30,
				},
			},
			RequiredAmount: 60,
		},
	}
}

func CreateAllStoryQuests(c *gin.Context, db *gorm.DB, userID uint) {
	allQuests := GetAllStoryQuests(c)
	for _, quest := range allQuests {
		newQuest := models.UserStoryQuest{
			UserID:          userID,
			QuestID:         uint16(quest.QuestID),
			Name:            quest.Name,
			Description:     quest.Description,
			Rewards:         quest.Rewards,
			RequiredAmount:  quest.RequiredAmount,
			CompletedAmount: 0,
			IsClaimed:       false,
		}
		if err := db.Create(&newQuest).Error; err != nil {
			fmt.Printf("Error creating quest %d for user %d: %v\n", quest.QuestID, userID, err)
		} else {
			fmt.Printf("Created quest %d for user %d\n", quest.QuestID, userID)
		}
	}
}

func GetAllStoryQuestsForUser(db *gorm.DB, userID uint) ([]models.UserStoryQuest, error) {
	var quests []models.UserStoryQuest
	if err := db.Where("user_id = ?", userID).Find(&quests).Error; err != nil {
		return nil, err
	}
	return quests, nil
}

func GetAllDailyQuestsForUser(db *gorm.DB, userID uint) ([]models.UserDailyQuest, error) {
	var quests []models.UserDailyQuest
	if err := db.Where("user_id = ?", userID).Find(&quests).Error; err != nil {
		return nil, err
	}
	return quests, nil
}

func UpdateStoryQuest(db *gorm.DB, questID uint, userID uint, amount ...uint32) error {
	var quest models.UserStoryQuest
	if err := db.Where("quest_id = ? AND user_id = ?", questID, userID).First(&quest).Error; err != nil {
		// If the quest record doesn't exist for the user, log it but don't block.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fmt.Printf("[WARN] UpdateStoryQuest: Story quest record %d not found for user %d.\n", questID, userID)
			return nil // Don't treat as a fatal error
		}
		return err // Return other DB errors
	}

	// If quest is already completed or claimed, do nothing
	if quest.IsClaimed || quest.CompletedAmount >= quest.RequiredAmount {
		return nil
	}

	if len(amount) > 0 {
		// Set specific amount (e.g., for level quests)
		targetAmount := amount[0]
		// Only update if the target amount represents progress
		quest.CompletedAmount += targetAmount
		return db.Save(&quest).Error
		
	} else {
		// Default: Increment by 1
		quest.CompletedAmount += 1
		// Ensure it doesn't exceed required amount (shouldn't happen with check above, but safety first)
		if quest.CompletedAmount > quest.RequiredAmount {
			quest.CompletedAmount = quest.RequiredAmount
		}
		fmt.Printf("[DEBUG] Incrementing quest %d progress for user %d to %d\n", questID, userID, quest.CompletedAmount)
		return db.Save(&quest).Error
	}
}

func UpdateDailyQuest(db *gorm.DB, questType uint8, userID uint, amount ...uint32) error {
	var quests []models.UserDailyQuest
	if err := db.Where("type = ? AND user_id = ? AND is_claimed = ?", questType, userID, false).Find(&quests).Error; err != nil {
		return err
	}

	increment := uint32(1)
	if len(amount) > 0 {
		increment = amount[0]
	}

	// Update all unclaimed quests of this type
	for i := range quests {
		quests[i].CompletedAmount += increment
		// Ensure it doesn't exceed required amount
		if quests[i].CompletedAmount > quests[i].RequiredAmount {
			quests[i].CompletedAmount = quests[i].RequiredAmount
		}
		if err := db.Save(&quests[i]).Error; err != nil {
			return fmt.Errorf("failed to update daily quest (Type: %d, ID: %d) for user %d: %w", questType, quests[i].ID, userID, err)
		}
	}

	return nil
}

// parseNumber attempts to parse a number that might be json.Number or float64 (from direct JSON unmarshal) or int types.
func parseNumberToUint64(val interface{}) (uint64, error) {
	switch v := val.(type) {
	case json.Number:
		return strconv.ParseUint(v.String(), 10, 64)
	case float64: // Standard JSON unmarshal for numbers
		return uint64(v), nil
	case int:
		return uint64(v), nil
	case int32:
		return uint64(v), nil
	case int64:
		return uint64(v), nil
	case uint:
		return uint64(v), nil
	case uint32:
		return uint64(v), nil
	case uint16:
		return uint64(v), nil
	case uint64:
		return v, nil
	default:
		return 0, fmt.Errorf("unsupported number type: %T", val)
	}
}

func parseNumberToFloat64(val interface{}) (float64, error) {
	switch v := val.(type) {
	case json.Number:
		return strconv.ParseFloat(v.String(), 64)
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case uint:
		return float64(v), nil
	case uint32:
		return float64(v), nil
	case uint16:
		return float64(v), nil
	case uint64:
		return float64(v), nil
	default:
		return 0, fmt.Errorf("unsupported number type for float64: %T", val)
	}
}

// ProcessRewards applies a set of rewards to a user within a given transaction.
// It does NOT handle transaction rollback; the caller is responsible.
func ProcessRewards(tx *gorm.DB, user *models.User, rewards datatypes.JSONMap) error {
	userID := user.ID
	userLang := user.Lang // Assuming models.User has a Lang field

	for rewardTypeKey, rewardValue := range rewards {
		switch rewardTypeKey {
		case fmt.Sprint(constants.QUEST_REWARD_ITEM):
			var itemsToProcess []map[string]interface{}

			switch v := rewardValue.(type) {
			case map[string]interface{}: // Single item reward
				itemsToProcess = append(itemsToProcess, v)
			case []interface{}: // List of items (generic interface slice)
				for _, itemEntry := range v {
					if itemMap, ok := itemEntry.(map[string]interface{}); ok {
						itemsToProcess = append(itemsToProcess, itemMap)
					} else {
						log.Printf("[WARN] ProcessRewards: Invalid item entry in []interface{} for user %d: %T", userID, itemEntry)
					}
				}
			case []map[string]interface{}: // List of items (specific map slice from packs)
				for _, itemMap := range v { // Iterate directly over the known map slice
					itemsToProcess = append(itemsToProcess, itemMap)
				}
			default:
				log.Printf("[WARN] ProcessRewards: Unexpected data type for QUEST_REWARD_ITEM for user %d: %T", userID, rewardValue)
				continue // Skip this reward type
			}

			for _, itemData := range itemsToProcess {
				itemIDVal, okItemID := itemData["item_id"]
				itemTypeVal, okItemType := itemData["type"]
				amountVal, okAmount := itemData["amount"]

				if !okItemID || !okItemType || !okAmount {
					log.Printf("[WARN] ProcessRewards: Missing item_id, type, or amount in itemData for user %d: %+v", userID, itemData)
					continue // Skip this item
				}

				itemID, err := parseNumberToUint64(itemIDVal)
				if err != nil {
					log.Printf("[WARN] ProcessRewards: Could not parse item_id (%v) for user %d: %v", itemIDVal, userID, err)
					continue
				}
				itemType, err := parseNumberToUint64(itemTypeVal)
				if err != nil {
					log.Printf("[WARN] ProcessRewards: Could not parse item type (%v) for user %d: %v", itemTypeVal, userID, err)
					continue
				}
				amount, err := parseNumberToUint64(amountVal)
				if err != nil {
					log.Printf("[WARN] ProcessRewards: Could not parse item amount (%v) for user %d: %v", amountVal, userID, err)
					continue
				}
				// AddDefaultItemToUser expects userLang, which we have from user.Lang
				if err := AddDefaultItemToUser(tx, userID, userLang, uint8(itemType), uint16(itemID), uint16(amount)); err != nil {
					return fmt.Errorf("failed to add item (ID: %d, Type: %d, Amount: %d) for user %d: %w", itemID, itemType, amount, userID, err)
				}
			}

		case fmt.Sprint(constants.QUEST_REWARD_EXPERIENCE):
			expVal, err := parseNumberToUint64(rewardValue)
			if err != nil {
				log.Printf("[WARN] ProcessRewards: Could not parse experience value (%v) for user %d: %v", rewardValue, userID, err)
				continue
			}
			if err := AddExperienceToUser(user, float64(expVal), tx); err != nil {
				return fmt.Errorf("failed to add experience for user %d: %w", userID, err)
			}

		case fmt.Sprint(constants.QUEST_REWARD_MONEY):
			moneyVal, err := parseNumberToFloat64(rewardValue)
			if err != nil {
				log.Printf("[WARN] ProcessRewards: Could not parse money value (%v) for user %d: %v", rewardValue, userID, err)
				continue
			}
			if err := AddMoneyToUser(user, moneyVal, tx); err != nil {
				return fmt.Errorf("failed to add money for user %d: %w", userID, err)
			}

		case fmt.Sprint(constants.QUEST_REWARD_SHADOW_COIN):
			shadowCoinVal, err := parseNumberToFloat64(rewardValue)
			if err != nil {
				log.Printf("[WARN] ProcessRewards: Could not parse shadow coin value (%v) for user %d: %v", rewardValue, userID, err)
				continue
			}
			if err := AddShadowCoinsToUser(user, shadowCoinVal, tx); err != nil {
				return fmt.Errorf("failed to add shadow coins for user %d: %w", userID, err)
			}

		case fmt.Sprint(constants.QUEST_REWARD_RANDOM_ITEM_BY_QUALITY):
			itemSpec, ok := rewardValue.(map[string]interface{})
			if !ok {
				log.Printf("[WARN] ProcessRewards: Invalid itemSpec for QUEST_REWARD_RANDOM_ITEM_BY_QUALITY for user %d: %T", userID, rewardValue)
				continue
			}
			qualityVal, okQuality := itemSpec["quality"]
			levelVal, okLevel := itemSpec["level"]

			if !okQuality || !okLevel {
				log.Printf("[WARN] ProcessRewards: Missing quality or level in itemSpec for user %d: %+v", userID, itemSpec)
				continue
			}

			quality, err := parseNumberToUint64(qualityVal)
			if err != nil {
				log.Printf("[WARN] ProcessRewards: Could not parse quality (%v) for user %d: %v", qualityVal, userID, err)
				continue
			}
			level, err := parseNumberToUint64(levelVal)
			if err != nil {
				log.Printf("[WARN] ProcessRewards: Could not parse level (%v) for user %d: %v", levelVal, userID, err)
				continue
			}

			randomItem, err := GenerateRandomItemWithQuality(tx, user.ID, uint16(level), int(quality)) // Assuming GenerateRandomItemWithQuality takes int for quality
			if err != nil {
				return fmt.Errorf("failed to generate random item (Quality: %d, Level: %d) for user %d: %w", quality, level, userID, err)
			}
			if err := tx.Create(randomItem).Error; err != nil {
				return fmt.Errorf("failed to save generated random item (Quality: %d, Level: %d) for user %d: %w", quality, level, userID, err)
			}
			log.Printf("[DEBUG] ProcessRewards: Added random item reward (Quality: %d, Level: %d) for user %d", quality, level, userID)

		default:
			log.Printf("[WARN] ProcessRewards: Unknown reward type '%s' for user %d", rewardTypeKey, userID)
		}
	}
	return nil
}

func ClaimQuestReward(db *gorm.DB, questID uint, questType uint8, user *models.User) error {
	userID := user.ID

	// Determine which quest type to process
	var rewards datatypes.JSONMap
	var updateFunc func(tx *gorm.DB) error

	// Start transaction
	tx := db.Begin()

	if questType == 1 {
		// Try story quest first
		var quest models.UserStoryQuest
		if err := tx.Where("quest_id = ? AND user_id = ?", questID, userID).First(&quest).Error; err != nil {
			tx.Rollback()
			return err
		}
		if quest.CompletedAmount < quest.RequiredAmount {
			tx.Rollback()
			return fmt.Errorf("quest not completed")
		}
		if quest.IsClaimed {
			tx.Rollback()
			return fmt.Errorf("reward already claimed")
		}
		rewards = quest.Rewards
		updateFunc = func(tx *gorm.DB) error {
			quest.IsClaimed = true
			return tx.Save(&quest).Error
		}
	} else if questType == 2 {
		var quest models.UserDailyQuest
		if err := tx.Where("quest_id = ? AND user_id = ?", questID, userID).First(&quest).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("daily quest not found")
		}
		if quest.CompletedAmount < quest.RequiredAmount {
			tx.Rollback()
			return fmt.Errorf("quest not completed")
		}
		if quest.IsClaimed {
			tx.Rollback()
			return fmt.Errorf("reward already claimed")
		}
		rewards = quest.Rewards
		updateFunc = func(tx *gorm.DB) error {
			quest.IsClaimed = true
			return tx.Save(&quest).Error
		}
	}

	// Process each reward
	if err := ProcessRewards(tx, user, rewards); err != nil {
		tx.Rollback()
		return err
	}

	// Mark quest as claimed
	if err := updateFunc(tx); err != nil {
		tx.Rollback()
		return err
	}

	tx.Commit()
	return nil
}

// RemoveDuplicateDailyQuests removes actual duplicate daily quests (same quest_id) for a user
func RemoveDuplicateDailyQuests(db *gorm.DB, userID uint) {
	// Find all daily quests for the user
	var userQuests []models.UserDailyQuest
	if err := db.Where("user_id = ?", userID).Find(&userQuests).Error; err != nil {
		fmt.Printf("Error fetching daily quests for duplicate removal for user %d: %v\n", userID, err)
		return
	}

	// Group quests by quest_id to find actual duplicates (same quest_id, same user)
	questMap := make(map[uint8][]models.UserDailyQuest)
	for _, quest := range userQuests {
		questMap[quest.QuestID] = append(questMap[quest.QuestID], quest)
	}

	duplicateCount := 0
	// Remove duplicates with same quest_id, keeping the one with most progress
	for questID, quests := range questMap {
		if len(quests) > 1 {
			fmt.Printf("[DEBUG] Found %d actual duplicates for user %d with quest_id %d\n", len(quests), userID, questID)
			
			// Find the best quest to keep (most progress, then most recent)
			bestQuestIndex := 0
			for i := 1; i < len(quests); i++ {
				current := quests[i]
				best := quests[bestQuestIndex]
				
				// Priority 1: Most progress
				if current.CompletedAmount > best.CompletedAmount {
					bestQuestIndex = i
				} else if current.CompletedAmount == best.CompletedAmount {
					// Priority 2: Most recent (higher ID)
					if current.ID > best.ID {
						bestQuestIndex = i
					}
				}
			}
			
			// Delete all except the best one
			for i, quest := range quests {
				if i != bestQuestIndex {
					if err := db.Delete(&quest).Error; err != nil {
						fmt.Printf("Error deleting duplicate daily quest %d (quest_id %d) for user %d: %v\n", quest.ID, quest.QuestID, userID, err)
					} else {
						fmt.Printf("[INFO] Deleted duplicate quest %d (quest_id %d, progress %d/%d) for user %d\n", 
							quest.ID, quest.QuestID, quest.CompletedAmount, quest.RequiredAmount, userID)
						duplicateCount++
					}
				}
			}
		}
	}
	
	if duplicateCount > 0 {
		fmt.Printf("[INFO] Removed %d actual duplicate daily quests for user %d\n", duplicateCount, userID)
	}
}

func CreateOrResetDailyQuests(db *gorm.DB, userLang string, userID uint) {
	// Simple approach: Create or update all daily quests for the user
	// Reset progress and claimed status to start fresh
	
	allQuests := GetAllDailyQuests(userLang)
	for _, quest := range allQuests {
		var existing models.UserDailyQuest
		
		// Try to find existing quest by quest_id (the definitive identifier)
		err := db.Where("user_id = ? AND quest_id = ?", userID, quest.ID).First(&existing).Error
		
		if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
			// Quest doesn't exist, create it
			newQuest := models.UserDailyQuest{
				UserID:          userID,
				QuestID:         uint8(quest.ID),
				Type:            quest.Type,
				Name:            quest.Name,
				Description:     quest.Description,
				Rewards:         quest.Rewards,
				RequiredAmount:  quest.RequiredAmount,
				CompletedAmount: 0,
				IsClaimed:       false,
			}
			
			if err := db.Create(&newQuest).Error; err != nil {
			} else {
			}
		} else if err == nil {
			// Quest exists, update it and reset progress
			fieldsToUpdate := map[string]interface{}{
				"type":             quest.Type,
				"name":             quest.Name,
				"description":      quest.Description,
				"rewards":          quest.Rewards,
				"required_amount":  quest.RequiredAmount,
				"completed_amount": 0,        // Reset progress
				"is_claimed":       false,    // Reset claimed status
			}
			
			if err := db.Model(&existing).Updates(fieldsToUpdate).Error; err != nil {
			} else {
			}
		} else {
		}
	}
	
	// Clean up any old quests that are no longer in the definitions
	// Get all valid quest IDs
	validQuestIDs := make([]uint, len(allQuests))
	for i, quest := range allQuests {
		validQuestIDs[i] = quest.ID
	}
	
	// Delete quests that are not in the valid list
	result := db.Where("user_id = ? AND quest_id NOT IN ?", userID, validQuestIDs).Delete(&models.UserDailyQuest{})
	if result.Error != nil {
	} else if result.RowsAffected > 0 {
	}
}
