package dto

import "godigin/models"

type CategoryDTO struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Goals       []GoalDTO `json:"goals,omitempty"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
}

func ConvertToCategoryDTO(category *models.Category) *CategoryDTO {
	if category == nil {
		return nil
	}
	goals := make([]GoalDTO, len(category.Goals))
	for i, goal := range category.Goals {
		dto := ConvertToGoalDTO(&goal)
		if dto != nil {
			goals[i] = *dto
		}
	}
	return &CategoryDTO{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		Goals:       goals,
		CreatedAt:   category.CreatedAt.String(),
		UpdatedAt:   category.UpdatedAt.String(),
	}
}

func ConvertToCategoriesDTO(categories *[]models.Category) []CategoryDTO {
	if categories == nil {
		return []CategoryDTO{}
	}
	var categoriesDTO []CategoryDTO
	for _, category := range *categories {
		categoriesDTO = append(categoriesDTO, *ConvertToCategoryDTO(&category))
	}
	return categoriesDTO
}
