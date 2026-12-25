package controllers

import (
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
)

type tmdbPersonCredit struct {
	ID           int     `json:"id"`
	MediaType    string  `json:"media_type"`
	Title        string  `json:"title"`
	Name         string  `json:"name"`
	PosterPath   string  `json:"poster_path"`
	BackdropPath string  `json:"backdrop_path"`
	ReleaseDate  string  `json:"release_date"`
	FirstAirDate string  `json:"first_air_date"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    int     `json:"vote_count"`
	Popularity   float64 `json:"popularity"`
	GenreIDs     []int   `json:"genre_ids"`
	Character    string  `json:"character"`
	Job          string  `json:"job"`
	Department   string  `json:"department"`
	EpisodeCount int     `json:"episode_count"`
}

type tmdbPerson struct {
	ID                 int    `json:"id"`
	Name               string `json:"name"`
	Biography          string `json:"biography"`
	Birthday           string `json:"birthday"`
	Deathday           string `json:"deathday"`
	PlaceOfBirth       string `json:"place_of_birth"`
	ProfilePath        string `json:"profile_path"`
	KnownForDepartment string `json:"known_for_department"`
	CombinedCredits    struct {
		Cast []tmdbPersonCredit `json:"cast"`
		Crew []tmdbPersonCredit `json:"crew"`
	} `json:"combined_credits"`
}

// PersonCredit is one title in a filmography. A person who both acted in and
// directed a title has one entry: the character they played, and the jobs.
type PersonCredit struct {
	models.TMDBMedia
	Character   string   `json:"character,omitempty"`
	Jobs        []string `json:"jobs"`
	Departments []string `json:"departments"`
	Episodes    int      `json:"episodes,omitempty"`
}

// TMDB genres for talk shows and news: guest spots there are not roles.
var appearanceGenres = map[int]bool{10767: true, 10763: true}

func isAppearance(c tmdbPersonCredit) bool {
	for _, g := range c.GenreIDs {
		if appearanceGenres[g] {
			return true
		}
	}
	ch := strings.ToLower(strings.TrimSpace(c.Character))
	return ch == "self" || ch == "himself" || ch == "herself" || strings.HasPrefix(ch, "self ") || strings.HasPrefix(ch, "himself ") || strings.HasPrefix(ch, "herself ")
}

func addUnique(list []string, v string) []string {
	if v == "" {
		return list
	}
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// filmography merges cast and crew credits by title, drops talk-show and news
// appearances, and orders the result newest first with undated titles last.
func filmography(p tmdbPerson) []PersonCredit {
	byKey := map[string]*PersonCredit{}
	var order []string
	add := func(c tmdbPersonCredit, dept string) {
		if c.MediaType != "movie" && c.MediaType != "tv" {
			return
		}
		key := fmt.Sprintf("%s:%d", c.MediaType, c.ID)
		pc, ok := byKey[key]
		if !ok {
			title, date := c.Title, c.ReleaseDate
			if c.MediaType == "tv" {
				title, date = c.Name, c.FirstAirDate
			}
			pc = &PersonCredit{TMDBMedia: models.TMDBMedia{
				ID: c.ID, MediaType: c.MediaType, Title: title, Name: title,
				PosterPath: c.PosterPath, BackdropPath: c.BackdropPath,
				ReleaseDate: date, VoteAverage: c.VoteAverage, VoteCount: c.VoteCount, Popularity: c.Popularity,
			}, Jobs: []string{}, Departments: []string{}}
			byKey[key] = pc
			order = append(order, key)
		}
		pc.Departments = addUnique(pc.Departments, dept)
		if dept == "Acting" {
			if pc.Character == "" {
				pc.Character = strings.TrimSpace(c.Character)
			}
		} else {
			pc.Jobs = addUnique(pc.Jobs, c.Job)
		}
		if c.EpisodeCount > pc.Episodes {
			pc.Episodes = c.EpisodeCount
		}
	}
	for _, c := range p.CombinedCredits.Cast {
		if !isAppearance(c) {
			add(c, "Acting")
		}
	}
	for _, c := range p.CombinedCredits.Crew {
		add(c, c.Department)
	}
	out := make([]PersonCredit, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].ReleaseDate, out[j].ReleaseDate
		if a == "" || b == "" {
			return a != "" && b == ""
		}
		return a > b
	})
	return out
}

// GetPerson returns an actor or filmmaker with everything they worked on.
func GetPerson(c *fiber.Ctx) error {
	id, ok := positiveIntQuery(c, "id", "")
	if !ok {
		return c.Status(400).JSON(fiber.Map{"error": "Parameter 'id' must be a positive number"})
	}
	key := fmt.Sprintf("person:%d", id)
	if cached, ok := getFromCache(key); ok {
		return c.JSON(fiber.Map{"success": true, "data": cached})
	}
	var p tmdbPerson
	err := tmdbGet(fmt.Sprintf("/person/%d", id), url.Values{"append_to_response": {"combined_credits"}}, &p)
	if errors.Is(err, errTMDBNotFound) || (err == nil && p.ID == 0) {
		return c.Status(404).JSON(fiber.Map{"error": "Person not found"})
	}
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "TMDB did not answer. Try again in a moment."})
	}
	data := fiber.Map{
		"id":                   p.ID,
		"name":                 p.Name,
		"biography":            p.Biography,
		"birthday":             p.Birthday,
		"deathday":             p.Deathday,
		"place_of_birth":       p.PlaceOfBirth,
		"profile_path":         p.ProfilePath,
		"known_for_department": p.KnownForDepartment,
		"credits":              filmography(p),
	}
	saveToCache(key, data, 24*time.Hour)
	return c.JSON(fiber.Map{"success": true, "data": data})
}
