package config

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// Ganti sesuai detail database sikappresisi kamu
	dsn := "root:@tcp(127.0.0.1:3306)/sikappresisi?charset=utf8mb4&parseTime=True&loc=Local"
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Gagal terhubung ke database!")
	}

	fmt.Println("Koneksi Database Berhasil!")
	DB = database
}