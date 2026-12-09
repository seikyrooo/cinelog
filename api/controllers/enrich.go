package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"cinelog-api/database"
	"cinelog-api/models"
)

// Web dan mobile hanya mengirim judul, poster, dan sejenisnya saat menambah
// item ke library. Durasi dan genre (dipakai untuk statistik) diambil sendiri
// dari TMDB di background, maksimal tiga request sekaligus.
var enrichSlots = make(chan struct{}, 3)

func enrichMediaAsync(mediaID uint) {
	// TMDB_BACKGROUND_ENRICH=off mematikan request ke TMDB di background
	// (dipakai di test, dan berguna kalau server tidak boleh keluar internet).
	if strings.EqualFold(os.Getenv("TMDB_BACKGROUND_ENRICH"), "off") {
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

// enrichMedia mengisi runtime dan genres yang masih kosong dari detail TMDB.
func enrichMedia(mediaID uint) error {
	var media models.Media
	if err := database.DB.First(&media, mediaID).Error; err != nil {
		return err
	}
	if media.Runtime > 0 && media.Genres != "" {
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

// applyDetailMetadata menyimpan runtime dan genre dari detail TMDB kalau kolom
// itu masih kosong di database.
func applyDetailMetadata(media *models.Media, detail models.TMDBDetail) error {
	updates := map[string]any{}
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
