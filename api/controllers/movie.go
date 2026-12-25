package controllers

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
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

// maxCacheEntries caps the cache. Keys include search text and page numbers,
// so without a cap the cache grows for as long as the server runs.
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

// evictCacheLocked drops expired entries. If the cache is still full, half of it
// goes, in Go's random map order. The caller must hold cacheMu.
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

// SearchMovies searches TMDB and orders the results: by default the titles
// that match the query best come first, and among them the ones more people
// know. ?sort=popular and ?sort=newest order by those alone.
func SearchMovies(c *fiber.Ctx) error {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Search query parameter 'q' is required"})
	}
	mediaType := c.Query("type", "all")
	path := "/search/multi"
	if mediaType == "movie" || mediaType == "tv" {
		path = "/search/" + mediaType
	}

	// Repeating a search, in any order, uses the cached answer; each request
	// sorts its own copy.
	found := searchTMDB(path, mediaType, query)
	results := append([]models.TMDBMedia{}, found...)
	rankSearchResults(results, query, c.Query("sort", "relevant"))
	return c.JSON(fiber.Map{"success": true, "data": results})
}

// searchTMDB asks TMDB for two pages, which give the ranking more to choose
// from than the first twenty. A complete answer is kept for ten minutes.
func searchTMDB(path, mediaType, query string) []models.TMDBMedia {
	cacheKey := "search:" + path + ":" + strings.ToLower(query)
	if cached, ok := getFromCache(cacheKey); ok {
		return cached.([]models.TMDBMedia)
	}

	pages := make([][]models.TMDBMedia, 2)
	failed := make([]bool, len(pages))
	var wg sync.WaitGroup
	for i := range pages {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var res models.TMDBResponse
			if tmdbGet(path, url.Values{"query": {query}, "page": {strconv.Itoa(i + 1)}}, &res) != nil {
				failed[i] = true
				return
			}
			pages[i] = res.Results
		}(i)
	}
	wg.Wait()

	seen := map[string]bool{}
	results := []models.TMDBMedia{}
	for _, page := range pages {
		for _, item := range sanitizeTMDBResults(page, mediaType) {
			key := fmt.Sprintf("%s:%d", item.MediaType, item.ID)
			if !seen[key] {
				seen[key] = true
				results = append(results, item)
			}
		}
	}
	if !failed[0] && !failed[1] {
		saveToCache(cacheKey, results, 10*time.Minute)
	}
	return results
}

var nonWord = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func normalizeTitle(s string) string {
	return strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(s), " "))
}

// titleMatch scores how well a title fits the query: 3 for the same title,
// 2 when it starts with the query, 1 when it holds every word of it.
func titleMatch(title, query string) float64 {
	t, q := normalizeTitle(title), normalizeTitle(query)
	switch {
	case q == "":
		return 0
	case t == q:
		return 3
	case strings.HasPrefix(t, q+" "):
		return 2
	}
	words := strings.Fields(t)
	for _, w := range strings.Fields(q) {
		found := false
		for _, tw := range words {
			if strings.HasPrefix(tw, w) {
				found = true
				break
			}
		}
		if !found {
			return 0
		}
	}
	return 1
}

func rankSearchResults(items []models.TMDBMedia, query, order string) {
	known := func(m models.TMDBMedia) float64 {
		return math.Log10(1+float64(m.VoteCount)) + 0.5*math.Log10(1+m.Popularity)
	}
	switch order {
	case "popular":
		sort.SliceStable(items, func(i, j int) bool { return known(items[i]) > known(items[j]) })
	case "newest":
		sort.SliceStable(items, func(i, j int) bool { return items[i].ReleaseDate > items[j].ReleaseDate })
	default:
		score := func(m models.TMDBMedia) float64 { return 2*titleMatch(m.Title, query) + known(m) }
		sort.SliceStable(items, func(i, j int) bool { return score(items[i]) > score(items[j]) })
	}
}

const detailTTL = 6 * time.Hour

type castMember struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Character   string `json:"character"`
	ProfilePath string `json:"profile_path"`
}

// GetMediaDetail returns a TMDB title with its credits, trailer, age rating and
// seasons. The answer is cached; when TMDB is down the library copy is used.
func GetMediaDetail(c *fiber.Ctx) error {
	id, ok := positiveIntQuery(c, "id", "")
	if !ok {
		return c.Status(400).JSON(fiber.Map{"error": "Parameter 'id' must be a positive number"})
	}
	mediaType := c.Query("type", "movie")
	if mediaType != "tv" {
		mediaType = "movie"
	}

	key := fmt.Sprintf("detail:%s:%d", mediaType, id)
	if cached, ok := getFromCache(key); ok {
		return c.JSON(fiber.Map{"success": true, "data": cached})
	}

	extras := "credits,videos,release_dates"
	if mediaType == "tv" {
		extras = "credits,videos,content_ratings"
	}
	var detail models.TMDBDetail
	if err := tmdbGet(fmt.Sprintf("/%s/%d", mediaType, id), url.Values{"append_to_response": {extras}}, &detail); err != nil {
		var localMedia models.Media
		if database.DB.Where("tmdb_id = ? AND media_type = ?", id, mediaType).First(&localMedia).Error == nil {
			return c.JSON(fiber.Map{"success": true, "data": localMedia})
		}
		return c.Status(404).JSON(fiber.Map{"error": "Media details not available"})
	}

	// With the detail at hand, fill in what the library copy is missing.
	var stored models.Media
	if database.DB.Where("tmdb_id = ? AND media_type = ?", id, mediaType).First(&stored).Error == nil {
		_ = applyDetailMetadata(&stored, detail)
		healStoredMedia(stored, detail)
	}

	title := detail.Title
	if title == "" {
		title = detail.Name
	}
	releaseDate := detail.ReleaseDate
	if releaseDate == "" {
		releaseDate = detail.FirstAirDate
	}

	var nextAirDate, nextEpsName string
	if detail.NextEpisodeToAir != nil {
		nextAirDate = detail.NextEpisodeToAir.AirDate
		nextEpsName = detail.NextEpisodeToAir.Name
	}

	seasons := []models.TMDBSeasonItem{}
	for _, s := range detail.Seasons {
		if s.SeasonNumber > 0 {
			seasons = append(seasons, s)
		}
	}

	castList := []castMember{}
	var topCast []string
	if detail.Credits != nil {
		for i, m := range detail.Credits.Cast {
			if i >= 12 {
				break
			}
			castList = append(castList, castMember{m.ID, m.Name, m.Character, m.ProfilePath})
			if i < 5 {
				topCast = append(topCast, m.Name)
			}
		}
	}

	genres := []string{}
	for _, g := range detail.Genres {
		genres = append(genres, g.Name)
	}

	certification, certCountry := detail.Certification("ID", "US")

	var trailer fiber.Map
	if v := detail.Trailer(); v != nil {
		trailer = fiber.Map{"key": v.Key, "name": v.Name}
	}
	var collection fiber.Map
	if detail.BelongsToCollection != nil && detail.BelongsToCollection.ID > 0 {
		collection = fiber.Map{"id": detail.BelongsToCollection.ID, "name": detail.BelongsToCollection.Name}
	}

	data := fiber.Map{
		"id":                    detail.ID,
		"title":                 title,
		"overview":              detail.Overview,
		"tagline":               detail.Tagline,
		"poster_path":           detail.PosterPath,
		"backdrop_path":         detail.BackdropPath,
		"release_date":          releaseDate,
		"vote_average":          detail.VoteAverage,
		"media_type":            mediaType,
		"director":              creatorOrDirector(detail, mediaType),
		"makers":                makers(detail, mediaType),
		"cast":                  strings.Join(topCast, ", "),
		"cast_list":             castList,
		"genres":                genres,
		"runtime":               detail.RuntimeMinutes(),
		"certification":         certification,
		"certification_country": certCountry,
		"trailer":               trailer,
		"collection":            collection,
		"total_seasons":         detail.NumberOfSeasons,
		"total_episodes":        detail.NumberOfEpisodes,
		"next_air_date":         nextAirDate,
		"next_episode_name":     nextEpsName,
		"media_status":          detail.Status,
		"seasons":               seasons,
	}
	saveToCache(key, data, detailTTL)
	return c.JSON(fiber.Map{"success": true, "data": data})
}

type personRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// makers lists who made the title: a movie's directors, or a series'
// creators (or, without them, its first producer, director or writer).
func makers(detail models.TMDBDetail, mediaType string) []personRef {
	out := []personRef{}
	if mediaType == "tv" {
		for _, creator := range detail.CreatedBy {
			if creator.Name != "" {
				out = append(out, personRef{creator.ID, creator.Name})
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	if detail.Credits == nil {
		return out
	}
	for _, crew := range detail.Credits.Crew {
		if crew.Job == "Director" {
			out = append(out, personRef{crew.ID, crew.Name})
		} else if mediaType == "tv" && (crew.Job == "Executive Producer" || crew.Job == "Writer") {
			return append(out, personRef{crew.ID, crew.Name})
		}
		if mediaType == "tv" && len(out) > 0 {
			return out
		}
	}
	return out
}

// creatorOrDirector is makers as one line of names.
func creatorOrDirector(detail models.TMDBDetail, mediaType string) string {
	var names []string
	for _, p := range makers(detail, mediaType) {
		names = append(names, p.Name)
	}
	return strings.Join(names, ", ")
}

// healStoredMedia updates the library copy of a title with images and counts
// that changed on TMDB, in the background.
func healStoredMedia(m models.Media, detail models.TMDBDetail) {
	go func() {
		updates := map[string]any{}
		if detail.PosterPath != "" && m.PosterPath != detail.PosterPath {
			updates["poster_path"] = detail.PosterPath
		}
		if detail.BackdropPath != "" && m.BackdropPath != detail.BackdropPath {
			updates["backdrop_path"] = detail.BackdropPath
		}
		if detail.Overview != "" && m.Overview == "" {
			updates["overview"] = detail.Overview
		}
		if detail.NumberOfSeasons > 0 && m.TotalSeasons == 0 {
			updates["total_seasons"] = detail.NumberOfSeasons
		}
		if detail.NumberOfEpisodes > 0 && m.TotalEpisodes == 0 {
			updates["total_episodes"] = detail.NumberOfEpisodes
		}
		if detail.Status != "" && m.MediaStatus == "" {
			updates["media_status"] = detail.Status
		}
		if len(updates) > 0 {
			database.DB.Model(&models.Media{}).Where("id = ?", m.ID).Updates(updates)
		}
	}()
}

// GetMovieCollection lists the movies of a TMDB collection (a film series such
// as "Dune Collection") in release order.
func GetMovieCollection(c *fiber.Ctx) error {
	id, ok := positiveIntQuery(c, "id", "")
	if !ok {
		return c.Status(400).JSON(fiber.Map{"error": "Parameter 'id' must be a positive number"})
	}
	key := fmt.Sprintf("movie-collection:%d", id)
	if cached, ok := getFromCache(key); ok {
		return c.JSON(fiber.Map{"success": true, "data": cached})
	}
	var col struct {
		ID    int                `json:"id"`
		Name  string             `json:"name"`
		Parts []models.TMDBMedia `json:"parts"`
	}
	if err := tmdbGet("/collection/"+strconv.Itoa(id), nil, &col); err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "Could not reach TMDB"})
	}
	parts := sanitizeTMDBResults(col.Parts, "movie")
	sort.SliceStable(parts, func(i, j int) bool {
		a, b := parts[i].ReleaseDate, parts[j].ReleaseDate
		if a == "" || b == "" {
			return b == "" && a != ""
		}
		return a < b
	})
	data := fiber.Map{"id": col.ID, "name": col.Name, "parts": parts}
	saveToCache(key, data, 24*time.Hour)
	return c.JSON(fiber.Map{"success": true, "data": data})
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

// positiveIntQuery reads a query parameter as a positive integer. The value goes
// into a TMDB URL path, so text like "550/../search" would call another TMDB
// endpoint with the server's API key.
func positiveIntQuery(c *fiber.Ctx, name, fallback string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(c.Query(name, fallback)))
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}
