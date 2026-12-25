package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"cinelog-api/config"
	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

// newTestApp builds the API on SQLite in a temporary folder, with the same /api
// routes as production. Rate limiting is off so tests do not block each other.
func newTestApp(t *testing.T) *fiber.App {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("JWT_SECRET", "test-secret-that-is-at-least-32-characters")
	t.Setenv("TMDB_API_KEY", "test-key")
	t.Setenv("DB_DSN", filepath.Join(dir, "test.db"))
	t.Setenv("UPLOAD_DIR", dir)
	t.Setenv("DB_LOG_LEVEL", "silent")
	t.Setenv("TMDB_BACKGROUND_ENRICH", "off")

	config.Load()
	database.ConnectDB()

	cfg := appConfig
	cfg.DisableStartupMessage = true
	app := fiber.New(cfg)
	noLimit := func(c *fiber.Ctx) error { return c.Next() }
	registerAppRoutes(app.Group("/api"), noLimit)
	return app
}

// call sends a JSON request and returns the status and the decoded body.
func call(t *testing.T, app *fiber.App, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out := map[string]any{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

type testUser struct {
	ID    uint
	Token string
}

func registerAndLogin(t *testing.T, app *fiber.App, name string) testUser {
	t.Helper()
	email := name + "@example.com"
	creds := map[string]string{"username": name, "email": email, "password": "password-" + name}
	if status, body := call(t, app, http.MethodPost, "/api/auth/register", "", creds); status != http.StatusCreated {
		t.Fatalf("register %s: %d %v", name, status, body)
	}
	status, body := call(t, app, http.MethodPost, "/api/auth/login", "", creds)
	if status != http.StatusOK {
		t.Fatalf("login %s: %d %v", name, status, body)
	}
	user := body["user"].(map[string]any)
	return testUser{ID: uint(user["id"].(float64)), Token: body["token"].(string)}
}

// addEntry writes a title and its library entry straight to the database, without TMDB.
func addEntry(t *testing.T, userID uint, tmdbID int, mediaType, status string) models.UserList {
	t.Helper()
	media := models.Movie{TMDBID: tmdbID, MediaType: mediaType, Title: fmt.Sprintf("Title %d", tmdbID)}
	if err := database.DB.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	entry := models.UserList{UserID: userID, MovieID: media.ID, Status: status}
	if err := database.DB.Create(&entry).Error; err != nil {
		t.Fatal(err)
	}
	return entry
}

func TestUpdateRatedMovieBecomesCompleted(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	entry := addEntry(t, alice.ID, 550, "movie", "watching")

	// The client sends no media_type; the server has to read the stored one.
	path := fmt.Sprintf("/api/me/library/%d", entry.ID)
	status, body := call(t, app, http.MethodPatch, path, alice.Token, map[string]any{"rating": 8, "status": "watching"})
	if status != http.StatusOK {
		t.Fatalf("update: %d %v", status, body)
	}

	var saved models.UserList
	database.DB.First(&saved, entry.ID)
	if saved.Status != "completed" || saved.Rating != 8 {
		t.Fatalf("got status=%q rating=%v, want completed/8", saved.Status, saved.Rating)
	}
}

func TestUpdateOtherUsersEntryIsNotFound(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	bob := registerAndLogin(t, app, "bob")
	entry := addEntry(t, alice.ID, 551, "movie", "plan_to_watch")

	path := fmt.Sprintf("/api/me/library/%d", entry.ID)
	if status, _ := call(t, app, http.MethodPatch, path, bob.Token, map[string]any{"rating": 1}); status != http.StatusNotFound {
		t.Fatalf("bob updating alice's entry: got %d, want 404", status)
	}
	if status, _ := call(t, app, http.MethodDelete, path, bob.Token, nil); status != http.StatusNotFound {
		t.Fatalf("bob deleting alice's entry: got %d, want 404", status)
	}
}

func TestTMDBProxyRejectsNonNumericIDs(t *testing.T) {
	app := newTestApp(t)
	// All of these must be rejected before anything is sent to TMDB.
	paths := []string{
		"/api/detail?id=550/../../search/multi",
		"/api/detail?id=abc",
		"/api/detail?id=-1",
		"/api/detail",
		"/api/tv/season?id=1399&season=1/../../credits",
		"/api/tv/season?id=1399%3Fx%3D1",
	}
	for _, p := range paths {
		if status, body := call(t, app, http.MethodGet, p, "", nil); status != http.StatusBadRequest {
			t.Errorf("GET %s: got %d %v, want 400", p, status, body)
		}
	}
}

func TestLikesAndCommentsRespectVisibility(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	bob := registerAndLogin(t, app, "bob")

	public := addEntry(t, alice.ID, 600, "movie", "completed")
	hidden := addEntry(t, alice.ID, 601, "movie", "completed")
	database.DB.Model(&hidden).Update("is_public_feed", false)

	like := func(u testUser, e models.UserList) int {
		status, _ := call(t, app, http.MethodPost, fmt.Sprintf("/api/me/activity/%d/like", e.ID), u.Token, nil)
		return status
	}
	comment := func(u testUser, e models.UserList) int {
		status, _ := call(t, app, http.MethodPost, fmt.Sprintf("/api/me/activity/%d/comments", e.ID), u.Token, map[string]string{"content": "nice"})
		return status
	}
	readComments := func(token string, e models.UserList) int {
		status, _ := call(t, app, http.MethodGet, fmt.Sprintf("/api/activity/%d/comments", e.ID), token, nil)
		return status
	}

	if got := like(bob, public); got != http.StatusOK {
		t.Errorf("bob likes public entry: got %d, want 200", got)
	}
	if got := like(bob, hidden); got != http.StatusNotFound {
		t.Errorf("bob likes hidden entry: got %d, want 404", got)
	}
	if got := comment(bob, hidden); got != http.StatusNotFound {
		t.Errorf("bob comments on hidden entry: got %d, want 404", got)
	}
	if got := readComments("", hidden); got != http.StatusNotFound {
		t.Errorf("anonymous reads comments of hidden entry: got %d, want 404", got)
	}
	if got := comment(alice, hidden); got != http.StatusCreated && got != http.StatusOK {
		t.Errorf("alice comments on her own hidden entry: got %d, want 2xx", got)
	}

	// One post, as a notification opens it: the counts match the feed's and
	// a hidden post stays hidden.
	comment(bob, public)
	status, body := call(t, app, http.MethodGet, fmt.Sprintf("/api/activity/%d", public.ID), bob.Token, nil)
	post, _ := body["data"].(map[string]any)
	if status != http.StatusOK || post["likes_count"] != float64(1) || post["is_liked"] != true || post["comments_count"] != float64(1) {
		t.Errorf("bob opens the public post: %d %v, want 1 like (his) and 1 comment", status, post)
	}
	if status, _ := call(t, app, http.MethodGet, fmt.Sprintf("/api/activity/%d", hidden.ID), bob.Token, nil); status != http.StatusNotFound {
		t.Errorf("bob opens the hidden post: got %d, want 404", status)
	}
	if status, _ := call(t, app, http.MethodGet, fmt.Sprintf("/api/activity/%d", hidden.ID), alice.Token, nil); status != http.StatusOK {
		t.Errorf("alice opens her own hidden post: got %d, want 200", status)
	}

	// A private account hides every entry, even ones marked public.
	database.DB.Model(&models.User{}).Where("id = ?", alice.ID).Update("is_public", false)
	if got := like(bob, public); got != http.StatusNotFound {
		t.Errorf("bob likes entry of private account: got %d, want 404", got)
	}
}

func TestUserStats(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")

	// Empty library: all zeros, and top_genres is an empty array, not null.
	status, body := call(t, app, http.MethodGet, "/api/me/stats", alice.Token, nil)
	if status != http.StatusOK {
		t.Fatalf("empty stats: %d %v", status, body)
	}
	empty := body["data"].(map[string]any)
	if empty["total_entries"].(float64) != 0 || empty["top_genres"] == nil {
		t.Fatalf("empty stats = %v", empty)
	}

	withMeta := func(tmdbID int, mediaType, status string, runtime int, genres string, rating float64, episodes int) {
		e := addEntry(t, alice.ID, tmdbID, mediaType, status)
		database.DB.Model(&models.Media{}).Where("id = ?", e.MovieID).Updates(map[string]any{"runtime": runtime, "genres": genres})
		updates := map[string]any{"rating": rating, "episodes_watched": episodes}
		if status == "completed" {
			updates["completed_at"] = time.Now()
		}
		database.DB.Model(&e).Updates(updates)
	}
	withMeta(1, "movie", "completed", 120, "Drama, Thriller", 8, 0)
	withMeta(2, "movie", "completed", 0, "Drama", 6, 0)        // runtime unknown
	withMeta(3, "movie", "plan_to_watch", 100, "Horror", 0, 0) // not counted
	withMeta(4, "tv", "watching", 0, "Drama, Crime", 0, 10)    // 10 x 45 minutes
	withMeta(5, "tv", "completed", 30, "Comedy", 9, 4)         // 4 x 30 minutes

	_, body = call(t, app, http.MethodGet, "/api/me/stats", alice.Token, nil)
	got := body["data"].(map[string]any)
	want := map[string]float64{
		"total_entries":          5,
		"movies_completed":       2,
		"series_completed":       1,
		"episodes_watched":       14,
		"watch_minutes":          120 + 10*45 + 4*30,
		"watch_hours":            11.5,
		"rated_count":            3,
		"average_rating":         7.7,
		"movies_missing_runtime": 1,
	}
	for k, v := range want {
		if got[k].(float64) != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
	top := got["top_genres"].([]any)
	if len(top) != 3 || top[0].(map[string]any)["name"] != "Drama" || top[0].(map[string]any)["count"].(float64) != 3 {
		t.Errorf("top_genres = %v, want Drama(3) first and 3 items", top)
	}

	// Ratings 8, 6 and 9 fall into the buckets for 8, 6 and 9.
	dist := got["rating_distribution"].([]any)
	if len(dist) != 10 || dist[7].(float64) != 1 || dist[5].(float64) != 1 || dist[8].(float64) != 1 {
		t.Errorf("rating_distribution = %v", dist)
	}
	months := got["completed_by_month"].([]any)
	if len(months) != 12 {
		t.Fatalf("completed_by_month has %d months, want 12", len(months))
	}
	last := months[11].(map[string]any)
	if last["month"] != time.Now().Format("2006-01") || last["count"].(float64) != 3 {
		t.Errorf("current month = %v, want 3 completed", last)
	}
}
