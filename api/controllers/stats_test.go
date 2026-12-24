package controllers

import (
	"testing"
	"time"

	"cinelog-api/models"
)

func TestStatsRatingBucketsAndOldMonths(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	at := func(y int, m time.Month) *time.Time { d := time.Date(y, m, 10, 0, 0, 0, 0, time.UTC); return &d }
	entries := []models.UserList{
		{Status: "completed", Rating: 7.5, CompletedAt: at(2026, 12)},
		{Status: "completed", Rating: 0.5, CompletedAt: at(2026, 1)},
		{Status: "completed", Rating: 10, CompletedAt: at(2025, 12)}, // older than 12 months
		{Status: "watching", Rating: 3, CompletedAt: at(2026, 12)},   // not finished
	}
	st := computeStats(entries, now)
	if st.RatingDistribution[7] != 1 || st.RatingDistribution[0] != 1 || st.RatingDistribution[9] != 1 || st.RatingDistribution[2] != 1 {
		t.Errorf("rating_distribution = %v", st.RatingDistribution)
	}
	if st.CompletedByMonth[0].Month != "2026-01" || st.CompletedByMonth[0].Count != 1 {
		t.Errorf("first month = %+v, want 2026-01 with 1", st.CompletedByMonth[0])
	}
	if st.CompletedByMonth[11].Count != 1 {
		t.Errorf("December = %+v, want 1", st.CompletedByMonth[11])
	}
}

func TestYearStatsCountOnlyTitlesFinishedThatYear(t *testing.T) {
	at := func(y int, m time.Month) *time.Time { d := time.Date(y, m, 10, 0, 0, 0, 0, time.UTC); return &d }
	movie := models.Movie{MediaType: "movie", Runtime: 120, Genres: "Drama"}
	series := models.Movie{MediaType: "tv", Runtime: 50, Genres: "Comedy"}
	entries := []models.UserList{
		{Status: "completed", Rating: 9, CompletedAt: at(2025, 3), Movie: movie},
		{Status: "completed", Rating: 6, CompletedAt: at(2025, 11), Movie: series, EpisodesWatched: 10},
		{Status: "completed", Rating: 8, CompletedAt: at(2026, 2), Movie: movie},
		{Status: "watching", EpisodesWatched: 30, Movie: series},
	}
	st := computeYearStats(entries, nil, 2025, time.UTC)
	if st.Year != 2025 || st.MoviesCompleted != 1 || st.SeriesCompleted != 1 || st.EpisodesWatched != 10 {
		t.Fatalf("2025: %+v", st)
	}
	if st.WatchMinutes != 120+10*50 || st.AverageRating != 7.5 {
		t.Errorf("2025 minutes=%d average=%v", st.WatchMinutes, st.AverageRating)
	}
	if st.CompletedByMonth[0].Month != "2025-01" || st.CompletedByMonth[2].Count != 1 || st.CompletedByMonth[10].Count != 1 {
		t.Errorf("2025 months = %+v", st.CompletedByMonth)
	}
	if got := finishedYears(entries, time.UTC); len(got) != 2 || got[0] != 2026 || got[1] != 2025 {
		t.Errorf("finished years = %v, want [2026 2025]", got)
	}
}

func TestYearStatsUseEpisodeHistory(t *testing.T) {
	at := func(y int, m time.Month) time.Time { return time.Date(y, m, 10, 0, 0, 0, 0, time.UTC) }
	done := at(2026, 3)
	series := models.Movie{MediaType: "tv", Runtime: 30}
	entries := []models.UserList{
		// Started in 2025, finished in March 2026: 4 episodes in 2025, 2 in 2026.
		{ID: 1, Status: "completed", CompletedAt: &done, EpisodesWatched: 6, TotalEpisodes: 6, Movie: series},
		// Still running, 3 episodes in 2026.
		{ID: 2, Status: "watching", EpisodesWatched: 3, Movie: series},
	}
	var watches []models.EpisodeWatch
	for i := 1; i <= 6; i++ {
		when := at(2025, 11)
		if i > 4 {
			when = at(2026, 2)
		}
		watches = append(watches, models.EpisodeWatch{UserMediaEntryID: 1, EpisodeIndex: i, WatchedAt: when})
	}
	for i := 1; i <= 3; i++ {
		watches = append(watches, models.EpisodeWatch{UserMediaEntryID: 2, EpisodeIndex: i, WatchedAt: at(2026, 5)})
	}

	st := computeYearStats(entries, watches, 2026, time.UTC)
	if st.EpisodesWatched != 5 || st.SeriesCompleted != 1 || st.WatchMinutes != 5*30 {
		t.Errorf("2026: episodes=%d series=%d minutes=%d, want 5, 1, 150", st.EpisodesWatched, st.SeriesCompleted, st.WatchMinutes)
	}
	st = computeYearStats(entries, watches, 2025, time.UTC)
	if st.EpisodesWatched != 4 || st.SeriesCompleted != 0 {
		t.Errorf("2025: episodes=%d series=%d, want 4 and 0", st.EpisodesWatched, st.SeriesCompleted)
	}
}

func TestStreaks(t *testing.T) {
	now := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	set := func(ds ...string) map[string]bool {
		m := map[string]bool{}
		for _, d := range ds {
			m[d] = true
		}
		return m
	}
	cases := []struct {
		name             string
		days             map[string]bool
		current, longest int
	}{
		{"empty", set(), 0, 0},
		{"ends today", set("2026-12-22", "2026-12-23", "2026-12-24"), 3, 3},
		{"ends yesterday", set("2026-12-22", "2026-12-23"), 2, 2},
		{"broken", set("2026-12-20", "2026-12-21", "2026-12-22", "2026-12-24"), 1, 3},
		{"over a month end", set("2026-11-30", "2026-12-01"), 0, 2},
	}
	for _, c := range cases {
		if cur, long := streaks(c.days, now); cur != c.current || long != c.longest {
			t.Errorf("%s: got %d/%d, want %d/%d", c.name, cur, long, c.current, c.longest)
		}
	}
}

func TestHighlightsFor(t *testing.T) {
	at := func(m time.Month, d int) *time.Time { v := time.Date(2026, m, d, 10, 0, 0, 0, time.UTC); return &v }
	entry := func(title string, rating float64, done *time.Time) models.UserList {
		return models.UserList{Status: "completed", Rating: rating, CompletedAt: done, Movie: models.Media{Title: title, MediaType: "movie"}}
	}
	entries := []models.UserList{
		entry("Arrival", 9, at(3, 2)),
		entry("Dune", 8, at(1, 5)),
		entry("Unrated", 0, at(12, 20)),
		entry("Last year", 10, func() *time.Time { v := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC); return &v }()),
		{Status: "watching", Movie: models.Media{Title: "In progress"}},
	}
	days := map[string]bool{"2026-01-05": true, "2026-01-06": true, "2026-01-07": true, "2026-03-02": true, "2025-12-31": true}
	h := highlightsFor(entries, days, 2026, time.UTC)
	if h.ActiveDays != 4 || h.LongestStreak != 3 {
		t.Errorf("days %d streak %d", h.ActiveDays, h.LongestStreak)
	}
	if h.First.Title != "Dune" || h.Last.Title != "Unrated" {
		t.Errorf("first %s last %s", h.First.Title, h.Last.Title)
	}
	if len(h.TopRated) != 2 || h.TopRated[0].Title != "Arrival" {
		t.Errorf("top rated %+v", h.TopRated)
	}
}
