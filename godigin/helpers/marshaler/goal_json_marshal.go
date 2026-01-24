package marshaler

import (
	"encoding/json"
	"godigin/dto"
	"godigin/models"
	"time"
)

type GoalMarshaler struct {
	models.Goal
}

func (gm GoalMarshaler) GoalMarshalJSON() ([]byte, error) {
	type Alias struct {
		ID             uint              `json:"id"`
		Title          string            `json:"title"`
		Description    string            `json:"description"`
		DonePercentage int               `json:"done_percentage"`
		CreatedAt      time.Time         `json:"created_at"`
		UpdatedAt      time.Time         `json:"updated_at"`
		UserID         uint              `json:"user_id"`
		Categories     []dto.CategoryDTO `json:"categories,omitempty"`
	}
	return json.Marshal(&Alias{
		ID:             gm.ID,
		Title:          gm.Title,
		Description:    gm.Description,
		DonePercentage: gm.DonePercentage,
		CreatedAt:      gm.CreatedAt,
		UpdatedAt:      gm.UpdatedAt,
		UserID:         gm.UserID,
		Categories:     dto.ConvertToCategoriesDTO(&gm.Categories),
	})
}
