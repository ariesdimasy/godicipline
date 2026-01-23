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
	User 			*User	  		`json:"user"`
	Category 		[]*Category 	`gorm:"many2many:categories;"`
}
