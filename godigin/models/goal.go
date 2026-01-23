package models

import (
	"time"
)

type Goal struct {
	ID              uint      		`json:"id" gorm:"primaryKey"`
	Title           string    		`json:"title"`
	Description     string    		`json:"description"`
	StartDate       time.Time 		`json:"start_date" gorm:"date"`
	EndDate         time.Time 		`json:"end_date" gorm:"date"`
	DonePercentage  int       		`json:"done_percentage"`
	CreatedAt       time.Time 		`json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time 		`json:"updated_at" gorm:"autoUpdateTime"`

	UserID 			uint 			`json:"user_id" gorm:"not null;index"`
	User 			*User	  		`json:"user,omitempty" gorm:"foreignKey:UserID;refences:ID"`
	Categories 		[]Category 		`json:"categories,omitempty" gorm:"many2many:goal_categories;"`
}

// GoalLite - Versi ringan dari Goal tanpa circular reference
type GoalLite struct {
    ID             uint      `json:"id"`
    Title          string    `json:"title"`
    Description    string    `json:"description"`
    DonePercentage int       `json:"done_percentage"`
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
    UserID         uint      `json:"user_id"` // Hanya ID user, bukan full user object
}

