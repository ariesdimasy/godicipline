package marshaler

import (
	"encoding/json"
	"godigin/dto"
	"godigin/models"
	"time"
)

type CategoryMarshaler struct {
	models.Category
}

func (cm CategoryMarshaler) CategoryMarshalJSON() ([]byte, error) {
	type Alias struct {
		ID          uint          `json:"id"`
		Name        string        `json:"name"`
		Description string        `json:"description"`
		Goals       []dto.GoalDTO `json:"goals,omitempty"`
		CreatedAt   time.Time     `json:"created_at"`
		UpdatedAt   time.Time     `json:"updated_at"`
	}

	return json.Marshal(&Alias{
		ID:          cm.ID,
		Name:        cm.Name,
		Description: cm.Description,
		Goals:       dto.ConvertToGoalsDTO(&cm.Goals),
		CreatedAt:   cm.CreatedAt,
		UpdatedAt:   cm.UpdatedAt,
	})
}
