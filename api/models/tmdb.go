package models

import "strings"

type TMDBMedia struct {
	ID           int     `json:"id"`
	Title        string  `json:"title,omitempty"`
	Name         string  `json:"name,omitempty"`
	Overview     string  `json:"overview"`
	PosterPath   string  `json:"poster_path"`
	BackdropPath string  `json:"backdrop_path"`
	ReleaseDate  string  `json:"release_date,omitempty"`
	FirstAirDate string  `json:"first_air_date,omitempty"`
	MediaType    string  `json:"media_type,omitempty"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    int     `json:"vote_count,omitempty"`
	Popularity   float64 `json:"popularity,omitempty"`
}

type TMDBResponse struct {
	Page         int         `json:"page"`
	Results      []TMDBMedia `json:"results"`
	TotalPages   int         `json:"total_pages"`
	TotalResults int         `json:"total_results"`
}

type TMDBCast struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Character   string `json:"character"`
	ProfilePath string `json:"profile_path"`
}

type TMDBCrew struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Job  string `json:"job"`
}

type TMDBCredits struct {
	Cast []TMDBCast `json:"cast"`
	Crew []TMDBCrew `json:"crew"`
}

type TMDBNextEpisode struct {
	AirDate       string `json:"air_date"`
	EpisodeNumber int    `json:"episode_number"`
	Name          string `json:"name"`
	SeasonNumber  int    `json:"season_number"`
	Runtime       int    `json:"runtime"`
}

type TMDBSeasonItem struct {
	ID           int    `json:"id"`
	SeasonNumber int    `json:"season_number"`
	Name         string `json:"name"`
	EpisodeCount int    `json:"episode_count"`
	AirDate      string `json:"air_date"`
	PosterPath   string `json:"poster_path"`
}

type TMDBDetail struct {
	ID               int              `json:"id"`
	Title            string           `json:"title,omitempty"`
	Name             string           `json:"name,omitempty"`
	Overview         string           `json:"overview"`
	PosterPath       string           `json:"poster_path"`
	BackdropPath     string           `json:"backdrop_path"`
	ReleaseDate      string           `json:"release_date,omitempty"`
	FirstAirDate     string           `json:"first_air_date,omitempty"`
	VoteAverage      float64          `json:"vote_average"`
	Status           string           `json:"status"`
	NumberOfSeasons  int              `json:"number_of_seasons"`
	NumberOfEpisodes int              `json:"number_of_episodes"`
	NextEpisodeToAir *TMDBNextEpisode `json:"next_episode_to_air"`
	LastEpisodeToAir *TMDBNextEpisode `json:"last_episode_to_air"`
	Credits          *TMDBCredits     `json:"credits"`
	CreatedBy        []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"created_by"`
	Seasons        []TMDBSeasonItem `json:"seasons"`
	Runtime        int              `json:"runtime,omitempty"`
	EpisodeRunTime []int            `json:"episode_run_time,omitempty"`
	Genres         []TMDBGenre      `json:"genres,omitempty"`
	Tagline        string           `json:"tagline,omitempty"`

	BelongsToCollection *struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"belongs_to_collection"`
	Videos *struct {
		Results []TMDBVideo `json:"results"`
	} `json:"videos"`
	// Movies carry age ratings in release_dates, series in content_ratings.
	ReleaseDates *struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Dates   []struct {
				Certification string `json:"certification"`
			} `json:"release_dates"`
		} `json:"results"`
	} `json:"release_dates"`
	ContentRatings *struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Rating  string `json:"rating"`
		} `json:"results"`
	} `json:"content_ratings"`
}

type TMDBVideo struct {
	Key      string `json:"key"`
	Name     string `json:"name"`
	Site     string `json:"site"`
	Type     string `json:"type"`
	Official bool   `json:"official"`
}

// Certification returns the age rating for the first of the countries that
// has one, and that country's code.
func (d TMDBDetail) Certification(countries ...string) (rating, country string) {
	for _, want := range countries {
		if d.ReleaseDates != nil {
			for _, r := range d.ReleaseDates.Results {
				if r.Country != want {
					continue
				}
				for _, rd := range r.Dates {
					if c := strings.TrimSpace(rd.Certification); c != "" {
						return c, want
					}
				}
			}
		}
		if d.ContentRatings != nil {
			for _, r := range d.ContentRatings.Results {
				if r.Country == want && strings.TrimSpace(r.Rating) != "" {
					return strings.TrimSpace(r.Rating), want
				}
			}
		}
	}
	return "", ""
}

// Trailer picks a YouTube trailer, official ones first, then a teaser.
func (d TMDBDetail) Trailer() *TMDBVideo {
	if d.Videos == nil {
		return nil
	}
	var best *TMDBVideo
	score := func(v TMDBVideo) int {
		s := 0
		if v.Type == "Trailer" {
			s += 2
		}
		if v.Official {
			s++
		}
		return s
	}
	for i, v := range d.Videos.Results {
		if v.Site != "YouTube" || v.Key == "" || (v.Type != "Trailer" && v.Type != "Teaser") {
			continue
		}
		if best == nil || score(v) > score(*best) {
			best = &d.Videos.Results[i]
		}
	}
	return best
}

type TMDBGenre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// RuntimeMinutes returns a movie's length, or the average episode length of a series.
func (d TMDBDetail) RuntimeMinutes() int {
	if d.Runtime > 0 {
		return d.Runtime
	}
	total, n := 0, 0
	for _, m := range d.EpisodeRunTime {
		if m > 0 {
			total += m
			n++
		}
	}
	if n > 0 {
		return total / n
	}
	// Many series leave episode_run_time empty; one aired episode is a fair estimate.
	for _, ep := range []*TMDBNextEpisode{d.LastEpisodeToAir, d.NextEpisodeToAir} {
		if ep != nil && ep.Runtime > 0 {
			return ep.Runtime
		}
	}
	return 0
}

// GenreList joins the genre names as "Drama, Crime".
func (d TMDBDetail) GenreList() string {
	names := make([]string, 0, len(d.Genres))
	for _, g := range d.Genres {
		if g.Name != "" {
			names = append(names, g.Name)
		}
	}
	return strings.Join(names, ", ")
}
