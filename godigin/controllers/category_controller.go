package controllers

import (
	"net/http"
	"godicipline/config"
	"godicipline/models"

	"github.com/gin-gonic/gin"
)

func GetCategoryList(ctx *gin.Context) {

	var categories []models.Category

	err := config.DB.Find(&categories)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success":false, 
			"message":err,
		})

		return 
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success":true, 
		"message":"get category list success",
		"data": categories,
	})

	return 
}