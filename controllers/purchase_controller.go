package controllers

import (
	"net/http"
	"shadow-streets/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GameProductData struct {
	ID uint `gorm:"primaryKey" json:"id"`
	ProductID string `json:"product_id"`
	ShortDescription string `json:"short_description"`
}

func GetProductList(c *gin.Context, db *gorm.DB) {
	var productList []GameProductData = []GameProductData{
		{
			ID: 1,
			ProductID: "com.shadowstreets.150.coin",
			ShortDescription: helpers.GetLocalizedMessage(c, "purchase.product.1.short_description"),
		},
		{
			ID: 2,
			ProductID: "com.shadowstreets.300.coin",
			ShortDescription: helpers.GetLocalizedMessage(c, "purchase.product.2.short_description"),
		},
		{
			ID: 3,
			ProductID: "com.shadowstreets.1000.coin",
			ShortDescription: helpers.GetLocalizedMessage(c, "purchase.product.3.short_description"),
		},
		{
			ID: 4,
			ProductID: "com.shadowstreets.3000.coin",
			ShortDescription: helpers.GetLocalizedMessage(c, "purchase.product.4.short_description"),
		},
	}
	c.JSON(http.StatusOK, gin.H{"products": productList})
}