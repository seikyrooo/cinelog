package controllers

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"cinelog-api/models"
)

func TestRankSearchResults(t *testing.T) {
	m := func(title, date string, votes int, pop float64) models.TMDBMedia {
		return models.TMDBMedia{Title: title, ReleaseDate: date, VoteCount: votes, Popularity: pop, MediaType: "movie"}
	}
	items := []models.TMDBMedia{
		m("Dune: The Making Of", "2021-10-01", 4, 1),
		m("Dune", "1984-12-14", 3200, 40),
		m("Children of Dune", "2003-03-16", 300, 12),
		m("Dune", "2021-09-15", 13000, 120),
		m("Dune", "2016-01-01", 2, 0.5),
		m("Dune: Part Two", "2024-02-27", 7000, 300),
	}
	titles := func(xs []models.TMDBMedia) []string {
		var out []string
		for _, x := range xs {
			out = append(out, x.Title+" "+x.ReleaseDate[:4])
		}
		return out
	}

	rankSearchResults(items, "dune", "relevant")
	got := titles(items)
	want := []string{"Dune 2021", "Dune 1984", "Dune: Part Two 2024", "Dune 2016"}
	for i, w := range want {
		if got[i] != w {
			t.Fatalf("relevant order %v, want it to start with %v", got, want)
		}
	}

	rankSearchResults(items, "dune", "newest")
	if items[0].Title != "Dune: Part Two" {
		t.Errorf("newest first: %v", titles(items))
	}
	rankSearchResults(items, "dune", "popular")
	if items[0].ReleaseDate != "2021-09-15" {
		t.Errorf("popular first: %v", titles(items))
	}
}

func TestTitleMatch(t *testing.T) {
	cases := map[[2]string]float64{
		{"Spider-Man: No Way Home", "spider man"}: 2,
		{"The Dark Knight", "dark knight"}:        1,
		{"Amélie", "amélie"}:                      3,
		{"Arrival", "dune"}:                       0,
	}
	for in, want := range cases {
		if got := titleMatch(in[0], in[1]); got != want {
			t.Errorf("titleMatch(%q, %q) = %v, want %v", in[0], in[1], got, want)
		}
	}
}

func TestSearchTMDBKeepsCompleteAnswers(t *testing.T) {
	resetCache()
	t.Cleanup(resetCache)
	var calls atomic.Int32
	fail := atomic.Bool{}
	original := tmdbHttpClient.Transport
	tmdbHttpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		if fail.Load() && r.URL.Query().Get("page") == "2" {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		body := `{"results":[{"id":438631,"media_type":"movie","title":"Dune","release_date":"2021-09-15","vote_count":9000}]}`
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	t.Cleanup(func() { tmdbHttpClient.Transport = original })

	first := searchTMDB("/search/multi", "all", "Dune")
	again := searchTMDB("/search/multi", "all", "dune")
	if len(first) != 1 || len(again) != 1 || calls.Load() != 2 {
		t.Fatalf("got %d and %d results after %d TMDB calls, want 1, 1 and 2", len(first), len(again), calls.Load())
	}

	fail.Store(true)
	searchTMDB("/search/multi", "all", "arrival")
	searchTMDB("/search/multi", "all", "arrival")
	if calls.Load() != 6 {
		t.Fatalf("a half-failed answer was cached: %d TMDB calls, want 6", calls.Load())
	}
}
