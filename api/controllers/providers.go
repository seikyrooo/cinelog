package controllers

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

const providersTTL = 24 * time.Hour

type watchProvider struct {
	ID       int    `json:"provider_id"`
	Name     string `json:"provider_name"`
	LogoPath string `json:"logo_path"`
	Priority int    `json:"display_priority"`
}

// regionProviders is one country's entry in TMDB's watch provider data, which
// TMDB takes from JustWatch.
type regionProviders struct {
	Link     string          `json:"link"`
	Flatrate []watchProvider `json:"flatrate"`
	Free     []watchProvider `json:"free"`
	Ads      []watchProvider `json:"ads"`
	Rent     []watchProvider `json:"rent"`
	Buy      []watchProvider `json:"buy"`
}

var regionCode = regexp.MustCompile(`^[A-Z]{2}$`)

// GetWatchProviders lists where a title can be streamed, rented or bought in one
// country (?region=, Indonesia by default).
func GetWatchProviders(c *fiber.Ctx) error {
	id := c.QueryInt("id")
	mediaType := c.Query("type", "movie")
	region := strings.ToUpper(c.Query("region", "ID"))
	if id <= 0 || (mediaType != "movie" && mediaType != "tv") || !regionCode.MatchString(region) {
		return c.Status(400).JSON(fiber.Map{"error": "id, type (movie or tv) and a two-letter region are required"})
	}

	key := fmt.Sprintf("providers:%s:%d", mediaType, id)
	var all map[string]regionProviders
	if cached, ok := getFromCache(key); ok {
		all = cached.(map[string]regionProviders)
	} else {
		var res struct {
			Results map[string]regionProviders `json:"results"`
		}
		if err := tmdbGetRetry(fmt.Sprintf("/%s/%d/watch/providers", mediaType, id), nil, &res); err != nil {
			return c.Status(502).JSON(fiber.Map{"error": "Could not reach TMDB"})
		}
		all = res.Results
		saveToCache(key, all, providersTTL)
	}

	data, ok := all[region]
	return c.JSON(fiber.Map{"success": true, "region": region, "available": ok, "data": data})
}
