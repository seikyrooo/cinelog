package main

import (
	"net/http"
	"testing"

	"cinelog-api/database"
	"cinelog-api/models"
)

func TestDismissedRecommendationCanBeUndone(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	bob := registerAndLogin(t, app, "bob")
	dismissals := func(userID uint) int64 {
		var n int64
		database.DB.Model(&models.Dismissal{}).Where("user_id = ? AND tmdb_id = ?", userID, 693134).Count(&n)
		return n
	}

	title := map[string]any{"tmdb_id": 693134, "media_type": "movie"}
	for _, who := range []testUser{alice, bob} {
		if status, body := call(t, app, http.MethodPost, "/api/me/recommendations/dismiss", who.Token, title); status != http.StatusOK {
			t.Fatalf("dismiss: %d %v", status, body)
		}
	}

	if status, body := call(t, app, http.MethodDelete, "/api/me/recommendations/dismiss/movie/693134", alice.Token, nil); status != http.StatusOK {
		t.Fatalf("undo: %d %v", status, body)
	}
	if dismissals(alice.ID) != 0 || dismissals(bob.ID) != 1 {
		t.Fatalf("after alice's undo: alice %d, bob %d; want 0 and 1", dismissals(alice.ID), dismissals(bob.ID))
	}

	// Undoing twice is fine; a bad type is refused.
	if status, _ := call(t, app, http.MethodDelete, "/api/me/recommendations/dismiss/movie/693134", alice.Token, nil); status != http.StatusOK {
		t.Fatalf("second undo: %d", status)
	}
	if status, _ := call(t, app, http.MethodDelete, "/api/me/recommendations/dismiss/person/693134", alice.Token, nil); status != http.StatusBadRequest {
		t.Fatalf("bad media type: %d, want 400", status)
	}
}
