package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestPersonFilmography(t *testing.T) {
	setupTestDB(t)
	fakeTMDBRoutes(t, map[string]string{
		"/3/person/525": `{"id":525,"name":"Christopher Nolan","known_for_department":"Directing","profile_path":"/n.jpg",
			"combined_credits":{
				"cast":[
					{"id":1,"media_type":"tv","name":"The Tonight Show","character":"Self","genre_ids":[10767],"first_air_date":"2014-02-17"},
					{"id":2,"media_type":"movie","title":"Following","character":"Cop","release_date":"1998-09-12"}
				],
				"crew":[
					{"id":2,"media_type":"movie","title":"Following","job":"Director","department":"Directing","release_date":"1998-09-12"},
					{"id":2,"media_type":"movie","title":"Following","job":"Writer","department":"Writing","release_date":"1998-09-12"},
					{"id":3,"media_type":"movie","title":"Oppenheimer","job":"Director","department":"Directing","release_date":"2023-07-19","vote_count":9000},
					{"id":4,"media_type":"movie","title":"The Odyssey","job":"Director","department":"Directing","release_date":""}
				]}}`,
	})
	app := fiber.New()
	app.Get("/person", GetPerson)
	res, err := app.Test(httptest.NewRequest("GET", "/person?id=525", nil))
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("status %v, err %v", res.StatusCode, err)
	}
	raw, _ := io.ReadAll(res.Body)
	var body struct {
		Data struct {
			Name    string `json:"name"`
			Credits []struct {
				Title       string   `json:"title"`
				Character   string   `json:"character"`
				Jobs        []string `json:"jobs"`
				Departments []string `json:"departments"`
			} `json:"credits"`
		} `json:"data"`
	}
	json.Unmarshal(raw, &body)
	got := body.Data.Credits
	if body.Data.Name != "Christopher Nolan" || len(got) != 3 {
		t.Fatalf("talk show not dropped or titles not merged: %+v", got)
	}
	if got[0].Title != "Oppenheimer" || got[1].Title != "Following" || got[2].Title != "The Odyssey" {
		t.Errorf("order newest first, undated last: %v, %v, %v", got[0].Title, got[1].Title, got[2].Title)
	}
	f := got[1]
	if len(f.Departments) != 3 || f.Character != "Cop" || len(f.Jobs) != 2 || f.Jobs[0] != "Director" {
		t.Errorf("Following should hold acting, directing and writing: %+v", f)
	}

	if res, _ := app.Test(httptest.NewRequest("GET", "/person?id=abc", nil)); res.StatusCode != 400 {
		t.Errorf("bad id: %d", res.StatusCode)
	}
}

func TestPersonTellsMissingFromUnreachable(t *testing.T) {
	resetCache()
	t.Cleanup(resetCache)
	original := tmdbHttpClient.Transport
	tmdbHttpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/3/person/1":
			return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(`{"success":false}`))}, nil
		case "/3/person/2":
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		return nil, errors.New("connection refused")
	})
	t.Cleanup(func() { tmdbHttpClient.Transport = original })

	app := fiber.New()
	app.Get("/person", GetPerson)
	for id, want := range map[string]int{"1": 404, "2": 502, "3": 502} {
		res, err := app.Test(httptest.NewRequest("GET", "/person?id="+id, nil))
		if err != nil || res.StatusCode != want {
			t.Errorf("person %s: status %v, want %d (err %v)", id, res.StatusCode, want, err)
		}
	}
}
