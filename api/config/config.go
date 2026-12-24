// Package config reads the required settings from the environment once at startup.
// The server refuses to start without JWT_SECRET and TMDB_API_KEY; there are no
// built-in defaults, because a default secret in a public repo is a leaked secret.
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

// Load must run at the start of main(), after .env has been read.
func Load() {
	jwtSecret = readRequired("JWT_SECRET")
	tmdbAPIKey = readRequired("TMDB_API_KEY")

	if len(jwtSecret) < 32 {
		log.Println("warning: JWT_SECRET is shorter than 32 characters; use a longer random string")
	}
}

func JWTSecret() []byte { return []byte(jwtSecret) }

func TMDBAPIKey() string { return tmdbAPIKey }

func readRequired(name string) string {
	// Some .env files quote their values.
	v := strings.Trim(strings.TrimSpace(os.Getenv(name)), `"'`)
	if v == "" {
		log.Fatalf("environment variable %s is required", name)
	}
	return v
}
