package config

import (
	"log"
	"order-service/models"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := os.Getenv("DATABASE_URI")
	if dsn == "" {
		log.Fatal("ENV variable belum diisi")
	}
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil{
		log.Fatal("Gagal koneksi ke database : ", err)
	}
	err = database.AutoMigrate(&models.Product{}, &models.User{})
	if err !=nil{
		log.Fatal("gagal migrate database : ", err)
	}

	DB = database
	log.Println("berhasil terkoneksi ke database")
}
