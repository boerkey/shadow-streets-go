package controllers

import (
	"errors" // Import errors package
	"fmt"
	"net/http"
	"shadow-streets/constants"
	"shadow-streets/helpers" // Assuming helpers package exists
	"shadow-streets/models"
	"sort" // Import the sort package

	"github.com/gin-gonic/gin"
	"gorm.io/gorm" // Import gorm
)

const (
	AVATAR_FRAME_GRADE_1_PRICE = 300
	AVATAR_FRAME_GRADE_2_PRICE = 1000
	AVATAR_FRAME_GRADE_3_PRICE = 2000
	AVATAR_FRAME_GRADE_4_PRICE = 3000
)

type Cosmetic struct {
	ID          int `json:"id"`
	Type        uint8    `json:"type"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
}

var avatarFramesList = []Cosmetic{
	{
		ID: 0,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: 0,
	},
	{
		ID: 1,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_3_PRICE,
	},
	{
		ID: 2,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_3_PRICE,
	},
	{
		ID: 3,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_3_PRICE,
	},
	{
		ID: 4,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_2_PRICE,
	},
	{
		ID: 5,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_2_PRICE,
	},
	{
		ID: 7,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_3_PRICE,
	},
	{
		ID: 8,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_3_PRICE,
	},
	{
		ID: 9,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_1_PRICE,
	},	
	{
		ID: 10,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_1_PRICE,
	},
	{
		ID: 11,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_1_PRICE,
	},

	{
		ID: 12,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_4_PRICE,
	},

	{
		ID: 13,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_4_PRICE,
	},

	{
		ID: 14,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_4_PRICE,
	},

	{
		ID: 15,
		Type: constants.COSMETIC_TYPE_AVATAR_FRAME,
		Price: AVATAR_FRAME_GRADE_4_PRICE,
	},
}

func GetCosmeticsList(c *gin.Context, db *gorm.DB) {
	// Initialize the response slice for all avatar frames
	localizedAvatarFrames := make([]Cosmetic, 0, len(avatarFramesList))

	// Loop through the predefined list to build localizedAvatarFrames
	for _, frame := range avatarFramesList {
		idString := fmt.Sprintf("%d.%d", frame.Type, frame.ID)
		nameKey := fmt.Sprintf("cosmetic.%s.name", idString)
		descKey := fmt.Sprintf("cosmetic.%s.description", idString)

		name := helpers.GetLocalizedMessage(c, nameKey)
		description := helpers.GetLocalizedMessage(c, descKey)

		localizedFrame := Cosmetic{
			ID:          frame.ID,
			Type:        frame.Type,
			Price:       frame.Price,
			Name:        name,
			Description: description,
		}
		localizedAvatarFrames = append(localizedAvatarFrames, localizedFrame)
	}

	// Sort the localizedAvatarFrames by Price in descending order
	sort.Slice(localizedAvatarFrames, func(i, j int) bool {
		return localizedAvatarFrames[i].Price > localizedAvatarFrames[j].Price
	})

	// Fetch user's owned cosmetics
	user, err := helpers.GetUser(c, db)
	var myOwnedCosmetics []models.UserCosmetic
	if err == nil { // If user is found, try to fetch their cosmetics
		if errDb := db.Where("user_id = ?", user.ID).Find(&myOwnedCosmetics).Error; errDb != nil {
			// Log the error but proceed, myOwnedCosmetics will be an empty slice or nil
			fmt.Printf("[WARN] GetCosmeticsList: Failed to fetch owned cosmetics for user %d: %v\n", user.ID, errDb)
		}
	} else {
		// User not found or other error from helpers.GetUser
		// Log or handle as appropriate, myOwnedCosmetics will remain empty/nil
		fmt.Printf("[INFO] GetCosmeticsList: User not found or error getting user: %v\n", err)
		// Depending on requirements, you might want to return an error here if user is mandatory
	}

	// Ensure my_cosmetics is an empty array [] instead of null if it's nil
	if myOwnedCosmetics == nil {
		myOwnedCosmetics = []models.UserCosmetic{}
	}

	// Return the JSON response
	c.JSON(http.StatusOK, gin.H{
		"avatar_frames": localizedAvatarFrames,
		"my_cosmetics":  myOwnedCosmetics, // Add the user's owned cosmetics
	})
}

func BuyCosmetic(c *gin.Context, db *gorm.DB) {
	var req struct {
		CosmeticID int   `json:"cosmetic_id" binding:"required"`
		Type       uint8 `json:"type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	// 1. Find the requested cosmetic in the predefined list
	var selectedCosmetic *Cosmetic
	for _, cosmetic := range avatarFramesList { // Assuming avatarFramesList holds all purchasable cosmetics for now
		if cosmetic.ID == req.CosmeticID && cosmetic.Type == req.Type {
			found := cosmetic // Create a copy to take its address
			selectedCosmetic = &found
			break
		}
	}

	if selectedCosmetic == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "cosmetic.notFound")})
		return
	}

	// Get the user from context (middleware already extracted it)
	user, err := helpers.GetUser(c, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}


	// 3. Check if user has enough ShadowCoin
	if user.ShadowCoin < float64(selectedCosmetic.Price) {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughShadowCoin")})
		return
	}

	// 4. Check if user already owns this specific cosmetic
	var existing models.UserCosmetic
	err = db.Where("user_id = ? AND cosmetic_id = ? AND type = ?", user.ID, uint(req.CosmeticID), req.Type).First(&existing).Error // Assuming UserCosmetic uses uint for ID
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": helpers.GetLocalizedMessage(c, "cosmetic.alreadyOwned")})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	} // If ErrRecordNotFound, it means they don't own it, so we can proceed.

	// 5. Check if this is the first avatar frame purchase (Type 1)
	var isFirstFramePurchase bool = false
	if req.Type == constants.COSMETIC_TYPE_AVATAR_FRAME { // Assuming 1 is Avatar Frame type
		var count int64
		// Check based on your actual UserCosmetic model structure
		if err := db.Model(&models.UserCosmetic{}).Where("user_id = ?", user.ID).Count(&count).Error; err != nil { // Removed Type check for now
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
		if count == 0 {
			isFirstFramePurchase = true
		}
	}

	// 6. Start Transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	rollbackNeeded := false
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			// Log panic if needed
		} else if rollbackNeeded {
			tx.Rollback()
		}
	}()

	// 7. Deduct ShadowCoin
	user.ShadowCoin -= float64(selectedCosmetic.Price)
	if err := tx.Save(&user).Error; err != nil {
		rollbackNeeded = true
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	// 8. Add the purchased cosmetic to user's inventory
	purchasedCosmetic := models.UserCosmetic{
		UserID:     user.ID,
		CosmeticID: uint(req.CosmeticID), 
		Type: req.Type,
		Status: 1,
	}
	if err := tx.Create(&purchasedCosmetic).Error; err != nil {
		rollbackNeeded = true
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "cosmetic.failedToAdd")})
		return
	}

	// 9. Add default frame (ID 0) if it's the first frame purchase
	if isFirstFramePurchase {
		defaultFrame := models.UserCosmetic{
			UserID:     user.ID,
			CosmeticID: 0, // Default frame ID (uint 0 is fine)
			Type: constants.COSMETIC_TYPE_AVATAR_FRAME, // COMMENTED OUT - Unknown field (Avatar Frame type)
			// IsEquipped:   true, // COMMENTED OUT - Unknown field (Optionally equip default)
		}
		var existingDefault models.UserCosmetic
		errDefault := tx.Where("user_id = ? AND cosmetic_id = ?", user.ID, 0).First(&existingDefault).Error // Removed Type check
		if errors.Is(errDefault, gorm.ErrRecordNotFound) {
			if err := tx.Create(&defaultFrame).Error; err != nil {
				rollbackNeeded = true
				c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "cosmetic.failedToAddDefault")})
				return
			}
		} else if errDefault != nil {
			rollbackNeeded = true
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
			return
		}
	}

	// Update AvatarFrameID if the purchased cosmetic is an avatar frame
	if req.Type == constants.COSMETIC_TYPE_AVATAR_FRAME {
		user.AvatarFrameID = uint8(req.CosmeticID)
		if err := tx.Save(&user).Error; err != nil {
			rollbackNeeded = true
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
			return
		}
	}

	// 10. Commit Transaction
	if err := tx.Commit().Error; err != nil {
		rollbackNeeded = true // Though if commit fails, it's likely already rolled back by the DB
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToCommitTransaction")})
		return
	}

	// 11. Success Response
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "cosmetic.purchaseSuccess")})
}


func ActivateAvatarFrame(c *gin.Context, db *gorm.DB) {
	var req struct {
		// AvatarFrameID is now optional. If omitted, it will be 0.
		// gte=0 ensures that if it IS provided, it's not negative.
		AvatarFrameID int `json:"avatar_frame_id" binding:"gte=0"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest") + " Validation Error: " + err.Error()})
		return
	}
	
	user, err := helpers.GetUser(c, db)
	if err != nil {
		// GetUser already sends a response if user not found or other error
		return
	}

	// Check if the user owns the requested avatar frame
	var ownedCosmetic models.UserCosmetic
	err = db.Where("user_id = ? AND cosmetic_id = ? AND type = ?", user.ID, uint(req.AvatarFrameID), constants.COSMETIC_TYPE_AVATAR_FRAME).First(&ownedCosmetic).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "cosmetic.notOwned")})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		}
		return
	}

	// Start Transaction
	tx := db.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.transactionError")})
		return
	}
	rollbackNeeded := false
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		} else if rollbackNeeded {
			tx.Rollback()
		}
	}()

	// Deactivate all other avatar frames for the user
	if err := tx.Model(&models.UserCosmetic{}).Where("user_id = ? AND type = ? AND cosmetic_id != ?", user.ID, constants.COSMETIC_TYPE_AVATAR_FRAME, uint(req.AvatarFrameID)).Update("status", 0).Error; err != nil {
		rollbackNeeded = true
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "cosmetic.activationFailed")})
		return
	}

	// Activate the selected frame (update its status to 1)
	if err := tx.Model(&ownedCosmetic).Update("status", 1).Error; err != nil {
		rollbackNeeded = true
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "cosmetic.activationFailed")})
		return
	}

	// Update user's AvatarFrameID
	user.AvatarFrameID = uint8(req.AvatarFrameID)
	if err := tx.Save(&user).Error; err != nil {
		rollbackNeeded = true
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.dbUpdateError")})
		return
	}

	// Commit Transaction
	if err := tx.Commit().Error; err != nil {
		rollbackNeeded = true
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToCommitTransaction")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "cosmetic.activateSuccess")})
}