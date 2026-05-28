package database

import (
	"fmt"
	"log"
	"os"
	"time"
	"voting-system/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectDatabase() *gorm.DB {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN tidak boleh kosong")
	}

	var db *gorm.DB
	var err error

	maxRetries := 15
	for i := 1; i <= maxRetries; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Percobaan koneksi database %d/%d gagal: %v", i, maxRetries, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Gagal menghubungkan ke database setelah beberapa percobaan: ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Gagal mengambil koneksi SQL DB: ", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)

	// Migrasi model
	if err := db.AutoMigrate(&models.Candidate{}, &models.Voter{}); err != nil {
		log.Fatal("Gagal migrasi tabel: ", err)
	}

	fmt.Println("Database terhubung dan migrasi berhasil")
	return db
}
