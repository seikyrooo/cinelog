package controllers

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Exports from Letterboxd and IMDb carry no TMDB id, so each title is looked up
// on TMDB before the import. That costs one request per title, hence the lower cap.
const (
	maxExternalRows   = 1000
	externalLookupers = 8
)

// tmdbLookup is what an external export knows about a title.
type tmdbLookup struct {
	imdbID string // "tt0111161", IMDb only
	title  string
	year   string
	tv     bool
}

// externalFormat names the export a CSV header comes from, or "" for none.
func externalFormat(col map[string]int) string {
	if _, ok := col["letterboxd uri"]; ok {
		return "letterboxd"
	}
	_, hasConst := col["const"]
	_, hasType := col["title type"]
	if hasConst && hasType {
		return "imdb"
	}
	return ""
}

// parseExternal reads the rows of a Letterboxd or IMDb CSV after its header.
// Letterboxd's watchlist.csv has the same columns as watched.csv, so the file
// name decides between the two.
func parseExternal(format, filename string, r *csv.Reader, get func([]string, string) string) ([]libraryRow, error) {
	var rows []libraryRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("the CSV is malformed")
		}
		row := libraryRow{Status: "completed"}
		switch format {
		case "letterboxd":
			stars, _ := strconv.ParseFloat(get(rec, "rating"), 64)
			row.Rating = stars * 2
			row.Review = get(rec, "review")
			date := get(rec, "watched date")
			if date == "" {
				date = get(rec, "date")
			}
			row.CompletedAt = parseDay(date)
			if strings.Contains(strings.ToLower(filename), "watchlist") {
				row.Status, row.CompletedAt = "plan_to_watch", nil
			}
			row.lookup = &tmdbLookup{title: get(rec, "name"), year: get(rec, "year")}
		case "imdb":
			kind := strings.ToLower(strings.ReplaceAll(get(rec, "title type"), " ", ""))
			if strings.Contains(kind, "episode") {
				continue
			}
			rating, _ := strconv.ParseFloat(get(rec, "your rating"), 64)
			row.Rating = rating
			row.CompletedAt = parseDay(get(rec, "date rated"))
			if rating == 0 {
				row.Status, row.CompletedAt = "plan_to_watch", nil
			}
			row.lookup = &tmdbLookup{imdbID: get(rec, "const"), title: get(rec, "title"), year: get(rec, "year"), tv: strings.Contains(kind, "series")}
		}
		row.Title = row.lookup.title
		row.Year = row.lookup.year
		rows = append(rows, row)
	}
	return rows, nil
}

func parseDay(s string) *time.Time {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	if err != nil {
		return parseTimeCell(s)
	}
	return &t
}

type tmdbMatch struct {
	id   int
	kind string
}

// resolveLookups fills TMDBID and MediaType of rows that came from an external
// export. Rows without a match keep TMDBID 0; the count of those is returned.
func resolveLookups(rows []libraryRow) (unmatched int) {
	var (
		mu    sync.Mutex
		cache = map[tmdbLookup]tmdbMatch{}
		jobs  = make(chan int)
		wg    sync.WaitGroup
	)
	for w := 0; w < externalLookupers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				key := *rows[i].lookup
				mu.Lock()
				m, seen := cache[key]
				mu.Unlock()
				if !seen {
					m = lookupTMDB(key)
					mu.Lock()
					cache[key] = m
					mu.Unlock()
				}
				rows[i].TMDBID, rows[i].MediaType = m.id, m.kind
			}
		}()
	}
	for i := range rows {
		if rows[i].lookup != nil {
			jobs <- i
		}
	}
	close(jobs)
	wg.Wait()

	for _, r := range rows {
		if r.lookup != nil && r.TMDBID == 0 {
			unmatched++
		}
	}
	return unmatched
}

func lookupTMDB(l tmdbLookup) tmdbMatch {
	type hit struct {
		ID int `json:"id"`
	}
	if l.imdbID != "" {
		var found struct {
			Movies []hit `json:"movie_results"`
			Shows  []hit `json:"tv_results"`
		}
		if tmdbGetRetry("/find/"+l.imdbID, url.Values{"external_source": {"imdb_id"}}, &found) != nil {
			return tmdbMatch{}
		}
		if l.tv && len(found.Shows) > 0 {
			return tmdbMatch{found.Shows[0].ID, "tv"}
		}
		if len(found.Movies) > 0 {
			return tmdbMatch{found.Movies[0].ID, "movie"}
		}
		if len(found.Shows) > 0 {
			return tmdbMatch{found.Shows[0].ID, "tv"}
		}
		return tmdbMatch{}
	}
	if l.title == "" {
		return tmdbMatch{}
	}
	// Letterboxd lists films; the year tells remakes apart. Searching without the
	// year only happens when the search with it came back empty, never after an
	// error, so a failed request cannot pick the wrong film.
	for _, withYear := range []bool{true, false} {
		q := url.Values{"query": {l.title}}
		if withYear {
			if l.year == "" {
				continue
			}
			q.Set("year", l.year)
		}
		var res struct {
			Results []hit `json:"results"`
		}
		if tmdbGetRetry("/search/movie", q, &res) != nil {
			return tmdbMatch{}
		}
		if len(res.Results) > 0 {
			return tmdbMatch{res.Results[0].ID, "movie"}
		}
	}
	return tmdbMatch{}
}

// tmdbGetRetry tries once more after a short pause; TMDB answers 429 when many
// lookups run at once.
func tmdbGetRetry(path string, query url.Values, out any) error {
	err := tmdbGet(path, query, out)
	if err != nil {
		time.Sleep(time.Second)
		err = tmdbGet(path, query, out)
	}
	return err
}
