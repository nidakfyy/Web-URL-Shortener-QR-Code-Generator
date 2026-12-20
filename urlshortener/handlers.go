package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// Struktur data untuk menerima URL
type ShortenRequest struct {
	URL string `json:"url"`
}

// Struktur data untuk mengirim hasil
type ShortenResponse struct {
	ShortURL string `json:"short_url"`
	Code     string `json:"code"`
}

// Menampilkan halaman utama
func homeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/index.html")
}

// Memproses URL menjadi URL pendek
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var request ShortenRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Format request tidak valid",
			http.StatusBadRequest)
		return
	}

	originalURL := strings.TrimSpace(request.URL)

	// Validasi URL
	if !validateURL(originalURL) {
		http.Error(w, "URL tidak valid",
			http.StatusBadRequest)
		return
	}

	// Membuat kode pendek
	var code string

	for i := 0; i < 5; i++ {
		code, err = generateShortCode()
		if err != nil {
			http.Error(w, "Gagal membuat kode",
				http.StatusInternalServerError)
			return
		}

		err = SaveURL(code, originalURL)
		if err == nil {
			break
		}
	}

	if err != nil {
		http.Error(w, "Gagal menyimpan URL",
			http.StatusInternalServerError)
		return
	}

	// Membuat alamat URL pendek
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}

	shortURL := scheme + "://" + r.Host + "/" + code

	// Mengirim hasil ke frontend
	response := ShortenResponse{
		ShortURL: shortURL,
		Code:     code,
	}

	json.NewEncoder(w).Encode(response)
}

// Mengarahkan URL pendek ke URL asli
func redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	originalURL, err := GetOriginalURL(code)

	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}

	if err != nil {
		http.Error(w, "Terjadi kesalahan server",
			http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, originalURL,
		http.StatusFound)
}
