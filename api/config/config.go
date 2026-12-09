// Package config membaca konfigurasi wajib dari environment satu kali saat startup.
//
// Sebelumnya JWT_SECRET dan TMDB_API_KEY punya nilai fallback yang ditulis langsung
// di source code. Karena repo ini publik, fallback itu sama saja dengan secret yang
// bocor: siapa pun bisa membuat token valid kalau server lupa diberi JWT_SECRET.
// Sekarang server menolak start bila salah satunya kosong.
package config

import (
	"log"
	"os"
	"strings"
)

var (
	jwtSecret  string
	tmdbAPIKey string
)

// Load wajib dipanggil di awal main(), setelah .env dibaca.
func Load() {
	jwtSecret = readRequired("JWT_SECRET")
	tmdbAPIKey = readRequired("TMDB_API_KEY")

	if len(jwtSecret) < 32 {
		log.Println("peringatan: JWT_SECRET kurang dari 32 karakter, sebaiknya diganti dengan string acak yang lebih panjang")
	}
}

func JWTSecret() []byte { return []byte(jwtSecret) }

func TMDBAPIKey() string { return tmdbAPIKey }

func readRequired(name string) string {
	// Trim tanda kutip karena beberapa file .env menulis nilainya sebagai "xxx".
	v := strings.Trim(strings.TrimSpace(os.Getenv(name)), `"'`)
	if v == "" {
		log.Fatalf("environment variable %s wajib diisi", name)
	}
	return v
}
