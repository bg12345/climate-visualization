package database

import (
	"climate-visualization/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(dsn string){

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("failed to connect database")
	}

	if err:=db.AutoMigrate(&models.LocationData{});err!=nil{
		panic(err)
	}

	DB = db

}