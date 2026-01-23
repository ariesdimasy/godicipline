package models 

import "time"

type Task struct {
	ID 			uint 		`json:"id" gorm:"primaryKey"`
	Title 		string 		`json:"title"`
	Report 		string 		`json:"report"`
	Startdate 	time.Time 	`json:"start_date"`
	EndDate		time.Time 	`json:"end_date"` 
	CreatedAt 	time.Time 	`json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt 	time.Time 	`json:"updated_at" gorm:"autoUpdateTime"`
	Goal		Goal 		`json:"goal"`
}