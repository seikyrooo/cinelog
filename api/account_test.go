package main

import (
	"fmt"
	"net/http"
	"testing"

	"cinelog-api/database"
	"cinelog-api/models"
)

func TestChangePasswordEndsOtherSessions(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	phone := alice.Token

	change := func(token, current, next string) (int, map[string]any) {
		return call(t, app, http.MethodPut, "/api/me/password", token, map[string]string{"current_password": current, "new_password": next})
	}
	if status, _ := change(alice.Token, "wrong-password", "a-new-password"); status != http.StatusForbidden {
		t.Fatalf("wrong current password: got %d, want 403", status)
	}
	if status, _ := change(alice.Token, "password-alice", "short"); status != http.StatusBadRequest {
		t.Fatalf("short new password: got %d, want 400", status)
	}
	status, body := change(alice.Token, "password-alice", "a-new-password")
	if status != http.StatusOK {
		t.Fatalf("change password: %d %v", status, body)
	}
	fresh := body["token"].(string)

	if status, _ := call(t, app, http.MethodGet, "/api/me", phone, nil); status != http.StatusUnauthorized {
		t.Errorf("token from before the change: got %d, want 401", status)
	}
	if status, _ := call(t, app, http.MethodGet, "/api/me", fresh, nil); status != http.StatusOK {
		t.Errorf("token returned by the change: got %d, want 200", status)
	}
	login := func(password string) int {
		status, _ := call(t, app, http.MethodPost, "/api/auth/login", "", map[string]string{"email": "alice@example.com", "password": password})
		return status
	}
	if got := login("password-alice"); got != http.StatusUnauthorized {
		t.Errorf("login with the old password: got %d, want 401", got)
	}
	if got := login("a-new-password"); got != http.StatusOK {
		t.Errorf("login with the new password: got %d, want 200", got)
	}
}

func TestRefreshGivesAWorkingToken(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	status, body := call(t, app, http.MethodPost, "/api/auth/refresh", alice.Token, nil)
	if status != http.StatusOK {
		t.Fatalf("refresh: %d %v", status, body)
	}
	if status, _ := call(t, app, http.MethodGet, "/api/me", body["token"].(string), nil); status != http.StatusOK {
		t.Errorf("refreshed token: got %d, want 200", status)
	}
	if status, _ := call(t, app, http.MethodPost, "/api/auth/refresh", "", nil); status != http.StatusUnauthorized {
		t.Errorf("refresh without a token: got %d, want 401", status)
	}
}

func TestDeleteAccountRemovesEverythingTiedToIt(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	bob := registerAndLogin(t, app, "bob")

	aliceEntry := addEntry(t, alice.ID, 700, "tv", "watching")
	bobEntry := addEntry(t, bob.ID, 701, "movie", "completed")
	database.DB.Create(&models.UserTVProgress{UserMediaEntryID: aliceEntry.ID, EpisodesWatched: 3})

	post := func(u testUser, path string, body any) {
		if status, out := call(t, app, http.MethodPost, path, u.Token, body); status >= 300 {
			t.Fatalf("POST %s: %d %v", path, status, out)
		}
	}
	post(bob, fmt.Sprintf("/api/me/follow/%d", alice.ID), nil)
	post(alice, fmt.Sprintf("/api/me/follow/%d", bob.ID), nil)
	post(bob, fmt.Sprintf("/api/me/activity/%d/like", aliceEntry.ID), nil)
	post(bob, fmt.Sprintf("/api/me/activity/%d/comments", aliceEntry.ID), map[string]string{"content": "good one"})
	post(alice, fmt.Sprintf("/api/me/activity/%d/like", bobEntry.ID), nil)
	post(alice, fmt.Sprintf("/api/me/activity/%d/comments", bobEntry.ID), map[string]string{"content": "agreed"})

	if status, _ := call(t, app, http.MethodDelete, "/api/me", alice.Token, map[string]string{"password": "nope"}); status != http.StatusForbidden {
		t.Fatalf("delete with the wrong password: got %d, want 403", status)
	}
	if status, body := call(t, app, http.MethodDelete, "/api/me", alice.Token, map[string]string{"password": "password-alice"}); status != http.StatusOK {
		t.Fatalf("delete account: %d %v", status, body)
	}

	count := func(model any, where string, args ...any) int64 {
		var n int64
		database.DB.Model(model).Where(where, args...).Count(&n)
		return n
	}
	checks := []struct {
		name string
		n    int64
	}{
		{"user", count(&models.User{}, "id = ?", alice.ID)},
		{"entries", count(&models.UserMediaEntry{}, "user_id = ?", alice.ID)},
		{"tv progress", count(&models.UserTVProgress{}, "user_media_entry_id = ?", aliceEntry.ID)},
		{"follows", count(&models.UserFollow{}, "follower_user_id = ? OR following_user_id = ?", alice.ID, alice.ID)},
		{"likes", count(&models.ActivityLike{}, "user_id = ? OR user_media_entry_id = ?", alice.ID, aliceEntry.ID)},
		{"comments", count(&models.ActivityComment{}, "user_id = ? OR user_media_entry_id = ?", alice.ID, aliceEntry.ID)},
		{"notifications", count(&models.Notification{}, "recipient_user_id = ? OR actor_user_id = ?", alice.ID, alice.ID)},
	}
	for _, c := range checks {
		if c.n != 0 {
			t.Errorf("%s left after delete: %d", c.name, c.n)
		}
	}
	if n := count(&models.UserMediaEntry{}, "user_id = ?", bob.ID); n != 1 {
		t.Errorf("bob's entries: got %d, want 1", n)
	}
	if status, _ := call(t, app, http.MethodGet, "/api/me", alice.Token, nil); status != http.StatusUnauthorized {
		t.Errorf("token of the deleted account: got %d, want 401", status)
	}
}

func TestFollowNotifiesOnceUntilRead(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	registerAndLogin(t, app, "bob")

	for _, method := range []string{http.MethodPost, http.MethodDelete, http.MethodPost} {
		if status, body := call(t, app, method, "/api/me/follow/bob", alice.Token, nil); status != http.StatusOK {
			t.Fatalf("%s follow: %d %v", method, status, body)
		}
	}

	var notes []models.Notification
	database.DB.Where("type = ?", "follow").Find(&notes)
	if len(notes) != 1 || notes[0].Message != "@alice started following you" {
		t.Fatalf("follow notifications = %+v, want one from alice", notes)
	}
}

func TestEpisodeHistoryFollowsProgress(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")

	status, body := call(t, app, http.MethodPost, "/api/me/library", alice.Token, map[string]any{
		"tmdb_id": 1399, "media_type": "tv", "title": "Game of Thrones", "status": "watching",
		"episodes_watched": 2, "total_episodes": 73,
	})
	if status != http.StatusOK && status != http.StatusCreated {
		t.Fatalf("add: %d %v", status, body)
	}
	var entry models.UserMediaEntry
	database.DB.Where("user_id = ?", alice.ID).First(&entry)

	history := func() []int {
		var idx []int
		database.DB.Model(&models.EpisodeWatch{}).Where("user_media_entry_id = ?", entry.ID).Order("episode_index").Pluck("episode_index", &idx)
		return idx
	}
	setTo := func(n int) {
		path := fmt.Sprintf("/api/me/library/%d/set-progress", entry.ID)
		if status, body := call(t, app, http.MethodPut, path, alice.Token, map[string]int{"episodes_watched": n}); status != http.StatusOK {
			t.Fatalf("set progress %d: %d %v", n, status, body)
		}
	}

	if got := history(); len(got) != 0 {
		t.Fatalf("episodes logged when the title was added have no date, got %v", got)
	}
	setTo(5)
	if got := history(); fmt.Sprint(got) != "[3 4 5]" {
		t.Fatalf("after 2 -> 5: %v, want [3 4 5]", got)
	}
	setTo(3)
	if got := history(); fmt.Sprint(got) != "[3]" {
		t.Fatalf("after 5 -> 3: %v, want [3]", got)
	}
}

func TestPeopleListsCountAndFollowState(t *testing.T) {
	app := newTestApp(t)
	alice := registerAndLogin(t, app, "alice")
	bob := registerAndLogin(t, app, "bob")
	registerAndLogin(t, app, "carol")
	for _, f := range []struct {
		who    testUser
		target string
	}{{alice, "bob"}, {alice, "carol"}, {bob, "carol"}} {
		if status, body := call(t, app, http.MethodPost, "/api/me/follow/"+f.target, f.who.Token, nil); status != http.StatusOK {
			t.Fatalf("follow %s: %d %v", f.target, status, body)
		}
	}

	byName := func(body map[string]any) map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, row := range body["data"].([]any) {
			u := row.(map[string]any)
			out[u["username"].(string)] = u
		}
		return out
	}

	_, body := call(t, app, http.MethodGet, "/api/users/search", alice.Token, nil)
	people := byName(body)
	if c := people["carol"]; c["followers_count"] != float64(2) || c["following_count"] != float64(0) || c["is_following"] != true {
		t.Fatalf("carol in search = %v, want 2 followers, followed by alice", c)
	}
	if a := people["alice"]; a["following_count"] != float64(2) || a["is_self"] != true || a["is_following"] != false {
		t.Fatalf("alice in search = %v, want herself following two", a)
	}

	_, body = call(t, app, http.MethodGet, "/api/users/carol/followers", bob.Token, nil)
	followers := byName(body)
	if len(followers) != 2 || followers["alice"]["is_following"] != false || followers["bob"]["is_self"] != true {
		t.Fatalf("carol's followers seen by bob = %v", followers)
	}

	_, body = call(t, app, http.MethodGet, "/api/users/alice/following", bob.Token, nil)
	following := byName(body)
	if following["carol"]["is_following"] != true || following["bob"]["is_self"] != true {
		t.Fatalf("alice's following seen by bob = %v", following)
	}
}
