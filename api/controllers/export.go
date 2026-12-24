package controllers

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// libraryRow is one title in an export file. The CSV columns follow this order.
type libraryRow struct {
	TMDBID          int        `json:"tmdb_id"`
	MediaType       string     `json:"media_type"`
	Title           string     `json:"title"`
	Year            string     `json:"year"`
	Status          string     `json:"status"`
	Rating          float64    `json:"rating"`
	Favorite        bool       `json:"favorite"`
	SeasonWatched   int        `json:"season_watched"`
	EpisodesWatched int        `json:"episodes_watched"`
	Review          string     `json:"review"`
	Notes           string     `json:"notes"`
	StartedAt       *time.Time `json:"started_at"`
	CompletedAt     *time.Time `json:"completed_at"`
	LastWatchedAt   *time.Time `json:"last_watched_at"`

	lookup *tmdbLookup // set for Letterboxd and IMDb rows, which still need a TMDB id
}

var csvHeader = []string{"tmdb_id", "media_type", "title", "year", "status", "rating", "favorite", "season_watched", "episodes_watched", "review", "notes", "started_at", "completed_at", "last_watched_at"}

const (
	maxImportBytes = 5 << 20
	maxImportRows  = 5000
)

type libraryExport struct {
	ExportedAt time.Time    `json:"exported_at"`
	Items      []libraryRow `json:"items"`
}

func timeCell(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func parseTimeCell(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil
	}
	return &t
}

// ExportLibrary sends the whole library as CSV (default) or JSON (?format=json).
func ExportLibrary(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	var entries []models.UserMediaEntry
	if err := database.DB.Preload("Movie").Where("user_id = ?", userID).Order("created_at").Find(&entries).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to read the library"})
	}

	rows := make([]libraryRow, 0, len(entries))
	for _, e := range entries {
		date := e.Movie.ReleaseDate
		if date == "" {
			date = e.Movie.FirstAirDate
		}
		year := ""
		if len(date) >= 4 {
			year = date[:4]
		}
		rows = append(rows, libraryRow{
			TMDBID: e.Movie.TMDBID, MediaType: e.Movie.MediaType, Title: e.Movie.Title, Year: year,
			Status: e.Status, Rating: e.Rating, Favorite: e.Favorite,
			SeasonWatched: e.SeasonWatched, EpisodesWatched: e.EpisodesWatched,
			Review: e.Review, Notes: e.Notes,
			StartedAt: e.StartedAt, CompletedAt: e.CompletedAt, LastWatchedAt: e.LastWatchedAt,
		})
	}

	stamp := time.Now().Format("2006-01-02")
	if c.Query("format") == "json" {
		c.Set(fiber.HeaderContentDisposition, fmt.Sprintf(`attachment; filename="cinelog-library-%s.json"`, stamp))
		return c.JSON(libraryExport{ExportedAt: time.Now().UTC(), Items: rows})
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write(csvHeader)
	for _, r := range rows {
		_ = w.Write([]string{
			strconv.Itoa(r.TMDBID), r.MediaType, r.Title, r.Year, r.Status,
			strconv.FormatFloat(r.Rating, 'f', -1, 64), strconv.FormatBool(r.Favorite),
			strconv.Itoa(r.SeasonWatched), strconv.Itoa(r.EpisodesWatched),
			r.Review, r.Notes, timeCell(r.StartedAt), timeCell(r.CompletedAt), timeCell(r.LastWatchedAt),
		})
	}
	w.Flush()
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set(fiber.HeaderContentDisposition, fmt.Sprintf(`attachment; filename="cinelog-library-%s.csv"`, stamp))
	return c.Send(buf.Bytes())
}

// parseImport reads rows from a Cinelog export, JSON or CSV. Unknown CSV
// columns are ignored, so a file edited in a spreadsheet still loads.
func parseImport(data []byte, filename string) ([]libraryRow, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("the file is empty")
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		var wrapped libraryExport
		if trimmed[0] == '{' {
			if err := json.Unmarshal(trimmed, &wrapped); err != nil {
				return nil, fmt.Errorf("not a Cinelog JSON export")
			}
			return wrapped.Items, nil
		}
		var rows []libraryRow
		if err := json.Unmarshal(trimmed, &rows); err != nil {
			return nil, fmt.Errorf("not a Cinelog JSON export")
		}
		return rows, nil
	}

	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(trimmed, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("could not read the CSV header")
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(rec []string, name string) string {
		if i, ok := col[name]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	if format := externalFormat(col); format != "" {
		return parseExternal(format, filename, r, get)
	}
	if _, ok := col["tmdb_id"]; !ok {
		return nil, fmt.Errorf("the CSV is not a Cinelog, Letterboxd or IMDb export")
	}
	var rows []libraryRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("the CSV is malformed")
		}
		id, _ := strconv.Atoi(get(rec, "tmdb_id"))
		rating, _ := strconv.ParseFloat(get(rec, "rating"), 64)
		season, _ := strconv.Atoi(get(rec, "season_watched"))
		episodes, _ := strconv.Atoi(get(rec, "episodes_watched"))
		rows = append(rows, libraryRow{
			TMDBID: id, MediaType: get(rec, "media_type"), Title: get(rec, "title"), Year: get(rec, "year"),
			Status: get(rec, "status"), Rating: rating, Favorite: strings.EqualFold(get(rec, "favorite"), "true"),
			SeasonWatched: season, EpisodesWatched: episodes,
			Review: get(rec, "review"), Notes: get(rec, "notes"),
			StartedAt: parseTimeCell(get(rec, "started_at")), CompletedAt: parseTimeCell(get(rec, "completed_at")),
			LastWatchedAt: parseTimeCell(get(rec, "last_watched_at")),
		})
	}
	return rows, nil
}

// ImportLibrary adds the titles of an export file to the library. Titles that
// are already in it are left as they are; new titles get their details from
// TMDB in the background.
func ImportLibrary(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	data := c.Body()
	filename := ""
	if fh, err := c.FormFile("file"); err == nil {
		filename = fh.Filename
		if fh.Size > maxImportBytes {
			return c.Status(400).JSON(fiber.Map{"error": "The file is larger than 5 MB"})
		}
		f, err := fh.Open()
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Could not read the file"})
		}
		data, err = io.ReadAll(io.LimitReader(f, maxImportBytes+1))
		f.Close()
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Could not read the file"})
		}
	}
	if len(data) > maxImportBytes {
		return c.Status(400).JSON(fiber.Map{"error": "The file is larger than 5 MB"})
	}

	rows, err := parseImport(data, filename)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Could not import: " + err.Error()})
	}
	limit := maxImportRows
	if len(rows) > 0 && rows[0].lookup != nil {
		limit = maxExternalRows
	}
	if len(rows) > limit {
		return c.Status(400).JSON(fiber.Map{"error": fmt.Sprintf("The file has more than %d titles", limit)})
	}
	unmatched := resolveLookups(rows)

	imported, skipped, invalid := 0, 0, 0
	var created []uint
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		for _, r := range rows {
			if r.lookup != nil && r.TMDBID == 0 {
				continue // counted in unmatched
			}
			if r.TMDBID <= 0 || (r.MediaType != "movie" && r.MediaType != "tv") {
				invalid++
				continue
			}
			var media models.Movie
			err := tx.Where("tmdb_id = ? AND media_type = ?", r.TMDBID, r.MediaType).First(&media).Error
			if err == gorm.ErrRecordNotFound {
				title := r.Title
				if title == "" {
					title = fmt.Sprintf("TMDB %d", r.TMDBID)
				}
				media = models.Movie{TMDBID: r.TMDBID, MediaType: r.MediaType, Title: title}
				if err := tx.Create(&media).Error; err != nil {
					return err
				}
				created = append(created, media.ID)
			} else if err != nil {
				return err
			}

			var existing int64
			tx.Model(&models.UserMediaEntry{}).Where("user_id = ? AND movie_id = ?", userID, media.ID).Count(&existing)
			if existing > 0 {
				skipped++
				continue
			}
			entry := models.UserMediaEntry{
				UserID: userID, MovieID: media.ID,
				Status: normalizeStatus(r.Status), Rating: normalizeRating(r.Rating), Favorite: r.Favorite,
				SeasonWatched: max(r.SeasonWatched, 1), EpisodesWatched: max(r.EpisodesWatched, 0),
				Review: r.Review, Notes: r.Notes,
				StartedAt: r.StartedAt, CompletedAt: r.CompletedAt, LastWatchedAt: r.LastWatchedAt,
				IsPublicFeed: true, VisibilityReview: "public", VisibilityRating: "public", VisibilityFavorite: "public",
			}
			if entry.Status == "completed" && entry.CompletedAt == nil {
				now := time.Now()
				entry.CompletedAt = &now
			}
			if err := tx.Create(&entry).Error; err != nil {
				return err
			}
			imported++
		}
		return nil
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Import failed, nothing was saved"})
	}
	for _, id := range created {
		enrichMediaAsync(id)
	}
	return c.JSON(fiber.Map{"imported": imported, "skipped": skipped, "invalid": invalid, "unmatched": unmatched})
}
