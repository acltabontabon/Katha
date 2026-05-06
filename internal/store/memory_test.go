package store

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/acltabontabon/katha/internal/domain"
)

func TestMemoryChapterRepositoryRecentAndGet(t *testing.T) {
	ctx := context.Background()
	r := NewMemoryChapterRepository()
	tr := domain.TimeRange{
		Preset: domain.RangeWeekly,
		From:   time.Now().Add(-time.Hour),
		To:     time.Now(),
	}
	cl := "Memory line to keep."
	k := domain.Katha{
		Range: tr,
		Source: domain.ChapterSourceTouched{
			Provider: "github", MainSources: 1, SmallerTouches: 0, ScannedSources: 1,
		},
		Chapter: domain.ChapterNarrative{
			Title:       "A",
			OpeningLine: "Open.",
			Body:        []string{"Body one. Two.", "Body two. Two."},
			ClosingLine: &cl,
			Tags:        []string{"alpha", "beta"},
		},
		Material: domain.ChapterMaterial{
			Fragments: []domain.MaterialFragment{{Source: "org/r", Label: "r", Details: []string{"d1"}}},
			Thread:    domain.MaterialThread{Label: "shape", Summary: "S."},
		},
		Generation: domain.GenerationInfo{
			Provider: "ollama", ModelName: "m",
			Diagnostics: domain.GenerationDiagnostics{},
		},
	}
	if err := r.SaveChapter(ctx, &k, domain.SourceActivityCounts{}); err != nil {
		t.Fatal(err)
	}
	sum, err := r.ListRecentChapters(ctx, 10)
	if err != nil || len(sum) != 1 {
		t.Fatalf("list %v err=%v", sum, err)
	}
	got, err := r.GetChapter(ctx, sum[0].ID)
	if err != nil || got.ChapterTitle() != "A" {
		t.Fatalf("get err=%v title=%q", err, got.ChapterTitle())
	}
	titles, err := r.RecentChapterTitles(ctx, 5)
	if err != nil || len(titles) != 1 || titles[0] != "A" {
		t.Fatalf("titles %v err=%v", titles, err)
	}
	lines, err := r.RecentChapterClosingLines(ctx, 5)
	if err != nil || len(lines) != 1 || lines[0] != "Memory line to keep." {
		t.Fatalf("RecentChapterClosingLines %v err=%v", lines, err)
	}
	hints, err := r.RecentChapterNarrativeHints(ctx, 5)
	if err != nil || len(hints) != 1 || !strings.Contains(hints[0], "A") {
		t.Fatalf("RecentChapterNarrativeHints %v err=%v", hints, err)
	}
	dedup, err := r.RecentChaptersForDedup(ctx, 5)
	if err != nil || len(dedup) != 1 {
		t.Fatalf("RecentChaptersForDedup %v err=%v", dedup, err)
	}
	if dedup[0].ClosingLine != "Memory line to keep." || len(dedup[0].MaterialSources) != 1 || dedup[0].MaterialSources[0] != "org/r" {
		t.Fatalf("dedup %+v", dedup[0])
	}
	if dedup[0].RangePreset != domain.RangeWeekly {
		t.Fatalf("RangePreset: got %q want weekly", dedup[0].RangePreset)
	}
}
