package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email    string `gorm:"uniqueIndex;not null"`
	Phone    string `gorm:"index"`
	Password string `gorm:"not null"`
}
