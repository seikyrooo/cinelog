package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestRewatchesAndDiary(t *testing.T) {
	app := newTestApp(t)
	u := registerAndLogin(t, app, "diarist")
	other := registerAndLogin(t, app, "nosy")

	add := func(body map[string]any) int {
		status, res := call(t, app, http.MethodPost, "/api/me/library", u.Token, body)
		if status != http.StatusOK && status != http.StatusCreated {
			t.Fatalf("add: %d %v", status, res)
		}
		return int(res["data"].(map[string]any)["id"].(float64))
	}
	movie := add(map[string]any{"tmdb_id": 438631, "media_type": "movie", "title": "Dune", "status": "completed", "rating": 9})
	show := add(map[string]any{"tmdb_id": 95396, "media_type": "tv", "title": "Severance", "status": "watching", "total_episodes": 19})
	planned := add(map[string]any{"tmdb_id": 693134, "media_type": "movie", "title": "Dune: Part Two", "status": "plan_to_watch"})

	// Three episodes ticked today become one diary line.
	for i := 0; i < 3; i++ {
		if status, res := call(t, app, http.MethodPut, fmt.Sprintf("/api/me/library/%d/progress", show), u.Token, nil); status != http.StatusOK {
			t.Fatalf("increment: %d %v", status, res)
		}
	}

	rw := func(id int, token string, body any) (int, map[string]any) {
		return call(t, app, http.MethodPost, fmt.Sprintf("/api/me/library/%d/rewatches", id), token, body)
	}
	if status, _ := rw(planned, u.Token, nil); status != http.StatusBadRequest {
		t.Fatalf("rewatch of an unwatched title: %d", status)
	}
	if status, _ := rw(movie, other.Token, nil); status != http.StatusNotFound {
		t.Fatalf("rewatch of someone else's entry: %d", status)
	}
	if status, _ := rw(movie, u.Token, map[string]any{"date": time.Now().AddDate(0, 0, 5).Format("2006-01-02")}); status != http.StatusBadRequest {
		t.Fatalf("rewatch in the future: %d", status)
	}
	status, res := rw(movie, u.Token, nil)
	if status != http.StatusCreated {
		t.Fatalf("rewatch: %d %v", status, res)
	}
	lastMonth := time.Now().AddDate(0, -1, 0)
	if status, res := rw(movie, u.Token, map[string]any{"date": lastMonth.Format("2006-01-02")}); status != http.StatusCreated {
		t.Fatalf("dated rewatch: %d %v", status, res)
	}

	_, res = call(t, app, http.MethodGet, fmt.Sprintf("/api/me/library/%d/rewatches", movie), u.Token, nil)
	if n := len(res["data"].([]any)); n != 2 {
		t.Fatalf("rewatches listed: %d", n)
	}
	_, res = call(t, app, http.MethodGet, "/api/me/library", u.Token, nil)
	for _, e := range res["data"].([]any) {
		entry := e.(map[string]any)
		if int(entry["id"].(float64)) == movie && entry["rewatch_count"].(float64) != 2 {
			t.Fatalf("rewatch_count in the library: %v", entry["rewatch_count"])
		}
	}

	_, res = call(t, app, http.MethodGet, "/api/me/diary?tz=Asia/Jakarta", u.Token, nil)
	kinds := map[string]float64{}
	for _, d := range res["days"].([]any) {
		for _, it := range d.(map[string]any)["items"].([]any) {
			item := it.(map[string]any)
			kinds[item["kind"].(string)]++
			if item["kind"] == "episodes" && item["episodes"].(float64) != 3 {
				t.Fatalf("episodes in one line: %v", item)
			}
		}
	}
	if kinds["episodes"] != 1 || kinds["finished"] != 1 || kinds["rewatch"] != 1 {
		t.Fatalf("this month: %v", kinds)
	}

	_, res = call(t, app, http.MethodGet, "/api/me/diary?month="+lastMonth.Format("2006-01"), u.Token, nil)
	if days := res["days"].([]any); len(days) != 1 {
		t.Fatalf("last month: %v", days)
	}
	if status, _ := call(t, app, http.MethodGet, "/api/me/diary?month=12-2026", u.Token, nil); status != http.StatusBadRequest {
		t.Fatalf("bad month: %d", status)
	}

	rid := int(res["days"].([]any)[0].(map[string]any)["items"].([]any)[0].(map[string]any)["entry_id"].(float64))
	if rid != movie {
		t.Fatalf("diary entry id %d, want %d", rid, movie)
	}
	_, res = call(t, app, http.MethodGet, fmt.Sprintf("/api/me/library/%d/rewatches", movie), u.Token, nil)
	first := int(res["data"].([]any)[0].(map[string]any)["id"].(float64))
	if status, _ := call(t, app, http.MethodDelete, fmt.Sprintf("/api/me/library/%d/rewatches/%d", movie, first), other.Token, nil); status != http.StatusNotFound {
		t.Fatalf("delete by someone else: %d", status)
	}
	if status, _ := call(t, app, http.MethodDelete, fmt.Sprintf("/api/me/library/%d/rewatches/%d", movie, first), u.Token, nil); status != http.StatusOK {
		t.Fatalf("delete: %d", status)
	}
}
