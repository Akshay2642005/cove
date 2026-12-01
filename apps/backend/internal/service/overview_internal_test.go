package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestOverviewCacheKeyScopesProjectAndRange(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 7)
	projectA := uuid.New()
	projectB := uuid.New()

	base := overviewCacheKey(projectA, from, to)

	if base != overviewCacheKey(projectA, from, to) {
		t.Fatal("same project and range must produce the same key")
	}
	if base == overviewCacheKey(projectB, from, to) {
		t.Fatal("different projects must not share a cache key")
	}
	if base == overviewCacheKey(projectA, from.AddDate(0, 0, -1), to) {
		t.Fatal("different ranges must not share a cache key")
	}
}
