package models

type Comment struct {
	GormModel
	UserID uint `gorm:"not null"`
	User User `gorm:"foreignkey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	PhotoID uint `gorm:"not null"`
	Photo Photo `gorm:"foreignkey:PhotoID;references:ID;constraint:OnDelete:CASCADE"`
	Message string `gorm:"not null"`
}