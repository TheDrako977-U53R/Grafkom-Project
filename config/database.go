package config

import (
	"fmt"
	"log"

	"med_schedule/models"

	"github.com/jinzhu/gorm"
	// Import driver MySQL. Perhatikan penggunaan '_' agar paket terinisialisasi.
	_ "github.com/jinzhu/gorm/dialects/mysql" 
)

// DB adalah instance database yang akan digunakan secara global
var DB *gorm.DB

// Struktur untuk menyimpan kredensial database
type DatabaseConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
}

// Konfigurasi koneksi MySQL Anda
// Ganti nilai-nilai di bawah ini sesuai dengan pengaturan MySQL Anda!
var dbConfig = DatabaseConfig{
	User:     "root",       // Ganti dengan username MySQL Anda
	Password: "",   // Ganti dengan password MySQL Anda
	Host:     "127.0.0.1",
	Port:     "3306",
	DBName:   "obat_db", // Pastikan database ini sudah dibuat di MySQL
}

func ConnectDatabase() {
	// Format string koneksi (DSN - Data Source Name) untuk GORM/MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.DBName)

	// Buka koneksi ke database MySQL
	database, err := gorm.Open("mysql", dsn)

	if err != nil {
		log.Fatalf("Gagal koneksi ke database MySQL: %v. Pastikan MySQL berjalan dan database '%s' sudah dibuat.", err, dbConfig.DBName)
	}

	// Set mode debug (opsional, untuk melihat query SQL yang dijalankan GORM)
	// database.LogMode(true) 

	// Migrasi skema database (membuat tabel jika belum ada)
	// GORM akan otomatis membuat tabel User dan Schedule di database MySQL
	database.AutoMigrate(&models.User{}, &models.Schedule{})

	DB = database
	fmt.Println("Koneksi database MySQL berhasil.")
}