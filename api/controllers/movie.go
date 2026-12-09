package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"cinelog-api/config"
	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

var tmdbHttpClient = &http.Client{
	Timeout: 10 * time.Second,
}

type cacheEntry struct {
	data      interface{}
	expiresAt time.Time
}

var (
	cacheMu   sync.RWMutex
	tmdbCache = make(map[string]cacheEntry)
)

func getFromCache(key string) (interface{}, bool) {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	entry, exists := tmdbCache[key]
	if !exists || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.data, true
}

// maxCacheEntries membatasi ukuran cache. Key cache memuat query pencarian dan
// nomor halaman, jadi tanpa batas jumlahnya terus bertambah selama server hidup.
const maxCacheEntries = 2000

func saveToCache(key string, data interface{}, ttl time.Duration) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if len(tmdbCache) >= maxCacheEntries {
		evictCacheLocked(time.Now())
	}
	tmdbCache[key] = cacheEntry{
		data:      data,
		expiresAt: time.Now().Add(ttl),
	}
}

// evictCacheLocked membuang entry yang sudah kedaluwarsa. Kalau cache masih penuh
// (semua entry masih berlaku), separuhnya dibuang; urutan map Go acak, jadi yang
// terbuang juga acak. Pemanggil wajib memegang cacheMu.
func evictCacheLocked(now time.Time) {
	for k, e := range tmdbCache {
		if now.After(e.expiresAt) {
			delete(tmdbCache, k)
		}
	}
	for k := range tmdbCache {
		if len(tmdbCache) < maxCacheEntries/2 {
			break
		}
		delete(tmdbCache, k)
	}
}

func sanitizeTMDBResults(results []models.TMDBMedia, defaultType string) []models.TMDBMedia {
	var filtered []models.TMDBMedia
	for _, item := range results {
		if item.MediaType == "" {
			if defaultType != "" && defaultType != "all" {
				item.MediaType = defaultType
			} else {
				if item.Title != "" {
					item.MediaType = "movie"
				} else if item.Name != "" {
					item.MediaType = "tv"
				}
			}
		}

		if item.MediaType == "movie" || item.MediaType == "tv" {
			if item.Title == "" && item.Name != "" {
				item.Title = item.Name
			}
			if item.ReleaseDate == "" && item.FirstAirDate != "" {
				item.ReleaseDate = item.FirstAirDate
			}
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func getTMDBApiKey() string {
	return config.TMDBAPIKey()
}

// GetTrending returns trending movies/TV shows from TMDB with in-memory caching
func GetTrending(c *fiber.Ctx) error {
	mediaType := c.Query("type", "all")
	timeWindow := c.Query("time", "week")

	if timeWindow != "day" && timeWindow != "week" {
		timeWindow = "week"
	}

	validType := "all"
	if mediaType == "movie" || mediaType == "tv" {
		validType = mediaType
	}

	cacheKey := fmt.Sprintf("trending:%s:%s", validType, timeWindow)
	if cached, ok := getFromCache(cacheKey); ok {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    cached,
			"cached":  true,
		})
	}

	apiKey := getTMDBApiKey()
	tmdbURL := "https://api.themoviedb.org/3/trending/" + validType + "/" + timeWindow + "?api_key=" + apiKey

	resp, err := tmdbHttpClient.Get(tmdbURL)
	if err != nil || resp.StatusCode != 200 {
		if cached, ok := getFromCache(cacheKey); ok {
			return c.JSON(fiber.Map{"success": true, "data": cached, "cached": true})
		}
		return c.JSON(fiber.Map{
			"success": true,
			"data":    []models.TMDBMedia{},
		})
	}
	defer resp.Body.Close()

	var tmdbResp models.TMDBResponse
	if err := json.NewDecoder(resp.Body).Decode(&tmdbResp); err != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    []models.TMDBMedia{},
		})
	}

	filteredResults := sanitizeTMDBResults(tmdbResp.Results, mediaType)
	saveToCache(cacheKey, filteredResults, 10*time.Minute)

	return c.JSON(fiber.Map{
		"success": true,
		"data":    filteredResults,
	})
}

// GetDiscover returns top popular or highest rated content with in-memory caching
func GetDiscover(c *fiber.Ctx) error {
	mediaType := c.Query("type", "movie")
	sortBy := c.Query("sort", "popularity.desc")

	endpoint := "movie"
	if mediaType == "tv" {
		endpoint = "tv"
	}

	cacheKey := fmt.Sprintf("discover:%s:%s", endpoint, sortBy)
	if cached, ok := getFromCache(cacheKey); ok {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    cached,
			"cached":  true,
		})
	}

	apiKey := getTMDBApiKey()

	tmdbURL := "https://api.themoviedb.org/3/discover/" + endpoint + "?sort_by=" + sortBy + "&vote_count.gte=100&api_key=" + apiKey

	resp, err := tmdbHttpClient.Get(tmdbURL)
	if err != nil || resp.StatusCode != 200 {
		if cached, ok := getFromCache(cacheKey); ok {
			return c.JSON(fiber.Map{"success": true, "data": cached, "cached": true})
		}
		return c.JSON(fiber.Map{
			"success": true,
			"data":    []models.TMDBMedia{},
		})
	}
	defer resp.Body.Close()

	var tmdbResp models.TMDBResponse
	if err := json.NewDecoder(resp.Body).Decode(&tmdbResp); err != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    []models.TMDBMedia{},
		})
	}

	filteredResults := sanitizeTMDBResults(tmdbResp.Results, endpoint)
	saveToCache(cacheKey, filteredResults, 10*time.Minute)

	return c.JSON(fiber.Map{
		"success": true,
		"data":    filteredResults,
	})
}

func SearchMovies(c *fiber.Ctx) error {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Search query parameter 'q' is required"})
	}

	mediaType := c.Query("type", "all")
	apiKey := getTMDBApiKey()

	escapedQuery := url.QueryEscape(query)
	var tmdbURL string
	if mediaType == "movie" {
		tmdbURL = "https://api.themoviedb.org/3/search/movie?query=" + escapedQuery + "&api_key=" + apiKey
	} else if mediaType == "tv" {
		tmdbURL = "https://api.themoviedb.org/3/search/tv?query=" + escapedQuery + "&api_key=" + apiKey
	} else {
		tmdbURL = "https://api.themoviedb.org/3/search/multi?query=" + escapedQuery + "&api_key=" + apiKey
	}

	resp, err := tmdbHttpClient.Get(tmdbURL)
	if err != nil || resp.StatusCode != 200 {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    []models.TMDBMedia{},
		})
	}
	defer resp.Body.Close()

	var tmdbResp models.TMDBResponse
	if err := json.NewDecoder(resp.Body).Decode(&tmdbResp); err != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    []models.TMDBMedia{},
		})
	}

	filteredResults := sanitizeTMDBResults(tmdbResp.Results, mediaType)

	return c.JSON(fiber.Map{
		"success": true,
		"data":    filteredResults,
	})
}

func GetMediaDetail(c *fiber.Ctx) error {
	id, ok := positiveIntQuery(c, "id", "")
	if !ok {
		return c.Status(400).JSON(fiber.Map{"error": "Parameter 'id' must be a positive number"})
	}

	mediaType := c.Query("type", "movie")
	apiKey := getTMDBApiKey()

	var tmdbURL string
	if mediaType == "tv" {
		tmdbURL = fmt.Sprintf("https://api.themoviedb.org/3/tv/%d?append_to_response=credits&api_key=%s", id, apiKey)
	} else {
		tmdbURL = fmt.Sprintf("https://api.themoviedb.org/3/movie/%d?append_to_response=credits&api_key=%s", id, apiKey)
	}

	resp, err := tmdbHttpClient.Get(tmdbURL)
	if err != nil || resp.StatusCode != 200 {
		if resp != nil {
			resp.Body.Close()
		}
		// Attempt to load from database cache
		var localMedia models.Media
		if errDb := database.DB.Where("(tmdb_id = ? OR id = ?) AND media_type = ?", id, id, mediaType).First(&localMedia).Error; errDb == nil {
			return c.JSON(fiber.Map{"success": true, "data": localMedia})
		}
		return c.Status(404).JSON(fiber.Map{"error": "Media details not available"})
	}
	defer resp.Body.Close()

	var detail models.TMDBDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to parse media details from TMDB"})
	}

	// Detail sudah di tangan; sekalian lengkapi durasi/genre media yang ada di library.
	var stored models.Media
	if database.DB.Where("tmdb_id = ? AND media_type = ?", id, mediaType).First(&stored).Error == nil {
		_ = applyDetailMetadata(&stored, detail)
	}

	var director string
	if mediaType == "tv" {
		var creators []string
		for _, creator := range detail.CreatedBy {
			if creator.Name != "" {
				creators = append(creators, creator.Name)
			}
		}
		if len(creators) > 0 {
			director = strings.Join(creators, ", ")
		} else if detail.Credits != nil {
			for _, crew := range detail.Credits.Crew {
				if crew.Job == "Executive Producer" || crew.Job == "Director" || crew.Job == "Writer" {
					director = crew.Name
					break
				}
			}
		}
	} else if detail.Credits != nil {
		for _, crew := range detail.Credits.Crew {
			if crew.Job == "Director" {
				director = crew.Name
				break
			}
		}
	}

	var topCast []string
	if detail.Credits != nil {
		for i, cast := range detail.Credits.Cast {
			if i >= 5 {
				break
			}
			topCast = append(topCast, cast.Name)
		}
	}
	castStr := strings.Join(topCast, ", ")

	title := detail.Title
	if title == "" {
		title = detail.Name
	}
	releaseDate := detail.ReleaseDate
	if releaseDate == "" {
		releaseDate = detail.FirstAirDate
	}

	var nextAirDate string
	var nextEpsName string
	if detail.NextEpisodeToAir != nil {
		nextAirDate = detail.NextEpisodeToAir.AirDate
		nextEpsName = detail.NextEpisodeToAir.Name
	}

	var seasonsList []models.TMDBSeasonItem
	for _, s := range detail.Seasons {
		if s.SeasonNumber > 0 {
			seasonsList = append(seasonsList, s)
		}
	}

	// Auto-heal/sync movie in local database if it already exists with missing metadata
	go func(tmdbID int, poster, backdrop, overview, relDate, status string, seasons, episodes int) {
		var m models.Movie
		if err := database.DB.Where("tmdb_id = ?", tmdbID).First(&m).Error; err == nil {
			updated := false
			if poster != "" && (m.PosterPath == "" || m.PosterPath != poster) {
				m.PosterPath = poster
				updated = true
			}
			if backdrop != "" && (m.BackdropPath == "" || m.BackdropPath != backdrop) {
				m.BackdropPath = backdrop
				updated = true
			}
			if overview != "" && m.Overview == "" {
				m.Overview = overview
				updated = true
			}
			if seasons > 0 && m.TotalSeasons == 0 {
				m.TotalSeasons = seasons
				updated = true
			}
			if episodes > 0 && m.TotalEpisodes == 0 {
				m.TotalEpisodes = episodes
				updated = true
			}
			if status != "" && m.MediaStatus == "" {
				m.MediaStatus = status
				updated = true
			}
			if updated {
				database.DB.Save(&m)
			}
		}
	}(detail.ID, detail.PosterPath, detail.BackdropPath, detail.Overview, releaseDate, detail.Status, detail.NumberOfSeasons, detail.NumberOfEpisodes)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"id":                detail.ID,
			"title":             title,
			"overview":          detail.Overview,
			"poster_path":       detail.PosterPath,
			"backdrop_path":     detail.BackdropPath,
			"release_date":      releaseDate,
			"vote_average":      detail.VoteAverage,
			"media_type":        mediaType,
			"director":          director,
			"cast":              castStr,
			"total_seasons":     detail.NumberOfSeasons,
			"total_episodes":    detail.NumberOfEpisodes,
			"next_air_date":     nextAirDate,
			"next_episode_name": nextEpsName,
			"media_status":      detail.Status,
			"seasons":           seasonsList,
		},
	})
}

type TMDBSeasonEpisode struct {
	AirDate       string  `json:"air_date"`
	EpisodeNumber int     `json:"episode_number"`
	Name          string  `json:"name"`
	Overview      string  `json:"overview"`
	StillPath     string  `json:"still_path"`
	VoteAverage   float64 `json:"vote_average"`
}

type TMDBSeasonResponse struct {
	Episodes []TMDBSeasonEpisode `json:"episodes"`
}

func GetTVSeasonEpisodes(c *fiber.Ctx) error {
	id, ok := positiveIntQuery(c, "id", "")
	if !ok {
		return c.Status(400).JSON(fiber.Map{"error": "Parameter 'id' must be a positive number"})
	}
	// Season 0 di TMDB berisi episode spesial, jadi 0 tetap diterima.
	season, err := strconv.Atoi(strings.TrimSpace(c.Query("season", "1")))
	if err != nil || season < 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Parameter 'season' must be a number"})
	}

	apiKey := getTMDBApiKey()
	tmdbURL := fmt.Sprintf("https://api.themoviedb.org/3/tv/%d/season/%d?api_key=%s", id, season, apiKey)

	resp, err := tmdbHttpClient.Get(tmdbURL)
	if err != nil || resp.StatusCode != 200 {
		if resp != nil {
			resp.Body.Close()
		}
		return c.Status(502).JSON(fiber.Map{"error": "Failed to fetch season episodes from TMDB"})
	}
	defer resp.Body.Close()

	var seasonResp TMDBSeasonResponse
	if err := json.NewDecoder(resp.Body).Decode(&seasonResp); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to parse season episodes from TMDB"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    seasonResp.Episodes,
	})
}

// positiveIntQuery membaca query parameter sebagai bilangan bulat positif.
// Nilainya disisipkan ke path URL TMDB, jadi teks bebas seperti "550/../search"
// tidak boleh lolos: itu akan memanggil endpoint TMDB lain dengan API key server.
func positiveIntQuery(c *fiber.Ctx, name, fallback string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(c.Query(name, fallback)))
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}
