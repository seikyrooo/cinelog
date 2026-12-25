package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// errTMDBNotFound means TMDB answered and has nothing under that id, as
// opposed to not answering at all.
var errTMDBNotFound = errors.New("tmdb: not found")

// tmdbGet fetches a TMDB v3 path such as "/movie/550" and decodes the JSON body into out.
func tmdbGet(path string, query url.Values, out any) error {
	if query == nil {
		query = url.Values{}
	}
	query.Set("api_key", getTMDBApiKey())
	resp, err := tmdbHttpClient.Get("https://api.themoviedb.org/3" + path + "?" + query.Encode())
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return errTMDBNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tmdb %s: status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
