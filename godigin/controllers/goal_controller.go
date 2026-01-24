package controllers

import (
	"godigin/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetGoal(ctx *gin.Context) {

	// get goal by user
	var goals []models.Goal

	ctx.JSON(http.StatusOK, gin.H{
		"message": "get all goals success",
		"data":    goals,
	})
	return
}
