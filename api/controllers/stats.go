package controllers

import (
	"math"
	"sort"
	"strconv"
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
	// Movies watched again (in Year, when set); their runtime is in watch_minutes.
	Rewatches int `json:"rewatches"`
	// Days in a row with something watched: the run up to today (or yesterday)
	// and the longest run. Both cover all time.
	CurrentStreak int `json:"current_streak"`
	LongestStreak int `json:"longest_streak"`
	// Highlights is set with Year, for the year in review.
	Highlights *yearHighlights `json:"highlights,omitempty"`
}

type highlightTitle struct {
	TMDBID     int        `json:"tmdb_id"`
	MediaType  string     `json:"media_type"`
	Title      string     `json:"title"`
	PosterPath string     `json:"poster_path"`
	Rating     float64    `json:"rating"`
	FinishedAt *time.Time `json:"finished_at"`
}

type yearHighlights struct {
	ActiveDays    int              `json:"active_days"`
	LongestStreak int              `json:"longest_streak"`
	TopRated      []highlightTitle `json:"top_rated"`
	First         *highlightTitle  `json:"first"`
	Last          *highlightTitle  `json:"last"`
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

	// Activity days come from ticked episodes, finished titles and rewatches.
	entryIDs := database.DB.Model(&models.UserList{}).Select("id").Where("user_id = ?", userID)
	var watchTimes []time.Time
	database.DB.Model(&models.EpisodeWatch{}).Where("user_media_entry_id IN (?)", entryIDs).Pluck("watched_at", &watchTimes)
	var rewatches []models.Rewatch
	database.DB.Where("user_media_entry_id IN (?)", entryIDs).Find(&rewatches)

	byEntry := make(map[uint]models.UserList, len(entries))
	days := map[string]bool{}
	for _, e := range entries {
		byEntry[e.ID] = e
		if e.Status == "completed" && e.CompletedAt != nil {
			days[e.CompletedAt.In(now.Location()).Format("2006-01-02")] = true
		}
	}
	for _, at := range watchTimes {
		days[at.In(now.Location()).Format("2006-01-02")] = true
	}
	for _, r := range rewatches {
		at := r.WatchedAt.In(now.Location())
		days[at.Format("2006-01-02")] = true
		if stats.Year != 0 && at.Year() != stats.Year {
			continue
		}
		stats.Rewatches++
		stats.WatchMinutes += byEntry[r.UserMediaEntryID].Movie.Runtime
	}
	stats.WatchHours = math.Round(float64(stats.WatchMinutes)/60*10) / 10
	stats.CurrentStreak, stats.LongestStreak = streaks(days, now)
	if stats.Year != 0 {
		stats.Highlights = highlightsFor(entries, days, stats.Year, now.Location())
	}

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

// streaks measures runs of consecutive days in a set of "2006-01-02" dates.
// The current run may end yesterday, so a day without anything yet does not
// break it before the day is over.
func streaks(days map[string]bool, now time.Time) (current, longest int) {
	dates := make([]time.Time, 0, len(days))
	for d := range days {
		if t, err := time.ParseInLocation("2006-01-02", d, now.Location()); err == nil {
			dates = append(dates, t)
		}
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
	run := 0
	for i, d := range dates {
		if i > 0 && dates[i-1].AddDate(0, 0, 1).Equal(d) {
			run++
		} else {
			run = 1
		}
		if run > longest {
			longest = run
		}
	}

	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if !days[day.Format("2006-01-02")] {
		day = day.AddDate(0, 0, -1)
	}
	for days[day.Format("2006-01-02")] {
		current++
		day = day.AddDate(0, 0, -1)
	}
	return current, longest
}

// highlightsFor picks what a year in review shows: the days with something
// watched, the longest run of them, the best-rated titles finished that year,
// and the first and last ones finished.
func highlightsFor(entries []models.UserList, days map[string]bool, year int, loc *time.Location) *yearHighlights {
	h := &yearHighlights{TopRated: []highlightTitle{}}
	prefix := strconv.Itoa(year) + "-"
	inYear := map[string]bool{}
	for d := range days {
		if strings.HasPrefix(d, prefix) {
			inYear[d] = true
		}
	}
	h.ActiveDays = len(inYear)
	_, h.LongestStreak = streaks(inYear, time.Date(year, time.December, 31, 12, 0, 0, 0, loc))

	var finished []highlightTitle
	for _, e := range entries {
		if e.Status != "completed" || e.CompletedAt == nil || e.CompletedAt.In(loc).Year() != year {
			continue
		}
		finished = append(finished, highlightTitle{
			TMDBID: e.Movie.TMDBID, MediaType: e.Movie.MediaType, Title: e.Movie.Title,
			PosterPath: e.Movie.PosterPath, Rating: e.Rating, FinishedAt: e.CompletedAt,
		})
	}
	if len(finished) == 0 {
		return h
	}
	sort.Slice(finished, func(i, j int) bool { return finished[i].FinishedAt.Before(*finished[j].FinishedAt) })
	first, last := finished[0], finished[len(finished)-1]
	h.First, h.Last = &first, &last

	rated := make([]highlightTitle, 0, len(finished))
	for _, t := range finished {
		if t.Rating > 0 {
			rated = append(rated, t)
		}
	}
	sort.SliceStable(rated, func(i, j int) bool { return rated[i].Rating > rated[j].Rating })
	if len(rated) > 5 {
		rated = rated[:5]
	}
	h.TopRated = rated
	return h
}
