package databases

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"final-challenge/models"
)

var (
	db *gorm.DB
	err error
)

func InitDB() {
	err := godotenv.Load()	
	if err != nil {
		panic("failed to load .env file")
	}
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	database := os.Getenv("DB_DATABASE")
	username := os.Getenv("DB_USERNAME")
	password := os.Getenv("DB_PASSWORD")
	dbPort, err := strconv.Atoi(port)
	if err != nil {
		panic("failed to convert port to int")
	}
	config := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai", host, dbPort, username, password, database)
	db, err = gorm.Open(postgres.Open(config), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database")
	}
	db.AutoMigrate(&models.User{}, &models.Photo{}, &models.Comment{})
}

func GetDB() *gorm.DB {
	return db
}