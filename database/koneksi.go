package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// =============================================================================
// Konfigurasi koneksi
//
// Sesuaikan user, password, host, dan port dengan instalasi XAMPP Anda.
//
// - XAMPP default MySQL: port 3306
// - Jika MySQL Anda di port 3307, ubah ke 3307
// - parseTime=true WAJIB agar kolom DATETIME/TIMESTAMP di-scan menjadi time.Time
// - loc=Local menyimpan waktu lokal (WIB)
// =============================================================================
const (
	dbUser     = "root"
	dbPassword = "" // XAMPP default: kosong
	dbHost     = "127.0.0.1"
	dbPort     = "3306" // ubah ke "3307" jika MySQL Anda di port 3307
	dbName     = "penjualan_kopi"

	dbMaxOpenConns    = 25
	dbMaxIdleConns    = 10
	dbConnMaxLifetime = 5 * time.Minute
	dbConnMaxIdleTime = 2 * time.Minute
)

// =============================================================================
// KoneksiDatabase — buka koneksi ke MySQL/MariaDB dan verifikasi
// =============================================================================
func KoneksiDatabase() *sql.DB {
	// PENTING: parseTime=true → DATETIME/TIMESTAMP otomatis jadi time.Time.
	//           loc=Local     → timezone mengikuti lokal server.
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Gagal membuka koneksi database: %v", err)
	}

	db.SetMaxOpenConns(dbMaxOpenConns)
	db.SetMaxIdleConns(dbMaxIdleConns)
	db.SetConnMaxLifetime(dbConnMaxLifetime)
	db.SetConnMaxIdleTime(dbConnMaxIdleTime)

	if err := db.Ping(); err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	log.Printf("Berhasil terhubung ke database %s@%s:%s/%s",
		dbUser, dbHost, dbPort, dbName)

	return db
}
