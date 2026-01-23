package config

import (
	"godicipline/models"

	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitPgDB(){

	dbUser := GetEnv("DB_USER","root")
	dbPass := GetEnv("DB_PASS","999999")
	dbHost := GetEnv("DB_HOST","localhost")
	dbPort := GetEnv("DB_PORT","5432")
	dbName := GetEnv("DB_NAME","godi_db")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		dbHost, dbUser, dbPass, dbName, dbPort,
	)

	// dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
	// 	dbUser, dbPass, dbHost, dbPort, dbName,
	// )

	// fmt.Println(dbUser, dbPass, dbHost, dbPort, dbName)
	// fmt.Println(dsn)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
	
	})

	if err != nil {
		log.Fatal("Failed to connect to database : ", err)
	}

	fmt.Println("Database connected successfully!")

	err = DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Goal{},
		&models.Task{},
	)

	if err != nil { 
		log.Fatal("Failed to migrate database: ", err )
	}

	fmt.Println("Database migrated sucessfully!")

}