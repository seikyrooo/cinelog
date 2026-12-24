package controllers

import (
	"testing"

	"cinelog-api/models"
)

func TestRankRecommendations(t *testing.T) {
	seeds := []models.Media{{Title: "Arrival"}, {Title: "Interstellar"}}
	m := func(id int, vote float64) models.TMDBMedia {
		return models.TMDBMedia{ID: id, MediaType: "movie", Title: "t", PosterPath: "/p.jpg", VoteAverage: vote}
	}
	lists := [][]models.TMDBMedia{
		{m(1, 7.0), m(2, 8.5), m(3, 9.0)},
		{m(1, 7.0), m(4, 6.0), {ID: 5, MediaType: "movie", VoteAverage: 9.9}},
	}
	got := rankRecommendations(seeds, lists, map[string]bool{"movie:3": true})

	var ids []int
	for _, r := range got {
		ids = append(ids, r.ID)
	}
	// 1 is suggested by both seeds; 3 is owned; 5 has no poster.
	if len(ids) != 3 || ids[0] != 1 || ids[1] != 2 || ids[2] != 4 {
		t.Fatalf("ids = %v, want [1 2 4]", ids)
	}
	if len(got[0].Because) != 2 || got[0].Because[0] != "Arrival" || got[0].Because[1] != "Interstellar" {
		t.Errorf("because = %v", got[0].Because)
	}
}
