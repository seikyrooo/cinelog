package main

import (
	"fmt"
	"net/http"
	"testing"

	"cinelog-api/database"
	"cinelog-api/models"
)

func TestCollectionOrder(t *testing.T) {
	app := newTestApp(t)
	u := registerAndLogin(t, app, "curator")
	other := registerAndLogin(t, app, "stranger")

	_, res := call(t, app, http.MethodPost, "/api/me/collections", u.Token, map[string]any{"name": "Heist films"})
	id := int(res["data"].(map[string]any)["id"].(float64))
	items := fmt.Sprintf("/api/me/collections/%d/items", id)
	for _, title := range []struct {
		id   int
		name string
	}{{107, "Snatch"}, {161, "Ocean's Eleven"}, {500, "Reservoir Dogs"}} {
		call(t, app, http.MethodPost, items, u.Token, map[string]any{"tmdb_id": title.id, "media_type": "movie", "title": title.name})
	}
	order := func() []int {
		_, res := call(t, app, http.MethodGet, fmt.Sprintf("/api/collections/%d", id), u.Token, nil)
		var ids []int
		for _, it := range res["data"].(map[string]any)["items"].([]any) {
			ids = append(ids, int(it.(map[string]any)["id"].(float64)))
		}
		return ids
	}
	if got := order(); fmt.Sprint(got) != "[107 161 500]" {
		t.Fatalf("added order %v", got)
	}

	path := fmt.Sprintf("/api/me/collections/%d/order", id)
	body := map[string]any{"order": []map[string]any{{"media_type": "movie", "tmdb_id": 500}, {"media_type": "movie", "tmdb_id": 107}}}
	if status, _ := call(t, app, http.MethodPut, path, other.Token, body); status != http.StatusNotFound {
		t.Fatalf("reorder by someone else: %d", status)
	}
	if status, res := call(t, app, http.MethodPut, path, u.Token, body); status != http.StatusOK {
		t.Fatalf("reorder: %d %v", status, res)
	}
	// The title left out of the list goes after the listed ones.
	if got := order(); fmt.Sprint(got) != "[500 107 161]" {
		t.Fatalf("after reorder %v", got)
	}
	call(t, app, http.MethodPost, items, u.Token, map[string]any{"tmdb_id": 1422, "media_type": "movie", "title": "The Italian Job"})
	if got := order(); fmt.Sprint(got) != "[500 107 161 1422]" {
		t.Fatalf("new title not last: %v", got)
	}
}

func TestDismissRecommendation(t *testing.T) {
	app := newTestApp(t)
	u := registerAndLogin(t, app, "picky")

	if status, _ := call(t, app, http.MethodPost, "/api/me/recommendations/dismiss", u.Token, map[string]any{"tmdb_id": 1, "media_type": "game"}); status != http.StatusBadRequest {
		t.Fatalf("bad type: %d", status)
	}
	for i := 0; i < 2; i++ {
		if status, res := call(t, app, http.MethodPost, "/api/me/recommendations/dismiss", u.Token, map[string]any{"tmdb_id": 27205, "media_type": "movie"}); status != http.StatusOK {
			t.Fatalf("dismiss %d: %d %v", i, status, res)
		}
	}
	var n int64
	database.DB.Model(&models.Dismissal{}).Where("tmdb_id = ? AND media_type = ?", 27205, "movie").Count(&n)
	if n != 1 {
		t.Fatalf("dismissals stored: %d", n)
	}
}
