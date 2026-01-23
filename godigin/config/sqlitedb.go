package config

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var _ *gorm.DB

func InitSqliteDB(){
	_, err := gorm.Open(sqlite.Open("godi.db"), &gorm.Config{})

	if err != nil {
		fmt.Println("Database sqlite not connected : ", err )
	}
}
