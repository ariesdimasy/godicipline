package models

import "time"

type Category struct {
	ID 			uint 		`json:"id" gorm:"primaryKey"`
	Name 		string 		`json:"name"`
	Description string 		`json:"description"`
	Goal 		[]*Goal 	`json:"goals,omitempty" gorm:"many2many:goal_categories;"`
	CreatedAt 	time.Time 	`json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt 	time.Time 	`json:"updated_at" gorm:"autoUpdateTime"`
}