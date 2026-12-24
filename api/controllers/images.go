package controllers

import (
	"log"
	"os"
	"strings"

	"cinelog-api/database"
	"cinelog-api/models"
	"cinelog-api/services"
)

// RepairLocalImages looks for titles whose cached poster or backdrop is gone from
// the uploads folder. Each one is downloaded again; when that fails the local
// path is cleared so clients fall back to the TMDB image.
func RepairLocalImages() {
	if backgroundEnrichOff() {
		return
	}
	go func() {
		fixed, cleared := repairLocalImages()
		if fixed+cleared > 0 {
			log.Printf("image check: %d downloaded again, %d cleared", fixed, cleared)
		}
	}()
}

func repairLocalImages() (fixed, cleared int) {
	var media []models.Media
	database.DB.Select("id", "poster_path", "backdrop_path", "local_poster_path", "local_backdrop_path").
		Where("local_poster_path <> '' OR local_backdrop_path <> ''").Find(&media)

	for _, m := range media {
		updates := map[string]any{}
		check := func(column, local, remote, dir string) {
			if local == "" || fileExists(local) {
				return
			}
			if path, err := services.DownloadTMDBImage(remote, dir); err == nil && path != "" {
				updates[column] = path
				fixed++
				return
			}
			updates[column] = ""
			cleared++
		}
		check("local_poster_path", m.LocalPosterPath, m.PosterPath, "posters")
		check("local_backdrop_path", m.LocalBackdropPath, m.BackdropPath, "backdrops")
		if len(updates) > 0 {
			database.DB.Model(&models.Media{}).Where("id = ?", m.ID).Updates(updates)
		}
	}
	return fixed, cleared
}

// fileExists takes a public path such as "/uploads/posters/a.jpg".
func fileExists(publicPath string) bool {
	_, err := os.Stat(strings.TrimPrefix(publicPath, "/"))
	return err == nil
}
