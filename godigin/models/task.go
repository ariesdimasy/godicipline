package models 

import "time"

type Task struct {
	ID 			uint 		`json:"id" gorm:"primaryKey"`
	Title 		string 		`json:"title"`
	Report 		string 		`json:"report"`
	StartDate 	time.Time 	`json:"start_date"`
	EndDate		time.Time 	`json:"end_date"` 
	IsCompleted bool 		`json:"is_completed" gorm:"default:false"`
	CreatedAt 	time.Time 	`json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt 	time.Time 	`json:"updated_at" gorm:"autoUpdateTime"`

	GoalID 		uint 		`json:"goal_id" gorm:"not null;index"`
	Goal		*Goal 		`json:"goal" gorm:"foreignKey:GoalID;references:ID;constraintLOnDelete:CASCADE"`
}