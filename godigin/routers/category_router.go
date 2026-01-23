package routers 

import (
	"github.com/gin-gonic/gin"
	"godicipline/controllers"
)

func CategoryRouter(router *gin.Engine) {

	router.GET("/api/categories", controllers.GetCategoryList)

}