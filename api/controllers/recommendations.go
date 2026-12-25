package controllers

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm/clause"
)

const (
	recommendationSeeds = 5
	recommendationLimit = 20
	recommendationTTL   = 24 * time.Hour
)

type recommendation struct {
	models.TMDBMedia
	Because []string `json:"because"`
	hits    int
}

// tmdbRecommendations reads TMDB's "people who liked this also liked" list for a title.
func tmdbRecommendations(mediaType string, tmdbID int) ([]models.TMDBMedia, error) {
	key := fmt.Sprintf("recommendations:%s:%d", mediaType, tmdbID)
	if cached, ok := getFromCache(key); ok {
		return cached.([]models.TMDBMedia), nil
	}
	var res models.TMDBResponse
	if err := tmdbGetRetry(fmt.Sprintf("/%s/%d/recommendations", mediaType, tmdbID), nil, &res); err != nil {
		return nil, err
	}
	items := sanitizeTMDBResults(res.Results, mediaType)
	saveToCache(key, items, recommendationTTL)
	return items, nil
}

// rankRecommendations merges the lists of several seed titles. A title suggested
// by more seeds ranks higher; ties go to the better TMDB score. Titles already in
// the library are left out.
func rankRecommendations(seeds []models.Media, lists [][]models.TMDBMedia, owned map[string]bool) []recommendation {
	byKey := map[string]*recommendation{}
	var order []string
	for i, list := range lists {
		for _, item := range list {
			key := fmt.Sprintf("%s:%d", item.MediaType, item.ID)
			if owned[key] || item.PosterPath == "" {
				continue
			}
			rec, ok := byKey[key]
			if !ok {
				rec = &recommendation{TMDBMedia: item}
				byKey[key] = rec
				order = append(order, key)
			}
			rec.hits++
			rec.Because = append(rec.Because, seeds[i].Title)
		}
	}
	out := make([]recommendation, 0, len(order))
	for _, key := range order {
		out = append(out, *byKey[key])
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].hits != out[j].hits {
			return out[i].hits > out[j].hits
		}
		return out[i].VoteAverage > out[j].VoteAverage
	})
	if len(out) > recommendationLimit {
		out = out[:recommendationLimit]
	}
	return out
}

// GetRecommendations suggests titles from TMDB based on the user's best-rated and
// favorite titles, most recently updated first.
func GetRecommendations(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	var entries []models.UserMediaEntry
	database.DB.Preload("Movie").Where("user_id = ?", userID).Order("updated_at desc").Find(&entries)

	// Titles in the library and titles the user dismissed are never suggested.
	owned := map[string]bool{}
	var dismissed []models.Dismissal
	database.DB.Where("user_id = ?", userID).Find(&dismissed)
	for _, d := range dismissed {
		owned[fmt.Sprintf("%s:%d", d.MediaType, d.TMDBID)] = true
	}
	var seeds []models.Media
	for _, e := range entries {
		owned[fmt.Sprintf("%s:%d", e.Movie.MediaType, e.Movie.TMDBID)] = true
		if len(seeds) < recommendationSeeds && (e.Rating >= 8 || e.Favorite) {
			seeds = append(seeds, e.Movie)
		}
	}
	if len(seeds) == 0 {
		return c.JSON(fiber.Map{"success": true, "data": []recommendation{}, "seeds": []string{}})
	}

	lists := make([][]models.TMDBMedia, len(seeds))
	var wg sync.WaitGroup
	for i, seed := range seeds {
		wg.Add(1)
		go func(i int, seed models.Media) {
			defer wg.Done()
			lists[i], _ = tmdbRecommendations(seed.MediaType, seed.TMDBID)
		}(i, seed)
	}
	wg.Wait()

	names := make([]string, len(seeds))
	for i, s := range seeds {
		names[i] = s.Title
	}
	return c.JSON(fiber.Map{"success": true, "data": rankRecommendations(seeds, lists, owned), "seeds": names})
}

// DismissRecommendation keeps a title out of the user's recommendations.
func DismissRecommendation(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	var input struct {
		TMDBID    int    `json:"tmdb_id"`
		MediaType string `json:"media_type"`
	}
	if err := c.BodyParser(&input); err != nil || input.TMDBID <= 0 || (input.MediaType != "movie" && input.MediaType != "tv") {
		return c.Status(400).JSON(fiber.Map{"error": "A title needs tmdb_id and media_type"})
	}
	row := models.Dismissal{UserID: userID, TMDBID: input.TMDBID, MediaType: input.MediaType}
	if err := database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not save that"})
	}
	return c.JSON(fiber.Map{"success": true})
}

// UndoDismissRecommendation lets a dismissed title be suggested again.
func UndoDismissRecommendation(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	tmdbID, err := strconv.Atoi(c.Params("tmdbId"))
	mediaType := c.Params("mediaType")
	if err != nil || tmdbID <= 0 || (mediaType != "movie" && mediaType != "tv") {
		return c.Status(400).JSON(fiber.Map{"error": "A title needs tmdb_id and media_type"})
	}
	if err := database.DB.Where("user_id = ? AND tmdb_id = ? AND media_type = ?", userID, tmdbID, mediaType).Delete(&models.Dismissal{}).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not save that"})
	}
	return c.JSON(fiber.Map{"success": true})
}
