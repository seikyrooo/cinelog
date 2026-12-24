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

// fakeTMDB replaces the TMDB HTTP transport for one test and records the requested paths.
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

func TestEnrichMediaFillsMissingDetails(t *testing.T) {
	setupTestDB(t)
	paths := fakeTMDB(t, `{"id":550,"runtime":139,"poster_path":"/fc.jpg","genres":[{"id":18,"name":"Drama"},{"id":53,"name":"Thriller"}]}`)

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

	// Already complete: no second request.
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
	// Existing genres are kept.
	if media.Runtime != 55 || media.Genres != "Drama" {
		t.Fatalf("got runtime=%d genres=%q, want 55 / Drama", media.Runtime, media.Genres)
	}
}

func TestBackfillFillsOnlyLibraryTitles(t *testing.T) {
	setupTestDB(t)
	paths := fakeTMDB(t, `{"id":1,"runtime":100,"genres":[{"id":18,"name":"Drama"}]}`)

	inLibrary := models.Media{TMDBID: 1, MediaType: "movie", Title: "In a library"}
	complete := models.Media{TMDBID: 2, MediaType: "movie", Title: "Complete", Runtime: 90, Genres: "Comedy", PosterPath: "/c.jpg"}
	cacheOnly := models.Media{TMDBID: 3, MediaType: "movie", Title: "Only searched"}
	database.DB.Create(&inLibrary)
	database.DB.Create(&complete)
	database.DB.Create(&cacheOnly)
	user := models.User{Username: "alice", Email: "alice@example.com", Password: "x"}
	database.DB.Create(&user)
	database.DB.Create(&models.UserList{UserID: user.ID, MovieID: inLibrary.ID, Status: "completed"})
	database.DB.Create(&models.UserList{UserID: user.ID, MovieID: complete.ID, Status: "completed"})

	done, failed := backfillLibraryMetadata(0)
	if done != 1 || failed != 0 {
		t.Fatalf("done=%d failed=%d, want 1 and 0", done, failed)
	}
	if len(*paths) != 1 || (*paths)[0] != "/3/movie/1" {
		t.Fatalf("TMDB requests = %v, want only /3/movie/1", *paths)
	}
	database.DB.First(&inLibrary, inLibrary.ID)
	if inLibrary.Runtime != 100 || inLibrary.Genres != "Drama" {
		t.Fatalf("library title not filled: runtime=%d genres=%q", inLibrary.Runtime, inLibrary.Genres)
	}
}

func TestEnrichFillsImportedTitleWithoutOverwriting(t *testing.T) {
	setupTestDB(t)
	fakeTMDB(t, `{"title":"Dune: Part Two","overview":"Paul joins the Fremen.","poster_path":"/p.jpg","backdrop_path":"/b.jpg","release_date":"2024-02-27","vote_average":8.1,"runtime":167,"genres":[{"name":"Science Fiction"}]}`)

	imported := models.Media{TMDBID: 693134, MediaType: "movie", Title: "TMDB 693134"}
	kept := models.Media{TMDBID: 438631, MediaType: "movie", Title: "Dune", PosterPath: "/own.jpg", Overview: "Kept as is."}
	database.DB.Create(&imported)
	database.DB.Create(&kept)

	for _, id := range []uint{imported.ID, kept.ID} {
		if err := enrichMedia(id); err != nil {
			t.Fatal(err)
		}
	}
	database.DB.First(&imported, imported.ID)
	database.DB.First(&kept, kept.ID)

	if imported.Title != "Dune: Part Two" || imported.PosterPath != "/p.jpg" || imported.ReleaseDate != "2024-02-27" || imported.Runtime != 167 {
		t.Errorf("imported title not filled: %+v", imported)
	}
	if kept.Title != "Dune" || kept.PosterPath != "/own.jpg" || kept.Overview != "Kept as is." {
		t.Errorf("existing values overwritten: %+v", kept)
	}
}
