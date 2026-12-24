package controllers

import (
	"math"
	"sort"
	"strings"
	"time"

	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

// Episode length used when a series has no runtime yet.
const defaultEpisodeMinutes = 45

// How many titles one stats request may fill in from TMDB, so a large library
// does not fire hundreds of requests at once.
const maxEnrichPerStatsRequest = 20

type genreCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type monthCount struct {
	Month string `json:"month"` // "2026-12"
	Count int    `json:"count"`
}

// statsMonths is how far back completed_by_month reaches, current month included.
const statsMonths = 12

type userStats struct {
	TotalEntries    int            `json:"total_entries"`
	ByStatus        map[string]int `json:"by_status"`
	MoviesCompleted int            `json:"movies_completed"`
	SeriesCompleted int            `json:"series_completed"`
	EpisodesWatched int            `json:"episodes_watched"`
	WatchMinutes    int            `json:"watch_minutes"`
	WatchHours      float64        `json:"watch_hours"`
	RatedCount      int            `json:"rated_count"`
	AverageRating   float64        `json:"average_rating"` // 0 to 10
	TopGenres       []genreCount   `json:"top_genres"`
	// RatingDistribution[i] counts ratings that round up to i+1, so 7.5 lands on 8.
	RatingDistribution []int `json:"rating_distribution"`
	// Titles finished per month, oldest first. Entries without completed_at are skipped.
	CompletedByMonth []monthCount `json:"completed_by_month"`
	// Finished movies with no known runtime; left out of watch_minutes.
	MoviesMissingRuntime int `json:"movies_missing_runtime"`
	// Year is set when the figures cover only the titles finished that year.
	Year int `json:"year,omitempty"`
	// Years that have at least one finished title, newest first.
	AvailableYears []int `json:"available_years"`
}

// GetUserStats returns viewing statistics for the signed-in user.
func GetUserStats(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	var entries []models.UserList
	if err := database.DB.Preload("Movie").Where("user_id = ?", userID).Find(&entries).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to load library"})
	}

	now := time.Now()
	var stats userStats
	if y := c.QueryInt("year"); y != 0 {
		if y < 1900 || y > now.Year() {
			return c.Status(400).JSON(fiber.Map{"error": "Unknown year"})
		}
		var watches []models.EpisodeWatch
		database.DB.Where("user_media_entry_id IN (?)",
			database.DB.Model(&models.UserList{}).Select("id").Where("user_id = ?", userID)).
			Find(&watches)
		stats = computeYearStats(entries, watches, y, now.Location())
	} else {
		stats = computeStats(entries, now)
	}
	stats.AvailableYears = finishedYears(entries, now.Location())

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

func computeStats(entries []models.UserList, now time.Time) userStats {
	stats := userStats{
		ByStatus: map[string]int{
			"plan_to_watch": 0, "watching": 0, "completed": 0, "on_hold": 0, "dropped": 0,
		},
		TopGenres:          []genreCount{},
		RatingDistribution: make([]int, 10),
		CompletedByMonth:   make([]monthCount, statsMonths),
	}
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -(statsMonths - 1), 0)
	monthIndex := map[string]int{}
	for i := range stats.CompletedByMonth {
		key := first.AddDate(0, i, 0).Format("2006-01")
		stats.CompletedByMonth[i].Month = key
		monthIndex[key] = i
	}
	genres := map[string]int{}
	ratingSum := 0.0

	for _, e := range entries {
		stats.TotalEntries++
		stats.ByStatus[e.Status]++

		if e.Rating > 0 {
			stats.RatedCount++
			ratingSum += e.Rating
			bucket := int(math.Ceil(e.Rating)) - 1
			stats.RatingDistribution[min(max(bucket, 0), 9)]++
		}

		if e.Status == "completed" && e.CompletedAt != nil {
			if i, ok := monthIndex[e.CompletedAt.In(now.Location()).Format("2006-01")]; ok {
				stats.CompletedByMonth[i].Count++
			}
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

		// Top genres come from what was watched, not from the plan-to-watch list.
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

// computeYearStats covers one calendar year: movies finished in it, and series
// episodes dated in it by episode_watches. A series with no episode history at
// all (progress logged before history existed) counts in full in the year it
// was completed.
func computeYearStats(entries []models.UserList, watches []models.EpisodeWatch, year int, loc *time.Location) userStats {
	inYear := map[uint]int{}
	tracked := map[uint]bool{}
	for _, w := range watches {
		tracked[w.UserMediaEntryID] = true
		if w.WatchedAt.In(loc).Year() == year {
			inYear[w.UserMediaEntryID]++
		}
	}

	var picked []models.UserList
	for _, e := range entries {
		finished := e.Status == "completed" && e.CompletedAt != nil && e.CompletedAt.In(loc).Year() == year
		if e.Movie.MediaType != "tv" {
			if finished {
				picked = append(picked, e)
			}
			continue
		}
		if !tracked[e.ID] {
			if finished {
				picked = append(picked, e)
			}
			continue
		}
		if inYear[e.ID] == 0 && !finished {
			continue
		}
		e.EpisodesWatched = inYear[e.ID]
		e.TotalEpisodes = 0
		if !finished {
			e.Status = "watching"
		}
		picked = append(picked, e)
	}

	stats := computeStats(picked, time.Date(year, time.December, 1, 0, 0, 0, 0, loc))
	stats.Year = year
	return stats
}

func finishedYears(entries []models.UserList, loc *time.Location) []int {
	seen := map[int]bool{}
	years := []int{}
	for _, e := range entries {
		if e.Status == "completed" && e.CompletedAt != nil {
			if y := e.CompletedAt.In(loc).Year(); !seen[y] {
				seen[y] = true
				years = append(years, y)
			}
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	return years
}
