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
	st := computeYearStats(entries, 2025, time.UTC)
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
