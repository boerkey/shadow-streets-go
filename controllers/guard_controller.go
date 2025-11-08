package controllers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetGuards(c *gin.Context, db *gorm.DB) {
	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // Error already handled by helper
	}

	// Get user's guards
	var userGuards []models.UserGuard
	if err := db.Preload("Upgrades").Preload("Tasks").Preload("Statistics").Where("user_id = ?", user.ID).Find(&userGuards).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Check if user has guard type 2 and if it's active (status is FREE)
	hasActiveGuardType2 := false
	for _, guard := range userGuards {
		if guard.Type == 2 && guard.Status == 0 { // 0 = FREE status
			hasActiveGuardType2 = true
			break
		}
	}

	// Check if there is an active group fight in the user's current street.
	// If a fight is ongoing, property access is locked to prevent interference.
	isFightActive, _ := helpers.HasActiveFightAtLocation(db, int(user.LocationX), int(user.LocationY))

	// Get user properties only if they have an active guard type 2
	var userProperties []models.UserProperty
	if hasActiveGuardType2 && !isFightActive {
		if err := db.Where("user_id = ?", user.ID).Find(&userProperties).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	// Add lastActivityAgo to each user guard
	userGuardsWithActivity := make([]map[string]interface{}, len(userGuards))
	for i, guard := range userGuards {
		guardMap := map[string]interface{}{
			"id":                  guard.ID,
			"user_id":             guard.UserID,
			"type":                guard.Type,
			"img_url":             guard.ImgURL,
			"name":                guard.Name,
			"status":              guard.Status,
			"health":              guard.Health,
			"max_health":          guard.MaxHealth,
			"energy":              guard.Energy,
			"max_energy":          guard.MaxEnergy,
			"experience":          guard.Experience,
			"required_experience": guard.RequiredExperience,
			"level":               guard.Level,
			"strength":            guard.Strength,
			"dexterity":           guard.Dexterity,
			"intelligence":        guard.Intelligence,
			"charisma":            guard.Charisma,
			"last_activity":       guard.LastActivity,
			"last_activity_ago":   helpers.GetTimeAgo(c, guard.LastActivity, false),
			"created_at":          guard.CreatedAt,
			"updated_at":          guard.UpdatedAt,
			"salary":              guard.Salary,
			"upgrades":            guard.Upgrades,
			"tasks":               guard.Tasks,
			"statistics":          guard.Statistics,
			"auto_eat":            guard.AutoEat,
		}
		userGuardsWithActivity[i] = guardMap
	}

	// Localize guard list
	localizedGuards := make([]map[string]interface{}, len(constants.GuardList))
	
	for i, guard := range constants.GuardList {
		localizedGuard := map[string]interface{}{
			"id":          guard.ID,
			"type":        guard.Type,
			"name":        helpers.GetLocalizedMessage(c, fmt.Sprintf("guard.%d.name", guard.ID)),
			"description": helpers.GetLocalizedMessage(c, fmt.Sprintf("guard.%d.description", guard.ID)),
			"cost":        guard.Cost,
			"salary":      guard.Salary,
		}

		// Localize upgrades
		localizedUpgrades := make([]map[string]interface{}, len(guard.Upgrades))
		for j, upgrade := range guard.Upgrades {
			localizedUpgrades[j] = map[string]interface{}{
				"id":                              upgrade.ID,
				"name":                           helpers.GetLocalizedMessage(c, fmt.Sprintf("guard.%d.upgrade.%d.name", guard.ID, upgrade.ID)),
				"description":                    helpers.GetLocalizedMessage(c, fmt.Sprintf("guard.%d.upgrade.%d.description", guard.ID, upgrade.ID)),
				"cost":                           upgrade.Cost,
				"bonus":                          upgrade.Bonus,
				"required_level":                 upgrade.RequiredLevel,
				"required_materials_to_upgrade":  upgrade.RequiredMaterialsToUpgrade,
				"base_value":                     upgrade.BaseValue,
				"normalizer_multiplier":          upgrade.NormalizerMultiplier,
			}
		}
		localizedGuard["upgrades"] = localizedUpgrades
		localizedGuards[i] = localizedGuard
	}

	response := gin.H{
		"guards":         localizedGuards,
		"user_guards":    userGuardsWithActivity,
		"user_properties": userProperties,
	}

	c.JSON(http.StatusOK, response)
}

func BuyGuard(c *gin.Context, db *gorm.DB) {
	var req struct {
		GuardID uint16 `json:"guard_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // Error already handled by helper
	}

	// Find the guard in constants
	var selectedGuard *models.DbGuard
	for _, guard := range constants.GuardList {
		if guard.ID == req.GuardID {
			selectedGuard = &guard
			break
		}
	}

	if selectedGuard == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.guardNotFound")})
		return
	}

	// Check if user already has this guard type
	var existingGuard models.UserGuard
	if err := db.Where("user_id = ? AND type = ?", user.ID, selectedGuard.Type).First(&existingGuard).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.alreadyHaveGuardType")})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Check if user has enough shadow coins
	if user.ShadowCoin < float64(selectedGuard.Cost) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughShadowCoin")})
		return
	}

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Subtract shadow coins
	if err := tx.Model(&models.User{}).Where("id = ?", user.ID).Update("shadow_coin", gorm.Expr("shadow_coin - ?", selectedGuard.Cost)).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	// Create new guard for user
	newGuard := models.UserGuard{
		UserID: user.ID,
		Type:   selectedGuard.Type,
		Name:   helpers.GetLocalizedMessage(c, fmt.Sprintf("guard.%d.name", selectedGuard.ID)),
		Salary: selectedGuard.Salary,
		LastActivity: time.Now(),
	}

	if err := tx.Create(&newGuard).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToCommitTransaction")})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "guard.success.purchased"),
		"guard":   newGuard,
	})
}

func UpgradeGuard(c *gin.Context, db *gorm.DB) {
	var req struct {
		GuardID   uint   `json:"guard_id"`
		UpgradeID uint16 `json:"upgrade_id"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // Error already handled by helper
	}

	// Get user's guard with upgrades
	var userGuard models.UserGuard
	if err := db.Preload("Upgrades").Where("id = ? AND user_id = ?", req.GuardID, user.ID).First(&userGuard).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.guardNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Find the guard template and upgrade
	var guardTemplate *models.DbGuard
	var upgradeTemplate *models.DbGuardUpgrade
	
	for _, guard := range constants.GuardList {
		if guard.Type == userGuard.Type {
			guardTemplate = &guard
			for _, upgrade := range guard.Upgrades {
				if upgrade.ID == req.UpgradeID {
					upgradeTemplate = &upgrade
					break
				}
			}
			break
		}
	}

	if guardTemplate == nil || upgradeTemplate == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.upgradeNotFound")})
		return
	}

	// Find current upgrade level
	var currentUpgrade *models.UserGuardUpgrade
	currentLevel := uint8(0)
	
	for _, upgrade := range userGuard.Upgrades {
		if upgrade.UpgradeID == uint8(req.UpgradeID) {
			currentUpgrade = &upgrade
			currentLevel = upgrade.Level
			break
		}
	}

	// Check if upgrade is maxed out
	if int(currentLevel) >= len(upgradeTemplate.Cost) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.upgradeMaxLevel")})
		return
	}

	nextLevel := currentLevel + 1
	nextLevelIndex := int(nextLevel - 1) // Array is 0-indexed

	// Check guard level requirement
	if userGuard.Level < upgradeTemplate.RequiredLevel[nextLevelIndex] {
		message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "guard.error.guardLevelRequired"), upgradeTemplate.RequiredLevel[nextLevelIndex])
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	// Check shadow coin cost
	upgradeCost := upgradeTemplate.Cost[nextLevelIndex]
	if user.ShadowCoin < float64(upgradeCost) {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughShadowCoin")})
		return
	}

	// Check material requirements
	requiredMaterials := upgradeTemplate.RequiredMaterialsToUpgrade[nextLevelIndex]
	for _, material := range requiredMaterials {
		var userMaterial models.UserMaterialItem
		if err := db.Where("user_id = ? AND item_id = ?", user.ID, material.ItemID).First(&userMaterial).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "common.insufficientMaterials"), material.ItemID)
				c.JSON(http.StatusBadRequest, gin.H{"error": message})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			}
			return
		}
		
		if userMaterial.Amount < uint32(material.Amount) {
			message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "common.insufficientMaterials"), material.ItemID)
			c.JSON(http.StatusBadRequest, gin.H{"error": message})
			return
		}
	}

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Subtract shadow coins
	if err := tx.Model(&models.User{}).Where("id = ?", user.ID).Update("shadow_coin", gorm.Expr("shadow_coin - ?", upgradeCost)).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	// Subtract materials
	for _, material := range requiredMaterials {
		// Find the user material item ID first
		var userMaterial models.UserMaterialItem
		if err := tx.Where("user_id = ? AND item_id = ?", user.ID, material.ItemID).First(&userMaterial).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		
		if err := helpers.SubtractUserItemAmount(tx, constants.ITEM_TYPE_MATERIAL, userMaterial.ID, uint32(material.Amount)); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	// Update or create upgrade
	if currentUpgrade != nil {
		// Update existing upgrade
		if err := tx.Model(currentUpgrade).Update("level", nextLevel).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
			return
		}
	} else {
		// Create new upgrade
		newUpgrade := models.UserGuardUpgrade{
			GuardID:   userGuard.ID,
			UpgradeID: uint8(req.UpgradeID),
			Level:     nextLevel,
		}
		if err := tx.Create(&newUpgrade).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToCommitTransaction")})
		return
	}

	helpers.CalculateAndUpdateGuardSalary(db, &userGuard)

	message := fmt.Sprintf(helpers.GetLocalizedMessage(c, "guard.success.upgraded"), nextLevel)
	c.JSON(http.StatusOK, gin.H{
		"message": message,
		"upgrade_id": req.UpgradeID,
		"new_level": nextLevel,
	})
}

func UpdateGuardTask(c *gin.Context, db *gorm.DB) {
	var req struct {
		GuardID uint `json:"guard_id"`
		TaskID uint `json:"task_id"` // Changed from uint8 to uint to support larger property IDs
		TaskValue uint32 `json:"task_value"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateGuardTask: JSON binding failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	log.Printf("[DEBUG] UpdateGuardTask: Received request - GuardID: %d, TaskID: %d, TaskValue: %d", req.GuardID, req.TaskID, req.TaskValue)

	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // Error already handled by helper
	}

	// Check if user owns this guard
	var userGuard models.UserGuard
	if err := db.Where("id = ? AND user_id = ?", req.GuardID, user.ID).First(&userGuard).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[ERROR] UpdateGuardTask: Guard not found - GuardID: %d, UserID: %d", req.GuardID, user.ID)
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.guardNotFound")})
		} else {
			log.Printf("[ERROR] UpdateGuardTask: Database error when finding guard: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	log.Printf("[DEBUG] UpdateGuardTask: Found guard - ID: %d, Type: %d, UserID: %d", userGuard.ID, userGuard.Type, userGuard.UserID)

	// Handle TaskValue = 0 (delete case)
	if req.TaskValue == 0 {
		log.Printf("[DEBUG] UpdateGuardTask: Deleting task - GuardID: %d, TaskID: %d", req.GuardID, req.TaskID)
		if err := db.Where("guard_id = ? AND task_id = ?", req.GuardID, req.TaskID).Delete(&models.UserGuardTask{}).Error; err != nil {
			log.Printf("[ERROR] UpdateGuardTask: Failed to delete task: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		log.Printf("[DEBUG] UpdateGuardTask: Task deleted successfully")
	} else {
		log.Printf("[DEBUG] UpdateGuardTask: Creating/updating task - GuardID: %d, TaskID: %d, TaskValue: %d", req.GuardID, req.TaskID, req.TaskValue)
		// Create or update task using FirstOrCreate + Save pattern
		var task models.UserGuardTask
		if err := db.Where("guard_id = ? AND task_id = ?", req.GuardID, req.TaskID).FirstOrCreate(&task, models.UserGuardTask{
			GuardID: req.GuardID,
			TaskID:  uint32(req.TaskID),
		}).Error; err != nil {
			log.Printf("[ERROR] UpdateGuardTask: Failed to create/find task: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
			return
		}
		
		log.Printf("[DEBUG] UpdateGuardTask: Task found/created - ID: %d, GuardID: %d, TaskID: %d, OldValue: %d", task.ID, task.GuardID, task.TaskID, task.TaskValue)
		
		// Update the task value and save
		task.TaskValue = req.TaskValue
		if err := db.Save(&task).Error; err != nil {
			log.Printf("[ERROR] UpdateGuardTask: Failed to save task: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
			return
		}
		log.Printf("[DEBUG] UpdateGuardTask: Task saved successfully - NewValue: %d", task.TaskValue)
	}

	log.Printf("[DEBUG] UpdateGuardTask: Operation completed successfully")
	c.JSON(http.StatusOK, gin.H{
		"message": helpers.GetLocalizedMessage(c, "guard.success.taskUpdated"),
	})
}

func UpdateGuardName(c *gin.Context, db *gorm.DB) {
	var req struct {
		GuardID uint `json:"guard_id"`
		Name    string `json:"name"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Validate name length
	if len(req.Name) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.nameTooShort")})
		return
	}
	
	if len(req.Name) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.nameTooLong")})
		return
	}

	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // Error already handled by helper
	}

	// Check if user owns this guard
	var userGuard models.UserGuard
	if err := db.Where("id = ? AND user_id = ?", req.GuardID, user.ID).First(&userGuard).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.guardNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Update guard name
	if err := db.Model(&userGuard).Update("name", req.Name).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func UpdateGuardImage(c *gin.Context, db *gorm.DB) {
	var req struct {
		GuardID uint `json:"guard_id"`
		ImgUrl   string `json:"img_url"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Validate image URL length (optional validation)
	if len(req.ImgUrl) > 500 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.nameTooLong")})
		return
	}

	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // Error already handled by helper
	}

	// Check if user owns this guard
	var userGuard models.UserGuard
	if err := db.Where("id = ? AND user_id = ?", req.GuardID, user.ID).First(&userGuard).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.guardNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Update guard image
	if err := db.Model(&userGuard).Update("img_url", req.ImgUrl).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func SwitchAutoEat(c *gin.Context, db *gorm.DB) {
	var req struct {
		GuardID uint `json:"guard_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // Error already handled by helper
	}

	// Check if user owns this guard
	var userGuard models.UserGuard
	if err := db.Where("id = ? AND user_id = ?", req.GuardID, user.ID).First(&userGuard).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.guardNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Toggle the AutoEat field
	newAutoEat := !userGuard.AutoEat
	if err := db.Model(&userGuard).Update("auto_eat", newAutoEat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func ResetStatistics(c *gin.Context, db *gorm.DB) {
	var req struct {
		GuardID uint `json:"guard_id"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// Get user using helper
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return // Error already handled by helper
	}

	// Check if user owns this guard
	var userGuard models.UserGuard
	if err := db.Where("id = ? AND user_id = ?", req.GuardID, user.ID).First(&userGuard).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "guard.error.guardNotFound")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbError")})
		}
		return
	}

	// Reset all statistics to 0
	resetValues := map[string]interface{}{
		"jobs":            0,
		"party_jobs":      0,
		"money_gain":      0,
		"experience_gain": 0,
		"energy_spent":    0,
	}

	if err := db.Model(&models.UserGuardStatistic{}).Where("guard_id = ?", req.GuardID).Updates(resetValues).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}