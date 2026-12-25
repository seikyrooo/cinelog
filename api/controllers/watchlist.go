package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"cinelog-api/database"
	"cinelog-api/models"
	"cinelog-api/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WatchlistInput struct {
	TMDBID             int     `json:"tmdb_id"`
	MediaType          string  `json:"media_type"` // "movie" or "tv"
	Title              string  `json:"title"`
	OriginalTitle      string  `json:"original_title"`
	Overview           string  `json:"overview"`
	PosterPath         string  `json:"poster_path"`
	BackdropPath       string  `json:"backdrop_path"`
	ReleaseDate        string  `json:"release_date"`
	FirstAirDate       string  `json:"first_air_date"`
	Genres             string  `json:"genres"`
	VoteAverage        float64 `json:"vote_average"`
	Popularity         float64 `json:"popularity"`
	Director           string  `json:"director"`
	Cast               string  `json:"cast"`
	TotalSeasons       int     `json:"total_seasons"`
	NextAirDate        string  `json:"next_air_date"`
	NextEpisodeName    string  `json:"next_episode_name"`
	MediaStatus        string  `json:"media_status"`
	Status             string  `json:"status"` // plan_to_watch, watching, completed, on_hold, dropped
	Rating             float64 `json:"rating"` // 0.0 to 10.0 scale
	Favorite           bool    `json:"favorite"`
	Notes              string  `json:"notes"`
	Review             string  `json:"review"`
	IsPublicFeed       *bool   `json:"is_public_feed"`
	VisibilityRating   string  `json:"visibility_rating"`
	VisibilityFavorite string  `json:"visibility_favorite"`
	SeasonWatched      int     `json:"season_watched"`
	EpisodesWatched    int     `json:"episodes_watched"`
	TotalEpisodes      int     `json:"total_episodes"`
}

func normalizeRating(rating float64) float64 {
	if rating < 0 {
		return 0
	}
	if rating > 10 {
		return 10
	}
	return rating
}

func normalizeStatus(status string) string {
	switch status {
	case "watching", "completed", "plan_to_watch", "on_hold", "dropped":
		return status
	case "":
		return "plan_to_watch"
	default:
		return "plan_to_watch"
	}
}

func normalizeVisibility(value string) string {
	if value == "private" {
		return "private"
	}
	return "public"
}

func deriveStatusTimestamps(status string, startedAt *time.Time, completedAt *time.Time) (*time.Time, *time.Time) {
	now := time.Now()

	if status == "watching" && startedAt == nil {
		startedAt = &now
	}

	if status == "completed" {
		if startedAt == nil {
			startedAt = &now
		}
		completedAt = &now
	}

	if status == "plan_to_watch" || status == "dropped" || status == "on_hold" {
		completedAt = nil
	}

	return startedAt, completedAt
}

func updateProgressMetadata(userList *models.UserList) {
	if userList.EpisodesWatched > 0 {
		now := time.Now()
		userList.LastWatchedAt = &now
		if userList.StartedAt == nil {
			userList.StartedAt = &now
		}
	}

	userList.StartedAt, userList.CompletedAt = deriveStatusTimestamps(userList.Status, userList.StartedAt, userList.CompletedAt)
}

func syncTVProgress(userList *models.UserList) {
	if userList.Movie.MediaType != "tv" {
		return
	}

	now := time.Now()
	progress := models.UserTVProgress{
		UserMediaEntryID: userList.ID,
		CurrentSeason:    userList.SeasonWatched,
		CurrentEpisode:   userList.EpisodesWatched,
		EpisodesWatched:  userList.EpisodesWatched,
		LastWatchedAt:    userList.LastWatchedAt,
		UpdatedAt:        now,
	}

	var existing models.UserTVProgress
	if err := database.DB.Where("user_media_entry_id = ?", userList.ID).First(&existing).Error; err != nil {
		// The first progress row is the starting point; when those episodes were
		// watched is unknown, so they get no history.
		database.DB.Create(&progress)
		return
	}
	recordEpisodeWatches(userList.ID, existing.EpisodesWatched, userList.EpisodesWatched, now)

	existing.CurrentSeason = progress.CurrentSeason
	existing.CurrentEpisode = progress.CurrentEpisode
	existing.EpisodesWatched = progress.EpisodesWatched
	existing.LastWatchedAt = progress.LastWatchedAt
	existing.UpdatedAt = now
	database.DB.Save(&existing)
}

// recordEpisodeWatches keeps episode_watches in step with a progress change from
// `from` to `to` episodes: new episodes are dated now, unmarked ones are removed.
func recordEpisodeWatches(entryID uint, from, to int, now time.Time) {
	if to < from {
		database.DB.Where("user_media_entry_id = ? AND episode_index > ?", entryID, to).Delete(&models.EpisodeWatch{})
		return
	}
	rows := make([]models.EpisodeWatch, 0, to-from)
	for i := from + 1; i <= to; i++ {
		rows = append(rows, models.EpisodeWatch{UserMediaEntryID: entryID, EpisodeIndex: i, WatchedAt: now})
	}
	if len(rows) > 0 {
		database.DB.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(rows, 200)
	}
}

// AddToWatchlist creates or updates a movie/tv item in DB & user's list
func AddToWatchlist(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	var input WatchlistInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON payload"})
	}

	if input.TMDBID == 0 || input.Title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "TMDB ID and Title are required"})
	}

	if input.MediaType == "" {
		input.MediaType = "movie"
	}
	input.Status = normalizeStatus(input.Status)
	input.Rating = normalizeRating(input.Rating)
	input.VisibilityRating = normalizeVisibility(input.VisibilityRating)
	input.VisibilityFavorite = normalizeVisibility(input.VisibilityFavorite)

	// 1. Check if media exists in database
	var movie models.Movie
	err = database.DB.Where("tmdb_id = ? AND media_type = ?", input.TMDBID, input.MediaType).First(&movie).Error
	if err != nil {
		localPoster, _ := services.DownloadTMDBImage(input.PosterPath, "posters")
		localBackdrop, _ := services.DownloadTMDBImage(input.BackdropPath, "backdrops")

		movie = models.Movie{
			TMDBID:            input.TMDBID,
			MediaType:         input.MediaType,
			Title:             input.Title,
			OriginalTitle:     input.OriginalTitle,
			Overview:          input.Overview,
			ReleaseDate:       input.ReleaseDate,
			FirstAirDate:      input.FirstAirDate,
			PosterPath:        input.PosterPath,
			BackdropPath:      input.BackdropPath,
			LocalPosterPath:   localPoster,
			LocalBackdropPath: localBackdrop,
			Genres:            input.Genres,
			VoteAverage:       input.VoteAverage,
			Popularity:        input.Popularity,
			Director:          input.Director,
			Cast:              input.Cast,
			TotalSeasons:      input.TotalSeasons,
			TotalEpisodes:     input.TotalEpisodes,
			NextAirDate:       input.NextAirDate,
			NextEpisodeName:   input.NextEpisodeName,
			MediaStatus:       input.MediaStatus,
		}

		if err := database.DB.Create(&movie).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to save media metadata to database"})
		}
		enrichMediaAsync(movie.ID)
	} else {
		if input.PosterPath != "" && (movie.PosterPath == "" || movie.PosterPath != input.PosterPath) {
			movie.PosterPath = input.PosterPath
			if localPoster, err := services.DownloadTMDBImage(input.PosterPath, "posters"); err == nil && localPoster != "" {
				movie.LocalPosterPath = localPoster
			}
		}
		if input.BackdropPath != "" && (movie.BackdropPath == "" || movie.BackdropPath != input.BackdropPath) {
			movie.BackdropPath = input.BackdropPath
			if localBackdrop, err := services.DownloadTMDBImage(input.BackdropPath, "backdrops"); err == nil && localBackdrop != "" {
				movie.LocalBackdropPath = localBackdrop
			}
		}
		if input.Title != "" {
			movie.Title = input.Title
		}
		if input.Overview != "" && movie.Overview == "" {
			movie.Overview = input.Overview
		}
		if input.ReleaseDate != "" && movie.ReleaseDate == "" {
			movie.ReleaseDate = input.ReleaseDate
		}
		if input.VoteAverage > 0 {
			movie.VoteAverage = input.VoteAverage
		}
		if input.OriginalTitle != "" {
			movie.OriginalTitle = input.OriginalTitle
		}
		if input.Director != "" {
			movie.Director = input.Director
		}
		if input.Cast != "" {
			movie.Cast = input.Cast
		}
		if input.TotalSeasons > 0 {
			movie.TotalSeasons = input.TotalSeasons
		}
		if input.TotalEpisodes > 0 {
			movie.TotalEpisodes = input.TotalEpisodes
		}
		if input.FirstAirDate != "" {
			movie.FirstAirDate = input.FirstAirDate
		}
		if input.Genres != "" {
			movie.Genres = input.Genres
		}
		if input.Popularity > 0 {
			movie.Popularity = input.Popularity
		}
		if input.NextAirDate != "" {
			movie.NextAirDate = input.NextAirDate
			movie.NextEpisodeName = input.NextEpisodeName
		}
		if input.MediaStatus != "" {
			movie.MediaStatus = input.MediaStatus
		}
		database.DB.Save(&movie)
	}

	// 2. Upsert UserList entry
	var userList models.UserList
	err = database.DB.Where("user_id = ? AND movie_id = ?", userID, movie.ID).First(&userList).Error

	seasonW := input.SeasonWatched
	if seasonW <= 0 {
		seasonW = 1
	}

	reviewText := input.Review
	if reviewText == "" {
		reviewText = input.Notes
	}
	notesText := input.Notes
	if notesText == "" {
		notesText = input.Review
	}

	statusVal := input.Status
	if (input.MediaType == "movie" || movie.MediaType == "movie") && input.Rating > 0 {
		statusVal = "completed"
	} else if input.Rating > 0 && (statusVal == "" || statusVal == "plan_to_watch") {
		statusVal = "completed"
	}
	isPubFeed := true
	if input.IsPublicFeed != nil {
		isPubFeed = *input.IsPublicFeed
	}

	if err != nil {
		userList = models.UserList{
			UserID:             userID,
			MovieID:            movie.ID,
			Status:             statusVal,
			Rating:             input.Rating,
			Favorite:           input.Favorite,
			Notes:              notesText,
			Review:             reviewText,
			IsPublicFeed:       isPubFeed,
			VisibilityRating:   input.VisibilityRating,
			VisibilityFavorite: input.VisibilityFavorite,
			SeasonWatched:      seasonW,
			EpisodesWatched:    input.EpisodesWatched,
			TotalEpisodes:      input.TotalEpisodes,
		}
		updateProgressMetadata(&userList)
		if err := database.DB.Create(&userList).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to add item to watchlist"})
		}
		// GORM leaves out a false bool on insert when the column has a default,
		// so a private entry is written in a second step.
		if !isPubFeed {
			database.DB.Model(&userList).Update("is_public_feed", false)
		}
	} else {
		userList.Status = statusVal
		userList.Rating = input.Rating
		userList.Favorite = input.Favorite
		userList.Notes = notesText
		userList.Review = reviewText
		if input.IsPublicFeed != nil {
			userList.IsPublicFeed = isPubFeed
		}
		userList.VisibilityRating = input.VisibilityRating
		userList.VisibilityFavorite = input.VisibilityFavorite
		userList.SeasonWatched = seasonW
		userList.EpisodesWatched = input.EpisodesWatched
		if input.TotalEpisodes > 0 {
			userList.TotalEpisodes = input.TotalEpisodes
		}
		updateProgressMetadata(&userList)
		database.DB.Save(&userList)
	}

	database.DB.Preload("Movie").First(&userList, userList.ID)
	syncTVProgress(&userList)

	return c.Status(200).JSON(fiber.Map{
		"message": "Saved to watchlist successfully",
		"data":    userList,
	})
}

// GetWatchlist retrieves user's watchlist with optional filters
func GetWatchlist(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	statusFilter := c.Query("status")
	favoriteFilter := c.Query("favorite")
	mediaTypeFilter := c.Query("media_type")

	query := database.DB.Model(&models.UserList{}).
		Preload("Movie").
		Where("user_lists.user_id = ?", userID)

	if statusFilter != "" && statusFilter != "all" {
		query = query.Where("user_lists.status = ?", statusFilter)
	}
	if favoriteFilter == "true" {
		query = query.Where("user_lists.favorite = ?", true)
	}

	if mediaTypeFilter != "" && mediaTypeFilter != "all" {
		query = query.Joins("JOIN movies ON movies.id = user_lists.movie_id").
			Where("movies.media_type = ?", mediaTypeFilter)
	}

	var list []models.UserList
	if err := query.Order("user_lists.updated_at desc").Find(&list).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch watchlist"})
	}

	var counts []struct {
		UserMediaEntryID uint
		N                int
	}
	database.DB.Model(&models.Rewatch{}).Select("user_media_entry_id, COUNT(*) AS n").
		Where("user_media_entry_id IN (?)", database.DB.Model(&models.UserList{}).Select("id").Where("user_id = ?", userID)).
		Group("user_media_entry_id").Scan(&counts)
	rewatches := make(map[uint]int, len(counts))
	for _, r := range counts {
		rewatches[r.UserMediaEntryID] = r.N
	}
	for i := range list {
		list[i].RewatchCount = rewatches[list[i].ID]
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    list,
	})
}

// GetLibraryItem retrieves one private library entry owned by the current user.
func GetLibraryItem(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	var userList models.UserList
	if err := database.DB.Preload("Movie").Where("id = ? AND user_id = ?", id, userID).First(&userList).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Library item not found"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    userList,
	})
}

// libraryUpdate is the body of an entry update. A field left out keeps its value,
// so a client can send only what changed.
type libraryUpdate struct {
	MediaType          string   `json:"media_type"`
	Status             *string  `json:"status"`
	Rating             *float64 `json:"rating"`
	Favorite           *bool    `json:"favorite"`
	Notes              *string  `json:"notes"`
	Review             *string  `json:"review"`
	IsPublicFeed       *bool    `json:"is_public_feed"`
	VisibilityRating   string   `json:"visibility_rating"`
	VisibilityFavorite string   `json:"visibility_favorite"`
	SeasonWatched      *int     `json:"season_watched"`
	EpisodesWatched    *int     `json:"episodes_watched"`
	TotalEpisodes      *int     `json:"total_episodes"`
}

// UpdateWatchlistItem changes the status, rating, favorite, notes or progress of an entry.
func UpdateWatchlistItem(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	// The rule below (a rated movie counts as completed) reads the stored MediaType,
	// so Movie has to be loaded instead of trusting the client's media_type.
	var userList models.UserList
	if err := database.DB.Preload("Movie").Where("id = ? AND user_id = ?", id, userID).First(&userList).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Watchlist item not found"})
	}

	var input libraryUpdate
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON input"})
	}

	status := ""
	if input.Status != nil {
		status = *input.Status
	}
	if input.Rating != nil {
		userList.Rating = normalizeRating(*input.Rating)
	}
	rated := input.Rating != nil && userList.Rating > 0
	isMovie := userList.Movie.MediaType == "movie" || input.MediaType == "movie"
	switch {
	case rated && isMovie:
		userList.Status = "completed"
	case rated && (status == "" || status == "plan_to_watch") && userList.Status == "plan_to_watch":
		userList.Status = "completed"
	case status != "":
		userList.Status = normalizeStatus(status)
	}
	if input.Favorite != nil {
		userList.Favorite = *input.Favorite
	}
	if input.IsPublicFeed != nil {
		userList.IsPublicFeed = *input.IsPublicFeed
	}
	// Notes and review are one text kept in two columns. Sending either sets
	// both; an empty string clears the review.
	if input.Review != nil || input.Notes != nil {
		text := ""
		for _, v := range []*string{input.Review, input.Notes} {
			if v != nil && *v != "" {
				text = *v
				break
			}
		}
		userList.Review = text
		userList.Notes = text
	}
	if input.VisibilityRating != "" {
		userList.VisibilityRating = normalizeVisibility(input.VisibilityRating)
	}
	if input.VisibilityFavorite != "" {
		userList.VisibilityFavorite = normalizeVisibility(input.VisibilityFavorite)
	}
	if input.SeasonWatched != nil && *input.SeasonWatched > 0 {
		userList.SeasonWatched = *input.SeasonWatched
	}
	if input.EpisodesWatched != nil {
		userList.EpisodesWatched = *input.EpisodesWatched
	}
	if input.TotalEpisodes != nil && *input.TotalEpisodes > 0 {
		userList.TotalEpisodes = *input.TotalEpisodes
	}
	updateProgressMetadata(&userList)

	// Omit associations: only the user_lists row changes, the title is not rewritten.
	if err := database.DB.Omit(clause.Associations).Save(&userList).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update watchlist item"})
	}
	database.DB.Preload("Movie").First(&userList, userList.ID)
	syncTVProgress(&userList)

	return c.JSON(fiber.Map{
		"message": "Watchlist updated successfully",
		"data":    userList,
	})
}

// IncrementEpisodeProgress advances watched episode count by 1 (TV Time gesture action)
func IncrementEpisodeProgress(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	var userList models.UserList
	if err := database.DB.Preload("Movie").Where("id = ? AND user_id = ?", id, userID).First(&userList).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Watchlist item not found"})
	}

	// 1. Determine total episodes
	totalEps := userList.TotalEpisodes
	if totalEps <= 0 && userList.Movie.TotalEpisodes > 0 {
		totalEps = userList.Movie.TotalEpisodes
		userList.TotalEpisodes = totalEps
	}

	totalSeasons := userList.Movie.TotalSeasons
	if totalSeasons <= 0 {
		totalSeasons = 1
	}

	// 2. Validation: If all known episodes are already watched (100%), cap and keep completed
	if totalEps > 0 && userList.EpisodesWatched >= totalEps {
		userList.EpisodesWatched = totalEps
		userList.Status = "completed"
		userList.SeasonWatched = totalSeasons
		database.DB.Save(&userList)
		syncTVProgress(&userList)

		return c.JSON(fiber.Map{
			"message": "All episodes already watched (100%)",
			"data":    userList,
		})
	}

	// 3. Increment episode
	userList.EpisodesWatched += 1

	// 4. Check if this increment completed the entire series
	if totalEps > 0 && userList.EpisodesWatched >= totalEps {
		userList.EpisodesWatched = totalEps
		userList.Status = "completed"
		userList.SeasonWatched = totalSeasons
	} else {
		userList.Status = "watching"
		// Dynamically advance season if multiple seasons exist
		if totalSeasons > 1 && totalEps > 0 {
			avgPerSeason := totalEps / totalSeasons
			if avgPerSeason <= 0 {
				avgPerSeason = 1
			}
			newSeason := (userList.EpisodesWatched / avgPerSeason) + 1
			if newSeason > totalSeasons {
				newSeason = totalSeasons
			}
			if newSeason > userList.SeasonWatched {
				userList.SeasonWatched = newSeason
			}
		}
	}

	updateProgressMetadata(&userList)
	database.DB.Save(&userList)
	syncTVProgress(&userList)

	return c.JSON(fiber.Map{
		"message": "Episode progress updated successfully",
		"data":    userList,
	})
}

type SetProgressInput struct {
	SeasonWatched   int `json:"season_watched"`
	EpisodesWatched int `json:"episodes_watched"`
	CurrentSeason   int `json:"current_season"`
	CurrentEpisode  int `json:"current_episode"`
}

// SetEpisodeWatchedProgress sets exact episode & season watched count
func SetEpisodeWatchedProgress(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	var input SetProgressInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON input"})
	}

	var userList models.UserList
	if err := database.DB.Preload("Movie").Where("id = ? AND user_id = ?", id, userID).First(&userList).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Watchlist item not found"})
	}

	totalEps := userList.TotalEpisodes
	if totalEps <= 0 && userList.Movie.TotalEpisodes > 0 {
		totalEps = userList.Movie.TotalEpisodes
		userList.TotalEpisodes = totalEps
	}

	totalSeasons := userList.Movie.TotalSeasons
	if totalSeasons <= 0 {
		totalSeasons = 1
	}

	if input.SeasonWatched > 0 {
		userList.SeasonWatched = input.SeasonWatched
	}
	if input.CurrentSeason > 0 {
		userList.SeasonWatched = input.CurrentSeason
	}

	var epsTarget int
	if input.CurrentEpisode > 0 {
		epsTarget = input.CurrentEpisode
	} else {
		epsTarget = input.EpisodesWatched
	}

	// Cap at maximum total episodes if known
	if totalEps > 0 && epsTarget > totalEps {
		epsTarget = totalEps
	}
	if epsTarget < 0 {
		epsTarget = 0
	}
	userList.EpisodesWatched = epsTarget

	if totalEps > 0 && userList.EpisodesWatched >= totalEps {
		userList.Status = "completed"
		userList.SeasonWatched = totalSeasons
	} else if userList.EpisodesWatched > 0 {
		userList.Status = "watching"
	}
	updateProgressMetadata(&userList)

	database.DB.Save(&userList)
	syncTVProgress(&userList)

	return c.JSON(fiber.Map{
		"message": "Progress updated successfully",
		"data":    userList,
	})
}

// DeleteWatchlistItem removes an item from user's list
func DeleteWatchlistItem(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	// Delete the user's own entry first, then its TV progress. In the other order,
	// anyone could delete another user's progress by guessing an entry ID.
	result := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.UserList{})
	if result.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Watchlist item not found"})
	}
	database.DB.Where("user_media_entry_id = ?", id).Delete(&models.UserTVProgress{})
	database.DB.Where("user_media_entry_id = ?", id).Delete(&models.EpisodeWatch{})
	database.DB.Where("user_media_entry_id = ?", id).Delete(&models.Rewatch{})

	return c.JSON(fiber.Map{
		"message": "Item deleted from watchlist successfully",
	})
}

// CheckLibraryItem checks if a TMDB item is already in the current user's private library.
func CheckLibraryItem(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	tmdbID, err := strconv.Atoi(c.Params("tmdbId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid TMDB ID"})
	}
	mediaType := c.Query("type", "movie")

	var movie models.Movie
	err = database.DB.Where("tmdb_id = ? AND media_type = ?", tmdbID, mediaType).First(&movie).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.JSON(fiber.Map{"in_library": false, "in_watchlist": false})
	}
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to check media metadata"})
	}

	var userList models.UserList
	err = database.DB.Preload("Movie").Where("user_id = ? AND movie_id = ?", userID, movie.ID).First(&userList).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.JSON(fiber.Map{"in_library": false, "in_watchlist": false})
	}
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to check library entry"})
	}

	return c.JSON(fiber.Map{
		"in_library":   true,
		"in_watchlist": true,
		"data":         userList,
	})
}

// GetReleaseRadar returns user's watchlist TV shows and movies with upcoming air dates & release status
func GetReleaseRadar(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	var watchlist []models.UserList
	if err := database.DB.Preload("Movie").Where("user_id = ? AND status <> ?", userID, "dropped").Find(&watchlist).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to load radar items"})
	}

	var radarItems []models.UserList
	for _, item := range watchlist {
		// Include if it is a TV show (ongoing or returning) or has a known next_air_date
		if item.Movie.MediaType == "tv" || item.Movie.NextAirDate != "" {
			radarItems = append(radarItems, item)
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    radarItems,
	})
}

// radarWorkers caps how many TMDB requests one air date check runs at once.
const radarWorkers = 6

// SyncRadarAirDates refreshes the next air date, season counts and status of
// every series the user has not dropped.
func SyncRadarAirDates(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	var watchlist []models.UserList
	if err := database.DB.Preload("Movie").Where("user_id = ? AND status <> ?", userID, "dropped").Find(&watchlist).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to query watchlist"})
	}
	var series []models.Movie
	for _, item := range watchlist {
		if item.Movie.MediaType == "tv" && item.Movie.TMDBID > 0 {
			series = append(series, item.Movie)
		}
	}

	checked := syncSeriesAirDates(series)
	message := fmt.Sprintf("Air dates checked for %d series.", checked)
	switch {
	case len(series) == 0:
		message = "There are no series in your library to check."
	case checked < len(series):
		message = fmt.Sprintf("Checked %d of %d series. TMDB did not answer for the rest, try again later.", checked, len(series))
	}
	return c.JSON(fiber.Map{"success": true, "message": message, "checked": checked, "total": len(series)})
}

// syncSeriesAirDates asks TMDB about each series a few at a time, then stores
// the answers one by one. It returns how many series were updated.
func syncSeriesAirDates(series []models.Movie) int {
	apiKey := getTMDBApiKey()
	details := make([]*models.TMDBDetail, len(series))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < min(radarWorkers, len(series)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if detail, ok := fetchSeriesDetail(series[i].TMDBID, apiKey); ok {
					details[i] = &detail
				}
			}
		}()
	}
	for i := range series {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	checked := 0
	for i, detail := range details {
		if detail == nil {
			continue
		}
		var nextAirDate, nextEpisodeName string
		if detail.NextEpisodeToAir != nil {
			nextAirDate = detail.NextEpisodeToAir.AirDate
			nextEpisodeName = detail.NextEpisodeToAir.Name
		}
		err := database.DB.Model(&models.Movie{}).Where("id = ?", series[i].ID).Updates(map[string]interface{}{
			"next_air_date":     nextAirDate,
			"next_episode_name": nextEpisodeName,
			"total_seasons":     detail.NumberOfSeasons,
			"total_episodes":    detail.NumberOfEpisodes,
			"media_status":      detail.Status,
		}).Error
		if err == nil {
			checked++
		}
	}
	return checked
}

func fetchSeriesDetail(tmdbID int, apiKey string) (models.TMDBDetail, bool) {
	var detail models.TMDBDetail
	resp, err := tmdbHttpClient.Get(fmt.Sprintf("https://api.themoviedb.org/3/tv/%d?api_key=%s", tmdbID, apiKey))
	if err != nil {
		return detail, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&detail) != nil || detail.ID == 0 {
		return detail, false
	}
	return detail, true
}
