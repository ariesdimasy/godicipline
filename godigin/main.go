package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	
	"godicipline/config"
	"godicipline/routers"
)

func main(){

	config.LoadEnv()

	config.InitPgDB()

	app := gin.Default()
	
	routers.CategoryRouter(app)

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

	app.Run(":"+ config.GetEnv("APP_PORT", "8082"))

}