package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"shadow-streets/constants"
	"shadow-streets/helpers"
	"shadow-streets/models"
)

func SetUsageFee(c *gin.Context, db *gorm.DB) {
	var req struct {
		PropertyID uint `json:"property_id" binding:"required"`
		UsageFee float64 `json:"usage_fee" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	user, err := helpers.GetUser(c, db)
	if err != nil {
		return
	}

	var property models.UserProperty
	db.Where("id = ?", req.PropertyID).First(&property)
	if property.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notOwner")})
		return
	}

	db.Model(&models.UserProperty{}).Where("id = ?", req.PropertyID).Update("usage_fee", req.UsageFee)
	
	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.usageFeeUpdated")})
}

func Craft(c *gin.Context, db *gorm.DB) {
	var req struct {
		ItemID uint16 `json:"item_id" binding:"required"`
		ItemType uint8 `json:"item_type" binding:"required"`
		Amount uint `json:"amount" binding:"required"`
		PropertyID uint `json:"property_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}		

	user, err := helpers.GetUser(c, db)
	if err != nil {
		return
	}

	var property models.UserProperty
	err = db.Where("id = ?", req.PropertyID).First(&property).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notFound")})
		return
	}
	if property.Type != constants.PROPERTY_TYPE_GARAGE || req.ItemType != constants.ITEM_TYPE_MATERIAL {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.invalidRequest")})
		return
	}

	fmt.Println(req.ItemType, req.ItemID, req.Amount, property.UsageFee)
	isOwnerOfProperty := property.UserID == user.ID
	craftingCost, feeCost, err := helpers.GetCraftingCost(req.ItemType, req.ItemID, req.Amount, property.UsageFee, isOwnerOfProperty)

	fmt.Println("err", err)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.internalServerError")})
		return
	}

	fmt.Println("craftingCost", craftingCost)
	fmt.Println("user.Money", user.Money)
	if craftingCost > user.Money {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "common.notEnoughMoney")})
		return
	}
	
	hasEnoughMaterials, _ := helpers.HasEnoughMaterials(db, user.ID, req.ItemType, req.ItemID, req.Amount)

	if !hasEnoughMaterials {
		c.JSON(http.StatusBadRequest, gin.H{"error": helpers.GetLocalizedMessage(c, "property.notEnoughMaterials")})
		return
	}	

	netMoneyForOwner, _ := helpers.GetTributeCutFromMoney(db, user, int(feeCost), constants.TRIBUTE_SOURCE_TYPE_GARAGE_CRAFTING)

	if err := helpers.AddMoneyToProperty(db, &property, float64(netMoneyForOwner)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToAddMoney")})
		return
	}
	if err := helpers.SubtractMoneyFromUser(user, float64(craftingCost), db); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": helpers.GetLocalizedMessage(c, "errors.failedToAddMoney")})
		return
	}
	
	helpers.CraftMaterial(db, user.ID, req.ItemType, req.ItemID, req.Amount)

	c.JSON(http.StatusOK, gin.H{"message": helpers.GetLocalizedMessage(c, "property.itemCraftedSuccessfully")})
}