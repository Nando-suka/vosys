package models

import "time"

type RefreshToken struct {
	ID        string     `gorm:"primaryKey;size:64"`
	AdminID   uint       `gorm:"not null;index"`
	Admin     Admin      `gorm:"foreignKey:AdminID"`
	TokenHash string     `gorm:"uniqueIndex;size:128;not null"`
	ExpiresAt time.Time  `gorm:"index;not null"`
	RevokedAt *time.Time `gorm:"index"`
	UserAgent string     `gorm:"size:512"`
	IP        string     `gorm:"size:64"`
}
