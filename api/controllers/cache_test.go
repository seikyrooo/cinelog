package controllers

import (
	"fmt"
	"testing"
	"time"
)

func resetCache() {
	cacheMu.Lock()
	tmdbCache = make(map[string]cacheEntry)
	cacheMu.Unlock()
}

func TestCacheExpiredEntriesAreEvictedWhenFull(t *testing.T) {
	resetCache()
	t.Cleanup(resetCache)

	for i := 0; i < maxCacheEntries; i++ {
		saveToCache(fmt.Sprintf("old-%d", i), i, -time.Second) // sudah kedaluwarsa
	}
	saveToCache("fresh", "value", time.Minute)

	if n := len(tmdbCache); n != 1 {
		t.Fatalf("cache size = %d, want 1 (only the fresh entry)", n)
	}
	if v, ok := getFromCache("fresh"); !ok || v != "value" {
		t.Fatalf("fresh entry missing after eviction")
	}
}

func TestCacheStaysBoundedWhenAllEntriesAreValid(t *testing.T) {
	resetCache()
	t.Cleanup(resetCache)

	for i := 0; i < maxCacheEntries*3; i++ {
		saveToCache(fmt.Sprintf("k-%d", i), i, time.Hour)
	}
	if n := len(tmdbCache); n > maxCacheEntries {
		t.Fatalf("cache size = %d, want <= %d", n, maxCacheEntries)
	}
}
