package database

import (
	"fmt"
	"log"
	"time"
	"voting-system/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect(dsn string) *gorm.DB {
	var db *gorm.DB
	var err error

	maxRetries := 15
	for i := 1; i <= maxRetries; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{TranslateError: true})
		if err == nil {
			break
		}
		log.Printf("database connection attempt %d/%d failed: %v", i, maxRetries, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("failed to connect database after retries: ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("failed to get sql.DB: ", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)

	if err := db.AutoMigrate(&models.Candidate{}, &models.Voter{}, &models.Admin{}, &models.RefreshToken{}); err != nil {
		log.Fatal("failed to migrate tables: ", err)
	}

	fmt.Println("database connected and migrated")
	return db
}
