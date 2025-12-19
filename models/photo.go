package models

type Photo struct {
	GormModel
	Title string `gorm:"not null"`
	Caption string `gorm:"not null"`
	PhotoURL string `gorm:"not null"`
	UserID uint `gorm:"not null"`
	User User `gorm:"foreignkey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}