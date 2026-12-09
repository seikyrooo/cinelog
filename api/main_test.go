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

	"cinelog-api/config"
	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

// newTestApp menyiapkan API dengan SQLite di folder sementara dan route yang sama
// dengan production (prefix /api). Rate limiter dimatikan supaya test tidak saling
// memblokir.
func newTestApp(t *testing.T) *fiber.App {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("JWT_SECRET", "test-secret-that-is-at-least-32-characters")
	t.Setenv("TMDB_API_KEY", "test-key")
	t.Setenv("DB_DSN", filepath.Join(dir, "test.db"))
	t.Setenv("UPLOAD_DIR", dir)
	t.Setenv("DB_LOG_LEVEL", "silent")

	config.Load()
	database.ConnectDB()

	app := fiber.New()
	noLimit := func(c *fiber.Ctx) error { return c.Next() }
	registerAppRoutes(app.Group("/api"), noLimit)
	return app
}

// call mengirim request JSON dan mengembalikan status serta body yang sudah di-decode.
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

// addEntry memasukkan film/series dan entry library langsung ke database, tanpa
// memanggil TMDB.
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

	// Client tidak mengirim media_type; server harus tahu dari data tersimpan.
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
	// Semua request ini harus ditolak sebelum ada panggilan ke TMDB.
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

	// Akun privat: semua entry-nya tertutup untuk orang lain, walaupun entry publik.
	database.DB.Model(&models.User{}).Where("id = ?", alice.ID).Update("is_public", false)
	if got := like(bob, public); got != http.StatusNotFound {
		t.Errorf("bob likes entry of private account: got %d, want 404", got)
	}
}
