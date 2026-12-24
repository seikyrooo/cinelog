package main

import (
	"fmt"
	"net/http"
	"testing"

	"cinelog-api/database"
	"cinelog-api/models"
)

func TestCollectionsLifecycle(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	bob := registerAndLogin(t, app, "bob")

	status, body := call(t, app, http.MethodPost, "/api/me/collections", alice.Token, map[string]any{
		"name": "  Middle-earth  ", "is_public": false,
		"items": []map[string]any{
			{"tmdb_id": 120, "media_type": "movie", "title": "The Fellowship of the Ring", "poster_path": "/a.jpg"},
			{"tmdb_id": 121, "media_type": "movie", "title": "The Two Towers"},
			{"tmdb_id": 0, "media_type": "movie", "title": "broken"},
		},
	})
	if status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	data := body["data"].(map[string]any)
	id := int(data["id"].(float64))
	if data["name"] != "Middle-earth" || data["count"].(float64) != 2 {
		t.Fatalf("created = %v, want trimmed name and 2 titles", data)
	}
	path := fmt.Sprintf("/api/collections/%d", id)

	if status, _ := call(t, app, http.MethodGet, path, bob.Token, nil); status != http.StatusNotFound {
		t.Fatalf("private collection seen by another user: %d", status)
	}
	if status, _ := call(t, app, http.MethodPost, fmt.Sprintf("/api/me/collections/%d/items", id), bob.Token, map[string]any{"tmdb_id": 122, "media_type": "movie", "title": "x"}); status != http.StatusNotFound {
		t.Fatalf("another user added to the collection: %d", status)
	}

	add := map[string]any{"tmdb_id": 122, "media_type": "movie", "title": "The Return of the King"}
	for range 2 {
		if status, body := call(t, app, http.MethodPost, fmt.Sprintf("/api/me/collections/%d/items", id), alice.Token, add); status != http.StatusOK {
			t.Fatalf("add: %d %v", status, body)
		}
	}
	_, body = call(t, app, http.MethodGet, path, alice.Token, nil)
	items := body["data"].(map[string]any)["items"].([]any)
	if len(items) != 3 || items[0].(map[string]any)["id"].(float64) != 120 || items[2].(map[string]any)["id"].(float64) != 122 {
		t.Fatalf("items = %v, want 120, 121, 122 once each", items)
	}

	call(t, app, http.MethodDelete, fmt.Sprintf("/api/me/collections/%d/items/movie/121", id), alice.Token, nil)
	call(t, app, http.MethodPatch, fmt.Sprintf("/api/me/collections/%d", id), alice.Token, map[string]any{"is_public": true})
	status, body = call(t, app, http.MethodGet, path, bob.Token, nil)
	if status != http.StatusOK || len(body["data"].(map[string]any)["items"].([]any)) != 2 {
		t.Fatalf("public collection for bob: %d %v", status, body)
	}

	_, body = call(t, app, http.MethodGet, "/api/me/collections?tmdb_id=120&type=movie", alice.Token, nil)
	if !body["data"].([]any)[0].(map[string]any)["has_title"].(bool) {
		t.Fatalf("picker does not see title 120: %v", body)
	}
	row := body["data"].([]any)[0].(map[string]any)
	if row["count"].(float64) != 2 || fmt.Sprint(row["posters"]) != "[/a.jpg]" {
		t.Fatalf("summary = %v, want 2 titles and the one poster", row)
	}
	_, body = call(t, app, http.MethodGet, "/api/me/collections?tmdb_id=121&type=movie", alice.Token, nil)
	if body["data"].([]any)[0].(map[string]any)["has_title"].(bool) {
		t.Fatalf("picker still sees removed title 121: %v", body)
	}

	if status, _ := call(t, app, http.MethodDelete, "/api/me", alice.Token, map[string]string{"password": "password-alice"}); status != http.StatusOK {
		t.Fatalf("delete account: %d", status)
	}
	var left int64
	database.DB.Model(&models.CollectionItem{}).Count(&left)
	if left != 0 {
		t.Fatalf("collection items left after the account was deleted: %d", left)
	}
}
