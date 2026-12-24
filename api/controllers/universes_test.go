package controllers

import "testing"

func TestUniverseMergesCollectionsInReleaseOrder(t *testing.T) {
	fakeTMDBRoutes(t, map[string]string{
		"/3/collection/119":    `{"parts":[{"id":122,"title":"The Return of the King","release_date":"2003-12-01"},{"id":120,"title":"The Fellowship of the Ring","release_date":"2001-12-18"}]}`,
		"/3/collection/121938": `{"parts":[{"id":49051,"title":"An Unexpected Journey","release_date":"2012-11-26"},{"id":999,"title":"Untitled","release_date":""}]}`,
	})
	u, ok := findUniverse("middle-earth")
	if !ok {
		t.Fatal("middle-earth missing")
	}
	items, err := universeItems(u)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, it := range items {
		ids = append(ids, it.ID)
		if it.MediaType != "movie" {
			t.Errorf("%s has media_type %q", it.Title, it.MediaType)
		}
	}
	if len(ids) != 4 || ids[0] != 120 || ids[1] != 122 || ids[2] != 49051 || ids[3] != 999 {
		t.Errorf("order = %v, want 120 122 49051 then the undated 999", ids)
	}
}

func TestUniverseSlugsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, u := range universes {
		if seen[u.Slug] {
			t.Errorf("duplicate slug %s", u.Slug)
		}
		seen[u.Slug] = true
		if len(u.collections) == 0 && u.companies == "" {
			t.Errorf("%s has no source", u.Slug)
		}
	}
}
