package main

import (
	"crypto/rand"
	"math/big"
	"net/url"
	"strings"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// Memeriksa apakah URL valid
func validateURL(input string) bool {
	input = strings.TrimSpace(input)

	parsedURL, err := url.ParseRequestURI(input)
	if err != nil {
		return false
	}

	// Hanya menerima HTTP dan HTTPS
	if parsedURL.Scheme != "http" &&
		parsedURL.Scheme != "https" {
		return false
	}

	// URL harus memiliki alamat host
	if parsedURL.Hostname() == "" {
		return false
	}

	return true
}

// Membuat kode URL pendek secara acak
func generateShortCode() (string, error) {
	const codeLength = 6

	var code strings.Builder

	for i := 0; i < codeLength; i++ {
		n, err := rand.Int(rand.Reader,
			big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}

		code.WriteByte(alphabet[n.Int64()])
	}

	return code.String(), nil
}
