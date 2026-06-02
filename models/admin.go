package models

import "gorm.io/gorm"

type Admin struct {
	gorm.Model
	Email        string `json:"email" gorm:"uniqueIndex;size:255;not null"`
	PasswordHash string `json:"-" gorm:"size:255;not null"`
	Name         string `json:"name" gorm:"size:255;not null"`
	Role         string `json:"role" gorm:"size:50;default:admin;not null"`
	Active       bool   `json:"active" gorm:"default:true;not null"`
}
