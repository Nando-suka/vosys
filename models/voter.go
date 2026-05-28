package models

import "gorm.io/gorm"

type Voter struct {
	gorm.Model
	Name        string  `json:"name" gorm:"size:255;not null"`
	Email       string  `json:"email" gorm:"uniqueIndex:idx_email;not null" validate:"required,email,max=255"`
	Voted       bool    `json:"voted" gorm:"default:false;index"`
	CandidateID uint   `json:"candidate_id"`
	Candidate   Candidate `gorm:"foreignKey:CandidateID"`
}
