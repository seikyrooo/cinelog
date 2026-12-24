package services

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const TMDBImageBaseURL = "https://image.tmdb.org/t/p/w500"

// TMDB paths look like "/<hash>.<ext>". The client sends them (poster_path in
// the request body), so they are checked before becoming a local file name;
// otherwise "../../x" could write outside the uploads folder.
var tmdbImagePath = regexp.MustCompile(`^/[A-Za-z0-9_-]+\.(jpg|jpeg|png|webp|svg)$`)

// http.Get has no timeout; one slow CDN response would hang the user's request.
var imageClient = &http.Client{Timeout: 15 * time.Second}

// DownloadTMDBImage saves a TMDB image to uploads/<subDir>/ and returns its public
// path, such as "/uploads/posters/abc.jpg". A file that already exists is reused.
func DownloadTMDBImage(tmdbPath string, subDir string) (string, error) {
	if tmdbPath == "" {
		return "", nil
	}
	if !tmdbImagePath.MatchString(tmdbPath) {
		return "", fmt.Errorf("invalid TMDB image path: %q", tmdbPath)
	}

	uploadDir := filepath.Join("uploads", subDir)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	fileName := tmdbPath[1:]
	localFilePath := filepath.Join(uploadDir, fileName)
	publicPath := "/uploads/" + subDir + "/" + fileName

	if _, err := os.Stat(localFilePath); err == nil {
		return publicPath, nil
	}

	resp, err := imageClient.Get(TMDBImageBaseURL + tmdbPath)
	if err != nil {
		return "", fmt.Errorf("failed to fetch image from TMDB: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("TMDB image request failed with status: %d", resp.StatusCode)
	}

	// Write to a temporary file and rename it, so a broken download never leaves
	// a half-written file that later counts as already downloaded.
	tmp, err := os.CreateTemp(uploadDir, ".dl-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return "", fmt.Errorf("failed to save image content: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("failed to save image content: %w", err)
	}
	if err := os.Rename(tmp.Name(), localFilePath); err != nil {
		return "", fmt.Errorf("failed to move image into place: %w", err)
	}

	return publicPath, nil
}
