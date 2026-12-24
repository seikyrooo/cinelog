package controllers

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"time"

	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

// A universe is a fixed set of titles read from TMDB: one or more of its
// collections (film series), or everything a studio made. The ids were checked
// against the TMDB API; studio lists skip documentaries, shorts and titles with
// few votes, which is where TMDB's company credits get noisy.
type universe struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	collections []int
	companies   string // TMDB company ids joined by "|"
	withSeries  bool
}

var universes = []universe{
	{Slug: "marvel-studios", Name: "Marvel Studios", Description: "Films and series credited to Marvel Studios on TMDB.", companies: "420", withSeries: true},
	{Slug: "dc", Name: "DC", Description: "Films and series credited to DC Films, DC Entertainment or DC Studios on TMDB.", companies: "128064|9993|429|184898", withSeries: true},
	{Slug: "star-wars", Name: "Star Wars", Description: "The Star Wars film saga.", collections: []int{10}},
	{Slug: "wizarding-world", Name: "Wizarding World", Description: "Harry Potter and Fantastic Beasts.", collections: []int{1241, 435259}},
	{Slug: "middle-earth", Name: "Middle-earth", Description: "The Lord of the Rings and The Hobbit.", collections: []int{119, 121938}},
	{Slug: "james-bond", Name: "James Bond", Description: "Every Bond film.", collections: []int{645}},
	{Slug: "mission-impossible", Name: "Mission: Impossible", Description: "The Mission: Impossible films.", collections: []int{87359}},
	{Slug: "fast-and-furious", Name: "Fast & Furious", Description: "The Fast & Furious films.", collections: []int{9485}},
	{Slug: "john-wick", Name: "John Wick", Description: "The John Wick films.", collections: []int{404609}},
	{Slug: "jurassic-park", Name: "Jurassic Park", Description: "Jurassic Park and Jurassic World.", collections: []int{328}},
	{Slug: "the-conjuring", Name: "The Conjuring", Description: "The Conjuring films.", collections: []int{313086}},
	{Slug: "pixar", Name: "Pixar", Description: "Feature films credited to Pixar on TMDB.", companies: "3"},
	{Slug: "studio-ghibli", Name: "Studio Ghibli", Description: "Feature films credited to Studio Ghibli on TMDB.", companies: "10342"},
}

const universeTTL = 12 * time.Hour

type universeCard struct {
	universe
	BackdropPath string `json:"backdrop_path"`
	Count        int    `json:"count"`
}

func findUniverse(slug string) (universe, bool) {
	for _, u := range universes {
		if u.Slug == slug {
			return u, true
		}
	}
	return universe{}, false
}

// universeItems returns the titles of a universe in release order, oldest first.
func universeItems(u universe) ([]models.TMDBMedia, error) {
	key := "universe:" + u.Slug
	if cached, ok := getFromCache(key); ok {
		return cached.([]models.TMDBMedia), nil
	}

	var items []models.TMDBMedia
	for _, id := range u.collections {
		var col struct {
			Parts []models.TMDBMedia `json:"parts"`
		}
		if err := tmdbGetRetry("/collection/"+strconv.Itoa(id), nil, &col); err != nil {
			return nil, err
		}
		items = append(items, sanitizeTMDBResults(col.Parts, "movie")...)
	}
	if u.companies != "" {
		kinds := []string{"movie"}
		if u.withSeries {
			kinds = append(kinds, "tv")
		}
		for _, kind := range kinds {
			found, err := companyTitles(u.companies, kind)
			if err != nil {
				return nil, err
			}
			items = append(items, found...)
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i].ReleaseDate, items[j].ReleaseDate
		if a == "" || b == "" {
			return b == "" && a != ""
		}
		return a < b
	})
	saveToCache(key, items, universeTTL)
	return items, nil
}

// companyTitles reads up to five pages of a studio's titles from TMDB discover.
func companyTitles(companies, kind string) ([]models.TMDBMedia, error) {
	q := url.Values{
		"with_companies": {companies},
		"without_genres": {"99"}, // documentaries
		"sort_by":        {"popularity.desc"},
	}
	if kind == "movie" {
		q.Set("vote_count.gte", "500")
		q.Set("with_runtime.gte", "60")
	} else {
		q.Set("vote_count.gte", "100")
	}
	var all []models.TMDBMedia
	for page := 1; page <= 5; page++ {
		q.Set("page", strconv.Itoa(page))
		var res models.TMDBResponse
		if err := tmdbGetRetry("/discover/"+kind, q, &res); err != nil {
			return nil, err
		}
		all = append(all, sanitizeTMDBResults(res.Results, kind)...)
		if page >= res.TotalPages {
			break
		}
	}
	return all, nil
}

// GetUniverses lists the universes with a backdrop from their best-known title.
func GetUniverses(c *fiber.Ctx) error {
	cards := make([]universeCard, len(universes))
	var wg sync.WaitGroup
	for i, u := range universes {
		cards[i] = universeCard{universe: u}
		wg.Add(1)
		go func(i int, u universe) {
			defer wg.Done()
			items, err := universeItems(u)
			if err != nil {
				return
			}
			cards[i].Count = len(items)
			best := -1.0
			for _, it := range items {
				if it.BackdropPath != "" && it.VoteAverage > best {
					best = it.VoteAverage
					cards[i].BackdropPath = it.BackdropPath
				}
			}
		}(i, u)
	}
	wg.Wait()
	return c.JSON(fiber.Map{"success": true, "data": cards})
}

// GetUniverse returns one universe and its titles.
func GetUniverse(c *fiber.Ctx) error {
	u, ok := findUniverse(c.Params("slug"))
	if !ok {
		return c.Status(404).JSON(fiber.Map{"error": "Unknown universe"})
	}
	items, err := universeItems(u)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": fmt.Sprintf("Could not load %s from TMDB", u.Name)})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"slug": u.Slug, "name": u.Name, "description": u.Description, "items": items,
	}})
}
