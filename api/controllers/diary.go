package controllers

import (
	"sort"
	"time"

	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

const maxRewatches = 500

// ownEntry loads a library entry of the signed-in user. With ok false the
// response is already written and err is what the handler should return.
func ownEntry(c *fiber.Ctx) (entry models.UserMediaEntry, ok bool, err error) {
	userID, err := GetContextUserID(c)
	if err != nil {
		return entry, false, err
	}
	if database.DB.Where("id = ? AND user_id = ?", c.Params("id"), userID).First(&entry).Error != nil {
		return entry, false, c.Status(404).JSON(fiber.Map{"error": "Library entry not found"})
	}
	return entry, true, nil
}

func GetRewatches(c *fiber.Ctx) error {
	entry, ok, err := ownEntry(c)
	if !ok {
		return err
	}
	rows := []models.Rewatch{}
	database.DB.Where("user_media_entry_id = ?", entry.ID).Order("watched_at desc").Find(&rows)
	return c.JSON(fiber.Map{"success": true, "data": rows})
}

// AddRewatch logs another viewing of a watched title, today or on the given
// date ("2026-12-24").
func AddRewatch(c *fiber.Ctx) error {
	entry, ok, err := ownEntry(c)
	if !ok {
		return err
	}
	if entry.Status != "completed" {
		return c.Status(400).JSON(fiber.Map{"error": "Mark the title watched first"})
	}
	var input struct {
		Date string `json:"date"`
	}
	_ = c.BodyParser(&input)

	at := time.Now()
	if input.Date != "" {
		day, err := time.Parse("2006-01-02", input.Date)
		// A day ahead is allowed for users east of the server's time zone.
		if err != nil || day.After(at.AddDate(0, 0, 1)) || day.Year() < 1900 {
			return c.Status(400).JSON(fiber.Map{"error": "Pick a date that is not in the future"})
		}
		// Noon keeps the day the same in every time zone the diary may use.
		at = day.Add(12 * time.Hour)
	}

	var count int64
	database.DB.Model(&models.Rewatch{}).Where("user_media_entry_id = ?", entry.ID).Count(&count)
	if count >= maxRewatches {
		return c.Status(400).JSON(fiber.Map{"error": "That is a lot of rewatches"})
	}
	row := models.Rewatch{UserMediaEntryID: entry.ID, WatchedAt: at}
	if err := database.DB.Create(&row).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not log the rewatch"})
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": row})
}

func DeleteRewatch(c *fiber.Ctx) error {
	entry, ok, err := ownEntry(c)
	if !ok {
		return err
	}
	res := database.DB.Where("id = ? AND user_media_entry_id = ?", c.Params("rewatchId"), entry.ID).Delete(&models.Rewatch{})
	if res.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Rewatch not found"})
	}
	return c.JSON(fiber.Map{"success": true})
}

type diaryItem struct {
	Kind       string  `json:"kind"` // episodes, finished or rewatch
	EntryID    uint    `json:"entry_id"`
	TMDBID     int     `json:"tmdb_id"`
	MediaType  string  `json:"media_type"`
	Title      string  `json:"title"`
	PosterPath string  `json:"poster_path"`
	Rating     float64 `json:"rating"`
	Episodes   int     `json:"episodes,omitempty"`
	at         time.Time
}

type diaryDay struct {
	Date  string      `json:"date"`
	Items []diaryItem `json:"items"`
}

// GetDiary lists what the user watched in one month, day by day, newest first:
// episodes ticked off, titles finished and rewatches. The days follow the
// time zone in ?tz (an IANA name), or UTC.
func GetDiary(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	loc, err := time.LoadLocation(c.Query("tz", "UTC"))
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	month := c.Query("month", now.Format("2006-01"))
	start, err := time.ParseInLocation("2006-01", month, loc)
	if err != nil || start.Year() < 1900 {
		return c.Status(400).JSON(fiber.Map{"error": "month must look like 2026-12"})
	}
	end := start.AddDate(0, 1, 0)

	var entries []models.UserMediaEntry
	database.DB.Preload("Movie").Where("user_id = ?", userID).Find(&entries)
	byID := make(map[uint]*models.UserMediaEntry, len(entries))
	ids := make([]uint, 0, len(entries))
	for i := range entries {
		byID[entries[i].ID] = &entries[i]
		ids = append(ids, entries[i].ID)
	}

	var watches []models.EpisodeWatch
	var rewatches []models.Rewatch
	if len(ids) > 0 {
		database.DB.Where("user_media_entry_id IN ? AND watched_at >= ? AND watched_at < ?", ids, start, end).
			Find(&watches)
		database.DB.Where("user_media_entry_id IN ? AND watched_at >= ? AND watched_at < ?", ids, start, end).
			Find(&rewatches)
	}

	days := map[string][]diaryItem{}
	base := func(e *models.UserMediaEntry, kind string, at time.Time) diaryItem {
		return diaryItem{Kind: kind, EntryID: e.ID, TMDBID: e.Movie.TMDBID, MediaType: e.Movie.MediaType,
			Title: e.Movie.Title, PosterPath: e.Movie.PosterPath, Rating: e.Rating, at: at}
	}

	// Episodes of one show on one day become a single line.
	type showDay struct {
		entry uint
		day   string
	}
	runs := map[showDay]*diaryItem{}
	for _, w := range watches {
		e := byID[w.UserMediaEntryID]
		if e == nil {
			continue
		}
		local := w.WatchedAt.In(loc)
		key := showDay{e.ID, local.Format("2006-01-02")}
		if run := runs[key]; run != nil {
			run.Episodes++
			if local.After(run.at) {
				run.at = local
			}
			continue
		}
		item := base(e, "episodes", local)
		item.Episodes = 1
		runs[key] = &item
	}
	for key, run := range runs {
		days[key.day] = append(days[key.day], *run)
	}

	for i := range entries {
		e := &entries[i]
		if e.Status == "completed" && e.CompletedAt != nil && !e.CompletedAt.Before(start) && e.CompletedAt.Before(end) {
			local := e.CompletedAt.In(loc)
			days[local.Format("2006-01-02")] = append(days[local.Format("2006-01-02")], base(e, "finished", local))
		}
	}
	for _, r := range rewatches {
		if e := byID[r.UserMediaEntryID]; e != nil {
			local := r.WatchedAt.In(loc)
			days[local.Format("2006-01-02")] = append(days[local.Format("2006-01-02")], base(e, "rewatch", local))
		}
	}

	out := make([]diaryDay, 0, len(days))
	for date, items := range days {
		sort.SliceStable(items, func(a, b int) bool { return items[a].at.After(items[b].at) })
		out = append(out, diaryDay{Date: date, Items: items})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Date > out[b].Date })

	return c.JSON(fiber.Map{"success": true, "month": start.Format("2006-01"), "days": out})
}
