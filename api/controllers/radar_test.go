package controllers

import (
	"testing"

	"cinelog-api/database"
	"cinelog-api/models"
)

func TestSyncSeriesAirDatesStoresWhatTMDBAnswers(t *testing.T) {
	setupTestDB(t)
	fakeTMDBRoutes(t, map[string]string{
		"/3/tv/95396": `{"id":95396,"status":"Returning Series","number_of_seasons":2,"number_of_episodes":19,
			"next_episode_to_air":{"air_date":"2027-01-16","name":"Hello, Ms. Cobel"}}`,
		"/3/tv/1396": `{"id":1396,"status":"Ended","number_of_seasons":5,"number_of_episodes":62}`,
	})

	severance := models.Media{TMDBID: 95396, MediaType: "tv", Title: "Severance"}
	breakingBad := models.Media{TMDBID: 1396, MediaType: "tv", Title: "Breaking Bad", NextAirDate: "2013-09-29"}
	unknown := models.Media{TMDBID: 1, MediaType: "tv", Title: "Gone from TMDB"}
	for _, m := range []*models.Media{&severance, &breakingBad, &unknown} {
		database.DB.Create(m)
	}

	if checked := syncSeriesAirDates([]models.Movie{severance, breakingBad, unknown}); checked != 2 {
		t.Fatalf("checked %d series, want 2", checked)
	}

	database.DB.First(&severance, severance.ID)
	if severance.NextAirDate != "2027-01-16" || severance.NextEpisodeName != "Hello, Ms. Cobel" || severance.TotalEpisodes != 19 {
		t.Fatalf("severance = %q %q %d", severance.NextAirDate, severance.NextEpisodeName, severance.TotalEpisodes)
	}
	database.DB.First(&breakingBad, breakingBad.ID)
	if breakingBad.NextAirDate != "" || breakingBad.MediaStatus != "Ended" || breakingBad.TotalSeasons != 5 {
		t.Fatalf("an ended series keeps an old air date: %q %q %d", breakingBad.NextAirDate, breakingBad.MediaStatus, breakingBad.TotalSeasons)
	}
	if syncSeriesAirDates(nil) != 0 {
		t.Fatal("no series should check nothing")
	}
}
