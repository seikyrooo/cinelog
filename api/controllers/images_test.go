package controllers

import (
	"os"
	"path/filepath"
	"testing"

	"cinelog-api/database"
	"cinelog-api/models"
)

func TestRepairLocalImagesClearsMissingFiles(t *testing.T) {
	setupTestDB(t)
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	t.Cleanup(func() { os.Chdir(wd) })

	os.MkdirAll(filepath.Join("uploads", "posters"), 0755)
	os.WriteFile(filepath.Join("uploads", "posters", "kept.jpg"), []byte("x"), 0644)

	kept := models.Media{TMDBID: 1, MediaType: "movie", Title: "Kept", LocalPosterPath: "/uploads/posters/kept.jpg"}
	// No TMDB path to download from, so the missing file can only be cleared.
	lost := models.Media{TMDBID: 2, MediaType: "movie", Title: "Lost", LocalPosterPath: "/uploads/posters/gone.jpg"}
	database.DB.Create(&kept)
	database.DB.Create(&lost)

	fixed, cleared := repairLocalImages()
	if fixed != 0 || cleared != 1 {
		t.Fatalf("fixed %d cleared %d, want 0 and 1", fixed, cleared)
	}
	database.DB.First(&kept, kept.ID)
	database.DB.First(&lost, lost.ID)
	if kept.LocalPosterPath == "" || lost.LocalPosterPath != "" {
		t.Fatalf("kept=%q lost=%q", kept.LocalPosterPath, lost.LocalPosterPath)
	}
}
