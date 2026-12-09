package controllers

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"cinelog-api/config"
	"cinelog-api/database"
	"cinelog-api/models"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func setupTestDB(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_SECRET", "test-secret-that-is-at-least-32-characters")
	t.Setenv("TMDB_API_KEY", "test-key")
	t.Setenv("DB_DSN", filepath.Join(t.TempDir(), "test.db"))
	t.Setenv("DB_LOG_LEVEL", "silent")
	config.Load()
	database.ConnectDB()
}

// fakeTMDB mengganti transport HTTP TMDB selama test dan mencatat path yang diminta.
func fakeTMDB(t *testing.T, body string) *[]string {
	t.Helper()
	var paths []string
	original := tmdbHttpClient.Transport
	tmdbHttpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})
	t.Cleanup(func() { tmdbHttpClient.Transport = original })
	return &paths
}

func TestEnrichMediaFillsRuntimeAndGenres(t *testing.T) {
	setupTestDB(t)
	paths := fakeTMDB(t, `{"id":550,"runtime":139,"genres":[{"id":18,"name":"Drama"},{"id":53,"name":"Thriller"}]}`)

	media := models.Media{TMDBID: 550, MediaType: "movie", Title: "Fight Club"}
	database.DB.Create(&media)

	if err := enrichMedia(media.ID); err != nil {
		t.Fatal(err)
	}
	database.DB.First(&media, media.ID)
	if media.Runtime != 139 || media.Genres != "Drama, Thriller" {
		t.Fatalf("got runtime=%d genres=%q", media.Runtime, media.Genres)
	}
	if len(*paths) != 1 || (*paths)[0] != "/3/movie/550" {
		t.Fatalf("unexpected TMDB requests: %v", *paths)
	}

	// Sudah lengkap: tidak ada request kedua.
	if err := enrichMedia(media.ID); err != nil {
		t.Fatal(err)
	}
	if len(*paths) != 1 {
		t.Fatalf("enrichMedia called TMDB again for complete media: %v", *paths)
	}
}

func TestEnrichSeriesUsesAverageEpisodeRuntime(t *testing.T) {
	setupTestDB(t)
	fakeTMDB(t, `{"id":1399,"episode_run_time":[50,60],"genres":[{"id":10765,"name":"Sci-Fi & Fantasy"}]}`)

	media := models.Media{TMDBID: 1399, MediaType: "tv", Title: "Game of Thrones", Genres: "Drama"}
	database.DB.Create(&media)

	if err := enrichMedia(media.ID); err != nil {
		t.Fatal(err)
	}
	database.DB.First(&media, media.ID)
	// Genre yang sudah ada tidak ditimpa.
	if media.Runtime != 55 || media.Genres != "Drama" {
		t.Fatalf("got runtime=%d genres=%q, want 55 / Drama", media.Runtime, media.Genres)
	}
}
