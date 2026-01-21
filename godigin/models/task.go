package models 

type Task struct {
	ID unit `json:"id" gorm:"primaryKey"`
	Title string `json:"title"`
	Report string `json:"report"`
	Startdate time.Time `json:"start_date"`
	EndDate	time.Time `json:"end_date"` 
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Goal	models.Goal `json:"goal"`
}