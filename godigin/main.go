package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func main(){

	app := gin.Default()

	app.GET("/", func (ctx *gin.Context){
		ctx.JSON(http.StatusOK, gin.H{
			"message":"godigin API",
		})
	})

	app.GET("/ping", func (ctx *gin.Context){
		ctx.JSON(http.StatusOK, gin.H{
			"message":"pong",
		})
	})

	app.Run(":8082")

}