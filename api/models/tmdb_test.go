package models

import "testing"

func TestRuntimeFallsBackToAiredEpisode(t *testing.T) {
	d := TMDBDetail{LastEpisodeToAir: &TMDBNextEpisode{Runtime: 52}}
	if got := d.RuntimeMinutes(); got != 52 {
		t.Errorf("runtime = %d, want 52 from the last aired episode", got)
	}
	d = TMDBDetail{EpisodeRunTime: []int{40, 50}, LastEpisodeToAir: &TMDBNextEpisode{Runtime: 90}}
	if got := d.RuntimeMinutes(); got != 45 {
		t.Errorf("runtime = %d, want the average 45", got)
	}
}
