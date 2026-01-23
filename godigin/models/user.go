package models

import (
	"time"
)

type User struct {
	ID         uint      		`json:"id" gorm:"primaryKey"`
	Name       string    		`json:"name" gorm:"size:100; not null"`
	Email      string    		`json:"email" gorm:""`
	Password   string    		`json:"-" gorm:"not null"`
	VerifiedAt time.Time 		`json:"verified_at,omitempty"`
	CreatedAt  time.Time 		`json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time 		`json:"updated_at" gorm:"autoUpdateTime"`

	Goals 	   []Goal    		`json:"goals, omitempty" gorm:"foreignKey:UserID; constraint:"OnDelete:CASCADE"`
}
