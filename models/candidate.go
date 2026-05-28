package models

import (
	"gorm.io/gorm"
)

type Candidate struct {
	gorm.Model
	Name    string `json:"name" gorm:"size:255;not null"`
	Votes   int    `json:"votes" gorm:"default:0"`
	Country string `json:"country"`
}
