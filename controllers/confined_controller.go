package controllers

import (
	"fmt"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetConfinedPeople(c *gin.Context, db *gorm.DB) {
	var confinedPeople []struct {
		ID            uint   `json:"id"`
		UserID        uint   `json:"user_id"`
		Name          string `json:"name"`
		Status        uint8  `json:"status"`
		Duration      int    `json:"duration"`
		Level         uint16 `json:"level"`
		ImgUrl        string `json:"img_url"`
		AvatarFrameId uint8  `json:"avatar_frame_id"`
		Type          uint8  `json:"type"` // 1 = user, 2 = guard
		OwnerID       uint   `json:"owner_id,omitempty"` // For guards, this is the user that owns the guard
	}

	now := time.Now()

	// Debug: Log the current time
	fmt.Printf("Current time: %v\n", now)

	// Debug: Show all users and their status values
	var allUsers []models.User
	if err := db.Model(&models.User{}).Find(&allUsers).Error; err != nil {
		fmt.Printf("Error fetching all users: %v\n", err)
	} else {
		fmt.Printf("\nAll users in database:\n")
		for _, user := range allUsers {
			fmt.Printf("User ID: %d, Name: %s, Status: %d, Block Until: %v\n", 
				user.ID, user.Name, user.Status, user.StatusBlockUntil)
		}
	}

	// Fetch confined users
	var confinedUsers []struct {
		ID            uint   `json:"id"`
		UserID        uint   `json:"user_id"`
		Name          string `json:"name"`
		Status        uint8  `json:"status"`
		Duration      int    `json:"duration"`
		Level         uint16 `json:"level"`
		ImgUrl        string `json:"img_url"`
		AvatarFrameId uint8  `json:"avatar_frame_id"`
	}

	err := db.Model(&models.User{}).
		Where("status != ? AND status_block_until > ?", 0, now).
		Select("id, id as user_id, name, level, status, img_url, avatar_frame_id, TIMESTAMPDIFF(SECOND, ?, status_block_until) as duration", now).
		Scan(&confinedUsers).Error

	if err != nil {
		fmt.Printf("Error fetching confined users: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Add confined users to the combined list
	for _, user := range confinedUsers {
		confinedPeople = append(confinedPeople, struct {
			ID            uint   `json:"id"`
			UserID        uint   `json:"user_id"`
			Name          string `json:"name"`
			Status        uint8  `json:"status"`
			Duration      int    `json:"duration"`
			Level         uint16 `json:"level"`
			ImgUrl        string `json:"img_url"`
			AvatarFrameId uint8  `json:"avatar_frame_id"`
			Type          uint8  `json:"type"`
			OwnerID       uint   `json:"owner_id,omitempty"`
		}{
			ID:            user.ID,
			UserID:        user.UserID,
			Name:          user.Name,
			Status:        user.Status,
			Duration:      user.Duration,
			Level:         user.Level,
			ImgUrl:        user.ImgUrl,
			AvatarFrameId: user.AvatarFrameId,
			Type:          1,
		})
	}

	// Fetch confined guards
	var confinedGuards []struct {
		ID       uint   `json:"id"`
		UserID   uint   `json:"user_id"`
		Name     string `json:"name"`
		Status   uint8  `json:"status"`
		Duration int    `json:"duration"`
		Level    uint16 `json:"level"`
		ImgUrl   string `json:"img_url"`
	}

	err = db.Model(&models.UserGuard{}).
		Where("status != ? AND status_block_until > ?", 0, now).
		Select("id, user_id, name, level, status, img_url, TIMESTAMPDIFF(SECOND, ?, status_block_until) as duration", now).
		Scan(&confinedGuards).Error

	if err != nil {
		fmt.Printf("Error fetching confined guards: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Add confined guards to the combined list
	for _, guard := range confinedGuards {
		confinedPeople = append(confinedPeople, struct {
			ID            uint   `json:"id"`
			UserID        uint   `json:"user_id"`
			Name          string `json:"name"`
			Status        uint8  `json:"status"`
			Duration      int    `json:"duration"`
			Level         uint16 `json:"level"`
			ImgUrl        string `json:"img_url"`
			AvatarFrameId uint8  `json:"avatar_frame_id"`
			Type          uint8  `json:"type"`
			OwnerID       uint   `json:"owner_id,omitempty"`
		}{
			ID:       guard.ID,
			UserID:   guard.UserID,
			Name:     guard.Name,
			Status:   guard.Status,
			Duration: guard.Duration,
			Level:    guard.Level,
			ImgUrl:   guard.ImgUrl,
			Type:     2,
			OwnerID:  guard.UserID, // For guards, UserID is the owner
		})
	}

	fmt.Printf("\nFound %d confined users and %d confined guards (total: %d)\n", len(confinedUsers), len(confinedGuards), len(confinedPeople))

	// Ensure an empty array is returned when no data exists
	if len(confinedPeople) == 0 {
		c.JSON(http.StatusOK, gin.H{"confined_people": []interface{}{}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"confined_people": confinedPeople})
}

func calculateRequiredEnergy(userLevel uint16) float32 {
	baseEnergy := 15.0
	return float32(baseEnergy + (float64(userLevel) * constants.ENERGY_PER_LEVEL * 0.3))
}

func calculateRequiredMoney(userLevel uint16) float64 {
	baseMoney := 200.0
	pricePerLevel := 100.0
	return baseMoney + float64(userLevel-1)*pricePerLevel
}

func SaveConfinedPerson(c *gin.Context, db *gorm.DB) {
	var request struct {
		ID   uint  `json:"id"`
		Type uint8 `json:"type"` // 1 = user, 2 = guard
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "confined.save.error.invalid_request")})
		return
	}

	// Validate type field
	if request.Type != 1 && request.Type != 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "confined.save.error.invalid_type")})
		return
	}

	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusGone, gin.H{"error": helpers.GetLocalizedMessage(c, "confined.save.error.user_not_found")})
		return
	}

	requiredEnergy := calculateRequiredEnergy(user.Level)
	requiredMoney := calculateRequiredMoney(user.Level)

	if user.Energy < float64(requiredEnergy) || user.Money < requiredMoney {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "confined.save.error.not_enough_resources")})
		return
	}

	var targetLevel uint16
	var targetName string
	var experienceMultiplier int

	if request.Type == 1 {
		// Handle saving a user
		userToSave, errToSave := helpers.GetUserByID(request.ID, db)
		if errToSave != nil {
			c.JSON(http.StatusGone, gin.H{"error": helpers.GetLocalizedMessage(c, "confined.save.error.user_not_found")})
			return
		}

		// Check if user is actually confined
		if userToSave.Status == 0 && userToSave.StatusBlockUntil == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "confined.save.error.not_confined")})
			return
		}

		// Release the user
		userToSave.Status = 0
		userToSave.StatusBlockUntil = nil

		if err := db.Save(&userToSave).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unableToSaveData")})
			return
		}

		helpers.SendMessageToUserWithNotification(
			db, userToSave.ID,
			helpers.GetLocalizedMessage(c, "confined.rescue"),
			fmt.Sprintf(helpers.GetLocalizedMessage(c, "confined.rescue.message"), user.Name, "prison"),
		)

		targetLevel = userToSave.Level
		targetName = userToSave.Name
		experienceMultiplier = 5

	} else {
		// Handle saving a guard
		var guardToSave models.UserGuard
		if err := db.Where("id = ?", request.ID).First(&guardToSave).Error; err != nil {
			c.JSON(http.StatusGone, gin.H{"error": helpers.GetLocalizedMessage(c, "confined.save.error.guard_not_found")})
			return
		}

		// Check if guard is actually confined
		if guardToSave.Status == 0 && guardToSave.StatusBlockUntil == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "confined.save.error.not_confined")})
			return
		}

		// Release the guard
		guardToSave.Status = 0
		guardToSave.StatusBlockUntil = nil

		if err := db.Save(&guardToSave).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unableToSaveData")})
			return
		}

		// Send message to the guard's owner
		helpers.SendMessageToUserWithNotification(
			db, guardToSave.UserID,
			helpers.GetLocalizedMessage(c, "confined.guard.rescue"),
			fmt.Sprintf(helpers.GetLocalizedMessage(c, "confined.guard.rescue.message"), guardToSave.Name, user.Name),
		)

		targetLevel = guardToSave.Level
		targetName = guardToSave.Name
		experienceMultiplier = 3 // Slightly less experience for saving guards
	}

	// Deduct resources from the rescuer
	user.Energy -= float64(requiredEnergy)
	user.Money -= requiredMoney

	if err := db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.unableToSaveData")})
		return
	}

	// Calculate rewards
	experienceGained := int(targetLevel) * experienceMultiplier
	prestigeGained := helpers.CalculatePrestigeGained(uint64(experienceGained), constants.PRESTIGE_ACTIVITY_CONFINED)

	helpers.AddExperienceToUser(user, float64(experienceGained), db)
	helpers.AddPrestigeToUser(user, prestigeGained, db)

	var successMessage string
	if request.Type == 1 {
		successMessage = fmt.Sprintf(
			helpers.GetLocalizedMessage(c, "confined.save.success"),
			float64(experienceGained),
			prestigeGained,
		)
	} else {
		successMessage = fmt.Sprintf(
			helpers.GetLocalizedMessage(c, "confined.guard.save.success"),
			targetName,
			float64(experienceGained),
			prestigeGained,
		)
	}

	helpers.AutoEatFood(c, db, user.ID)

	c.JSON(http.StatusOK, gin.H{
		"message":          successMessage,
		"user_id":          user.ID,
		"remaining_energy": user.Energy,
		"remaining_money":  user.Money,
		"target_type":      request.Type,
		"target_name":      targetName,
	})
}
