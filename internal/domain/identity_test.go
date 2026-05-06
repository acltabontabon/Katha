package domain

import (
	"testing"
	"time"
)

func TestSameChapterIdentity_trueWhenPresetRangeAndSourcesMatch(t *testing.T) {
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	tr := TimeRange{Preset: RangeMonthly, From: from, To: to}
	frags := []MaterialFragment{{Source: "Acme/Katha", Label: "K"}}
	prev := RecentChapterDedup{
		RangePreset:     RangeMonthly,
		RangeStart:      from.UTC().Format(time.RFC3339Nano),
		RangeEnd:        to.UTC().Format(time.RFC3339Nano),
		MaterialSources: []string{"acme/katha"},
	}
	if !SameChapterIdentity(tr, frags, prev) {
		t.Fatal("expected same identity for matching preset, bounds, and normalized sources")
	}
}

func TestSameChapterIdentity_falseWhenPresetDiffers(t *testing.T) {
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	tr := TimeRange{Preset: RangeWeekly, From: from, To: to}
	frags := []MaterialFragment{{Source: "acme/katha"}}
	prev := RecentChapterDedup{
		RangePreset:     RangeMonthly,
		RangeStart:      from.UTC().Format(time.RFC3339Nano),
		RangeEnd:        to.UTC().Format(time.RFC3339Nano),
		MaterialSources: []string{"acme/katha"},
	}
	if SameChapterIdentity(tr, frags, prev) {
		t.Fatal("expected different identity when preset differs")
	}
}
