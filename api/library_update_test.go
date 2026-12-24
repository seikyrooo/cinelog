package main

import (
	"fmt"
	"net/http"
	"testing"
)

func TestPartialUpdateKeepsOtherFields(t *testing.T) {
	app := newTestApp(t)
	u := registerAndLogin(t, app, "partial")

	status, body := call(t, app, http.MethodPost, "/api/me/library", u.Token, map[string]any{
		"tmdb_id": 95396, "media_type": "tv", "title": "Severance", "status": "watching",
		"rating": 9, "episodes_watched": 5, "total_episodes": 19,
	})
	if status != http.StatusOK && status != http.StatusCreated {
		t.Fatalf("add: %d %v", status, body)
	}
	id := int(body["data"].(map[string]any)["id"].(float64))
	path := fmt.Sprintf("/api/me/library/%d", id)

	_, body = call(t, app, http.MethodPut, path, u.Token, map[string]any{"favorite": true})
	e := body["data"].(map[string]any)
	if e["favorite"] != true || e["rating"].(float64) != 9 || e["episodes_watched"].(float64) != 5 || e["status"] != "watching" {
		t.Fatalf("after favorite only: %v", e)
	}

	// Rating a series that is being watched leaves it in Watching.
	_, body = call(t, app, http.MethodPut, path, u.Token, map[string]any{"rating": 7})
	if e := body["data"].(map[string]any); e["status"] != "watching" || e["rating"].(float64) != 7 {
		t.Fatalf("after rating: %v", e)
	}

	_, body = call(t, app, http.MethodPatch, path, u.Token, map[string]any{"review": "Slow start, worth it."})
	if e := body["data"].(map[string]any); e["review"] != "Slow start, worth it." || e["notes"] != "Slow start, worth it." || e["rating"].(float64) != 7 {
		t.Fatalf("after review: %v", e)
	}
	_, body = call(t, app, http.MethodPatch, path, u.Token, map[string]any{"review": ""})
	if e := body["data"].(map[string]any); e["review"] != "" {
		t.Fatalf("review not cleared: %v", e)
	}

	_, body = call(t, app, http.MethodPut, path, u.Token, map[string]any{"rating": 0})
	if e := body["data"].(map[string]any); e["rating"].(float64) != 0 || e["favorite"] != true {
		t.Fatalf("clearing the rating: %v", e)
	}
}

func TestPrivateEntryStaysPrivate(t *testing.T) {
	app := newTestApp(t)
	u := registerAndLogin(t, app, "quiet")
	_, body := call(t, app, http.MethodPost, "/api/me/library", u.Token, map[string]any{
		"tmdb_id": 120, "media_type": "movie", "title": "The Fellowship of the Ring", "status": "plan_to_watch", "is_public_feed": false,
	})
	id := int(body["data"].(map[string]any)["id"].(float64))
	_, body = call(t, app, http.MethodGet, fmt.Sprintf("/api/me/library/%d", id), u.Token, nil)
	if body["data"].(map[string]any)["is_public_feed"] != false {
		t.Fatalf("entry added as private came back public: %v", body["data"])
	}
}
