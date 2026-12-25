package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

type fakeTMDB func(*http.Request) (*http.Response, error)

func (f fakeTMDB) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The search cache keeps each title's media type, taken from ?type= when
// TMDB leaves it out. Values read from a request must stay the same after the
// handler returns: a browser sends its next request on the same connection,
// and that request must not rewrite what the cache holds.
func TestCachedSearchKeepsMediaType(t *testing.T) {
	app := newTestApp(t)
	tmdb := fakeTMDB(func(r *http.Request) (*http.Response, error) {
		body := `{"results":[{"id":95396,"name":"Severance","first_air_date":"2022-02-17","vote_count":900}]}`
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	original := http.DefaultTransport
	http.DefaultTransport = tmdb
	t.Cleanup(func() { http.DefaultTransport = original })

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go app.Listener(ln)
	t.Cleanup(func() { app.Shutdown() })

	// Two browser tabs, each on its own keep-alive connection.
	tab := func() *http.Client { return &http.Client{Transport: &http.Transport{MaxConnsPerHost: 1}} }
	first, second := tab(), tab()
	base := "http://" + ln.Addr().String()
	get := func(client *http.Client, path string) []map[string]any {
		res, err := client.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var body struct {
			Data []map[string]any `json:"data"`
		}
		raw, _ := io.ReadAll(res.Body)
		json.Unmarshal(raw, &body)
		return body.Data
	}

	if got := get(first, "/api/search?q=severance&type=tv"); len(got) == 0 || got[0]["media_type"] != "tv" {
		t.Fatalf("first search: %v", got)
	}
	// The first tab moves on while the second asks for the same search.
	get(first, "/api/tv/season?id=95396&season=1")
	if got := get(second, "/api/search?q=severance&type=tv"); len(got) == 0 || got[0]["media_type"] != "tv" {
		t.Fatalf("cached search from another tab: media_type %q", got[0]["media_type"])
	}
}
