package models

type User struct {
	GormModel
	Username string `gorm:"not null"`
	Email string `gorm:"not null"`
	Password string `gorm:"not null"`
	Age int `gorm:"not null"`
}