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

// Path dari TMDB selalu berbentuk "/<hash>.<ext>". Path dikirim oleh client
// (poster_path di body request), jadi harus divalidasi sebelum dipakai sebagai
// nama file lokal; tanpa ini "../../x" bisa menulis di luar folder uploads.
var tmdbImagePath = regexp.MustCompile(`^/[A-Za-z0-9_-]+\.(jpg|jpeg|png|webp|svg)$`)

// http.Get tidak punya timeout; satu CDN yang lambat bisa menggantung request user.
var imageClient = &http.Client{Timeout: 15 * time.Second}

// DownloadTMDBImage menyimpan gambar TMDB ke uploads/<subDir>/ dan mengembalikan
// path publiknya, misalnya "/uploads/posters/abc.jpg". File yang sudah ada dipakai ulang.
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

	// Tulis ke file sementara lalu rename, supaya download yang putus di tengah
	// tidak meninggalkan file setengah jadi yang nanti dianggap "sudah ada".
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
