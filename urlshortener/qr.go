package main

import (
	"net/http"
	"os"

	"github.com/skip2/go-qrcode"
)

// Membuat QR Code dari URL
func generateQRCode(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")

	// Memeriksa URL
	if url == "" {
		http.Error(w, "URL tidak boleh kosong", http.StatusBadRequest)
		return
	}

	if !validateURL(url) {
		http.Error(w, "URL tidak valid", http.StatusBadRequest)
		return
	}

	// Mengambil alamat publik dari environment variable
	baseURL := os.Getenv("BASE_URL")

	if baseURL != "" {
		// Jika URL yang diberikan merupakan localhost,
		// ganti dengan alamat publik
		url = baseURL + r.URL.Query().Get("url")
	}

	// Membuat QR Code
	qrCode, err := qrcode.Encode(
		url,
		qrcode.Medium,
		256,
	)

	if err != nil {
		http.Error(w, "Gagal membuat QR Code", http.StatusInternalServerError)
		return
	}

	// Mengirim gambar QR Code
	w.Header().Set("Content-Type", "image/png")
	w.Write(qrCode)
}
