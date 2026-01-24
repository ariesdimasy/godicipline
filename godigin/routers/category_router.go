package routers

import (
	"godigin/controllers"

	"github.com/gin-gonic/gin"
)

func CategoryRouter(router *gin.Engine) {

	router.GET("/api/categories", controllers.GetCategoryList)
	router.GET("/api/categories/:id", controllers.GetCategoryByID)
	router.POST("/api/categories", controllers.CreateCategory)
	router.PUT("/api/categories/:id", controllers.UpdateCategory)
	router.DELETE("/api/categories/:id", controllers.DeleteCategory)

}
