package controllers

import (
	"math"
	"sort"
	"strings"

	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

// Durasi episode yang dipakai kalau runtime series belum diketahui.
const defaultEpisodeMinutes = 45

// Batas media yang dilengkapi dari TMDB per request stats, supaya library besar
// tidak memicu ratusan request sekaligus.
const maxEnrichPerStatsRequest = 20

type genreCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type userStats struct {
	TotalEntries    int            `json:"total_entries"`
	ByStatus        map[string]int `json:"by_status"`
	MoviesCompleted int            `json:"movies_completed"`
	SeriesCompleted int            `json:"series_completed"`
	EpisodesWatched int            `json:"episodes_watched"`
	WatchMinutes    int            `json:"watch_minutes"`
	WatchHours      float64        `json:"watch_hours"`
	RatedCount      int            `json:"rated_count"`
	AverageRating   float64        `json:"average_rating"` // skala 0-10
	TopGenres       []genreCount   `json:"top_genres"`
	// Film selesai yang durasinya belum diketahui; tidak ikut dihitung di watch_minutes.
	MoviesMissingRuntime int `json:"movies_missing_runtime"`
}

// GetUserStats menghitung statistik tontonan user yang sedang login.
func GetUserStats(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	var entries []models.UserList
	if err := database.DB.Preload("Movie").Where("user_id = ?", userID).Find(&entries).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to load library"})
	}

	stats := computeStats(entries)

	queued := 0
	for _, e := range entries {
		if queued == maxEnrichPerStatsRequest {
			break
		}
		if e.Movie.ID != 0 && (e.Movie.Runtime == 0 || e.Movie.Genres == "") {
			enrichMediaAsync(e.Movie.ID)
			queued++
		}
	}

	return c.JSON(fiber.Map{"success": true, "data": stats})
}

func computeStats(entries []models.UserList) userStats {
	stats := userStats{
		ByStatus: map[string]int{
			"plan_to_watch": 0, "watching": 0, "completed": 0, "on_hold": 0, "dropped": 0,
		},
		TopGenres: []genreCount{},
	}
	genres := map[string]int{}
	ratingSum := 0.0

	for _, e := range entries {
		stats.TotalEntries++
		stats.ByStatus[e.Status]++

		if e.Rating > 0 {
			stats.RatedCount++
			ratingSum += e.Rating
		}

		isSeries := e.Movie.MediaType == "tv"
		switch {
		case !isSeries && e.Status == "completed":
			stats.MoviesCompleted++
			if e.Movie.Runtime > 0 {
				stats.WatchMinutes += e.Movie.Runtime
			} else {
				stats.MoviesMissingRuntime++
			}
		case isSeries:
			episodes := e.EpisodesWatched
			if e.Status == "completed" {
				stats.SeriesCompleted++
				if episodes == 0 {
					episodes = e.TotalEpisodes
				}
			}
			perEpisode := e.Movie.Runtime
			if perEpisode == 0 {
				perEpisode = defaultEpisodeMinutes
			}
			stats.EpisodesWatched += episodes
			stats.WatchMinutes += episodes * perEpisode
		}

		// Genre favorit dihitung dari yang benar-benar ditonton, bukan rencana tonton.
		if e.Status == "completed" || e.Status == "watching" {
			for _, g := range strings.Split(e.Movie.Genres, ",") {
				if g = strings.TrimSpace(g); g != "" {
					genres[g]++
				}
			}
		}
	}

	if stats.RatedCount > 0 {
		stats.AverageRating = math.Round(ratingSum/float64(stats.RatedCount)*10) / 10
	}
	stats.WatchHours = math.Round(float64(stats.WatchMinutes)/60*10) / 10

	for name, n := range genres {
		stats.TopGenres = append(stats.TopGenres, genreCount{Name: name, Count: n})
	}
	sort.Slice(stats.TopGenres, func(i, j int) bool {
		a, b := stats.TopGenres[i], stats.TopGenres[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		return a.Name < b.Name
	})
	if len(stats.TopGenres) > 3 {
		stats.TopGenres = stats.TopGenres[:3]
	}
	return stats
}
