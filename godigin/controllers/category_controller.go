package controllers

import (
	"godigin/config"
	"godigin/dto"
	"godigin/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCategoryList(ctx *gin.Context) {

	var categories []models.Category

	var searchParams = ctx.Request.URL.Query()

	var result = *config.DB.Preload("Goals")

	// Filter by name if provided

	if name, exists := searchParams["name"]; exists {
		result = *result.Where("name LIKE ?", "%"+name[0]+"%")
	}

	result = *result.Find(&categories)

	if result.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": result.Error,
		})

		return
	}

	response := make([]dto.CategoryDTO, len(categories))
	for i, category := range categories {
		response[i] = *dto.ConvertToCategoryDTO(&category)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "get category list success",
		"data":    response,
	})
	return
}

func GetCategoryByID(ctx *gin.Context) {
	id := ctx.Param("id")
	var category models.Category
	result := config.DB.Preload("Goals").First(&category, id)
	if result.Error != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "category not found",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "get category success",
		"data":    dto.ConvertToCategoryDTO(&category),
	})
	return
}

func CreateCategory(ctx *gin.Context) {
	var categoryInput dto.CategoryDTO
	if err := ctx.ShouldBindJSON(&categoryInput); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	category := models.Category{
		Name:        categoryInput.Name,
		Description: categoryInput.Description,
	}

	result := config.DB.Create(&category)
	if result.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,

			"message": result.Error,
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{

		"success": true,
		"message": "create category success",
		"data":    dto.ConvertToCategoryDTO(&category),
	})
	return
}

func UpdateCategory(ctx *gin.Context) {
	var categoryInput dto.CategoryDTO
	if err := ctx.ShouldBindJSON(&categoryInput); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	var id = ctx.Param("id")
	var category models.Category
	if err := config.DB.First(&category, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "category not found",
		})
		return
	}

	category.Name = categoryInput.Name
	category.Description = categoryInput.Description

	result := config.DB.Save(&category)
	if result.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": result.Error,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "update category success",
		"data":    dto.ConvertToCategoryDTO(&category),
	})
	return
}

func DeleteCategory(ctx *gin.Context) {
	id := ctx.Param("id")
	var category models.Category

	if err := config.DB.First(&category, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "category not found",
		})
		return
	}

	result := config.DB.Delete(&category)
	if result.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": result.Error,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "delete category success",
	})
	return
}
