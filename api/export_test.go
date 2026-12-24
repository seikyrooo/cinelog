package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

func rawGet(t *testing.T, app *fiber.App, path, token string) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body
}

func upload(t *testing.T, app *fiber.App, token, name string, data []byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile("file", name)
	part.Write(data)
	w.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/me/import", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out := map[string]any{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestExportThenImportRoundTrip(t *testing.T) {
	t.Setenv("TMDB_BACKGROUND_ENRICH", "off")
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	bob := registerAndLogin(t, app, "bob")

	done := time.Date(2026, 11, 2, 20, 0, 0, 0, time.UTC)
	movie := addEntry(t, alice.ID, 800, "movie", "completed")
	database.DB.Model(&movie).Updates(map[string]any{"rating": 8.5, "favorite": true, "review": "Long, but, worth it", "completed_at": done})
	show := addEntry(t, alice.ID, 801, "tv", "watching")
	database.DB.Model(&show).Updates(map[string]any{"season_watched": 2, "episodes_watched": 14})

	for _, format := range []string{"csv", "json"} {
		status, file := rawGet(t, app, "/api/me/export?format="+format, alice.Token)
		if status != http.StatusOK {
			t.Fatalf("export %s: %d %s", format, status, file)
		}
		if format == "csv" && !strings.HasPrefix(string(file), "tmdb_id,media_type,title") {
			t.Fatalf("csv header: %q", strings.SplitN(string(file), "\n", 2)[0])
		}

		database.DB.Where("user_id = ?", bob.ID).Delete(&models.UserMediaEntry{})
		status, res := upload(t, app, bob.Token, "library."+format, file)
		if status != http.StatusOK || res["imported"].(float64) != 2 {
			t.Fatalf("import %s: %d %v", format, status, res)
		}

		var got models.UserMediaEntry
		database.DB.Joins("Movie").Where("user_lists.user_id = ? AND \"Movie\".tmdb_id = ?", bob.ID, 800).First(&got)
		if got.Rating != 8.5 || !got.Favorite || got.Review != "Long, but, worth it" || got.Status != "completed" || got.CompletedAt == nil || !got.CompletedAt.Equal(done) {
			t.Errorf("%s movie after import: %+v", format, got)
		}
		var gotShow models.UserMediaEntry
		database.DB.Joins("Movie").Where("user_lists.user_id = ? AND \"Movie\".tmdb_id = ?", bob.ID, 801).First(&gotShow)
		if got := gotShow; got.SeasonWatched != 2 || got.EpisodesWatched != 14 || got.Status != "watching" {
			t.Errorf("%s show after import: season %d episodes %d status %s", format, got.SeasonWatched, got.EpisodesWatched, got.Status)
		}

		if _, res := upload(t, app, bob.Token, "again."+format, file); res["skipped"].(float64) != 2 || res["imported"].(float64) != 0 {
			t.Errorf("%s second import: %v, want everything skipped", format, res)
		}
	}
}

func TestImportRejectsBadFiles(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")

	if status, _ := upload(t, app, alice.Token, "x.csv", []byte("name,year\nDune,2021\n")); status != http.StatusBadRequest {
		t.Errorf("CSV without tmdb_id: got %d, want 400", status)
	}
	if status, _ := upload(t, app, alice.Token, "x.json", []byte("{not json")); status != http.StatusBadRequest {
		t.Errorf("broken JSON: got %d, want 400", status)
	}
	csv := "tmdb_id,media_type,status\n0,movie,completed\n900,book,completed\n901,movie,whatever\n"
	status, res := upload(t, app, alice.Token, "x.csv", []byte(csv))
	if status != http.StatusOK || res["invalid"].(float64) != 2 || res["imported"].(float64) != 1 {
		t.Fatalf("mixed rows: %d %v", status, res)
	}
	var entry models.UserMediaEntry
	database.DB.Where("user_id = ?", alice.ID).First(&entry)
	if entry.Status != "plan_to_watch" {
		t.Errorf("unknown status imported as %q, want plan_to_watch", entry.Status)
	}
}
