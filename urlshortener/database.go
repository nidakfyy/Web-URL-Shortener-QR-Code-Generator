
package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var db *sql.DB

// Menghubungkan aplikasi dengan database
func InitDB() {
	var err error

	db, err = sql.Open("sqlite", "urlshortener.db")
	if err != nil {
		log.Fatal("Gagal membuka database:", err)
	}

	// Memeriksa koneksi database
	if err = db.Ping(); err != nil {
		log.Fatal("Gagal menghubungkan database:", err)
	}

	// Membuat tabel URL
	query := `
	CREATE TABLE IF NOT EXISTS urls (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		short_code TEXT UNIQUE NOT NULL,
		original_url TEXT NOT NULL
	);
	`

	_, err = db.Exec(query)
	if err != nil {
		log.Fatal("Gagal membuat tabel:", err)
	}

	log.Println("Database berhasil terhubung!")
}

// Menyimpan URL ke database
func SaveURL(shortCode, originalURL string) error {
	query := `
	INSERT INTO urls (short_code, original_url)
	VALUES (?, ?)
	`

	_, err := db.Exec(query, shortCode, originalURL)
	return err
}

// Mengambil URL asli berdasarkan kode pendek
func GetOriginalURL(shortCode string) (string, error) {
	var originalURL string

	query := `
	SELECT original_url
	FROM urls
	WHERE short_code = ?
	`

	err := db.QueryRow(query, shortCode).Scan(&originalURL)

	return originalURL, err
}
