package controllers

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxCollectionsPerUser = 100
	maxCollectionItems    = 500
	maxCollectionName     = 80
	maxCollectionNote     = 500
)

// collectionTitle is the part of a TMDB title the clients send along, enough to
// show a poster before the background lookup fills in the rest.
type collectionTitle struct {
	TMDBID       int     `json:"tmdb_id"`
	MediaType    string  `json:"media_type"`
	Title        string  `json:"title"`
	Overview     string  `json:"overview"`
	PosterPath   string  `json:"poster_path"`
	BackdropPath string  `json:"backdrop_path"`
	ReleaseDate  string  `json:"release_date"`
	VoteAverage  float64 `json:"vote_average"`
}

type collectionInput struct {
	Name        *string           `json:"name"`
	Description *string           `json:"description"`
	IsPublic    *bool             `json:"is_public"`
	Items       []collectionTitle `json:"items"`
}

// findOrCreateMedia returns the media row of a TMDB title, creating it when new.
func findOrCreateMedia(tx *gorm.DB, t collectionTitle) (models.Media, bool, error) {
	var media models.Media
	err := tx.Where("tmdb_id = ? AND media_type = ?", t.TMDBID, t.MediaType).First(&media).Error
	if err == nil {
		return media, false, nil
	}
	if err != gorm.ErrRecordNotFound {
		return media, false, err
	}
	media = models.Media{
		TMDBID: t.TMDBID, MediaType: t.MediaType, Title: t.Title, Overview: t.Overview,
		PosterPath: t.PosterPath, BackdropPath: t.BackdropPath, VoteAverage: t.VoteAverage,
	}
	if t.MediaType == "tv" {
		media.FirstAirDate = t.ReleaseDate
	} else {
		media.ReleaseDate = t.ReleaseDate
	}
	return media, true, tx.Create(&media).Error
}

func validTitle(t collectionTitle) bool {
	return t.TMDBID > 0 && (t.MediaType == "movie" || t.MediaType == "tv") && strings.TrimSpace(t.Title) != ""
}

// addTitles puts titles into a collection, skipping ones already in it.
func addTitles(tx *gorm.DB, collectionID uint, titles []collectionTitle) (created []uint, err error) {
	now := time.Now()
	var last int
	tx.Model(&models.CollectionItem{}).Where("collection_id = ?", collectionID).
		Select("COALESCE(MAX(position), 0)").Scan(&last)
	for i, t := range titles {
		if !validTitle(t) {
			continue
		}
		media, isNew, err := findOrCreateMedia(tx, t)
		if err != nil {
			return nil, err
		}
		if isNew {
			created = append(created, media.ID)
		}
		// Later titles get a later time so a batch keeps its order.
		item := models.CollectionItem{CollectionID: collectionID, MovieID: media.ID,
			AddedAt: now.Add(time.Duration(i) * time.Millisecond), Position: last + i + 1}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&item).Error; err != nil {
			return nil, err
		}
	}
	return created, nil
}

// ownCollection loads a collection of the signed-in user. With ok false the
// response is already written and err is what the handler should return.
func ownCollection(c *fiber.Ctx) (col models.Collection, ok bool, err error) {
	userID, err := GetContextUserID(c)
	if err != nil {
		return col, false, err
	}
	id, _ := strconv.Atoi(c.Params("id"))
	if database.DB.Where("id = ? AND user_id = ?", id, userID).First(&col).Error != nil {
		return col, false, c.Status(404).JSON(fiber.Map{"error": "Collection not found"})
	}
	return col, true, nil
}

// collectionSummaries adds the title count and the first four posters to each
// collection. With hasMedia > 0 it also says whether that title is in it.
// Three queries in all, however many collections there are.
func collectionSummaries(cols []models.Collection, hasMedia uint) []fiber.Map {
	ids := make([]uint, len(cols))
	for i, col := range cols {
		ids[i] = col.ID
	}
	counts := countBy(&models.CollectionItem{}, "collection_id", ids)

	posters := make(map[uint][]string, len(cols))
	if len(ids) > 0 {
		var rows []struct {
			CollectionID uint
			PosterPath   string
		}
		database.DB.Model(&models.CollectionItem{}).
			Select("collection_items.collection_id, movies.poster_path").
			Joins("JOIN movies ON movies.id = collection_items.movie_id").
			Where("collection_items.collection_id IN ? AND movies.poster_path <> ''", ids).
			Order("collection_items.collection_id, collection_items.position, collection_items.added_at").
			Scan(&rows)
		for _, r := range rows {
			if len(posters[r.CollectionID]) < 4 {
				posters[r.CollectionID] = append(posters[r.CollectionID], r.PosterPath)
			}
		}
	}

	holding := map[uint]bool{}
	if hasMedia > 0 && len(ids) > 0 {
		var with []uint
		database.DB.Model(&models.CollectionItem{}).
			Where("collection_id IN ? AND movie_id = ?", ids, hasMedia).
			Pluck("collection_id", &with)
		for _, id := range with {
			holding[id] = true
		}
	}

	out := make([]fiber.Map, 0, len(cols))
	for _, col := range cols {
		p := posters[col.ID]
		if p == nil {
			p = []string{}
		}
		row := fiber.Map{
			"id": col.ID, "name": col.Name, "description": col.Description, "is_public": col.IsPublic,
			"count": counts[col.ID], "posters": p, "updated_at": col.UpdatedAt,
		}
		if hasMedia > 0 {
			row["has_title"] = holding[col.ID]
		}
		out = append(out, row)
	}
	return out
}

func cleanName(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxCollectionName {
		s = string(r[:maxCollectionName])
	}
	return s
}

func cleanNote(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxCollectionNote {
		s = string(r[:maxCollectionNote])
	}
	return s
}

// GetMyCollections lists the signed-in user's collections. ?tmdb_id=&type= marks
// the ones that already hold that title, for the "add to collection" picker.
func GetMyCollections(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	var cols []models.Collection
	database.DB.Where("user_id = ?", userID).Order("updated_at desc").Find(&cols)

	var mediaID uint
	if tmdbID := c.QueryInt("tmdb_id"); tmdbID > 0 {
		var media models.Media
		if database.DB.Select("id").Where("tmdb_id = ? AND media_type = ?", tmdbID, c.Query("type", "movie")).First(&media).Error == nil {
			mediaID = media.ID
		} else {
			mediaID = ^uint(0) // a title no collection can hold yet
		}
	}
	return c.JSON(fiber.Map{"success": true, "data": collectionSummaries(cols, mediaID)})
}

// CreateCollection makes a collection, optionally filled with titles at once.
func CreateCollection(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	var input collectionInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON input"})
	}
	if input.Name == nil || cleanName(*input.Name) == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Give the collection a name"})
	}
	if len(input.Items) > maxCollectionItems {
		return c.Status(400).JSON(fiber.Map{"error": "A collection holds at most 500 titles"})
	}
	var owned int64
	database.DB.Model(&models.Collection{}).Where("user_id = ?", userID).Count(&owned)
	if owned >= maxCollectionsPerUser {
		return c.Status(400).JSON(fiber.Map{"error": "You already have 100 collections"})
	}

	col := models.Collection{UserID: userID, Name: cleanName(*input.Name), IsPublic: true}
	if input.Description != nil {
		col.Description = cleanNote(*input.Description)
	}
	if input.IsPublic != nil {
		col.IsPublic = *input.IsPublic
	}
	var created []uint
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&col).Error; err != nil {
			return err
		}
		created, err = addTitles(tx, col.ID, input.Items)
		return err
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not create the collection"})
	}
	for _, id := range created {
		enrichMediaAsync(id)
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": collectionSummaries([]models.Collection{col}, 0)[0]})
}

// UpdateCollection renames a collection or changes its description or visibility.
func UpdateCollection(c *fiber.Ctx) error {
	col, ok, err := ownCollection(c)
	if !ok {
		return err
	}
	var input collectionInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON input"})
	}
	if input.Name != nil {
		if cleanName(*input.Name) == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Give the collection a name"})
		}
		col.Name = cleanName(*input.Name)
	}
	if input.Description != nil {
		col.Description = cleanNote(*input.Description)
	}
	if input.IsPublic != nil {
		col.IsPublic = *input.IsPublic
	}
	database.DB.Save(&col)
	return c.JSON(fiber.Map{"success": true, "data": collectionSummaries([]models.Collection{col}, 0)[0]})
}

func DeleteCollection(c *fiber.Ctx) error {
	col, ok, err := ownCollection(c)
	if !ok {
		return err
	}
	database.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("collection_id = ?", col.ID).Delete(&models.CollectionItem{})
		return tx.Delete(&col).Error
	})
	return c.JSON(fiber.Map{"success": true})
}

func AddCollectionItem(c *fiber.Ctx) error {
	col, ok, err := ownCollection(c)
	if !ok {
		return err
	}
	var t collectionTitle
	if err := c.BodyParser(&t); err != nil || !validTitle(t) {
		return c.Status(400).JSON(fiber.Map{"error": "A title needs tmdb_id, media_type and title"})
	}
	var count int64
	database.DB.Model(&models.CollectionItem{}).Where("collection_id = ?", col.ID).Count(&count)
	if count >= maxCollectionItems {
		return c.Status(400).JSON(fiber.Map{"error": "A collection holds at most 500 titles"})
	}
	var created []uint
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		created, err = addTitles(tx, col.ID, []collectionTitle{t})
		if err == nil {
			err = tx.Model(&col).Update("updated_at", time.Now()).Error
		}
		return err
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not add the title"})
	}
	for _, id := range created {
		enrichMediaAsync(id)
	}
	return c.JSON(fiber.Map{"success": true})
}

// RemoveCollectionItem takes a title out, named by its TMDB type and id.
func RemoveCollectionItem(c *fiber.Ctx) error {
	col, ok, err := ownCollection(c)
	if !ok {
		return err
	}
	var media models.Media
	if database.DB.Select("id").Where("tmdb_id = ? AND media_type = ?", c.Params("tmdbId"), c.Params("type")).First(&media).Error == nil {
		database.DB.Where("collection_id = ? AND movie_id = ?", col.ID, media.ID).Delete(&models.CollectionItem{})
		database.DB.Model(&col).Update("updated_at", time.Now())
	}
	return c.JSON(fiber.Map{"success": true})
}

// ReorderCollection puts the titles of a collection in the order given as
// {"order": [{"media_type": "movie", "tmdb_id": 603}, ...]}. Titles left out
// keep their order after the listed ones.
func ReorderCollection(c *fiber.Ctx) error {
	col, ok, err := ownCollection(c)
	if !ok {
		return err
	}
	var input struct {
		Order []struct {
			MediaType string `json:"media_type"`
			TMDBID    int    `json:"tmdb_id"`
		} `json:"order"`
	}
	if err := c.BodyParser(&input); err != nil || len(input.Order) > maxCollectionItems {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order"})
	}
	var items []models.CollectionItem
	database.DB.Preload("Movie").Where("collection_id = ?", col.ID).Order("position, added_at").Find(&items)

	rank := map[string]int{}
	for i, t := range input.Order {
		rank[fmt.Sprintf("%s:%d", t.MediaType, t.TMDBID)] = i
	}
	sort.SliceStable(items, func(a, b int) bool {
		ra, okA := rank[fmt.Sprintf("%s:%d", items[a].Movie.MediaType, items[a].Movie.TMDBID)]
		rb, okB := rank[fmt.Sprintf("%s:%d", items[b].Movie.MediaType, items[b].Movie.TMDBID)]
		if okA != okB {
			return okA
		}
		return okA && ra < rb
	})
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		for i, it := range items {
			if err := tx.Model(&models.CollectionItem{}).Where("id = ?", it.ID).Update("position", i+1).Error; err != nil {
				return err
			}
		}
		return tx.Model(&col).Update("updated_at", time.Now()).Error
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not save the order"})
	}
	return c.JSON(fiber.Map{"success": true})
}

// GetCollection shows a public collection, or a private one to its owner.
func GetCollection(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var col models.Collection
	if err := database.DB.First(&col, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Collection not found"})
	}
	viewer := getOptionalUserID(c)
	var owner models.User
	database.DB.First(&owner, col.UserID)
	if viewer != col.UserID && (!col.IsPublic || !owner.IsPublic) {
		return c.Status(404).JSON(fiber.Map{"error": "Collection not found"})
	}
	var items []models.CollectionItem
	database.DB.Preload("Movie").Where("collection_id = ?", col.ID).Order("position, added_at").Find(&items)

	titles := make([]fiber.Map, 0, len(items))
	for _, it := range items {
		m := it.Movie
		date := m.ReleaseDate
		if m.MediaType == "tv" {
			date = m.FirstAirDate
		}
		titles = append(titles, fiber.Map{
			"id": m.TMDBID, "media_type": m.MediaType, "title": m.Title,
			"overview": m.Overview, "poster_path": m.PosterPath, "backdrop_path": m.BackdropPath,
			"release_date": date, "vote_average": m.VoteAverage, "added_at": it.AddedAt,
		})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"id": col.ID, "name": col.Name, "description": col.Description, "is_public": col.IsPublic,
		"owner": publicUserResponse(owner), "is_owner": viewer == col.UserID, "items": titles,
	}})
}

// GetUserCollections lists the public collections of a user.
func GetUserCollections(c *fiber.Ctx) error {
	user, err := findUserByIdentifier(strings.TrimSpace(c.Params("username")))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}
	var cols []models.Collection
	query := database.DB.Where("user_id = ?", user.ID)
	if getOptionalUserID(c) != user.ID {
		if !user.IsPublic {
			return c.JSON(fiber.Map{"success": true, "data": []fiber.Map{}})
		}
		query = query.Where("is_public = ?", true)
	}
	query.Order("updated_at desc").Find(&cols)
	return c.JSON(fiber.Map{"success": true, "data": collectionSummaries(cols, 0)})
}
