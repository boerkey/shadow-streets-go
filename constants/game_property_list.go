package constants

import "shadow-streets/models"

var GamePropertyList = []models.DbProperty{
	{ID: 1, Name: "Flat", Description: "", Type: PROPERTY_TYPE_FLAT, Price: 5000},
	{ID: 3, Name: "Production", Description: "", Type: PROPERTY_TYPE_PRODUCTION, Price: 25000},
	{ID: 2, Name: "Shop", Description: "", Type: PROPERTY_TYPE_SHOP, Price: 30000},
	{ID: 4, Name: "Casino", Description: "", Type: PROPERTY_TYPE_CASINO, Price: 50000, OS: "android"},
	{ID: 6, Name: "Garage", Description: "", Type: PROPERTY_TYPE_GARAGE, Price: 100000},
}
