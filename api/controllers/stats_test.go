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
