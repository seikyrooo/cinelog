package controllers

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// fakeTMDBRoutes answers each TMDB path with its own body; unknown paths get no results.
func fakeTMDBRoutes(t *testing.T, routes map[string]string) {
	t.Helper()
	original := tmdbHttpClient.Transport
	tmdbHttpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		key := r.URL.Path
		if q := r.URL.Query().Get("query"); q != "" {
			key += "?" + q + "&" + r.URL.Query().Get("year")
		}
		body, ok := routes[key]
		if !ok {
			body = `{"results":[],"movie_results":[],"tv_results":[]}`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	t.Cleanup(func() { tmdbHttpClient.Transport = original })
}

func TestImportLetterboxdRatings(t *testing.T) {
	fakeTMDBRoutes(t, map[string]string{
		"/3/search/movie?Parasite&2019":    `{"results":[{"id":496243}]}`,
		"/3/search/movie?Not A Real Film&": `{"results":[]}`,
	})
	csvData := "Date,Name,Year,Letterboxd URI,Rating\n" +
		"2024-05-01,Parasite,2019,https://boxd.it/x,4.5\n" +
		"2024-05-02,Not A Real Film,,https://boxd.it/y,3\n"
	rows, err := parseImport([]byte(csvData), "ratings.csv")
	if err != nil {
		t.Fatal(err)
	}
	if unmatched := resolveLookups(rows); unmatched != 1 {
		t.Fatalf("unmatched = %d, want 1", unmatched)
	}
	p := rows[0]
	if p.TMDBID != 496243 || p.MediaType != "movie" || p.Rating != 9 || p.Status != "completed" || p.CompletedAt.Format("2006-01-02") != "2024-05-01" {
		t.Errorf("Parasite row = %+v", p)
	}

	rows, _ = parseImport([]byte(csvData), "watchlist.csv")
	if rows[0].Status != "plan_to_watch" || rows[0].CompletedAt != nil {
		t.Errorf("watchlist row = %+v, want plan_to_watch without a date", rows[0])
	}
}

func TestImportIMDbRatings(t *testing.T) {
	fakeTMDBRoutes(t, map[string]string{
		"/3/find/tt0111161": `{"movie_results":[{"id":278}],"tv_results":[]}`,
		"/3/find/tt0903747": `{"movie_results":[],"tv_results":[{"id":1396}]}`,
	})
	csvData := "Const,Your Rating,Date Rated,Title,Original Title,URL,Title Type,IMDb Rating,Runtime (mins),Year\n" +
		"tt0111161,10,2023-01-02,The Shawshank Redemption,,,Movie,9.3,142,1994\n" +
		"tt0903747,9,2023-02-03,Breaking Bad,,,TV Series,9.5,49,2008\n" +
		"tt0959621,8,2023-02-04,Pilot,,,TV Episode,9.0,58,2008\n"
	rows, err := parseImport([]byte(csvData), "ratings.csv")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2 (episodes are skipped)", len(rows))
	}
	if unmatched := resolveLookups(rows); unmatched != 0 {
		t.Fatalf("unmatched = %d", unmatched)
	}
	if rows[0].TMDBID != 278 || rows[0].MediaType != "movie" || rows[0].Rating != 10 {
		t.Errorf("movie row = %+v", rows[0])
	}
	if rows[1].TMDBID != 1396 || rows[1].MediaType != "tv" {
		t.Errorf("series row = %+v", rows[1])
	}
}
