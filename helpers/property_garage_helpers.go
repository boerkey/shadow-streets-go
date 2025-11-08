package helpers

import (
	"errors"
	"fmt"
	"shadow-streets/constants"
	"shadow-streets/models"

	"gorm.io/gorm"
)

// GetCraftingCost calculates the total base cost to craft a certain amount of an item.
// It sums the prices of required sub-materials and adds the target item's own CraftingCost (recipe fee),
// then multiplies by the desired amount. This cost does NOT include any tributes or external fees.
// Currently, this is designed primarily for items of type ITEM_TYPE_MATERIAL as they have
// CraftingCost and RequiredMaterialsToCraft defined in constants.
func GetCraftingCost(itemType uint8, itemID uint16, amount uint, propertyUsageFee float64, isOwner bool) (float64, float64, error) {
	if amount == 0 {
		return 0, 0, nil
	}

	targetItemData, err := GetItemByTypeAndID(itemType, itemID)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get target item definition (type: %d, ID: %d): %w", itemType, itemID, err)
	}

	var costForOne float64

	switch item := targetItemData.(type) {
	case *models.DbMaterialItem:
		costForOne = item.CraftingCost

	default:
		return 0, 0, fmt.Errorf("item type %T (ID: %d) is not currently supported by GetCraftingCost "+
			"or does not have a direct crafting recipe (CraftingCost and RequiredMaterialsToCraft) defined in constants", targetItemData, itemID)
	}
	
	var feeCost float64
	// Apply property usage fee if the crafter is not the owner
	if !isOwner {
		feeCost = costForOne * propertyUsageFee * float64(amount)
	}

	totalCost := (costForOne + (costForOne * propertyUsageFee)) * float64(amount)
	if isOwner {
		totalCost = costForOne * float64(amount)
	}
	
	return totalCost, feeCost, nil
}

// HasEnoughMaterials checks if a user has all the required sub-materials in sufficient quantities to craft a target material.
// It returns true if all materials are sufficient, false otherwise, and an error if one occurred during the check.
func HasEnoughMaterials(db *gorm.DB, userID uint, itemTypeToCraft uint8, itemIDToCraft uint16, amountToCraft uint) (bool, error) {
	if amountToCraft == 0 {
		return true, nil // Crafting zero items requires no materials.
	}

	// This function is specifically for checking materials needed to craft another material.
	if itemTypeToCraft != constants.ITEM_TYPE_MATERIAL {
		return false, fmt.Errorf("HasEnoughMaterials is intended for crafting materials (type %d); item type %d (ID: %d) is not supported for this check", constants.ITEM_TYPE_MATERIAL, itemTypeToCraft, itemIDToCraft)
	}

	targetItemData, err := GetItemByTypeAndID(itemTypeToCraft, itemIDToCraft)
	if err != nil {
		return false, fmt.Errorf("failed to get target item definition (type: %d, ID: %d): %w", itemTypeToCraft, itemIDToCraft, err)
	}

	targetMaterial, ok := targetItemData.(*models.DbMaterialItem)
	if !ok {
		return false, fmt.Errorf("target item (ID: %d) is not a valid *models.DbMaterial for crafting material check, got %T", itemIDToCraft, targetItemData)
	}

	requiredMaterialsList := targetMaterial.RequiredMaterialsToCraft

	if len(requiredMaterialsList) == 0 {
		// If the material has no defined sub-materials (e.g., it\'s a base material itself), then the user technically has "enough".
		return true, nil
	}

	for _, reqMat := range requiredMaterialsList {
		totalRequiredForThisMat := uint(reqMat.Amount) * amountToCraft

		var ownedMaterial models.UserMaterialItem
		dbErr := db.Where("user_id = ? AND item_id = ? AND type = ?", userID, reqMat.ItemID, constants.ITEM_TYPE_MATERIAL).First(&ownedMaterial).Error

		ownedAmount := uint32(0)
		if dbErr == nil {
			// Record found, user has this material
			ownedAmount = ownedMaterial.Amount
		} else if errors.Is(dbErr, gorm.ErrRecordNotFound) {
			// Record not found, user effectively has 0 of this material.
			// ownedAmount is already 0 (initialized), so no explicit assignment needed here.
			// This case is now explicitly acknowledged.
		} else {
			// An actual unexpected DB error occurred
			return false, fmt.Errorf("error checking user material (UserID: %d, ItemID: %d): %w", userID, reqMat.ItemID, dbErr)
		}

		if ownedAmount < uint32(totalRequiredForThisMat) {
			// As per request, return a generic error if not enough materials, instead of a detailed list.
			// The frontend will handle displaying requirements separately.
			fmt.Printf("HasEnoughMaterials: UserID %d attempting to craft item %d. Insufficient sub-material ID %d. Owned: %d, Required: %d\n", userID, itemIDToCraft, reqMat.ItemID, ownedAmount, totalRequiredForThisMat)
			return false, errors.New("not_enough_materials") // Generic error key
		}
	}

	return true, nil // All required materials are sufficient
}

func CraftMaterial(db *gorm.DB, userID uint, itemTypeToCraft uint8, itemIDToCraft uint16, amountToCraft uint) (bool, error) {
	if amountToCraft == 0 {
		return true, nil // Nothing to craft
	}

	if itemTypeToCraft != constants.ITEM_TYPE_MATERIAL {
		return false, fmt.Errorf("CraftMaterial is intended for crafting materials (type %d); item type %d (ID: %d) is not supported", 
			constants.ITEM_TYPE_MATERIAL, itemTypeToCraft, itemIDToCraft)
	}

	targetItemData, err := GetItemByTypeAndID(itemTypeToCraft, itemIDToCraft)
	if err != nil {
		return false, fmt.Errorf("failed to get target material definition (ID: %d): %w", itemIDToCraft, err)
	}

	targetMaterial, ok := targetItemData.(*models.DbMaterialItem)
	if !ok {
		return false, fmt.Errorf("target item (ID: %d) is not a valid *models.DbMaterial for crafting, got %T", itemIDToCraft, targetItemData)
	}

	baseRequiredMaterials := targetMaterial.RequiredMaterialsToCraft
	if len(baseRequiredMaterials) == 0 {
		// If it's a base material with no recipe, but user tries to "craft" it, depends on desired game logic.
		// For now, let's assume this means it cannot be crafted this way.
		return false, errors.New("material_has_no_crafting_recipe")
	}

	var user models.User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		return false, fmt.Errorf("failed to fetch user information: %w", err)
	}

	tx := db.Begin()
	if tx.Error != nil {
		return false, fmt.Errorf("failed to start transaction: %w", tx.Error)
	}

	// Convert baseRequiredMaterials to []UpgradeRequiredMaterialInfo and apply amountToCraft
	materialsToDeduct := make([]UpgradeRequiredMaterialInfo, 0, len(baseRequiredMaterials))
	for _, reqMat := range baseRequiredMaterials {
		totalRequiredForThisMat := uint(reqMat.Amount) * amountToCraft
		if totalRequiredForThisMat == 0 { // Skip if result is 0, e.g. reqMat.Amount was 0
			continue
		}
		materialsToDeduct = append(materialsToDeduct, UpgradeRequiredMaterialInfo{
			ItemID: reqMat.ItemID,
			Amount: totalRequiredForThisMat,
		})
	}

	if len(materialsToDeduct) > 0 {
		deductionErr := ProcessMaterialDeduction(tx, userID, materialsToDeduct)
		if deductionErr != nil {
			tx.Rollback()
			if errors.Is(deductionErr, ErrInsufficientMaterials) {
				// Return the original "not_enough_materials" string error for consistency with how CraftMaterial previously behaved
				return false, errors.New("not_enough_materials") 
			}
			return false, fmt.Errorf("material deduction failed during crafting of %s (ItemID: %d, Amount: %d, UserID: %d): %w", targetMaterial.Name, itemIDToCraft, amountToCraft, userID, deductionErr)
		}
	} else if len(baseRequiredMaterials) > 0 {
        // This case means baseRequiredMaterials was not empty, but materialsToDeduct became empty (e.g., all amounts were zero or amountToCraft was zero after all)
        // If amountToCraft was already checked to be > 0 at the start, this implies all reqMat.Amount were 0.
        // Depending on game logic, this might be an invalid recipe or handled as "no materials effectively needed".
        // For now, if base materials were defined but none are effectively needed, we can proceed.
        // If this scenario is an error (e.g. recipe must have non-zero material amounts), add a check earlier.
    }

	if err := AddDefaultItemToUser(tx, userID, user.Lang, itemTypeToCraft, itemIDToCraft, uint16(amountToCraft)); err != nil {
		tx.Rollback()
		return false, fmt.Errorf("failed to add crafted material to inventory: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return false, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return true, nil
}

// Note: ProcessedMaterialRequirement, ErrGenericNotEnoughMaterials, and ProcessMaterialDeduction
// have been moved to helpers/upgrade_helpers.go to consolidate.