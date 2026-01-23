package controllers

import (
	"github.com/gin-gonic/gin"
	"godicipline/models/user"
)

func GetGoal(ctx *gin.Context) error {

	// get goal by user
	goals = []models.Goal

	ctx.JSON(http.StatusOK, gin.h{
		"message":"get all goals success"
		"data":goals
	})
}