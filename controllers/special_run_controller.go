package controllers

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetSpecialRunList returns the available difficulty levels, categories, and current special run if any
func GetSpecialRunList(c *gin.Context, db *gorm.DB) {
	fmt.Printf("[GetSpecialRunList] User requesting special run list\n")
	
	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		fmt.Printf("[GetSpecialRunList] User authentication failed\n")
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	fmt.Printf("[GetSpecialRunList] User %d (%s) requesting list\n", user.ID, user.Name)

	// Load the user's timeouts to access AvailableSpecialRuns
	if err := db.Preload("Timeouts").First(user, user.ID).Error; err != nil {
		fmt.Printf("[GetSpecialRunList] Failed to load user timeouts for user %d: %v\n", user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}
	
	fmt.Printf("[GetSpecialRunList] User %d has %d available special runs\n", user.ID, user.Timeouts.AvailableSpecialRuns)

	// Check for active session and get current special run details
	var currentSpecialRun gin.H
	hasActiveSession := false
	
	fmt.Printf("[GetSpecialRunList] Checking for active session for user %d\n", user.ID)
	if session, err := helpers.GetUserActiveSession(db, user.ID); err == nil {
		hasActiveSession = true
		fmt.Printf("[GetSpecialRunList] Found active session: ID=%d, CurrentNodeID=%d, IsCompleted=%t\n", 
			session.ID, session.CurrentNodeID, session.IsCompleted)
		
		// Always create the basic session info
		currentSpecialRun = gin.H{
			"session_id":   session.ID,
			"operation":    session.Name,
			"difficulty":   session.Difficulty,
			"is_completed": session.IsCompleted,
			"created_at":   session.CreatedAt,
		}
		
		// Try to get session effects
		var sessionEffects models.UserSpecialRunSessionEffect
		if err := db.Where("session_id = ?", session.ID).First(&sessionEffects).Error; err == nil {
			currentSpecialRun["accumulated_effects"] = formatSessionEffects(&sessionEffects)
		} else {
			// Fallback if session effects not found
			currentSpecialRun["accumulated_effects"] = gin.H{
				"prison_chance":      0,
				"hospital_chance":    0,
				"taken_damage":       0,
				"gained_experience":  0,
				"gained_strength":    0,
				"gained_dexterity":   0,
				"gained_intelligence": 0,
				"gained_charisma":    0,
				"gained_money":       0,
				"gained_shadow_coin": 0,
			}
		}
		
		// Try to get current node
		fmt.Printf("[GetSpecialRunList] Attempting to get current node for session %d, node %d\n", 
			session.ID, session.CurrentNodeID)
		currentNode, nodeErr := helpers.GetCurrentNode(db, session)
		if nodeErr == nil && currentNode != nil {
			fmt.Printf("[GetSpecialRunList] Successfully retrieved current node: %s\n", currentNode.Title)
			currentSpecialRun["current_node"] = formatNode(currentNode)
		} else {
			fmt.Printf("[GetSpecialRunList] Failed to get current node: %v\n", nodeErr)
			// If node retrieval fails, add a fallback node info
			currentSpecialRun["current_node"] = gin.H{
				"node_id":    session.CurrentNodeID,
				"title":      "Loading...",
				"story_text": "Retrieving current mission status...",
				"is_end_node": false,
				"choices":    []gin.H{},
			}
		}
	}

	difficulties := []gin.H{
		{
			"difficulty":      models.DIFFICULTY_SHORT,
			"name":           "Short Mission",
			"description":    "Quick operation with basic rewards. 2-4 story nodes.",
			"required_energy": constants.EASY_ENERGY_COST,
		},
		{
			"difficulty":      models.DIFFICULTY_MEDIUM,
			"name":           "Medium Mission", 
			"description":    "Complex operation with good rewards. 4-7 story nodes.",
			"required_energy": constants.MEDIUM_ENERGY_COST,
		},
		{
			"difficulty":      models.DIFFICULTY_LONG,
			"name":           "Long Mission",
			"description":    "Epic operation with great rewards. 6-10 story nodes.",
			"required_energy": constants.HARD_ENERGY_COST,
		},
	}

	categories := []gin.H{
		{
			"category": models.CATEGORY_TRAINING, 
			"name": "Training Operations", 
			"description": "Combat and skill development missions with +50% stat bonuses (Strength, Dexterity, Intelligence, Charisma)",
		},
		{
			"category": models.CATEGORY_HEIST, 
			"name": "Heist Operations", 
			"description": "High-value theft missions with +50% money and shadow coin rewards",
		},
		{
			"category": models.CATEGORY_RAID, 
			"name": "Raid Operations", 
			"description": "Supply acquisition missions with +50% item drop chance and quality",
		},
	}

	response := gin.H{
		"difficulties":         difficulties,
		"categories":          categories,
		"available_runs":      user.Timeouts.AvailableSpecialRuns,
		"daily_limit":         constants.DAILY_SPECIAL_RUN_LIMIT,
	}

	// Add current special run if exists
	if hasActiveSession && currentSpecialRun != nil {
		fmt.Printf("[GetSpecialRunList] Adding current_special_run to response\n")
		response["current_special_run"] = currentSpecialRun
	} else {
		fmt.Printf("[GetSpecialRunList] Not adding current_special_run - hasActiveSession: %t, currentSpecialRun != nil: %t\n", 
			hasActiveSession, currentSpecialRun != nil)
	}

	// Add last special run rewards if available
	if lastRewards, err := helpers.GetLastSpecialRunRewards(db, c, user.ID); err == nil {
		fmt.Printf("[GetSpecialRunList] Adding last_special_run_rewards to response\n")
		response["last_special_run_rewards"] = lastRewards
	} else {
		fmt.Printf("[GetSpecialRunList] No last rewards found: %v\n", err)
	}

	c.JSON(http.StatusOK, response)
}

// StartSpecialRun starts a new special operation
func StartSpecialRun(c *gin.Context, db *gorm.DB) {
	fmt.Printf("[StartSpecialRun] User requesting to start special run\n")
	
	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		fmt.Printf("[StartSpecialRun] User authentication failed\n")
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	fmt.Printf("[StartSpecialRun] User %d (%s) wants to start operation\n", user.ID, user.Name)

	// Parse request
	var request struct {
		Difficulty uint8 `json:"difficulty" binding:"required,min=1,max=3"`
		Category   uint8 `json:"category" binding:"required,min=1,max=3"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		fmt.Printf("[StartSpecialRun] Invalid request format: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	fmt.Printf("[StartSpecialRun] Request: Difficulty=%d, Category=%d\n", request.Difficulty, request.Category)

	// Check if user can start operation
	canStart, reason := helpers.CanUserStartOperation(db, user.ID)
	if !canStart {
		// Parse reason as error code and return localized message
		if errorCode, parseErr := strconv.Atoi(reason); parseErr == nil {
			switch errorCode {
			case constants.SPECIAL_RUN_ERROR_ALREADY_ACTIVE_SESSION:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_ACTIVE_SESSION),
				})
			case constants.SPECIAL_RUN_ERROR_DAILY_LIMIT_REACHED:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_DAILY_LIMIT_REACHED),
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": helpers.GetLocalizedMessage(c, "errors.internalServerError"),
				})
			}
		} else {
			// Fallback for non-numeric reasons
			c.JSON(http.StatusForbidden, gin.H{"error": reason})
		}
		return
	}

	// Start the operation
	session, err := helpers.StartSpecialOperation(db, user.ID, request.Difficulty, request.Category)
	if err != nil {
		// Handle error codes from StartSpecialOperation
		errorMsg := err.Error()
		if errorCode, parseErr := strconv.Atoi(errorMsg); parseErr == nil {
			switch errorCode {
			case constants.SPECIAL_RUN_ERROR_ALREADY_ACTIVE_SESSION:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_ACTIVE_SESSION),
				})
			case constants.SPECIAL_RUN_ERROR_USER_NOT_FOUND:
				c.JSON(http.StatusNotFound, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_USER_NOT_FOUND),
				})
			case constants.SPECIAL_RUN_ERROR_INSUFFICIENT_ENERGY:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_INSUFFICIENT_ENERGY),
				})
			case constants.SPECIAL_RUN_ERROR_DEDUCT_ENERGY_FAILED,
				 constants.SPECIAL_RUN_ERROR_GENERATE_OP_FAILED,
				 constants.SPECIAL_RUN_ERROR_CREATE_SESSION_FAILED,
				 constants.SPECIAL_RUN_ERROR_CREATE_EFFECTS_FAILED,
				 constants.SPECIAL_RUN_ERROR_CREATE_NODE_FAILED:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": helpers.GetLocalizedMessage(c, "errors.internalServerError"),
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": helpers.GetLocalizedMessage(c, "errors.internalServerError"),
				})
			}
		} else {
			// Fallback for non-numeric errors
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
				"type": "general_error",
			})
		}
		return
	}

	// Get the first node
	currentNode, err := helpers.GetCurrentNode(db, session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	// Process node entry effects
	if err := helpers.ProcessNodeEntry(db, session, currentNode); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_START_SUCCESS),
		"session_id":   session.ID,
		"operation":    session.Name,
		"current_node": formatNode(currentNode),
	})
}

// MakeSpecialRunChoice processes a user's choice in a special operation
func MakeSpecialRunChoice(c *gin.Context, db *gorm.DB) {
	fmt.Printf("[MakeSpecialRunChoice] User requesting to make choice\n")
	
	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		fmt.Printf("[MakeSpecialRunChoice] User authentication failed\n")
		c.JSON(http.StatusUnauthorized, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unauthorized")})
		return
	}

	fmt.Printf("[MakeSpecialRunChoice] User %d (%s) making choice\n", user.ID, user.Name)

	// Parse request
	var request struct {
		ChoiceID uint8 `json:"choice_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		fmt.Printf("[MakeSpecialRunChoice] Invalid request format: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	fmt.Printf("[MakeSpecialRunChoice] User %d choosing option %d\n", user.ID, request.ChoiceID)

	// Get user's active session
	session, err := helpers.GetUserActiveSession(db, user.ID)
	if err != nil {
		fmt.Printf("[MakeSpecialRunChoice] User %d has no active session: %v\n", user.ID, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_NO_ACTIVE_SESSION)})
		return
	}

	fmt.Printf("[MakeSpecialRunChoice] User %d active session found: ID=%d, CurrentNode=%d\n", user.ID, session.ID, session.CurrentNodeID)

	// Make the choice
	_, individualChoiceSuccess, err := helpers.MakeChoice(db, session, request.ChoiceID)
	if err != nil {
		fmt.Printf("[MakeSpecialRunChoice] Choice processing failed: %v\n", err)
		
		// Parse error code for specific error handling
		if errorCode, parseErr := strconv.Atoi(err.Error()); parseErr == nil {
			switch errorCode {
			case constants.SPECIAL_RUN_ERROR_OPERATION_FAILED_PRISON:
				c.JSON(http.StatusBadRequest, gin.H{
					"message": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_PRISON_OUTCOME),
					"type": "operation_ended",
					"operation_completed": true,
					"outcome": "prison",
				})
			case constants.SPECIAL_RUN_ERROR_OPERATION_FAILED_HOSPITAL:
				c.JSON(http.StatusBadRequest, gin.H{
					"message": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_HOSPITAL_OUTCOME),
					"type": "operation_ended",
					"operation_completed": true,
					"outcome": "hospital",
				})
			case constants.SPECIAL_RUN_ERROR_INVALID_CHOICE:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_INVALID_CHOICE),
					"type": "validation_error",
				})
			case constants.SPECIAL_RUN_ERROR_INSUFFICIENT_MONEY:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_INSUFFICIENT_MONEY),
					"type": "validation_error",
				})
			case constants.SPECIAL_RUN_ERROR_STAT_REQUIREMENT_FAILED:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_STAT_REQUIREMENT_FAILED),
					"type": "validation_error",
				})
			case constants.SPECIAL_RUN_ERROR_USER_NOT_FOUND:
				c.JSON(http.StatusNotFound, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_USER_NOT_FOUND),
					"type": "general_error",
				})
			case constants.SPECIAL_RUN_ERROR_DAILY_LIMIT_REACHED:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_DAILY_LIMIT_REACHED),
					"type": "validation_error",
				})
			case constants.SPECIAL_RUN_ERROR_ALREADY_ACTIVE_SESSION:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_ACTIVE_SESSION),
					"type": "validation_error",
				})
			case constants.SPECIAL_RUN_ERROR_INSUFFICIENT_ENERGY:
				c.JSON(http.StatusBadRequest, gin.H{
					"error": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_KEY_INSUFFICIENT_ENERGY),
					"type": "validation_error",
				})
			case constants.SPECIAL_RUN_ERROR_DEDUCT_ENERGY_FAILED,
				 constants.SPECIAL_RUN_ERROR_GENERATE_OP_FAILED,
				 constants.SPECIAL_RUN_ERROR_CREATE_SESSION_FAILED,
				 constants.SPECIAL_RUN_ERROR_CREATE_EFFECTS_FAILED,
				 constants.SPECIAL_RUN_ERROR_SESSION_NODE_NOT_FOUND,
				 constants.SPECIAL_RUN_ERROR_SESSION_CHOICES_NOT_FOUND,
				 constants.SPECIAL_RUN_ERROR_SESSION_EFFECTS_NOT_FOUND,
				 constants.SPECIAL_RUN_ERROR_CREATE_NODE_FAILED,
				 constants.SPECIAL_RUN_ERROR_CREATE_CHOICES_FAILED:
				// Internal server errors
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": helpers.GetLocalizedMessage(c, "errors.internalServerError"),
					"type": "general_error",
				})
			default:
				// Unknown error code
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": helpers.GetLocalizedMessage(c, "errors.internalServerError"),
					"type": "general_error",
				})
			}
		} else {
			// Fallback for non-numeric errors
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
				"type": "general_error",
			})
		}
		return
	}

	// Refresh session to get updated status
	db.First(session, session.ID)

	fmt.Printf("[MakeSpecialRunChoice] Choice completed - Individual success: %t, Operation completed: %t\n", 
		individualChoiceSuccess, session.IsCompleted)

	// Check if operation completed and handle success/failure
	if session.IsCompleted {
		// Check if operation was successful or failed
		wasSuccess := session.CurrentNodeID == constants.NODE_ID_END_SUCCESS
		
		if wasSuccess {
			c.JSON(http.StatusOK, gin.H{
				"message": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_CHOICE_SUCCESS),
				"type": "operation_completed_success",
				"operation_completed": true,
				"operation_successful": true,
			})
		} else {
			// Operation completed but failed - return 400 for orange warning
			c.JSON(http.StatusBadRequest, gin.H{
				"message": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_CHOICE_FAILED),
				"type": "operation_completed_failed", 
				"operation_completed": true,
				"operation_successful": false,
			})
		}
		return
	}

	// Return appropriate response based on individual choice success and operation status
	if individualChoiceSuccess {
		c.JSON(http.StatusOK, gin.H{
			"message": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_CHOICE_SUCCESS),
			"type": "choice_success",
			"operation_completed": session.IsCompleted,
			"choice_successful": true,
		})
	} else {
		// Return 400 for failed choices so frontend shows orange warning
		c.JSON(http.StatusBadRequest, gin.H{
			"message": helpers.GetLocalizedMessage(c, constants.SPECIAL_RUN_CHOICE_FAILED),
			"type": "choice_failed",
			"operation_completed": session.IsCompleted,
			"choice_successful": false,
		})
	}
}

// Helper functions

func formatNode(node *helpers.ExtendedSpecialOperationNode) gin.H {
	if node == nil {
		return nil
	}

	nodeData := gin.H{
		"node_id":    node.NodeID,
		"title":      node.Title,
		"story_text": node.StoryText,
		"is_end_node": node.IsEndNode,
	}

	if !node.IsEndNode && len(node.Choices) > 0 {
		choices := make([]gin.H, len(node.Choices))
		for i, choice := range node.Choices {
			choices[i] = gin.H{
				"choice_id":    choice.ChoiceID,
				"choice_text":  choice.ChoiceText,
				"risk_level":   choice.RiskLevel,
				"flavor_text":  choice.FlavorText,
				"requirements": formatChoiceRequirements(choice.SpecialOperationChoice),
			}
		}
		
		// Sort choices by risk level (ascending order)
		sort.Slice(choices, func(i, j int) bool {
			return choices[i]["risk_level"].(uint8) < choices[j]["risk_level"].(uint8)
		})
		
		nodeData["choices"] = choices
	}

	return nodeData
}

func formatChoiceRequirements(choice *models.SpecialOperationChoice) gin.H {
	requirements := gin.H{}
	
	if choice.RequiredStrength > 0 {
		requirements["strength"] = choice.RequiredStrength
	}
	if choice.RequiredDexterity > 0 {
		requirements["dexterity"] = choice.RequiredDexterity
	}
	if choice.RequiredIntelligence > 0 {
		requirements["intelligence"] = choice.RequiredIntelligence
	}
	if choice.RequiredCharisma > 0 {
		requirements["charisma"] = choice.RequiredCharisma
	}
	if choice.RequiredLevel > 0 {
		requirements["level"] = choice.RequiredLevel
	}
	if choice.RequiredMoney > 0 {
		requirements["money"] = choice.RequiredMoney
	}
	if choice.RequiredDamage > 0 {
		requirements["damage"] = choice.RequiredDamage
	}
	if choice.RequiredDefence > 0 {
		requirements["defence"] = choice.RequiredDefence
	}

	return requirements
}

func formatSessionEffects(effects *models.UserSpecialRunSessionEffect) gin.H {
	return gin.H{
		"prison_chance":      effects.PrisonChance,
		"hospital_chance":    effects.HospitalChance,
		"taken_damage":       effects.TakenDamage,
		"gained_experience":  effects.GainedExperience,
		"gained_strength":    effects.GainedStrength,
		"gained_dexterity":   effects.GainedDexterity,
		"gained_intelligence": effects.GainedIntelligence,
		"gained_charisma":    effects.GainedCharisma,
		"gained_money":       effects.GainedMoney,
		"gained_shadow_coin": effects.GainedShadowCoin,
	}
} 