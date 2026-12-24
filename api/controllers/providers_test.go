package controllers

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestWatchProvidersPickTheRegion(t *testing.T) {
	fakeTMDBRoutes(t, map[string]string{
		"/3/movie/77/watch/providers": `{"results":{"ID":{"link":"https://www.themoviedb.org/movie/77/watch?locale=ID","flatrate":[{"provider_id":8,"provider_name":"Netflix","logo_path":"/n.png"}]},"US":{"rent":[{"provider_id":2,"provider_name":"Apple TV Store"}]}}}`,
	})
	app := fiber.New()
	app.Get("/p", GetWatchProviders)

	read := func(query string) (int, map[string]any) {
		res, err := app.Test(httptest.NewRequest("GET", "/p?"+query, nil))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		var body map[string]any
		json.Unmarshal(raw, &body)
		return res.StatusCode, body
	}

	_, body := read("id=77&type=movie")
	data := body["data"].(map[string]any)
	if body["available"] != true || data["flatrate"].([]any)[0].(map[string]any)["provider_name"] != "Netflix" {
		t.Fatalf("Indonesia = %v", body)
	}
	if _, body := read("id=77&type=movie&region=fr"); body["available"] != false {
		t.Fatalf("France should have nothing: %v", body)
	}
	if status, _ := read("id=77&type=person"); status != 400 {
		t.Fatalf("bad type accepted: %d", status)
	}
}
