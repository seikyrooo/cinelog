package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"cinelog-api/database"
	"cinelog-api/models"
)

// The clients send only the title, poster and similar fields when adding to the
// library. Runtime and genres, which the stats need, are fetched from TMDB in
// the background, at most three requests at a time.
var enrichSlots = make(chan struct{}, 3)

// backgroundEnrichOff reports TMDB_BACKGROUND_ENRICH=off (tests, or a server without internet).
func backgroundEnrichOff() bool {
	return strings.EqualFold(os.Getenv("TMDB_BACKGROUND_ENRICH"), "off")
}

func enrichMediaAsync(mediaID uint) {
	if backgroundEnrichOff() {
		return
	}
	go func() {
		enrichSlots <- struct{}{}
		defer func() { <-enrichSlots }()
		if err := enrichMedia(mediaID); err != nil {
			log.Printf("enrich media %d: %v", mediaID, err)
		}
	}()
}

// enrichMedia fills an empty runtime and genres from the TMDB detail.
func enrichMedia(mediaID uint) error {
	var media models.Media
	if err := database.DB.First(&media, mediaID).Error; err != nil {
		return err
	}
	if media.Runtime > 0 && media.Genres != "" && media.PosterPath != "" {
		return nil
	}

	kind := "movie"
	if media.MediaType == "tv" {
		kind = "tv"
	}
	url := fmt.Sprintf("https://api.themoviedb.org/3/%s/%d?api_key=%s", kind, media.TMDBID, getTMDBApiKey())
	resp, err := tmdbHttpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tmdb status %d", resp.StatusCode)
	}

	var detail models.TMDBDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return err
	}
	return applyDetailMetadata(&media, detail)
}

// applyDetailMetadata fills empty columns from a TMDB detail. Titles added by an
// import start with little more than the TMDB id, so every column is a candidate.
func applyDetailMetadata(media *models.Media, detail models.TMDBDetail) error {
	updates := map[string]any{}
	setText := func(column, current, value string) {
		if current == "" && value != "" {
			updates[column] = value
		}
	}
	title := detail.Title
	if title == "" {
		title = detail.Name
	}
	if title != "" && media.Title == fmt.Sprintf("TMDB %d", media.TMDBID) {
		updates["title"] = title
	}
	setText("overview", media.Overview, detail.Overview)
	setText("poster_path", media.PosterPath, detail.PosterPath)
	setText("backdrop_path", media.BackdropPath, detail.BackdropPath)
	setText("release_date", media.ReleaseDate, detail.ReleaseDate)
	setText("first_air_date", media.FirstAirDate, detail.FirstAirDate)
	if media.VoteAverage == 0 && detail.VoteAverage > 0 {
		updates["vote_average"] = detail.VoteAverage
	}
	if media.TotalSeasons == 0 && detail.NumberOfSeasons > 0 {
		updates["total_seasons"] = detail.NumberOfSeasons
	}
	if media.TotalEpisodes == 0 && detail.NumberOfEpisodes > 0 {
		updates["total_episodes"] = detail.NumberOfEpisodes
	}
	if media.Runtime == 0 {
		if m := detail.RuntimeMinutes(); m > 0 {
			updates["runtime"] = m
		}
	}
	if media.Genres == "" {
		if g := detail.GenreList(); g != "" {
			updates["genres"] = g
		}
	}
	if len(updates) == 0 {
		return nil
	}
	return database.DB.Model(media).Updates(updates).Error
}

// BackfillLibraryMetadata fills runtime and genres, once, for every title that is
// in someone's library but still lacks them. Without it the stats page would only
// catch up a few titles each time it is opened.
func BackfillLibraryMetadata() {
	if backgroundEnrichOff() {
		return
	}
	go func() {
		filled, failed := backfillLibraryMetadata(250 * time.Millisecond)
		if filled+failed > 0 {
			log.Printf("metadata backfill: %d titles checked, %d failed", filled, failed)
		}
	}()
}

func backfillLibraryMetadata(pause time.Duration) (done, failed int) {
	var ids []uint
	inLibrary := database.DB.Model(&models.UserList{}).Select("movie_id")
	database.DB.Model(&models.Media{}).
		Where("(runtime = 0 OR genres = '' OR genres IS NULL OR poster_path = '' OR poster_path IS NULL) AND id IN (?)", inLibrary).
		Order("id").Pluck("id", &ids)

	for i, id := range ids {
		if i > 0 {
			time.Sleep(pause)
		}
		if err := enrichMedia(id); err != nil {
			failed++
			continue
		}
		done++
	}
	return done, failed
}
