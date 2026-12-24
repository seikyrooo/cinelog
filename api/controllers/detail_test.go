package controllers

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestMediaDetailExtras(t *testing.T) {
	setupTestDB(t)
	fakeTMDBRoutes(t, map[string]string{
		"/3/movie/438631": `{"id":438631,"title":"Dune","tagline":"Beyond fear, destiny awaits.","runtime":155,
			"genres":[{"id":878,"name":"Science Fiction"},{"id":12,"name":"Adventure"}],
			"belongs_to_collection":{"id":726871,"name":"Dune Collection"},
			"credits":{"cast":[{"name":"Timothée Chalamet","character":"Paul Atreides","profile_path":"/t.jpg"}],"crew":[{"id":137427,"name":"Denis Villeneuve","job":"Director"}]},
			"videos":{"results":[{"key":"teaser1","site":"YouTube","type":"Teaser","official":true},{"key":"fan","site":"YouTube","type":"Trailer","official":false},{"key":"main","site":"YouTube","type":"Trailer","official":true},{"key":"v","site":"Vimeo","type":"Trailer","official":true}]},
			"release_dates":{"results":[{"iso_3166_1":"US","release_dates":[{"certification":"PG-13"}]},{"iso_3166_1":"ID","release_dates":[{"certification":""},{"certification":"13+"}]}]}}`,
		"/3/tv/1396": `{"id":1396,"name":"Breaking Bad","episode_run_time":[47],"created_by":[{"id":66633,"name":"Vince Gilligan"}],
			"seasons":[{"season_number":0,"name":"Specials","episode_count":9},{"season_number":1,"name":"Season 1","episode_count":7,"air_date":"2008-01-20"}],
			"content_ratings":{"results":[{"iso_3166_1":"US","rating":"TV-MA"}]}}`,
		"/3/collection/726871": `{"id":726871,"name":"Dune Collection","parts":[
			{"id":693134,"title":"Dune: Part Two","release_date":"2024-02-27","poster_path":"/b.jpg"},
			{"id":1,"title":"Dune: Part Three","release_date":"","poster_path":"/c.jpg"},
			{"id":438631,"title":"Dune","release_date":"2021-09-15","poster_path":"/a.jpg"}]}`,
	})
	app := fiber.New()
	app.Get("/detail", GetMediaDetail)
	app.Get("/collection", GetMovieCollection)
	read := func(path string) map[string]any {
		res, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		var body map[string]any
		json.Unmarshal(raw, &body)
		return body["data"].(map[string]any)
	}

	d := read("/detail?id=438631&type=movie")
	if d["tagline"] != "Beyond fear, destiny awaits." || d["runtime"].(float64) != 155 || d["director"] != "Denis Villeneuve" {
		t.Fatalf("basics: %v", d)
	}
	if d["certification"] != "13+" || d["certification_country"] != "ID" {
		t.Errorf("rating: %v %v", d["certification"], d["certification_country"])
	}
	if d["trailer"].(map[string]any)["key"] != "main" {
		t.Errorf("trailer: %v", d["trailer"])
	}
	if d["collection"].(map[string]any)["name"] != "Dune Collection" || len(d["genres"].([]any)) != 2 {
		t.Errorf("collection or genres: %v %v", d["collection"], d["genres"])
	}
	if m := d["makers"].([]any)[0].(map[string]any); m["id"].(float64) != 137427 || m["name"] != "Denis Villeneuve" {
		t.Errorf("makers: %v", d["makers"])
	}
	if c := d["cast_list"].([]any)[0].(map[string]any); c["character"] != "Paul Atreides" || c["profile_path"] != "/t.jpg" {
		t.Errorf("cast: %v", c)
	}

	tv := read("/detail?id=1396&type=tv")
	if tv["certification"] != "TV-MA" || tv["certification_country"] != "US" || tv["runtime"].(float64) != 47 || tv["director"] != "Vince Gilligan" {
		t.Errorf("tv: %v", tv)
	}
	if s := tv["seasons"].([]any); len(s) != 1 || tv["trailer"] != nil || tv["collection"] != nil {
		t.Errorf("tv seasons/trailer/collection: %v %v %v", s, tv["trailer"], tv["collection"])
	}

	col := read("/collection?id=726871")
	var titles []string
	for _, p := range col["parts"].([]any) {
		titles = append(titles, p.(map[string]any)["title"].(string))
	}
	if len(titles) != 3 || titles[0] != "Dune" || titles[2] != "Dune: Part Three" {
		t.Errorf("collection order: %v", titles)
	}
}
