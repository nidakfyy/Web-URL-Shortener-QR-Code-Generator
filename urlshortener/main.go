package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// Inisialisasi database
	InitDB()

	// Membuat router
	mux := http.NewServeMux()

	// Routing halaman utama
	mux.HandleFunc("GET /", homeHandler)

	// Routing URL Shortener
	mux.HandleFunc("POST /shorten", shortenHandler)

	// Routing QR Code
	mux.HandleFunc("GET /qr", generateQRCode)

	// Routing redirect URL pendek
	mux.HandleFunc("GET /{code}", redirectHandler)

	// Menghubungkan folder static
	mux.Handle("GET /static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))

	// Konfigurasi port untuk hosting
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Menjalankan server
	log.Println("Server berjalan di port " + port)

	err := http.ListenAndServe(":"+port, mux)
	if err != nil {
		log.Fatal(err)
	}
}
