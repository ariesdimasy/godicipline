package dto

import (
	"godigin/models"
	"time"
)

type GoalDTO struct {
	ID             uint      `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	DonePercentage int       `json:"done_percentage"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	UserID         uint      `json:"user_id"` // Hanya ID user, bukan full user object
}

func ConvertToGoalDTO(goal *models.Goal) *GoalDTO {
	if goal == nil {
		return nil
	}
	return &GoalDTO{
		ID:             goal.ID,
		Title:          goal.Title,
		Description:    goal.Description,
		DonePercentage: goal.DonePercentage,
		CreatedAt:      goal.CreatedAt,
		UpdatedAt:      goal.UpdatedAt,
		UserID:         goal.UserID,
	}
}

func ConvertToGoalsDTO(goals *[]models.Goal) []GoalDTO {
	if goals == nil {
		return []GoalDTO{}
	}

	var goalsDTO []GoalDTO
	for _, goal := range *goals {
		goalsDTO = append(goalsDTO, *ConvertToGoalDTO(&goal))
	}
	return goalsDTO
}
